package kernel

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Act is what a call does and what it acts on, as a connector says it. On is
// a text of the connector, such as a path or the name of a repo. A part of
// the thing follows after a #, such as a branch of a repo.
type Act struct {
	Name string `json:"act"`
	On   string `json:"on"`
}

func (a Act) String() string { return a.Name + " on " + a.On }

// connectorCall is all that a connector gets to see of a call. It holds no
// credential, and no address of the service.
type connectorCall struct {
	Method string
	// Segments is the path after the address of the connection, split at
	// each slash and decoded. No segment is empty but the last one, and none
	// is a dot or two dots.
	Segments []string
	Path     string // the same path, as it was sent
	Query    map[string][]string
	Start    []byte // the start of the body
	Whole    bool   // Start is the whole body
}

// connector is the code that knows one kind of outside service. judge says
// which acts a call is, and refuses with an error what it cannot read. It
// reaches nothing: a connector may become a WebAssembly module later.
type connector interface {
	// settle fills in and checks what a connection of this kind needs.
	settle(c *Connection) error
	// checkAct refuses the name of an act that the connector does not know.
	checkAct(name string) error
	// reads reports whether an act that it knows changes nothing outside.
	reads(act string) bool
	// route says at which address of the service a path is, and what is left
	// of the path there.
	route(c Connection, path string) (base, rest string)
	judge(call connectorCall) ([]Act, error)
	// authorize adds the credential to the headers of a call and returns
	// the secret texts that it added.
	authorize(h http.Header, c Connection, path, key string) []string
	// marks are what the service writes in front of a key of its own that it
	// hands out in a reply (scrubber).
	marks(path string) []string
}

// thingChecker is a connector whose things have a form of their own. A grant
// on something else would never cover a call, so a start refuses it.
type thingChecker interface {
	checkThing(on string) error
}

var connectors = map[string]connector{
	"http": httpConnector{},
}

// httpConnector serves a service that Loom knows nothing about. The act of a
// call is its method, and what it acts on is its path. A HEAD is a GET whose
// reply has no body, so it is the act GET.
type httpConnector struct{}

var httpActs = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

func (httpConnector) settle(c *Connection) error {
	if c.URL == "" {
		return errors.New("has no url")
	}
	if c.APIURL != "" {
		return errors.New("has an api_url, which the connector http does not know")
	}
	if c.User != "" && c.Header != "" {
		return errors.New("has a user and a header, and the credential goes out in one way")
	}
	return nil
}

func (httpConnector) checkAct(name string) error {
	for _, act := range httpActs {
		if name == act {
			return nil
		}
	}
	return fmt.Errorf("names the act %q, and the acts of the connector http are the methods %s", name, strings.Join(httpActs, ", "))
}

func (httpConnector) reads(act string) bool { return act == http.MethodGet }

func (httpConnector) marks(string) []string { return nil }

func (httpConnector) route(c Connection, path string) (string, string) { return c.URL, path }

func (k httpConnector) judge(call connectorCall) ([]Act, error) {
	method := call.Method
	if method == http.MethodHead {
		method = http.MethodGet
	}
	if err := k.checkAct(method); err != nil {
		return nil, fmt.Errorf("the method %s is no act", method)
	}
	// A slash inside a segment stays apart from one between two segments.
	inside := strings.NewReplacer("%", "%25", "/", "%2F")
	parts := make([]string, len(call.Segments))
	for i, segment := range call.Segments {
		parts[i] = inside.Replace(segment)
	}
	return []Act{{Name: method, On: "/" + strings.Join(parts, "/")}}, nil
}

func (httpConnector) authorize(h http.Header, c Connection, _, key string) []string {
	switch {
	case c.User != "":
		return setHeader(h, "Authorization", basicAuth(c.User, key), key)
	case c.Header != "":
		h.Set(c.Header, key)
		return []string{key}
	}
	return setHeader(h, "Authorization", "Bearer "+key, key)
}
