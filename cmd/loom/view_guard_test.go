package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
	"time"
)

// The tests of loom view with --addr, a port in use and an interrupt
// (design.md, Seam map: View command). They pick a free port of their own,
// so they do not clash with the tests on the default port 7420.

// freeAddr returns host with a port that nothing listens on now.
func freeAddr(t *testing.T, host string) string {
	t.Helper()
	ln, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	return addr
}

// tokenOf returns the token of the URL that loom view printed for addr: the
// line is http://<addr>/?token=<token>.
func tokenOf(t *testing.T, printed, addr string) string {
	t.Helper()
	prefix := "http://" + addr + "/?token="
	line := strings.TrimSuffix(printed, "\n")
	if strings.Contains(line, "\n") || !strings.HasPrefix(line, prefix) || len(line) == len(prefix) {
		t.Fatalf("loom view --addr %s printed %q, want one line %s<token>", addr, printed, prefix)
	}
	return strings.TrimPrefix(line, prefix)
}

func TestViewOnAnotherAddressPrintsATokenURL(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: loom view --addr with an address that is not loopback prints a URL with no token, or a URL of another address
	fakeWorkflowsEnv(t)
	addr := freeAddr(t, otherAddress(t))
	tokenOf(t, startView(t, "--addr", addr), addr)
}

func TestViewOnAnotherAddressPrintsANewTokenEachTime(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: the token of loom view --addr is fixed, so two starts print the same token
	fakeWorkflowsEnv(t)
	other := otherAddress(t)
	first := freeAddr(t, other)
	second := freeAddr(t, other)
	a := tokenOf(t, startView(t, "--addr", first), first)
	b := tokenOf(t, startView(t, "--addr", second), second)
	if a == b {
		t.Fatalf("two starts of loom view --addr printed the same token %q, want a random token", a)
	}
}

// getWith sends GET url with the header Authorization: Bearer <token> when
// token is not empty, through client, and returns the answer with its body
// read and closed.
func getWith(t *testing.T, client *http.Client, url, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	io.Copy(io.Discard, resp.Body) //nolint:errcheck
	resp.Body.Close()
	return resp
}

func TestViewOnAnotherAddressRefusesTheAPIWithoutTheToken(t *testing.T) {
	// Scenario: Another address needs the token
	// Guard: the guard refuses it already; it is the refusing side of the rule.
	// Fails when: loom view --addr with an address that is not loopback serves GET /api/runs to a request that carries the token neither in the header Authorization nor in the query
	fakeWorkflowsEnv(t)
	addr := freeAddr(t, otherAddress(t))
	startView(t, "--addr", addr)
	resp := getWith(t, http.DefaultClient, "http://"+addr+"/api/runs", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET http://%s/api/runs with no token: status %d, want 401", addr, resp.StatusCode)
	}
}

func TestViewOnAnotherAddressServesThePageFilesWithNoToken(t *testing.T) {
	// Scenario: The page files need no token
	// Fails when: loom view --addr with an address that is not loopback refuses GET / with no token, as the guard of the old cookie did, or sets a cookie in its answer
	fakeWorkflowsEnv(t)
	addr := freeAddr(t, otherAddress(t))
	startView(t, "--addr", addr)
	resp := getWith(t, http.DefaultClient, "http://"+addr+"/", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET http://%s/ with no token: status %d, want 200 and the page", addr, resp.StatusCode)
	}
	if cs := resp.Header.Values("Set-Cookie"); len(cs) != 0 {
		t.Errorf("GET http://%s/ sets the cookies %q, want none", addr, cs)
	}
}

func TestViewOnAnotherAddressTakesThePrintedTokenInTheHeaderOrTheQueryAndSetsNoCookie(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: the URL that loom view --addr prints does not get the page, GET /api/runs with its token in the header Authorization: Bearer or in ?token= is not answered with 200, or any of these answers leaves a cookie in the client, so a later request with no token gets in
	fakeWorkflowsEnv(t)
	addr := freeAddr(t, otherAddress(t))
	printed := strings.TrimSpace(startView(t, "--addr", addr))
	token := tokenOf(t, printed+"\n", addr)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, Timeout: 10 * time.Second}
	api := "http://" + addr + "/api/runs"
	for _, c := range []struct{ what, url, token string }{
		{"the printed URL", printed, ""},
		{"/api/runs with the token in the header", api, token},
		{"/api/runs with the token in the query", api + "?token=" + token, ""},
	} {
		if resp := getWith(t, client, c.url, c.token); resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s: status %d, want 200", c.what, resp.StatusCode)
		}
	}
	u, err := url.Parse(api)
	if err != nil {
		t.Fatal(err)
	}
	if cs := jar.Cookies(u); len(cs) != 0 {
		t.Errorf("the client holds the cookies %v of loom view, want none", cs)
	}
	if resp := getWith(t, client, api, ""); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("GET /api/runs with no token after the printed URL: status %d, want 401", resp.StatusCode)
	}
}

