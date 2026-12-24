package kernel

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// The tests of the gateway go through its HTTP interface, as a step does, to
// a stand-in service on httptest, with a real SQLite store in a temp folder.

const standInKey = "stand-in-key-4711"

// outsideService stands in for an outside service. It keeps what it got.
type outsideService struct {
	*httptest.Server
	mu   sync.Mutex
	got  []*http.Request
	body []string
}

// newOutsideService answers every call with the given handler, or with the
// headers that it got, as some services do.
func newOutsideService(t *testing.T, answer http.HandlerFunc) *outsideService {
	t.Helper()
	s := &outsideService{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		s.got = append(s.got, r)
		s.body = append(s.body, string(body))
		s.mu.Unlock()
		if answer != nil {
			answer(w, r)
			return
		}
		w.Header().Set("X-Seen", r.Header.Get("Authorization"))
		w.Header().Set("Set-Cookie", "session=worth-as-much-as-the-key")
		json.NewEncoder(w).Encode(r.Header) //nolint:errcheck
	}))
	t.Cleanup(s.Close)
	return s
}

func newHTTPServer(t *testing.T, h http.Handler) *httptest.Server {
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return s
}

func (s *outsideService) calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.got)
}

// writeConnections writes a file of connections and returns its path.
func writeConnections(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "connections.json")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// openGateway starts a gateway on loopback with the connections, and opens a
// launch of callRun at callStep with the grants.
func openGateway(t *testing.T, store *SQLite, connections string, grants ...Grant) (*Gateway, *GatewayLaunch) {
	t.Helper()
	proxy, err := StartModelProxy("127.0.0.1:0", "", store)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { proxy.Close() })
	g := NewGateway(store)
	path := writeConnections(t, connections)
	g.Connections = func() (map[string]Connection, error) { return ReadConnections(path) }
	proxy.Serve(g)
	l, err := g.Open(LaunchCaller{Run: callRun, Step: callStep, Workflow: "toy",
		Actor: Actor{Kind: ActorLaunch, Name: "run/" + callRun + "/step/" + callStep + "/visit/1/launch/1", For: &LocalPerson}}, grants)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return g, l
}

// serviceConnection is a file with one connection, service, to the address.
func serviceConnection(address, more string) string {
	return `{"connections": {"service": {"connector": "http", "url": "` + address + `", "credential": "env://STANDIN_KEY", "acts": ["GET", "POST"]` + more + `}}}`
}

// callOut makes one call as a step does and returns its status and body.
func callOut(t *testing.T, method, address, body string, header map[string]string) (int, string, http.Header) {
	t.Helper()
	req, err := http.NewRequest(method, address, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(got), resp.Header
}

// outsideCalls returns the entries of the calls of a run that have ended.
func outsideCalls(t *testing.T, store *SQLite, run string) []OutsideCall {
	t.Helper()
	entries, err := store.Journal(run)
	if err != nil {
		t.Fatal(err)
	}
	var calls []OutsideCall
	for _, e := range entries {
		if e.Event != EventOutsideCall {
			continue
		}
		c, err := ReadOutsideCall(e)
		if err != nil {
			t.Fatal(err)
		}
		calls = append(calls, c)
	}
	return calls
}

// noKeyIn fails when a text holds the key, plain or in base64.
func noKeyIn(t *testing.T, what, text string) {
	t.Helper()
	for _, form := range []string{standInKey, base64.StdEncoding.EncodeToString([]byte(standInKey)), base64.StdEncoding.EncodeToString([]byte("me:" + standInKey))} {
		if strings.Contains(text, form) {
			t.Fatalf("%s holds the key: %s", what, text)
		}
	}
}

// noKeyInStore reads every row of the journal and every body.
func noKeyInStore(t *testing.T, store *SQLite) {
	t.Helper()
	rows, err := store.db.Query(`SELECT attrs || body FROM journal`)
	if err != nil {
		t.Fatal(err)
	}
	var all []string
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			t.Fatal(err)
		}
		all = append(all, text)
	}
	rows.Close()
	rows, err = store.db.Query(`SELECT digest FROM bodies`)
	if err != nil {
		t.Fatal(err)
	}
	var digests []string
	for rows.Next() {
		var d string
		rows.Scan(&d) //nolint:errcheck
		digests = append(digests, d)
	}
	rows.Close()
	for _, d := range digests {
		body, _, err := store.Body(d)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, string(body))
	}
	for _, text := range all {
		noKeyIn(t, "the store", text)
	}
}

