package view_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The tests of the guard of the viewer server (design.md, Interface sheet,
// Viewer server, Guard): the handler through httptest, so a test sets the
// Host, the Origin, the token and the cookie of each request itself.

// loopbackAddr is the listen address of the viewer on loopback in these
// tests, the default address of loom view.
const loopbackAddr = "127.0.0.1:7420"

// otherAddr is an address that is not a loopback address, the one of the
// scenario "Another address needs the token".
const otherAddr = "100.64.0.1:7420"

// theToken is the token that the viewer on otherAddr was given.
const theToken = "k3J9vQ2xLm8pR4tZ"

// emptyStore opens a new store in a temp folder.
func emptyStore(t *testing.T) *kernel.SQLite {
	t.Helper()
	store, err := kernel.OpenSQLite(filepath.Join(t.TempDir(), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

// onLoopback is the handler of a viewer that listens on loopbackAddr.
func onLoopback(t *testing.T) http.Handler {
	t.Helper()
	return view.Server{Store: emptyStore(t), Workflows: t.TempDir(), Addr: loopbackAddr}.Handler()
}

// withToken is the handler of a viewer that listens on otherAddr with
// theToken.
func withToken(t *testing.T) http.Handler {
	t.Helper()
	return view.Server{Store: emptyStore(t), Workflows: t.TempDir(), Addr: otherAddr, Token: theToken}.Handler()
}

// serve sends one request to h and returns its answer.
func serve(h http.Handler, r *http.Request) *http.Response {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Result()
}

// get is a GET of target with the Host host.
func get(host, target string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, target, nil)
	r.Host = host
	return r
}

func TestTheViewerServesTheHostItListensOn(t *testing.T) {
	// Scenario: A request for another host name is refused
	// Guard: the allowed side of the rule; it holds before the guard exists.
	// Fails when: the guard refuses a request on loopback whose Host is the listen address itself
	resp := serve(onLoopback(t), get(loopbackAddr, "/api/runs"))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/runs with the Host %s: status %d, want 200", loopbackAddr, resp.StatusCode)
	}
}

func TestTheViewerRefusesAnotherHostName(t *testing.T) {
	// Scenario: A request for another host name is refused
	// Fails when: the viewer on loopback serves a request whose Host names another host on its port, evil.example:7420
	resp := serve(onLoopback(t), get("evil.example:7420", "/api/runs"))
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("GET /api/runs with the Host evil.example:7420: status %d, want 403", resp.StatusCode)
	}
}

func TestTheViewerRefusesTheHostOfAnotherPort(t *testing.T) {
	// Scenario: A request for another host name is refused
	// Fails when: the guard compares only the host name of the Host and serves 127.0.0.1 on a port it does not listen on
	resp := serve(onLoopback(t), get("127.0.0.1:7421", "/api/runs"))
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("GET /api/runs with the Host 127.0.0.1:7421: status %d, want 403", resp.StatusCode)
	}
}

func TestTheViewerRefusesThePageToAnotherHostName(t *testing.T) {
	// Scenario: A request for another host name is refused
	// Fails when: the guard covers the API but not the page, so another host name gets GET /
	resp := serve(onLoopback(t), get("evil.example:7420", "/"))
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("GET / with the Host evil.example:7420: status %d, want 403", resp.StatusCode)
	}
}

func TestTheViewerRefusesARequestFromAnotherSite(t *testing.T) {
	// Scenario: A request from another site is refused
	// Fails when: the viewer on loopback serves a request that names the Origin http://evil.example
	r := get(loopbackAddr, "/api/runs")
	r.Header.Set("Origin", "http://evil.example")
	resp := serve(onLoopback(t), r)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("GET /api/runs with the Origin http://evil.example: status %d, want 403", resp.StatusCode)
	}
}

func TestTheViewerRefusesTheOriginOfAnotherLocalPort(t *testing.T) {
	// Scenario: A request from another site is refused
	// Fails when: the guard compares only the host name of the Origin, so a page of another program on 127.0.0.1 reaches the viewer
	r := get(loopbackAddr, "/api/runs")
	r.Header.Set("Origin", "http://127.0.0.1:3000")
	resp := serve(onLoopback(t), r)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("GET /api/runs with the Origin http://127.0.0.1:3000: status %d, want 403", resp.StatusCode)
	}
}

func TestTheViewerServesItsOwnOrigin(t *testing.T) {
	// Scenario: A request from another site is refused
	// Guard: the allowed side of the rule; it holds before the guard exists.
	// Fails when: the guard refuses the page's own Origin http://127.0.0.1:7420, so the page cannot call its API
	r := get(loopbackAddr, "/api/runs")
	r.Header.Set("Origin", "http://"+loopbackAddr)
	resp := serve(onLoopback(t), r)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/runs with the Origin http://%s: status %d, want 200", loopbackAddr, resp.StatusCode)
	}
}

