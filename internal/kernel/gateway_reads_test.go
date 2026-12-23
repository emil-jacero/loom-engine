package kernel

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// readThrough makes one call as a package tool does, with the address of the
// launch as its web proxy.
func readThrough(t *testing.T, server *httptest.Server, proxy, method, address string) (int, string, error) {
	t.Helper()
	at, err := url.Parse(proxy)
	if err != nil {
		t.Fatal(err)
	}
	transport := server.Client().Transport.(*http.Transport).Clone()
	transport.Proxy = http.ProxyURL(at)
	defer transport.CloseIdleConnections()
	req, err := http.NewRequest(method, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := transport.RoundTrip(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body), err
}

func TestAReadPassesOnlyForAHostThatTheStepNames(t *testing.T) {
	served := 0
	packages := func(w http.ResponseWriter, _ *http.Request) {
		served++
		io.WriteString(w, "a package") //nolint:errcheck
	}
	secure := httptest.NewTLSServer(http.HandlerFunc(packages))
	defer secure.Close()
	plain := newHTTPServer(t, http.HandlerFunc(packages))
	other := newHTTPServer(t, http.HandlerFunc(packages))
	hostOf := func(s *httptest.Server) string { return s.Listener.Addr().String() }
	_, port, _ := strings.Cut(hostOf(plain), ":")

	store := callStore(t)
	_, l := openGateway(t, store, `{}`, Grant{Hosts: []string{hostOf(secure), hostOf(plain), "localhost:" + port}})
	proxy := l.ProxyURL()
	for _, s := range []*httptest.Server{secure, plain} {
		if status, body, err := readThrough(t, s, proxy, "GET", s.URL+"/p.tar.gz"); err != nil || status != 200 || body != "a package" {
			t.Fatalf("%s: got %d %q %v", s.URL, status, body, err)
		}
	}
	served = 0
	refused := []struct{ method, address, reason string }{
		{"GET", other.URL + "/p", "no grant to read from the host " + hostOf(other)},
		{"GET", "https://" + hostOf(other) + "/p", "no grant to read from the host " + hostOf(other)},
		{"POST", plain.URL + "/upload", "POST is no read"},
	}
	for _, c := range refused {
		status, body, err := readThrough(t, plain, proxy, c.method, c.address)
		if err == nil && (status != 403 || !strings.Contains(body, c.reason)) {
			t.Errorf("%s %s: got %d %q", c.method, c.address, status, body)
		}
	}
	// A name that leads inside is not read, although the step names it.
	if status, body, err := readThrough(t, plain, proxy, "GET", "http://localhost:"+port+"/p"); err != nil || status != 502 || !strings.Contains(body, "an address inside") {
		t.Errorf("a name that leads inside: got %d %q %v", status, body, err)
	}
	// No token, and the token of nobody.
	for _, login := range []string{"", "loom:0123@"} {
		if status, _, err := readThrough(t, plain, "http://"+login+l.gateway.address, "GET", plain.URL); err != nil || status != 407 {
			t.Errorf("the login %q: got %d %v", login, status, err)
		}
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if status, _, err := readThrough(t, plain, proxy, "GET", plain.URL+"/p"); err != nil || status != 403 {
		t.Errorf("after the launch: got %d %v", status, err)
	}
	if served != 0 {
		t.Fatalf("%d refused reads reached a host", served)
	}

	calls := outsideCalls(t, store, callRun)
	if len(calls) != 7 {
		t.Fatalf("got %d entries: %v", len(calls), calls)
	}
	// The first read is the encrypted one: its host and sizes, and nothing of
	// what was read.
	first, second := calls[0], calls[1]
	if first.Outcome != OutsidePassed || first.Host != hostOf(secure) || first.Method != "CONNECT" || first.Path != "" ||
		first.Sent == 0 || first.Received == 0 || first.Reply != nil || first.Grant == nil || first.Acts[0].Name != ActRead {
		t.Errorf("the encrypted read: %+v", first)
	}
	if second.Outcome != OutsidePassed || second.HTTPStatus != 200 || second.Received != 9 || second.Path != "/p.tar.gz" {
		t.Errorf("the plain read: %+v", second)
	}
	for i, c := range refused {
		if got := calls[2+i]; got.Outcome != OutsideRefused || !strings.Contains(got.Reason, c.reason) {
			t.Errorf("refusal %d: %+v", i, got)
		}
	}
}

func TestAHostWithNoPortIsItsUsualOne(t *testing.T) {
	grants := []Grant{{Connection: "forge"}, {Hosts: []string{"pypi.org", "a.example:8443"}}}
	for _, c := range []struct {
		host, port string
		encrypted  bool
		want       bool
	}{
		{"pypi.org", "443", true, true}, {"pypi.org", "80", false, true}, {"pypi.org", "22", true, false},
		{"pypi.org", "80", true, false}, {"sub.pypi.org", "443", true, false},
		{"a.example", "8443", true, true}, {"a.example", "443", true, false},
	} {
		if g, _ := grantForHost(grants, c.host, c.port, c.encrypted); (g != nil) != c.want {
			t.Errorf("%+v: got %v", c, g)
		}
	}
}
