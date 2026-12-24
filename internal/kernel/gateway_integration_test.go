//go:build integration

package kernel

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cgi"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// These tests run the module test/modules/outside as a step, on a real Dagger
// engine. The step calls stand-in services through the gateway, with curl and
// git. No test reaches a real service through it.

// outsideOutput is what the step hands over.
type outsideOutput struct {
	Printed string   `json:"printed"`
	Exit    int      `json:"exit"`
	Found   []string `json:"found"`
}

// runOutside runs one step with the script, the grants and the file of
// connections through the kernel, and returns the run and its output.
func runOutside(t *testing.T, store *SQLite, connections, script string, grants ...Grant) (string, outsideOutput) {
	t.Helper()
	return runOutsideLooking(t, store, connections, script, standInKey, grants...)
}

// runOutsideLooking is runOutside with a step that looks for the given text.
func runOutsideLooking(t *testing.T, store *SQLite, connections, script, lookFor string, grants ...Grant) (string, outsideOutput) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	t.Setenv("LOOM_CONNECTIONS", writeConnections(t, connections))
	runner := testRunner(t, "", store)
	first, _, _ := strings.Cut(script, "\n")
	address, asked := strings.CutPrefix(first, moduleReads)
	if !asked {
		address = ""
	}
	config, err := json.Marshal(map[string]any{
		"module_reads": address,
		"script":       script, "dagger_api": strings.HasPrefix(script, withDaggerAPI), "look_for": []string{lookFor[:9], lookFor[9:]},
		"ask_for": []string{"env://STANDIN_KEY", "file:///proc/self/environ", "cmd://printenv STANDIN_KEY"}})
	if err != nil {
		t.Fatal(err)
	}
	top := Topology{Schema: SchemaV1, Name: "toy", Entry: "ship", Steps: []Step{{ID: "ship", Kind: KindAgent,
		Module: repoPath(t, "test/modules/outside"), Config: config, Grants: grants, Takes: []Take{},
		Gives: []Give{{Name: "printed", MediaType: "application/json"}, {Name: "exit", MediaType: "application/json"}, {Name: "found", MediaType: "application/json"}},
		On:    map[string]string{"done": TerminalDeliver}}}}
	r := NewRun(NewRunID(), repoPath(t, "test/modules/outside"), "", top, []byte(`{"question": "?"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	k := &Kernel{Store: store, Runner: runner, Artifacts: store.Artifacts, Timeout: 4 * time.Minute}
	if err := k.Serve(ctx, 0, true); err != nil {
		t.Fatal(err)
	}
	entries, err := store.Journal(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Event == EventStepEnd {
			var body struct {
				Output outsideOutput `json:"output"`
			}
			if err := json.Unmarshal(e.Body, &body); err == nil && body.Output.Printed != "" {
				t.Logf("the step printed:\n%s\nand found: %v", body.Output.Printed, body.Output.Found)
				return r.ID, body.Output
			}
		}
	}
	for _, e := range entries {
		t.Logf("%d %s %s %s", e.Seq, e.Event, e.Attrs, e.Body)
	}
	t.Fatal("the step handed over nothing")
	return "", outsideOutput{}
}

// gitService serves a bare repo over HTTP to whoever sends the key, as a git
// forge does, with git's own http-backend. It also answers any other path
// with the headers that it got.
func gitService(t *testing.T) (*outsideService, string) {
	t.Helper()
	root := t.TempDir()
	repo := filepath.Join(root, "shop.git")
	for _, args := range [][]string{{"init", "-q", "--bare", "-b", "main", repo}, {"-C", repo, "config", "http.receivepack", "true"}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	backend := &cgi.Handler{Path: git, Args: []string{"http-backend"}, Env: []string{"GIT_PROJECT_ROOT=" + root, "GIT_HTTP_EXPORT_ALL=1"}, InheritEnv: []string{"PATH"}}
	want := basicAuth("x-access-token", standInKey)
	s := &outsideService{}
	s.Server = newHTTPServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.got = append(s.got, r)
		s.mu.Unlock()
		if r.Header.Get("Authorization") != want {
			w.Header().Set("WWW-Authenticate", "Basic")
			http.Error(w, "who are you", http.StatusUnauthorized)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/shop.git/") {
			// git sends a large push in chunks. A forge takes them, and Go's
			// cgi handler does not, so the stand-in reads the body first.
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			r.Body, r.ContentLength, r.TransferEncoding = io.NopCloser(bytes.NewReader(body)), int64(len(body)), nil
			backend.ServeHTTP(w, r)
			return
		}
		json.NewEncoder(w).Encode(r.Header) //nolint:errcheck
	}))
	return s, repo
}

const pushScript = `
set -e
echo "the step has: $(env | cut -d= -f1 | tr '\n' ' ')"
echo "address backwards: $(printf %s "$LOOM_CONNECTION_SERVICE" | rev)"
echo "== a plain call"
curl -sS -i "$LOOM_CONNECTION_SERVICE/items"
echo
echo "== git"
export GIT_TERMINAL_PROMPT=0
git config --global user.name step && git config --global user.email step@example.invalid
git config --global init.defaultBranch main
git clone -q "$LOOM_CONNECTION_SERVICE/shop.git" /shop
cd /shop
echo one > a.txt && git add . && git commit -q -m "one"
git push -q origin HEAD:main && echo "pushed a small commit"
head -c 3000000 /dev/urandom > big.bin && git add . && git commit -q -m "three megabytes"
git push -q origin HEAD:main && echo "pushed a large commit"
git clone -q "$LOOM_CONNECTION_SERVICE/shop.git" /again && ls -l /again/big.bin
`

// Points 1, 2 and 5 of the plan: the service saw the key, and the step, which
// printed and searched everything that it could read, did not.
func TestAStepUsesAServiceWithoutTheKey(t *testing.T) {
	t.Setenv("STANDIN_KEY", standInKey)
	service, repo := gitService(t)
	store := callStore(t)
	connections := serviceConnection(service.URL, `, "user": "x-access-token"`)
	run, out := runOutside(t, store, connections, pushScript, Grant{Connection: "service", Acts: []string{"GET", "POST"}, On: []string{"/items", "/shop.git/*"}})
	if out.Exit != 0 {
		t.Fatalf("the script ended with %d", out.Exit)
	}
	if len(out.Found) != 0 {
		t.Fatalf("the step found the key: %v", out.Found)
	}
	if want := basicAuth("x-access-token", standInKey); service.calls() == 0 || service.got[0].Header.Get("Authorization") != want {
		t.Fatal("the service did not see the key")
	}
	log, err := exec.Command("git", "-C", repo, "log", "--format=%s", "main").Output()
	if err != nil || string(log) != "three megabytes\none\n" {
		t.Fatalf("the repo holds %q, %v", log, err)
	}
	noKeyInStore(t, store)
	noKeyInFolder(t, filepath.Dir(store.Artifacts.Dir))

	// The step gave its address away, and the address is worth nothing now.
	_, rest, _ := strings.Cut(out.Printed, "address backwards: ")
	line, _, _ := strings.Cut(rest, "\n")
	address := []byte(line)
	slices.Reverse(address)
	before := service.calls()
	resp, err := lastClient(t).Get(string(address) + "/items")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	said, _ := io.ReadAll(resp.Body)
	t.Logf("after the launch, %s gives %d: %s", address, resp.StatusCode, said)
	if resp.StatusCode != http.StatusForbidden || service.calls() != before {
		t.Fatal("the address works after its launch")
	}
	for _, c := range outsideCalls(t, store, run) {
		t.Logf("journal: %s %s %v %s %d", c.Outcome, c.Method, c.Acts, c.Reason, c.HTTPStatus)
	}
}

// The control of the test above: the step does find a text that it can read,
// in the environment of the module and of the container, and in a file.
func TestTheStepFindsWhatItCanRead(t *testing.T) {
	const there = "/usr/local/sbin:/usr"
	_, out := runOutsideLooking(t, callStore(t), `{}`, `printf %s "$PATH" > /planted; echo done`, there)
	for _, want := range []string{"module: variable PATH", "container: in an environment", "container: /planted"} {
		if !slices.Contains(out.Found, want) {
			t.Errorf("the step did not find %q in %v", want, out.Found)
		}
	}
}

// noKeyInFolder reads the raw files of LOOM_HOME.
func noKeyInFolder(t *testing.T, dir string) {
	t.Helper()
	err := filepath.WalkDir(dir, func(path string, e os.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			return err
		}
		data, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(data), standInKey) {
			t.Errorf("the file %s holds the key", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
