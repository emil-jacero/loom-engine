package view_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The tests of POST /api/outside-calls: the web API with the real gateway on
// a real store, and a service on this computer that keeps what it got.

const outsideKey = "stand-in-key-4711"

type service struct {
	*httptest.Server
	mu   sync.Mutex
	keys []string // the Authorization of each call
}

// newService repeats the headers that it got, as some services do.
func newService(t *testing.T) *service {
	s := &service{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.keys = append(s.keys, r.Header.Get("Authorization"))
		s.mu.Unlock()
		switch r.URL.Path {
		case "/away":
			panic(http.ErrAbortHandler)
		case "/bytes":
			w.Write([]byte{0xff, 0, 0xfe}) //nolint:errcheck
			return
		case "/none":
			w.WriteHeader(http.StatusNotFound)
		}
		w.Header().Set("X-Seen", r.Header.Get("Authorization"))
		body, _ := io.ReadAll(r.Body)
		fmt.Fprintf(w, "%s %s %s, with the key %s", r.Method, r.URL, body, r.Header.Get("Authorization"))
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *service) calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.keys)
}

// newOutside is the web API with the gateway and one connection, service.
func newOutside(t *testing.T, more string) (api, *service) {
	t.Setenv("STANDIN_KEY", outsideKey)
	srv := newService(t)
	file := filepath.Join(t.TempDir(), "connections.json")
	text := fmt.Sprintf(`{"connections": {"service": {"connector": "http", "url": %q, "credential": "env://STANDIN_KEY", "acts": ["GET", "POST"]%s}}}`, srv.URL, more)
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LOOM_CONNECTIONS", file)
	store := emptyStore(t)
	return api{t, store, view.Server{Store: store, Workflows: t.TempDir(), Addr: loopbackAddr, Outside: kernel.NewGateway(store).Call}.Handler()}, srv
}

const nightly = `"actor": {"kind": "automation", "name": "new advisories", "for": {"kind": "person", "name": "local"}}`

// throughService is a call through the connection that a grant for GET and
// POST on /items covers.
func throughService(method, path, more string) string {
	return fmt.Sprintf(`{%s, "grants": [{"connection": "service", "acts": ["GET", "POST"], "on": ["/items*", "/none", "/away", "/bytes"]}],
		"method": %q, "connection": "service", "path": %q%s}`, nightly, method, path, more)
}

func (a api) outside(body string, header ...string) (status int, got map[string]any, raw string) {
	a.t.Helper()
	resp := a.do("POST", "/api/outside-calls", body, append([]string{"Content-Type", "application/json"}, header...)...)
	b, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(b, &got); err != nil {
		a.t.Fatalf("no JSON: %v: %s", err, b)
	}
	return resp.StatusCode, got, string(b)
}

// outsideEntries are the calls of a caller that is no step, as they ended.
func (a api) outsideEntries() []kernel.OutsideCall {
	a.t.Helper()
	entries, err := a.store.Journal("")
	if err != nil {
		a.t.Fatal(err)
	}
	var out []kernel.OutsideCall
	for _, e := range entries {
		if strings.Contains(string(e.Attrs)+string(e.Body), outsideKey) {
			a.t.Errorf("entry %d holds the key", e.Seq)
		}
		if e.Event == kernel.EventOutsideCall {
			c, err := kernel.ReadOutsideCall(e)
			if err != nil {
				a.t.Fatal(err)
			}
			out = append(out, c)
		}
	}
	return out
}

func TestAProgramCallsTheOutsideAndSeesNoKey(t *testing.T) {
	// Fails when: the service gets no key, the program sees it in the body or a header, or the entry does not say who asked and for whom
	a, srv := newOutside(t, "")
	status, got, raw := a.outside(throughService("POST", "/items?a=1", `, "body": "hello", "headers": {"Authorization": "Bearer mine"}`))
	if status != 200 || got["outcome"] != "passed" || got["status"] != 200.0 {
		t.Fatalf("status %d: %s", status, raw)
	}
	if want := "POST /items?a=1 hello, with the key Bearer *****************"; got["body"] != want {
		t.Errorf("the body is %q, want %q", got["body"], want)
	}
	if strings.Contains(raw, outsideKey) || srv.keys[0] != "Bearer "+outsideKey {
		t.Errorf("the service got %q, and the program %s", srv.keys[0], raw)
	}
	calls := a.outsideEntries()
	if len(calls) != 1 || calls[0].Call != got["call"] || calls[0].Run != "" {
		t.Fatalf("the journal holds %+v", calls)
	}
	by := calls[0].Actor
	if by.Kind != "automation" || by.Name != "new advisories" || by.For == nil || *by.For != kernel.LocalPerson {
		t.Errorf("the entry names %+v", by)
	}
	if c := calls[0]; !c.Reply.Kept || len(c.Grants) != 1 || c.HTTPStatus != 200 {
		t.Errorf("the entry is %+v", c)
	}
}