func TestTheServiceGetsTheKeyAndTheStepDoesNot(t *testing.T) {
	t.Setenv("STANDIN_KEY", standInKey)
	for name, more := range map[string]string{
		"Bearer " + standInKey: ``,
		"Basic " + base64.StdEncoding.EncodeToString([]byte("me:"+standInKey)): `, "user": "me"`,
	} {
		service := newOutsideService(t, nil)
		store := callStore(t)
		_, l := openGateway(t, store, serviceConnection(service.URL, more), Grant{Connection: "service", Acts: []string{"GET"}, On: []string{"/items"}})
		status, body, header := callOut(t, "GET", l.ConnectionURL("service")+"/items?page=2", "", map[string]string{"Authorization": "Bearer of-the-step", "Cookie": "a=b"})
		if status != 200 || service.calls() != 1 {
			t.Fatalf("got the status %d and %d calls at the service: %s", status, service.calls(), body)
		}
		got := service.got[0]
		if got.Header.Get("Authorization") != name || got.Header.Get("Cookie") != "" || got.URL.String() != "/items?page=2" {
			t.Fatalf("the service got %s with %v", got.URL, got.Header)
		}
		noKeyIn(t, "the reply", body)
		for k, v := range header {
			noKeyIn(t, "the header "+k, strings.Join(v, " "))
		}
		if header.Get("Set-Cookie") != "" {
			t.Fatal("a cookie of the service reached the step")
		}
		noKeyInStore(t, store)
	}
}