func TestTheViewerServesARequestWithNoOrigin(t *testing.T) {
	// Scenario: A request from another site is refused
	// Guard: the allowed side of the rule; it holds before the guard exists.
	// Fails when: the guard refuses a request that names no Origin, as a typed URL or a plain GET of the browser sends
	resp := serve(onLoopback(t), get(loopbackAddr, "/"))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET / with no Origin: status %d, want 200", resp.StatusCode)
	}
}

func TestARefusedRequestFromAnotherSiteChangesNothing(t *testing.T) {
	// Scenario: A request from another site is refused
	// Fails when: a POST that names the Origin http://evil.example gets past the guard to the routes, or leaves a run in the store
	h := onLoopback(t)
	r := httptest.NewRequest(http.MethodPost, "/api/runs", strings.NewReader(`{"workflow":"stub","question":"why?"}`))
	r.Host = loopbackAddr
	r.Header.Set("Origin", "http://evil.example")
	r.Header.Set("Content-Type", "application/json")
	resp := serve(h, r)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("POST /api/runs with the Origin http://evil.example: status %d, want 403", resp.StatusCode)
	}
	list := serve(h, get(loopbackAddr, "/api/runs"))
	raw, _ := io.ReadAll(list.Body)
	if strings.TrimSpace(string(raw)) != "[]" {
		t.Fatalf("the run list after the refused POST is %s, want []", raw)
	}
}

// bearer sets the header Authorization: Bearer <token> on r, as the run
// page sends the token, and returns r.
func bearer(r *http.Request, token string) *http.Request {
	r.Header.Set("Authorization", "Bearer "+token)
	return r
}

// setsNoCookie fails the test when resp sets a cookie.
func setsNoCookie(t *testing.T, what string, resp *http.Response) {
	t.Helper()
	if cs := resp.Header.Values("Set-Cookie"); len(cs) != 0 {
		t.Errorf("%s sets the cookies %q, want none", what, cs)
	}
}

func TestTheViewerWithATokenRefusesTheAPIWithoutIt(t *testing.T) {
	// Scenario: Another address needs the token
	// Guard: the guard refuses it already; it is the refusing side of the rule.
	// Fails when: the viewer with a token serves the run list to a request that carries the token neither in the header Authorization nor in the query
	resp := serve(withToken(t), get(otherAddr, "/api/runs"))
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET /api/runs with no token: status %d, want 401", resp.StatusCode)
	}
}

func TestTheTokenInTheHeaderGetsTheAPIAndSetsNoCookie(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: the viewer with a token refuses GET /api/runs that carries the header Authorization: Bearer <token>, or its answer sets a cookie
	resp := serve(withToken(t), bearer(get(otherAddr, "/api/runs"), theToken))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/runs with the token in the header: status %d, want 200", resp.StatusCode)
	}
	setsNoCookie(t, "GET /api/runs with the token in the header", resp)
}

func TestTheTokenInTheQueryGetsTheAPIAndSetsNoCookie(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: the viewer with a token refuses GET /api/runs?token=<token>, or its answer sets a cookie, as the cookie loom_view that the token set before
	resp := serve(withToken(t), get(otherAddr, "/api/runs?token="+theToken))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/runs?token= with the token: status %d, want 200", resp.StatusCode)
	}
	setsNoCookie(t, "GET /api/runs?token= with the token", resp)
}

func TestTheViewerRefusesAWrongToken(t *testing.T) {
	// Scenario: Another address needs the token
	// Guard: the guard refuses it already; it is the refusing side of the rule.
	// Fails when: the viewer serves GET /api/runs whose ?token= or Bearer header is not its token, as when it checks only that a token is there
	rows := []struct {
		name string
		req  *http.Request
	}{
		{"a wrong token in the query", get(otherAddr, "/api/runs?token=wrong-"+theToken)},
		{"a wrong token in the header", bearer(get(otherAddr, "/api/runs"), "wrong-"+theToken)},
		{"an empty token in the header", bearer(get(otherAddr, "/api/runs"), "")},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if resp := serve(withToken(t), row.req); resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("GET /api/runs with %s: status %d, want 401", row.name, resp.StatusCode)
			}
		})
	}
}

