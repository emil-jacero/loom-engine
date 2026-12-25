package kernel

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

// build builds the module of a step, and the modules that it calls, before
// the function of the step runs. Only for this time can a container read
// packages. The engine keeps what was built, so the launch after it reads
// none.
//
// Dagger builds a module at the first call of one of its functions, and has
// no command that only builds. So this calls the constructor of each module,
// which is the one function that does nothing of the step. A module that
// another one calls is built in a way of its own (see constructCalled).
func (d Dagger) build(ctx context.Context, dir string, leave *engineLeave, module string) error {
	if leave == nil {
		return nil
	}
	modules, err := modulesOf(module)
	if err != nil {
		return fmt.Errorf("the build of the module: %w", err)
	}
	if slices.ContainsFunc(modules, IsRemoteModuleRef) {
		if err := leave.fetch(true); err != nil {
			return err
		}
	}
	key := ""
	if !IsRemoteModuleRef(module) {
		for _, m := range modules {
			digest := ""
			if !IsRemoteModuleRef(m) {
				if digest, err = DirDigest(m); err != nil {
					return fmt.Errorf("the build of the module: %w", err)
				}
			}
			key += m + "\n" + digest + "\n"
		}
		if leave.of.isBuilt(key) {
			return nil
		}
	}
	if err := leave.setBuilding(true); err != nil {
		return err
	}
	err = d.construct(ctx, dir, leave, modules)
	if closing := leave.setBuilding(false); err == nil {
		err = closing
	}
	if err != nil {
		return fmt.Errorf("the build of the module: %w", err)
	}
	leave.of.nowBuilt(key)
	return nil
}

// stillBuilt is how long a build counts. The engine may drop what it built, to
// make room, and what was used last goes last. With all in its cache a build
// takes under a second.
const stillBuilt = time.Minute

// isBuilt says whether this process built these modules a moment ago.
func (c *ClosedEngine) isBuilt(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return time.Since(c.built[key]) < stillBuilt
}

func (c *ClosedEngine) nowBuilt(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.built == nil {
		c.built = map[string]time.Time{}
	}
	c.built[key] = time.Now()
}

// forgetBuilds has the next launch build its modules again.
func (c *ClosedEngine) forgetBuilds() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.built = nil
}

// clientTarget is the line of a generated Python client that names the module
// the client calls.
var clientTarget = regexp.MustCompile(`(?m)^REF = "([^"]+)"$`)

// modulesOf returns the module, and every module that it calls through a
// generated client, however deep. A client names a module of the same
// repository by its path from the top of the tree of the step module. That
// holds for the clients of the called modules too.
func modulesOf(module string) ([]string, error) {
	if IsRemoteModuleRef(module) {
		return []string{module}, nil
	}
	module, err := filepath.Abs(module)
	if err != nil {
		return nil, err
	}
	all := []string{module}
	for i := 0; i < len(all); i++ {
		if IsRemoteModuleRef(all[i]) {
			continue
		}
		clients, err := filepath.Glob(filepath.Join(all[i], "clients", "*", "src", "dagger_clients", "*", "_target.py"))
		if err != nil {
			return nil, err
		}
		for _, client := range clients {
			src, err := os.ReadFile(client)
			if err != nil {
				return nil, err
			}
			match := clientTarget.FindSubmatch(src)
			if match == nil {
				continue // the client of Dagger's own functions
			}
			called := string(match[1])
			if strings.HasPrefix(called, "/") {
				if called, err = inTree(module, called); err != nil {
					return nil, fmt.Errorf("%s: %w", all[i], err)
				}
			}
			if !slices.Contains(all, called) {
				all = append(all, called)
			}
		}
	}
	return all, nil
}

// treeOf returns the top of the tree of a module: the nearest folder above it
// that holds a repository, as Dagger has it. It is empty when there is none.
func treeOf(module string) string {
	for at := module; ; at = filepath.Dir(at) {
		if _, err := os.Lstat(filepath.Join(at, ".git")); err == nil {
			return at
		}
		if at == filepath.Dir(at) {
			return ""
		}
	}
}

// inTree finds the folder that a client names, from the top of the tree of the
// step module. With no repository Dagger launches no such step. The digests
// still want the files then, and take the nearest folder that fits.
func inTree(step, path string) (string, error) {
	top := treeOf(step)
	at := top
	if top == "" {
		at = step
	}
	for ; ; at = filepath.Dir(at) {
		if info, err := os.Stat(filepath.Join(at, path)); err == nil && info.IsDir() {
			return filepath.Join(at, path), nil
		}
		if top != "" || at == filepath.Dir(at) {
			return "", fmt.Errorf("it calls the module %s, which is not in its tree", path)
		}
	}
}

