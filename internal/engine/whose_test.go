package engine

import (
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	ofA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	ofB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestTheRelayKnowsWhoseContainerAnAddressIs(t *testing.T) {
	dir, proc := t.TempDir(), t.TempDir()
	container := func(id, pid, address string, env ...string) {
		write(t, filepath.Join(dir, id, "init.pid"), pid)
		write(t, filepath.Join(dir, id, "config.json"), `{"process":{"env":["`+strings.Join(env, `","`)+`"]}}`)
		write(t, filepath.Join(proc, pid, "net", "fib_trie"), "Local:\n           |-- "+address+"\n              /32 host LOCAL\n           |-- 10.87.255.255\n              /32 link BROADCAST\n")
	}
	container("one", "11", "10.87.0.5", "A=1", Traceparent(ofA))
	// The container set the variable itself, and the engine's comes after it.
	container("two", "12", "10.87.0.51", Traceparent(ofA), "B=2", Traceparent(ofB))
	container("odd", "13", "10.87.0.6", "TRACEPARENT=00-../../../../etc/passwd-1-01")
	container("none", "14", "10.87.0.7", "A=1")
	write(t, filepath.Join(dir, "resolv.conf"), "")
	write(t, filepath.Join(dir, "starts", "config.json"), "{}")
	for address, want := range map[string]string{
		"10.87.0.5": ofA, "10.87.0.51": ofB, "10.87.0.6": "", "10.87.0.7": "", "10.87.0.8": "", "10.87.255.255": "",
	} {
		if got := traceAt(dir, proc, netip.MustParseAddr(address)); got != want {
			t.Errorf("%s belongs to %q, want %q", address, got, want)
		}
	}
}

func TestAPackageConnectionSaysWhoseItIs(t *testing.T) {
	for _, trace := range []string{ofA, ""} {
		inner, err := net.Listen("unix", filepath.Join(t.TempDir(), "s"))
		if err != nil {
			t.Fatal(err)
		}
		defer inner.Close()
		go func() {
			c, err := net.Dial("unix", inner.Addr().String())
			if err == nil {
				io.WriteString(c, trace+"\nCONNECT pypi.org:443\n") //nolint:errcheck
				c.Close()
			}
		}()
		c, err := packageListener{inner}.Accept()
		if err != nil {
			t.Fatal(err)
		}
		said, err := io.ReadAll(struct{ io.Reader }{c})
		if err != nil || string(said) != "CONNECT pypi.org:443\n" || c.(*PackageConn).Trace() != trace {
			t.Errorf("read %q of %q, %v; want the trace %q", said, c.(*PackageConn).Trace(), err, trace)
		}
	}
}