func TestTheStatusOfTheServiceIsNotThatOfTheCall(t *testing.T) {
	// Fails when: a 404 of the service looks like one of Loom, or bytes that are no text come back broken
	a, _ := newOutside(t, "")
	if status, got, raw := a.outside(throughService("GET", "/none", "")); status != 200 || got["status"] != 404.0 || got["outcome"] != "passed" {
		t.Errorf("status %d: %s", status, raw)
	}
	_, got, raw := a.outside(throughService("GET", "/bytes", ""))
	if _, text := got["body"]; text || got["body_base64"] != "/wD+" {
		t.Errorf("the bytes came as %s", raw)
	}
}

func TestACallThatNoGrantCoversIsRefusedAndRecorded(t *testing.T) {
	// Fails when: a call goes out with no grant, on another path, or through a connection that is for workflows only, or the journal does not hold it
	a, srv := newOutside(t, "")
	for name, body := range map[string]string{
		"another path": throughService("GET", "/secrets", ""),
		"another act":  throughService("DELETE", "/items", ""),
		"no grant":     `{` + nightly + `, "grants": [], "method": "GET", "connection": "service", "path": "/items"}`,
		"no list":      `{` + nightly + `, "method": "GET", "connection": "service", "path": "/items"}`,
		"no host":      `{` + nightly + `, "grants": [{"hosts": ["example.org"]}], "method": "GET", "url": "` + srv.URL + `/items"}`,
	} {
		status, got, raw := a.outside(body)
		if status != 403 || got["outcome"] != "refused" || got["error"] == "" {
			t.Errorf("%s: status %d: %s", name, status, raw)
		}
		calls := a.outsideEntries()
		if last := calls[len(calls)-1]; last.Call != got["call"] || last.Outcome != kernel.OutsideRefused {
			t.Errorf("%s: the last entry is %+v", name, last)
		}
	}
	if srv.calls() != 0 {
		t.Errorf("%d refused calls went out", srv.calls())
	}

	a, srv = newOutside(t, `, "workflows": ["ship-it"]`)
	if status, _, raw := a.outside(throughService("GET", "/items", "")); status != 403 || srv.calls() != 0 {
		t.Errorf("a connection for a workflow only: status %d, %d calls: %s", status, srv.calls(), raw)
	}
}

func TestAServiceThatBreaksOffIsToldApartFromARefusal(t *testing.T) {
	// Fails when: a service that is away looks like a refusal, or the error holds the key
	a, _ := newOutside(t, "")
	status, got, raw := a.outside(throughService("GET", "/away", ""))
	if status != 502 || got["outcome"] != "failed" || got["call"] != a.outsideEntries()[0].Call || strings.Contains(raw, outsideKey) {
		t.Errorf("status %d: %s", status, raw)
	}
	t.Setenv("STANDIN_KEY", "")
	if status, got, raw = a.outside(throughService("GET", "/items", "")); status != 502 || got["outcome"] != "failed" {
		t.Errorf("a key that is not there: status %d: %s", status, raw)
	}
	t.Setenv("LOOM_CONNECTIONS", t.TempDir()) // a folder, which is no file of connections
	if status, got, raw = a.outside(throughService("GET", "/items", "")); status != 502 || got["outcome"] != "failed" || len(a.outsideEntries()) != 3 {
		t.Errorf("a file of connections that cannot be read: status %d: %s", status, raw)
	}
}

func TestAPageMakesNoCallToTheOutside(t *testing.T) {
	// Fails when: a page that a person has open acts outside with their keys, be it of another site, of another program here, or of Loom itself
	a, srv := newOutside(t, "")
	body := throughService("GET", "/items", "")
	for _, header := range [][2]string{
		{"Origin", "http://evil.example"}, {"Origin", "null"}, {"Origin", "http://127.0.0.1:3000"}, {"Origin", "http://" + loopbackAddr},
		{"Sec-Fetch-Site", "cross-site"}, {"Sec-Fetch-Site", "same-origin"}, {"Sec-Fetch-Site", "none"},
	} {
		if status, _, raw := a.outside(body, header[0], header[1]); status != 403 {
			t.Errorf("%s %s: status %d: %s", header[0], header[1], status, raw)
		}
	}
	// What a form of another site can send without a question of the browser.
	for _, mediaType := range []string{"text/plain", "application/x-www-form-urlencoded", "multipart/form-data; boundary=x"} {
		if status, _, raw := a.outside(body, "Content-Type", mediaType); status != 400 {
			t.Errorf("%s: status %d: %s", mediaType, status, raw)
		}
	}
	if srv.calls() != 0 || len(a.outsideEntries()) != 0 {
		t.Errorf("%d calls went out, and the journal holds %+v", srv.calls(), a.outsideEntries())
	}
}

func TestAnEngineWithATokenMakesNoCallWithoutIt(t *testing.T) {
	// Fails when: an engine that other computers reach makes a call for a program that has no token
	_, srv := newOutside(t, "")
	store := emptyStore(t)
	h := view.Server{Store: store, Workflows: t.TempDir(), Addr: otherAddr, Token: theToken, Outside: kernel.NewGateway(store).Call}.Handler()
	ask := func(token string) int {
		r := httptest.NewRequest("POST", "/api/outside-calls", strings.NewReader(throughService("GET", "/items", "")))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer "+token)
		return serve(h, r).StatusCode
	}
	if status := ask("wrong"); status != 401 || srv.calls() != 0 {
		t.Errorf("a wrong token: status %d, %d calls", status, srv.calls())
	}
	if status := ask(theToken); status != 200 || srv.calls() != 1 {
		t.Errorf("the token: status %d, %d calls", status, srv.calls())
	}
}