func TestTheTokenInTheHeaderNeedsTheBearerScheme(t *testing.T) {
	// Scenario: Another address needs the token
	// Guard: the guard refuses it already; it is the refusing side of the rule.
	// Fails when: the viewer serves GET /api/runs whose header Authorization holds the token with no scheme or with the scheme Basic, and not as Bearer <token>
	rows := []struct{ name, value string }{
		{"the token with no scheme", theToken},
		{"the token with the scheme Basic", "Basic " + theToken},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			r := get(otherAddr, "/api/runs")
			r.Header.Set("Authorization", row.value)
			if resp := serve(withToken(t), r); resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("GET /api/runs with the header Authorization: %s: status %d, want 401", row.value, resp.StatusCode)
			}
		})
	}
}

func TestACookieIsNoToken(t *testing.T) {
	// Scenario: A cookie is no token
	// Fails when: the viewer with a token serves GET /api/runs that carries the right token only in a cookie loom_view, as the cookie that the old guard set
	r := get(otherAddr, "/api/runs")
	r.AddCookie(&http.Cookie{Name: "loom_view", Value: theToken})
	if resp := serve(withToken(t), r); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET /api/runs with the token only in the cookie loom_view: status %d, want 401", resp.StatusCode)
	}
}

func TestThePageFilesNeedNoToken(t *testing.T) {
	// Scenario: The page files need no token
	// Fails when: the viewer with a token refuses GET /, /app.js or /style.css with no token, or the page it gives holds the id of a run of the store, or the answer sets a cookie; or GET /index.html with no token is not the file server's redirect to /, which needs no token and sets no cookie
	store := emptyStore(t)
	r := created(t, store, oneStep)
	h := view.Server{Store: store, Workflows: t.TempDir(), Addr: otherAddr, Token: theToken}.Handler()
	t.Run("/index.html", func(t *testing.T) {
		// The file server answers /index.html with a redirect to /; the viewer
		// adds no route of its own for it (owner at verify, F265).
		resp := serve(h, get(otherAddr, "/index.html"))
		if resp.StatusCode != http.StatusMovedPermanently {
			t.Fatalf("GET /index.html with no token: status %d, want 301, the file server's redirect to /", resp.StatusCode)
		}
		loc, err := url.Parse(resp.Header.Get("Location"))
		if err != nil {
			t.Fatalf("GET /index.html with no token: the Location %q: %v", resp.Header.Get("Location"), err)
		}
		if got := (&url.URL{Path: "/index.html"}).ResolveReference(loc).String(); got != "/" {
			t.Errorf("GET /index.html with no token redirects to %q, want /", got)
		}
		setsNoCookie(t, "GET /index.html with no token", resp)
	})
	for _, path := range []string{"/", "/app.js", "/style.css"} {
		t.Run(path, func(t *testing.T) {
			resp := serve(h, get(otherAddr, path))
			raw, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("GET %s with no token: status %d, want 200 and the page", path, resp.StatusCode)
			}
			if strings.Contains(string(raw), r.ID) {
				t.Errorf("GET %s with no token gives the id of the run %s, want a page that holds no run data", path, r.ID)
			}
			setsNoCookie(t, "GET "+path+" with no token", resp)
		})
	}
}

func TestThePrintedURLGetsThePageAndSetsNoCookie(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: GET / with the token in the query, as the URL that loom view printed, does not answer 200 with the page, or sets a cookie
	resp := serve(withToken(t), get(otherAddr, "/?token="+theToken))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET / with the token: status %d, want 200 and the page", resp.StatusCode)
	}
	setsNoCookie(t, "GET / with the token", resp)
}

func TestTheStreamOfARunTakesTheTokenInTheQuery(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: on a viewer with a token, GET /api/runs/{id}/stream?token=<token> of a delivered run does not answer 200 with the event stream and its doc, as the run page opens it with no header; or the same stream with no token is not refused with 401
	store := emptyStore(t)
	r := created(t, store, oneStep)
	begun(t, store, r)
	finished(t, store, r, kernel.Done)
	h := view.Server{Store: store, Workflows: t.TempDir(), Addr: otherAddr, Token: theToken}.Handler()
	path := "/api/runs/" + r.ID + "/stream"

	if resp := serve(h, get(otherAddr, path)); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("GET the stream with no token: status %d, want 401", resp.StatusCode)
	}
	resp := serve(h, get(otherAddr, path+"?token="+theToken))
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("GET the stream with the token in the query: status %d, type %q, want 200 and text/event-stream: %s",
			resp.StatusCode, resp.Header.Get("Content-Type"), raw)
	}
	if !strings.Contains(string(raw), "event: doc") {
		t.Errorf("the stream with the token in the query sends no doc:\n%s", raw)
	}
	setsNoCookie(t, "GET the stream with the token in the query", resp)
}
