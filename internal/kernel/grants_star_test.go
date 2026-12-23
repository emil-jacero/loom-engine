package kernel

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAStarNamesPublicHostsOnly(t *testing.T) {
	for _, tc := range []struct {
		granted, host, port string
		covered             bool
	}{
		{"*", "example.org", "443", true},
		{"*", "example.org", "8443", false}, // only the usual port
		{"*", "127.0.0.1", "443", false},    // an address is no name
		{"*", "8.8.8.8", "443", false},
		{"*.example.org", "a.example.org", "443", true},
		{"*.example.org", "a.b.example.org", "443", true},
		{"*.example.org", "example.org", "443", false},
		{"*.example.org", "badexample.org", "443", false},
		{"*.example.org", "example.org.evil.test", "443", false},
	} {
		grant, byAddress := grantForHost([]Grant{{Hosts: []string{tc.granted}}}, tc.host, tc.port, true)
		if (grant != nil) != tc.covered || byAddress {
			t.Errorf("%s for %s:%s: covered is %v, by address %v", tc.granted, tc.host, tc.port, grant != nil, byAddress)
		}
	}

	// A public name may lead inside, because its owner decides where it leads.
	inside := httptest.NewServer(http.NotFoundHandler())
	defer inside.Close()
	_, port, _ := net.SplitHostPort(inside.Listener.Addr().String())
	if c, err := dialRead(false)(context.Background(), "tcp4", net.JoinHostPort("localhost", port)); err == nil {
		c.Close()
		t.Error("a name led to this computer")
	}
}