func TestACallIsInTheJournalWithItsReply(t *testing.T) {
	t.Setenv("STANDIN_KEY", standInKey)
	store := callStore(t)
	var before []Entry
	service := newOutsideService(t, func(w http.ResponseWriter, r *http.Request) {
		before, _ = store.Journal(callRun)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(201)
		io.WriteString(w, "made") //nolint:errcheck
	})
	grant := Grant{Connection: "service", Acts: []string{"POST"}, On: []string{"/items*"}}
	_, l := openGateway(t, store, serviceConnection(service.URL, ""), grant)
	if status, body, _ := callOut(t, "POST", l.ConnectionURL("service")+"/items", "one", nil); status != 201 || body != "made" {
		t.Fatalf("got %d %q", status, body)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if len(before) != 1 || before[0].Event != EventOutsideCallStart {
		t.Fatalf("while the call was out, the journal held %v", before)
	}
	calls := outsideCalls(t, store, callRun)
	if len(calls) != 1 {
		t.Fatalf("got %d entries", len(calls))
	}
	c := calls[0]
	if c.Step != callStep || c.Actor.Kind != ActorLaunch || c.Actor.For == nil || *c.Actor.For != LocalPerson ||
		c.Connection != "service" || !slices.Equal(c.Acts, []Act{{"POST", "/items"}}) || c.Outcome != OutsidePassed ||
		c.HTTPStatus != 201 || len(c.Grants) != 1 || c.Grants[0].On[0] != "/items*" || c.Sent != 3 || c.Received != 4 {
		t.Fatalf("got the entry %+v", c)
	}
	if c.Reply == nil || !c.Reply.Kept {
		t.Fatalf("the reply is not kept: %+v", c.Reply)
	}
	if body, ok, err := store.Body(c.Reply.Digest); err != nil || !ok || string(body) != "made" {
		t.Fatalf("the kept reply is %q, %v, %v", body, ok, err)
	}
}

func TestAConnectionThatIsNotInTheFileIsNoMissingGrant(t *testing.T) {
	// Fails when: the author of a program looks for a missing grant, and the connection is what is missing
	store := callStore(t)
	g := &Gateway{Journal: store, Connections: func() (map[string]Connection, error) { return nil, nil }}
	_, err := g.Call(t.Context(), LocalPerson, []Grant{{Connection: "gone", Acts: []string{"GET"}, On: []string{"*"}}},
		CallRequest{Method: "GET", Connection: "gone", Path: "/items"})
	var refused *RefusedCall
	if !errors.As(err, &refused) || !strings.Contains(err.Error(), `the file of connections has no connection "gone"`) {
		t.Errorf("got %v", err)
	}
}

func TestACallWithNoGrantDoesNotReachTheService(t *testing.T) {
	t.Setenv("STANDIN_KEY", standInKey)
	service := newOutsideService(t, nil)
	store := callStore(t)
	_, l := openGateway(t, store, serviceConnection(service.URL, `, "on": ["/items*"]`),
		Grant{Connection: "service", Acts: []string{"GET"}, On: []string{"/items", "/items/a*"}})
	base := l.ConnectionURL("service")
	refused := []struct{ method, address, reason string }{
		{"POST", base + "/items", "no grant to POST on /items"},
		{"DELETE", base + "/items", "no grant to DELETE on /items"},
		{"GET", base + "/itemsmore", "no grant to GET on /itemsmore"},
		{"GET", base + "/items/%2E%2E/secret", "not a plain one"},
		{"GET", base + "/items/a..%2F..%2Fsecret", "not a plain one"},
		{"GET", base + "//items", "not a plain one"},
		{"PROPFIND", base + "/items", "the method PROPFIND is no act"},
		{"GET", l.ConnectionURL("unknown") + "/items", `no grant for a connection "unknown"`},
	}
	for _, c := range refused {
		status, body, _ := callOut(t, c.method, c.address, "", nil)
		if status != 403 || !strings.Contains(body, c.reason) {
			t.Errorf("%s %s: got %d %q, want the reason %q", c.method, c.address, status, body, c.reason)
		}
	}
	// A grant on everything reaches no further than the connection.
	_, all := openGateway(t, callStore(t), serviceConnection(service.URL, `, "on": ["/items*"]`), Grant{Connection: "service", Acts: []string{"GET"}, On: []string{"*"}})
	if status, body, _ := callOut(t, "GET", all.ConnectionURL("service")+"/other", "", nil); status != 403 || !strings.Contains(body, "does not allow to GET on /other") {
		t.Errorf("a grant on everything: got %d %q", status, body)
	}
	if service.calls() != 0 {
		t.Fatalf("%d refused calls reached the service", service.calls())
	}
	calls := outsideCalls(t, store, callRun)
	if len(calls) != len(refused) {
		t.Fatalf("the journal holds %d refusals, want %d", len(calls), len(refused))
	}
	for i, c := range calls {
		if c.Outcome != OutsideRefused || !strings.Contains(c.Reason, refused[i].reason) || c.Grants != nil {
			t.Errorf("entry %d: %+v", i, c)
		}
	}
}

func TestTheAddressEndsWithTheLaunch(t *testing.T) {
	t.Setenv("STANDIN_KEY", standInKey)
	held := make(chan struct{})
	service := newOutsideService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			w.WriteHeader(200)
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		}
	})
	store := callStore(t)
	_, l := openGateway(t, store, serviceConnection(service.URL, ""), Grant{Connection: "service", Acts: []string{"GET"}, On: []string{"*"}})
	broken := make(chan error, 1)
	go func() {
		resp, err := http.Get(l.ConnectionURL("service") + "/slow")
		close(held)
		if err == nil {
			_, err = io.ReadAll(resp.Body)
			resp.Body.Close()
		}
		broken <- err
	}()
	<-held
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-broken:
		if err == nil {
			t.Fatal("a call under way ended well after its launch")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a call under way went on after its launch")
	}
	status, body, _ := callOut(t, "GET", l.ConnectionURL("service")+"/items", "", nil)
	if status != 403 || !strings.Contains(body, "the launch has ended") || service.calls() != 1 {
		t.Fatalf("got %d %q, and the service got %d calls", status, body, service.calls())
	}
	calls := outsideCalls(t, store, callRun)
	if len(calls) != 2 || calls[0].Outcome != OutsideCut || calls[1].Outcome != OutsideRefused {
		t.Fatalf("got the entries %+v", calls)
	}
	if status, _, _ := callOut(t, "GET", strings.Replace(l.ConnectionURL("service"), l.token, "0123", 1)+"/items", "", nil); status != 403 {
		t.Fatalf("an unknown token got %d", status)
	}
}

