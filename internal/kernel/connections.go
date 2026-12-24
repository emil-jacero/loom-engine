package kernel

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Connection is one account at an outside service that a person has
// connected. It is an entry in a file of the person, outside every repo
// (ConnectionsFile). It holds where the credential is found, and never the
// credential.
type Connection struct {
	// Connector names the code that knows the service: http or github.
	Connector string `json:"connector"`
	// URL is the address of the service. APIURL is the address of its web
	// API, for a connector whose service has two addresses.
	URL    string `json:"url,omitempty"`
	APIURL string `json:"api_url,omitempty"`
	// Credential is env://NAME, file://PATH or cmd://COMMAND. The kernel
	// reads it at the moment of a call.
	Credential string `json:"credential"`
	// User and Header say how an http connection sends the credential: as
	// the password of User, or as the value of Header. With neither it is a
	// bearer token.
	User   string `json:"user,omitempty"`
	Header string `json:"header,omitempty"`
	// Acts are the acts that the connection allows at most. On limits what
	// they may act on, and Workflows which workflows may use the connection.
	// An empty On or Workflows sets no limit.
	Acts      []string `json:"acts"`
	On        []string `json:"on,omitempty"`
	Workflows []string `json:"workflows,omitempty"`
}

// ConnectionsFile returns the path of the person's file of connections: the
// variable LOOM_CONNECTIONS, or loom/connections.json in the folder for
// settings of the person.
func ConnectionsFile() (string, error) {
	if path := os.Getenv("LOOM_CONNECTIONS"); path != "" {
		return path, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("connections: %w: set LOOM_CONNECTIONS to the file", err)
	}
	return filepath.Join(dir, "loom", "connections.json"), nil
}