func TestARequestThatIsNoCallYetIsNotRecorded(t *testing.T) {
	// Fails when: Loom guesses at what is missing, takes a launch as the actor, or lets an automation act for nobody
	a, srv := newOutside(t, "")
	grants := `"grants": [{"connection": "service", "acts": ["GET"], "on": ["*"]}]`
	call := `"method": "GET", "connection": "service", "path": "/items"`
	for name, body := range map[string]string{
		"null":                     `null`,
		"two objects":              `{}{}`,
		"no actor":                 `{` + grants + `, ` + call + `}`,
		"a launch":                 `{"actor": {"kind": "launch", "name": "run/r-1/step/x/visit/1/launch/1"}, ` + grants + `, ` + call + `}`,
		"an automation for nobody": `{"actor": {"kind": "automation", "name": "x"}, ` + grants + `, ` + call + `}`,
		"live data for nobody":     `{"actor": {"kind": "live-data", "name": "x"}, ` + grants + `, ` + call + `}`,
		"a grant with no acts":     `{` + nightly + `, "grants": [{"connection": "service", "on": ["*"]}], ` + call + `}`,
		"a value of a memory":      `{` + nightly + `, "grants": [{"connection": "service", "acts": ["GET"], "on": ["*", "{memory:targets/repo}"]}], ` + call + `}`,
		"for no person":            `{"actor": {"kind": "automation", "name": "x", "for": {"kind": "automation", "name": "y"}}, ` + grants + `, ` + call + `}`,
		"a name of two lines":      `{"actor": {"kind": "program", "name": "x\ny"}, ` + grants + `, ` + call + `}`,
		"a space in the query":     `{` + nightly + `, ` + grants + `, "method": "GET", "connection": "service", "path": "/items?q=a b"}`,
		"a bad name of a header":   `{` + nightly + `, ` + grants + `, ` + call + `, "headers": {"X Y": "1"}}`,
		"a header of two lines":    `{` + nightly + `, ` + grants + `, ` + call + `, "headers": {"X-Y": "1\r\nZ: 2"}}`,
		"a body to a host":         `{` + nightly + `, "grants": [{"hosts": ["example.org"]}], "method": "GET", "url": "https://example.org/", "body": "x"}`,
		"no method":                `{` + nightly + `, ` + grants + `, "connection": "service", "path": "/items"}`,
		"a method of two words":    `{` + nightly + `, ` + grants + `, "method": "GET /x", "connection": "service", "path": "/items"}`,
		"no address":               `{` + nightly + `, ` + grants + `, "method": "GET"}`,
		"two addresses":            `{` + nightly + `, ` + grants + `, ` + call + `, "url": "https://example.org/"}`,
		"a login in the url":       `{` + nightly + `, "grants": [{"hosts": ["example.org"]}], "method": "GET", "url": "https://a:b@example.org/"}`,
		"two bodies":               `{` + nightly + `, ` + grants + `, ` + call + `, "body": "x", "body_base64": "eA=="}`,
		"broken base64":            `{` + nightly + `, ` + grants + `, ` + call + `, "body_base64": "%"}`,
		"an unknown field":         `{` + nightly + `, ` + grants + `, ` + call + `, "grant": []}`,
	} {
		if status, got, raw := a.outside(body); status != 400 || got["error"] == "" || got["call"] != nil {
			t.Errorf("%s: status %d: %s", name, status, raw)
		}
	}
	if srv.calls() != 0 || len(a.outsideEntries()) != 0 {
		t.Errorf("%d calls went out, and the journal holds %+v", srv.calls(), a.outsideEntries())
	}
}

func TestAReplyThatIsNotKeptIsStillNamed(t *testing.T) {
	// Fails when: live data fills the store, or its entry no longer says what came back
	a, srv := newOutside(t, "")
	read := `{` + nightly + `, "grants": [{"hosts": ["` + strings.TrimPrefix(srv.URL, "http://") + `"]}], "method": "GET", "url": "` + srv.URL + `/items", "keep_reply": false}`
	for _, body := range []string{throughService("GET", "/items", `, "keep_reply": false`), read} {
		status, got, raw := a.outside(body)
		if status != 200 || got["body"] == "" {
			t.Fatalf("status %d: %s", status, raw)
		}
		calls := a.outsideEntries()
		reply := calls[len(calls)-1].Reply
		if reply == nil || reply.Kept || reply.Size == 0 || reply.Digest == "" {
			t.Fatalf("the entry names the reply %+v", reply)
		}
		if _, kept, err := a.store.Body(reply.Digest); kept || err != nil {
			t.Errorf("the store holds the reply: %v, %v", kept, err)
		}
	}
}
