package view_test

import (
	"io"
	"net/http"
	"net/http/httptest"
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

func TestTheViewerWithATokenRefusesTheAPIWithoutIt(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: the viewer with a token serves the run list to a request with neither the token nor its cookie
	resp := serve(withToken(t), get(otherAddr, "/api/runs"))
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET /api/runs with no token and no cookie: status %d, want 401", resp.StatusCode)
	}
}

func TestTheViewerWithATokenRefusesThePageWithoutIt(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: the token check covers the API but not the page, so GET / is served with no token
	resp := serve(withToken(t), get(otherAddr, "/"))
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET / with no token and no cookie: status %d, want 401", resp.StatusCode)
	}
}

func TestTheViewerRefusesAWrongToken(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: the viewer serves a request whose ?token= is not its token, as when it checks only that a token is there
	resp := serve(withToken(t), get(otherAddr, "/?token=wrong-"+theToken))
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET / with a wrong token: status %d, want 401", resp.StatusCode)
	}
}

func TestTheViewerRefusesAWrongCookie(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: the viewer serves a request whose loom_view cookie does not hold what its token set, as when it checks only that the cookie is there
	r := get(otherAddr, "/api/runs")
	r.AddCookie(&http.Cookie{Name: "loom_view", Value: "wrong"})
	resp := serve(withToken(t), r)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET /api/runs with the cookie loom_view=wrong: status %d, want 401", resp.StatusCode)
	}
}

// viewCookie returns the cookie loom_view that resp sets, or nil.
func viewCookie(resp *http.Response) *http.Cookie {
	for _, c := range resp.Cookies() {
		if c.Name == "loom_view" {
			return c
		}
	}
	return nil
}

func TestTheTokenGetsThePageAndAStrictCookie(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: the request with the right token does not get the page, or the cookie loom_view it sets is missing, readable by scripts or not SameSite=Strict
	resp := serve(withToken(t), get(otherAddr, "/?token="+theToken))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET / with the token: status %d, want 200 and the page", resp.StatusCode)
	}
	c := viewCookie(resp)
	if c == nil {
		t.Fatalf("GET / with the token sets the cookies %v, want loom_view", resp.Cookies())
	}
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
		t.Fatalf("the cookie loom_view is HttpOnly=%v SameSite=%v, want HttpOnly and SameSite=Strict", c.HttpOnly, c.SameSite)
	}
}

func TestTheCookieAloneIsEnough(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: a later request that carries only the cookie loom_view set by the token is refused
	h := withToken(t)
	c := viewCookie(serve(h, get(otherAddr, "/?token="+theToken)))
	if c == nil {
		t.Fatal("GET / with the token set no cookie loom_view")
	}
	r := get(otherAddr, "/api/runs")
	r.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
	resp := serve(h, r)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/runs with only the cookie loom_view: status %d, want 200", resp.StatusCode)
	}
}