// ReadConnections reads a file of connections, by name. A file that is not
// there holds none.
func ReadConnections(path string) (map[string]Connection, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]Connection{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("connections: %w", err)
	}
	var file struct {
		Connections map[string]Connection `json:"connections"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("connections: %s: %w", path, err)
	}
	for _, name := range slices.Sorted(maps.Keys(file.Connections)) {
		c := file.Connections[name]
		if err := checkName(name); err != nil {
			return nil, fmt.Errorf("connections: %s: the name %q %w", path, name, err)
		}
		if err := c.settle(); err != nil {
			return nil, fmt.Errorf("connections: %s: the connection %s %w", path, name, err)
		}
		file.Connections[name] = c
	}
	if file.Connections == nil {
		file.Connections = map[string]Connection{}
	}
	return file.Connections, nil
}

// settle fills in what the connector knows and refuses an entry that is not
// well formed. No message holds the value of the field credential or an
// address, because a person may have written the key itself there.
func (c *Connection) settle() error {
	k, ok := connectors[c.Connector]
	if !ok {
		return fmt.Errorf("has the unknown connector %q (connectors: %s)", c.Connector, strings.Join(slices.Sorted(maps.Keys(connectors)), ", "))
	}
	if err := k.settle(c); err != nil {
		return err
	}
	for _, address := range []string{c.URL, c.APIURL} {
		if address == "" {
			continue
		}
		u, err := url.Parse(address)
		if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return errors.New("has an address that is no plain web address: give https://HOST/PATH, with no name, no key and no query in it")
		}
		if u.Scheme != "https" && !(u.Scheme == "http" && isLoopback(u.Hostname())) {
			return errors.New("has an address that is not https, and a credential goes out over https only")
		}
	}
	scheme, rest, ok := strings.Cut(c.Credential, "://")
	if !ok || rest == "" || !slices.Contains([]string{"env", "file", "cmd"}, scheme) {
		return errors.New("has a credential that says no place: give env://NAME, file://PATH or cmd://COMMAND, and never the key itself")
	}
	if len(c.Acts) == 0 {
		return errors.New("allows no act: list in acts what may be done through it at most")
	}
	for _, act := range c.Acts {
		if err := k.checkAct(act); err != nil {
			return err
		}
	}
	for _, on := range c.On {
		if err := checkPattern(on); err != nil {
			return fmt.Errorf("has the entry %q in on, which %w", on, err)
		}
	}
	return nil
}

// CheckConnections checks the grants of a step against the connections of the
// person: each connection is there, is for the workflow, and allows each act
// that the step asks for and all that it wants to act on. The gateway checks each call again.
func CheckConnections(workflow, step string, grants []Grant, connections map[string]Connection) error {
	for _, g := range grants {
		if g.Connection == "" {
			continue
		}
		c, ok := connections[g.Connection]
		if !ok {
			return fmt.Errorf("step %s needs the connection %q, which the file of connections does not have", step, g.Connection)
		}
		if len(c.Workflows) > 0 && !slices.Contains(c.Workflows, workflow) {
			return fmt.Errorf("step %s needs the connection %q, which is not for the workflow %s", step, g.Connection, workflow)
		}
		for _, act := range g.Acts {
			if err := connectors[c.Connector].checkAct(act); err != nil {
				return fmt.Errorf("step %s: the grant for the connection %q %w", step, g.Connection, err)
			}
			if !slices.Contains(c.Acts, act) {
				return fmt.Errorf("step %s asks for the act %s at the connection %q, which does not allow it", step, act, g.Connection)
			}
		}
		for _, on := range g.On {
			if one, ok := connectors[c.Connector].(thingChecker); ok {
				if err := one.checkThing(on); err != nil {
					return fmt.Errorf("step %s: the grant for the connection %q %w", step, g.Connection, err)
				}
			}
			if !c.allowsOn(on) {
				return fmt.Errorf("step %s asks for %q at the connection %q, which allows only %s", step, on, g.Connection, strings.Join(c.On, ", "))
			}
		}
	}
	return nil
}

// allowsOn reports whether the connection allows everything that an entry of
// a grant covers. The entry * asks for no more than the connection allows.
func (c Connection) allowsOn(on string) bool {
	if len(c.On) == 0 || on == "*" {
		return true
	}
	// Any run will do for {run}: the ids have one form.
	start, open := strings.CutSuffix(strings.ReplaceAll(on, runPlaceholder, "r-000000"), "*")
	return slices.ContainsFunc(c.On, func(allowed string) bool {
		if !open {
			return patternCovers(allowed, start)
		}
		// Everything that begins with start has to be covered.
		if limit, ok := strings.CutSuffix(allowed, "*"); ok {
			return strings.HasPrefix(start, limit)
		}
		return strings.HasPrefix(start, allowed+"#")
	})
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}

// envOfCredentials returns the names of the variables that hold the
// credential of a connection.
func envOfCredentials(connections map[string]Connection) []string {
	var names []string
	for _, c := range connections {
		if name, ok := strings.CutPrefix(c.Credential, "env://"); ok {
			names = append(names, name)
		}
	}
	return names
}

// minCredential is the fewest characters of a credential. The gateway takes
// the credential out of every reply, and a shorter text could be part of the
// reply by chance.
const minCredential = 8

// credentialTime is how long the command for a credential may take. A
// variable, so that a test can lower it.
var credentialTime = 30 * time.Second

// readCredential reads the credential of a connection from its place. The
// error says what went wrong and holds nothing of what was read, nor of the
// place, because a person may have written the key itself there.
func (c Connection) readCredential(ctx context.Context) (string, error) {
	scheme, rest, _ := strings.Cut(c.Credential, "://")
	var raw string
	switch scheme {
	case "env":
		if raw = os.Getenv(rest); raw == "" {
			return "", errors.New("the variable that it names is not set")
		}
	case "file":
		data, err := os.ReadFile(rest)
		if err != nil {
			var at *fs.PathError
			if errors.As(err, &at) {
				err = at.Err
			}
			return "", fmt.Errorf("the file that it names: %w", err)
		}
		raw = string(data)
	case "cmd":
		ctx, cancel := context.WithTimeout(ctx, credentialTime)
		defer cancel()
		cmd := exec.CommandContext(ctx, "sh", "-c", rest)
		// A session of its own has no terminal, so the command cannot wait
		// for an answer there. It is also a process group, so what the
		// command started ends with it.
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
		cmd.WaitDelay = time.Second
		// The output of the command, its errors too, can hold the key.
		out, err := cmd.Output()
		var exit *exec.ExitError
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			return "", fmt.Errorf("the command for it did not end within %s", credentialTime)
		case ctx.Err() != nil:
			return "", errors.New("the call ended before the command for it")
		case errors.As(err, &exit):
			return "", fmt.Errorf("the command for it ended with %s", exit.ProcessState)
		case err != nil:
			return "", errors.New("the command for it could not be run")
		}
		raw = string(out)
	}
	key := strings.TrimSpace(raw)
	if len(key) < minCredential {
		return "", fmt.Errorf("it has fewer than %d characters", minCredential)
	}
	if strings.ContainsFunc(key, func(r rune) bool { return r < ' ' || r == 0x7f }) {
		return "", errors.New("it holds a line break or another control character")
	}
	return key, nil
}

// basicAuth is the value of the header Authorization for a user and a
// password.
func basicAuth(user, password string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+password))
}

// setHeader sets one header and returns the secret texts that it holds, in
// the forms in which a reply could give them back.
func setHeader(h http.Header, name, value, key string) []string {
	h.Set(name, value)
	_, encoded, _ := strings.Cut(value, " ")
	return []string{key, encoded}
}