// construct calls the constructor of each module, in one session.
func (d Dagger) construct(ctx context.Context, dir string, leave *engineLeave, modules []string) error {
	// The session ends with this function, and Pdeathsig follows the thread
	// that started it (see callModule).
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	cmd, err := d.process(ctx, dir, leave.environ(modelEnv(withoutCredentials(os.Environ()), ""), true), "session", "--silent", "--skip-workspace-modules")
	if err != nil {
		return err
	}
	stderr := &tail{max: 4096}
	cmd.Stderr = stderr
	stdin, err := cmd.StdinPipe() // the session ends when this closes
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	var session daggerSession
	line, err := bufio.NewReader(stdout).ReadBytes('\n')
	if err == nil {
		err = json.Unmarshal(line, &session)
	}
	var called []string // from the tree of the module of the step
	for i, module := range modules {
		if err != nil {
			break
		}
		if i > 0 && !IsRemoteModuleRef(module) {
			called = append(called, module)
		} else if err = session.construct(ctx, module); err != nil {
			err = fmt.Errorf("%s: %w", module, err)
		}
	}
	if err == nil && len(called) > 0 {
		err = d.constructCalled(ctx, session, dir, modules[0], called)
	}
	stdin.Close()
	if ended := cmd.Wait(); err != nil {
		return errors.Join(err, ended, errors.New(strings.TrimSpace(stderr.String())))
	}
	return nil
}

// daggerSession is what `dagger session` prints: where the API of its engine
// answers.
type daggerSession struct {
	Port  int    `json:"port"`
	Token string `json:"session_token"`
	// Trace names the trace of the containers that the session starts, where
	// the session does not have it from its own process.
	Trace string `json:"-"`
}

// loadedModule is what the constructor of a module takes.
type loadedModule struct {
	Name    string
	Objects []struct {
		AsObject struct {
			Name        string
			Constructor struct {
				Args []struct {
					Name         string
					DefaultValue *string
					TypeDef      struct {
						Kind     string
						Optional bool
						AsObject struct{ Name string }
					}
				}
			}
		}
	}
}

// emptyObjects says how an empty object of a type is made.
var emptyObjects = map[string]string{
	"Secret":    `setSecret(name: "loom-build", plaintext: "")`,
	"Directory": `directory`,
	"File":      `file(name: "empty", contents: "")`,
}

// construct loads the module and calls its constructor.
func (s daggerSession) construct(ctx context.Context, module string) error {
	loaded, err := s.load(ctx, module)
	if err != nil {
		return err
	}
	return s.callConstructor(ctx, loaded)
}

// load serves the module in the session and says what its constructor takes.
func (s daggerSession) load(ctx context.Context, module string) (loadedModule, error) {
	var loaded struct {
		ModuleSource struct{ AsModule loadedModule }
	}
	err := s.query(ctx, `query($module: String!) { moduleSource(refString: $module) { asModule { serve name objects { asObject {
		name constructor { args { name defaultValue typeDef { kind optional asObject { name } } } } } } } } }`,
		map[string]any{"module": module}, &loaded)
	return loaded.ModuleSource.AsModule, err
}

// callConstructor calls the constructor of a module that the session serves.
// An argument that has to be there is given an empty value.
func (s daggerSession) callConstructor(ctx context.Context, module loadedModule) error {
	name := strings.NewReplacer("-", "", "_", "").Replace(module.Name)
	var given []string
	found := false
	for _, o := range module.Objects {
		if !strings.EqualFold(o.AsObject.Name, name) {
			continue
		}
		found = true
		for _, arg := range o.AsObject.Constructor.Args {
			switch {
			case arg.DefaultValue != nil || arg.TypeDef.Optional:
			case arg.TypeDef.Kind == "STRING_KIND":
				given = append(given, arg.Name+`: ""`)
			case emptyObjects[arg.TypeDef.AsObject.Name] != "":
				var empty map[string]struct{ ID string }
				if err := s.query(ctx, "{ empty: "+emptyObjects[arg.TypeDef.AsObject.Name]+" { id } }", nil, &empty); err != nil {
					return err
				}
				given = append(given, fmt.Sprintf("%s: %q", arg.Name, empty["empty"].ID))
			default:
				return fmt.Errorf("its constructor needs the argument %s, and Loom can give a constructor only a text, a secret, a file or a folder while it builds", arg.Name)
			}
		}
	}
	if !found {
		return fmt.Errorf("no object of it is named after the module %s", module.Name)
	}

	// The schema says how the constructor is spelled.
	var schema struct {
		Type struct{ Fields []struct{ Name string } } `json:"__type"`
	}
	if err := s.query(ctx, `{ __type(name: "Query") { fields { name } } }`, nil, &schema); err != nil {
		return err
	}
	for _, field := range schema.Type.Fields {
		if strings.EqualFold(field.Name, name) {
			call := field.Name
			if len(given) > 0 {
				call += "(" + strings.Join(given, ", ") + ")"
			}
			return s.query(ctx, "{ "+call+" { id } }", nil, nil)
		}
	}
	return fmt.Errorf("the engine serves no constructor for the module %s", module.Name)
}

// query asks the API of the session, and reads the data of the answer into
// the value that into points to.
func (s daggerSession) query(ctx context.Context, query string, variables map[string]any, into any) error {
	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("http://127.0.0.1:%d/query", s.Port), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(s.Token, "")
	if s.Trace != "" {
		req.Header.Set("traceparent", s.Trace)
	}
	// The session is on this computer, so no proxy of the environment counts.
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var answer struct {
		Data   json.RawMessage
		Errors []struct{ Message string }
	}
	if err := json.NewDecoder(res.Body).Decode(&answer); err != nil {
		return fmt.Errorf("the answer of the engine (%s): %w", res.Status, err)
	}
	if len(answer.Errors) > 0 {
		return errors.New(answer.Errors[0].Message)
	}
	if into == nil {
		return nil
	}
	return json.Unmarshal(answer.Data, into)
}