func TestACredentialThatCannotBeReadSaysNothingOfIt(t *testing.T) {
	service := newOutsideService(t, nil)
	store := callStore(t)
	file := `{"connections": {"service": {"connector": "http", "url": "` + service.URL + `", "acts": ["GET"],
		"credential": "cmd://echo ` + standInKey + `; echo ` + standInKey + ` >&2; exit 3"}}}`
	_, l := openGateway(t, store, file, Grant{Connection: "service", Acts: []string{"GET"}, On: []string{"*"}})
	status, body, _ := callOut(t, "GET", l.ConnectionURL("service")+"/items", "", nil)
	if status != 502 || service.calls() != 0 {
		t.Fatalf("got %d, and the service got %d calls", status, service.calls())
	}
	noKeyIn(t, "the reply", body)
	noKeyInStore(t, store)
	if calls := outsideCalls(t, store, callRun); calls[0].Outcome != OutsideFailed || !strings.Contains(calls[0].Reason, "exit status 3") {
		t.Fatalf("got %+v", calls[0])
	}
}

func TestACallThatCannotBeRecordedDoesNotGoOut(t *testing.T) {
	t.Setenv("STANDIN_KEY", standInKey)
	service := newOutsideService(t, nil)
	store := callStore(t)
	_, l := openGateway(t, store, serviceConnection(service.URL, ""), Grant{Connection: "service", Acts: []string{"GET"}, On: []string{"*"}})
	if _, err := store.db.Exec(`DROP TABLE journal`); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := callOut(t, "GET", l.ConnectionURL("service")+"/items", "", nil); status != 500 || service.calls() != 0 {
		t.Fatalf("got %d, and the service got %d calls", status, service.calls())
	}
	if err := l.Close(); err == nil {
		t.Fatal("the launch does not know that a call was not recorded")
	}
}

func TestARedirectGoesBackToTheStepWithoutTheKey(t *testing.T) {
	t.Setenv("STANDIN_KEY", standInKey)
	elsewhere := newOutsideService(t, nil)
	var service *outsideService
	service = newOutsideService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/away" {
			w.Header().Set("Location", elsewhere.URL+"/x")
		} else if r.URL.Path == "/a/relative" {
			w.Header().Set("Location", "../items?a=1")
		} else if r.URL.Path == "/rooted" {
			w.Header().Set("Location", "/items")
		} else {
			w.Header().Set("Location", service.URL+"/items")
		}
		w.WriteHeader(302)
	})
	_, l := openGateway(t, callStore(t), serviceConnection(service.URL, ""), Grant{Connection: "service", Acts: []string{"GET"}, On: []string{"*"}})
	base := l.ConnectionURL("service")
	if _, _, h := callOut(t, "GET", base+"/here", "", nil); h.Get("Location") != base+"/items" {
		t.Fatalf("a redirect inside the service leads to %q", h.Get("Location"))
	}
	if _, _, h := callOut(t, "GET", base+"/a/relative", "", nil); h.Get("Location") != base+"/items?a=1" {
		t.Errorf("a relative redirect leads to %q", h.Get("Location"))
	}
	if _, _, h := callOut(t, "GET", base+"/rooted", "", nil); h.Get("Location") != base+"/items" {
		t.Errorf("a redirect with no host leads to %q", h.Get("Location"))
	}
	if _, _, h := callOut(t, "GET", base+"/away", "", nil); h.Get("Location") != elsewhere.URL+"/x" || elsewhere.calls() != 0 {
		t.Fatalf("a redirect away leads to %q, and %d calls went there", h.Get("Location"), elsewhere.calls())
	}
}