func TestViewOnALoopbackAddrPrintsThatURLWithNoToken(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: loom view --addr with another loopback address does not listen there, or prints a token for a loopback address
	fakeWorkflowsEnv(t)
	addr := freeAddr(t, "127.0.0.1")
	want := "http://" + addr + "/"
	printed := startView(t, "--addr", addr)
	if printed != want+"\n" {
		t.Fatalf("loom view --addr %s printed %q, want %q", addr, printed, want+"\n")
	}
	resp, err := http.Get(want)
	if err != nil {
		t.Fatalf("GET %s: %v", want, err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status %d, want 200 and the page", want, resp.StatusCode)
	}
}

// viewUntilEnd runs loom view with args, cancels it as an interrupt does
// once it has printed its first line, and returns what it printed and the
// error it ended with.
func viewUntilEnd(t *testing.T, args ...string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := &syncBuffer{}
	finished := make(chan error, 1)
	go func() {
		defer func() {
			if p := recover(); p != nil {
				finished <- fmt.Errorf("panic: %v", p)
			}
		}()
		finished <- run(ctx, append([]string{"view"}, args...), out)
	}()
	deadline := time.After(10 * time.Second)
	for {
		select {
		case err := <-finished:
			return out.String(), err
		case <-deadline:
			t.Fatalf("loom view %s did not end in 10 seconds; it printed %q", strings.Join(args, " "), out.String())
		case <-time.After(20 * time.Millisecond):
			if strings.Contains(out.String(), "\n") {
				cancel()
			}
		}
	}
}

func TestViewOnAnAddrInUseIsAnError(t *testing.T) {
	// Scenario: A port in use is an error
	// Fails when: loom view --addr on an address where another program listens ends with no error, or with an error that does not name the address
	fakeWorkflowsEnv(t)
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	addr := busy.Addr().String()
	printed, runErr := viewUntilEnd(t, "--addr", addr)
	if runErr == nil {
		t.Fatalf("loom view --addr %s on a port in use ended with no error (exit 0), printed %q; want exit 1", addr, printed)
	}
	if !strings.Contains(runErr.Error(), addr) {
		t.Fatalf("loom view --addr %s on a port in use: error %q does not name the address", addr, runErr)
	}
}

func TestViewOnTheDefaultAddressInUseIsAnError(t *testing.T) {
	// Scenario: A port in use is an error
	// Guard: it holds since S1, where loom view listens on 127.0.0.1:7420 only.
	// Fails when: loom view with no flag, while another program listens on 127.0.0.1:7420, ends with no error or with an error that does not name 127.0.0.1:7420
	fakeWorkflowsEnv(t)
	busy, err := net.Listen("tcp", "127.0.0.1:7420")
	if err != nil {
		t.Skipf("127.0.0.1:7420 is in use already: %v", err)
	}
	defer busy.Close()
	printed, runErr := viewUntilEnd(t)
	if runErr == nil {
		t.Fatalf("loom view on a port in use ended with no error (exit 0), printed %q; want exit 1", printed)
	}
	if !strings.Contains(runErr.Error(), "127.0.0.1:7420") {
		t.Fatalf("loom view on a port in use: error %q does not name 127.0.0.1:7420", runErr)
	}
}

func TestAnInterruptEndsTheViewerCleanly(t *testing.T) {
	// Scenario: An interrupt ends the viewer cleanly
	// Fails when: loom view --addr, stopped by an interrupt once it serves, ends with an error, which the binary turns into exit 1
	fakeWorkflowsEnv(t)
	addr := freeAddr(t, "127.0.0.1")
	printed, runErr := viewUntilEnd(t, "--addr", addr)
	if !strings.HasPrefix(printed, "http://"+addr+"/") {
		t.Fatalf("loom view --addr %s ended before it served: printed %q, error %v", addr, printed, runErr)
	}
	if runErr != nil {
		t.Fatalf("loom view --addr %s after an interrupt: error %v, want none (exit 0)", addr, runErr)
	}
}

func TestAnInterruptEndsTheViewerOnTheDefaultAddressCleanly(t *testing.T) {
	// Scenario: An interrupt ends the viewer cleanly
	// Guard: it holds since S1, where loom view returns when its context ends.
	// Fails when: loom view with no flag, stopped by an interrupt once it serves, ends with an error or does not end
	fakeWorkflowsEnv(t)
	printed, runErr := viewUntilEnd(t)
	if printed != viewDefaultURL+"\n" {
		t.Fatalf("loom view ended before it served: printed %q, error %v", printed, runErr)
	}
	if runErr != nil {
		t.Fatalf("loom view after an interrupt: error %v, want none (exit 0)", runErr)
	}
}