func TestAReplyPastTheLimitIsPassedOnAndNotKept(t *testing.T) {
	t.Setenv("STANDIN_KEY", standInKey)
	old := maxKeptReply
	maxKeptReply = 1000
	defer func() { maxKeptReply = old }()
	long := strings.Repeat("0123456789", 500)
	service := newOutsideService(t, func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, long) }) //nolint:errcheck
	store := callStore(t)
	_, l := openGateway(t, store, serviceConnection(service.URL, ""), Grant{Connection: "service", Acts: []string{"GET"}, On: []string{"*"}})
	if _, body, _ := callOut(t, "GET", l.ConnectionURL("service")+"/long", "", nil); body != long {
		t.Fatalf("the step got %d bytes", len(body))
	}
	l.Close() //nolint:errcheck
	if c := outsideCalls(t, store, callRun)[0]; c.Reply.Kept || c.Reply.Size != 5000 || c.Outcome != OutsidePassed {
		t.Fatalf("got %+v", c.Reply)
	}
}

// Seam 6: a caller that is no step uses the same gateway through one function.
func TestACallerThatIsNoStepUsesTheSameDoor(t *testing.T) {
	t.Setenv("STANDIN_KEY", standInKey)
	service := newOutsideService(t, nil)
	store := callStore(t)
	g, _ := openGateway(t, store, serviceConnection(service.URL, ""))
	by := Actor{Kind: ActorAutomation, Name: "nightly", For: &LocalPerson}
	grants := []Grant{{Connection: "service", Acts: []string{"GET"}, On: []string{"/items"}}}
	reply, err := g.Call(context.Background(), by, grants, CallRequest{Connection: "service", Method: "GET", Path: "/items?a=1"})
	if err != nil || reply.Status != 200 {
		t.Fatalf("got %+v, %v", reply, err)
	}
	noKeyIn(t, "the reply", string(reply.Body))
	_, err = g.Call(context.Background(), by, grants, CallRequest{Connection: "service", Method: "POST", Path: "/items"})
	var refused *RefusedCall
	if !errors.As(err, &refused) || service.calls() != 1 {
		t.Fatalf("got %v, and the service got %d calls", err, service.calls())
	}
	calls := outsideCalls(t, store, "")
	if len(calls) != 2 || calls[0].Call != reply.Call || calls[0].Actor.Name != "nightly" || calls[1].Outcome != OutsideRefused {
		t.Fatalf("got the entries %+v", calls)
	}
}

func TestTheScrubberFindsAKeyThatIsCutInTwo(t *testing.T) {
	text := "before " + standInKey + " between " + standInKey[:9] + " after " + standInKey
	for size := 1; size < 30; size++ {
		s := newScrubber(standInKey)
		var out bytes.Buffer
		for part := range slices.Chunk([]byte(text), size) {
			out.Write(s.next(part))
		}
		out.Write(s.rest())
		want := strings.ReplaceAll(text, standInKey, strings.Repeat("*", len(standInKey)))
		if out.String() != want {
			t.Fatalf("in parts of %d: got %q", size, out.String())
		}
	}
}

func TestTheCutOfAReplySaysNothingOfTheKey(t *testing.T) {
	// Fails when: what the scrubber holds back depends on whether the text could begin the key, so that a step that chooses the text works out the key one character at a time
	for size := 1; size < 60; size++ {
		text := strings.Repeat("x", size)
		for known := 0; known <= min(size, len(standInKey)-1); known++ {
			guess := text[known:] + standInKey[:known]
			if got, want := len(newScrubber(standInKey).next([]byte(guess))), len(newScrubber(standInKey).next([]byte(text))); got != want {
				t.Fatalf("of %d bytes that end with %d of the key %d pass, and of others %d", size, known, got, want)
			}
		}
	}
}

func TestAPartOfAReplyIsNotAskedFor(t *testing.T) {
	// Fails when: a step asks for a reply in two parts and gets the key in two halves, which the gateway does not find
	t.Setenv("STANDIN_KEY", standInKey)
	service := newOutsideService(t, func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "seen.txt", time.Time{}, strings.NewReader("got "+r.Header.Get("Authorization")))
	})
	_, l := openGateway(t, callStore(t), serviceConnection(service.URL, ""), Grant{Connection: "service", Acts: []string{"GET"}, On: []string{"/items"}})
	for _, part := range []string{"bytes=0-19", "bytes=20-"} {
		status, body, _ := callOut(t, "GET", l.ConnectionURL("service")+"/items", "", map[string]string{"Range": part, "If-Range": `"x"`})
		if status != 200 || body != "got Bearer "+strings.Repeat("*", len(standInKey)) {
			t.Errorf("%s: got %d %q", part, status, body)
		}
	}
}

func TestTheEntryNamesEachGrantOfACall(t *testing.T) {
	// Fails when: a push of a branch and a tag that needs two grants names only one of them
	t.Setenv("STANDIN_KEY", standInKey)
	service := newOutsideService(t, nil)
	store := callStore(t)
	_, l := openGateway(t, store, `{"connections": {"forge": {"connector": "github", "url": "`+service.URL+`", "credential": "env://STANDIN_KEY", "acts": ["push", "push-tag"]}}}`,
		Grant{Connection: "forge", Acts: []string{"push"}, On: []string{"a/b#x", "a/b#y"}},
		Grant{Connection: "forge", Acts: []string{"push-tag"}, On: []string{"a/b#tag/v1"}})
	none, some := strings.Repeat("0", 40), strings.Repeat("1", 40)
	body := pkt(none+" "+some+" refs/heads/x\x00report-status") + pkt(none+" "+some+" refs/heads/y") + pkt(none+" "+some+" refs/tags/v1") + "0000PACK"
	if status, text, _ := callOut(t, "POST", l.ConnectionURL("forge")+"/a/b.git/git-receive-pack", body, nil); status != 200 {
		t.Fatalf("got %d %q", status, text)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if c := outsideCalls(t, store, callRun)[0]; len(c.Acts) != 3 || len(c.Grants) != 2 || c.Grants[1].Acts[0] != "push-tag" {
		t.Errorf("the entry holds the acts %v and the grants %+v", c.Acts, c.Grants)
	}
}

func TestAFileOfConnectionsIsChecked(t *testing.T) {
	entry := func(fields string) string { return `{"connections": {"service": {` + fields + `}}}` }
	for text, want := range map[string]string{
		entry(`"connector": "ftp"`):                                                                            `unknown connector "ftp"`,
		entry(`"connector": "http", "acts": ["GET"]`):                                                          "has no url",
		entry(`"connector": "http", "url": "http://example.com"`):                                              "over https only",
		entry(`"connector": "http", "url": "https://a:b@c.com"`):                                               "no plain web address",
		entry(`"connector": "http", "url": "https://example.com", "credential": "ghp_plainkey"`):               "says no place",
		entry(`"connector": "http", "url": "https://example.com", "credential": "env://K"`):                    "allows no act",
		entry(`"connector": "http", "url": "https://example.com", "credential": "env://K", "acts": ["merge"]`): `the act "merge"`,
		entry(`"connector": "http", "key": "x"`):                                                               "unknown field",
	} {
		_, err := ReadConnections(writeConnections(t, text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", text, err, want)
		} else if strings.Contains(err.Error(), "ghp_plainkey") || strings.Contains(err.Error(), "a:b") {
			t.Errorf("the error holds the key: %v", err)
		}
	}
	if got, err := ReadConnections(filepath.Join(t.TempDir(), "none.json")); err != nil || len(got) != 0 {
		t.Fatalf("a missing file gave %v, %v", got, err)
	}
}

func TestAPlaceWithNoCredentialIsNotRepeated(t *testing.T) {
	// Fails when: a person writes the key where its place belongs, and an error or the journal holds it
	for _, scheme := range []string{"env://", "file://"} {
		store := callStore(t)
		_, l := openGateway(t, store, `{"connections": {"service": {"connector": "http", "url": "http://127.0.0.1:1", "acts": ["GET"], "credential": "`+scheme+standInKey+`"}}}`,
			Grant{Connection: "service", Acts: []string{"GET"}, On: []string{"*"}})
		status, body, _ := callOut(t, "GET", l.ConnectionURL("service")+"/items", "", nil)
		if status != 502 {
			t.Errorf("%s: got %d", scheme, status)
		}
		noKeyIn(t, "the reply", body)
		noKeyInStore(t, store)
	}
}

func TestACommandForACredentialThatWaitsIsStopped(t *testing.T) {
	// Fails when: a command that started another one holds up the call, and with it the end of its launch
	old := credentialTime
	credentialTime = 300 * time.Millisecond
	defer func() { credentialTime = old }()
	store := callStore(t)
	_, l := openGateway(t, store, `{"connections": {"service": {"connector": "http", "url": "http://127.0.0.1:1", "acts": ["GET"], "credential": "cmd://sleep 20 | head -1"}}}`,
		Grant{Connection: "service", Acts: []string{"GET"}, On: []string{"*"}})
	started := time.Now()
	if status, _, _ := callOut(t, "GET", l.ConnectionURL("service")+"/items", "", nil); status != 502 {
		t.Errorf("got %d", status)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(started); took > 10*time.Second {
		t.Errorf("the call took %s", took)
	}
	if c := outsideCalls(t, store, callRun)[0]; !strings.Contains(c.Reason, "did not end within") {
		t.Errorf("got %+v", c)
	}
}

func TestAGatewayWithNoPlaceForConnectionsServesOtherSteps(t *testing.T) {
	// Fails when: loom serve needs HOME for steps that reach nothing outside
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "LOOM_CONNECTIONS"} {
		t.Setenv(name, "")
	}
	if _, err := NewGateway(callStore(t)).Connections(); err == nil {
		t.Error("the connections have a place, so this test shows nothing")
	}
}

func TestAReplyThatIsTooLongForACallerIsCut(t *testing.T) {
	// Fails when: a service can fill the memory of the kernel through a caller that is no step, or the caller takes a part for the whole
	t.Setenv("STANDIN_KEY", standInKey)
	old := maxKeptReply
	maxKeptReply = 1000
	t.Cleanup(func() { maxKeptReply = old })
	service := newOutsideService(t, func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, strings.Repeat("0123456789", 5000)) }) //nolint:errcheck
	store := callStore(t)
	g, _ := openGateway(t, store, serviceConnection(service.URL, ""))
	by := Actor{Kind: ActorAutomation, Name: "nightly", For: &LocalPerson}
	host := strings.TrimPrefix(service.URL, "http://")
	for _, req := range []CallRequest{{Connection: "service", Method: "GET", Path: "/items"}, {Method: "GET", URL: service.URL + "/items"}} {
		_, err := g.Call(context.Background(), by, []Grant{{Connection: "service", Acts: []string{"GET"}, On: []string{"*"}}, {Hosts: []string{host}}}, req)
		var broken *BrokenCall
		if !errors.As(err, &broken) || broken.Outcome != OutsideCut || !strings.Contains(broken.Reason, "1000 bytes") {
			t.Errorf("%+v: got %v", req, err)
		}
	}
	for _, c := range outsideCalls(t, store, "") {
		if c.Outcome != OutsideCut || c.Reply != nil && c.Reply.Kept {
			t.Errorf("the entry is %+v", c)
		}
	}
}
