package engine

import (
	"bufio"
	"encoding/json"
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Dagger says nowhere for whom a container runs. But it hands the trace id of
// a dagger command on to each container that it starts for the command, as a
// variable of the environment. So the kernel gives each launch and each build
// a trace id of its own, and the relay looks up the id of the container that
// a connection or a packet comes from. It reads the id where the engine wrote
// it to start the container. No container sees that file.

// containersDir is where the engine keeps a folder for each running container.
const containersDir = "/var/lib/dagger/worker/executor"

// traceVariable is the variable that carries the trace id.
const traceVariable = "TRACEPARENT"

// Traceparent is the entry of the environment of a dagger command that gives
// it the trace id, which is 32 digits in hex.
func Traceparent(trace string) string {
	return traceVariable + "=00-" + trace + "-" + trace[:16] + "-01"
}

// traceAt returns the trace id of the container with an address, or nothing
// when no running container has it.
func traceAt(dir, proc string, address netip.Addr) string {
	entries, _ := os.ReadDir(dir) //nolint:errcheck // no folder has no containers
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pid, err := os.ReadFile(filepath.Join(dir, e.Name(), "init.pid"))
		if err != nil {
			continue // it has not started, or it has just ended
		}
		routes, err := os.ReadFile(filepath.Join(proc, strings.TrimSpace(string(pid)), "net", "fib_trie"))
		if err != nil || !hasAddress(string(routes), address) {
			continue
		}
		spec, err := os.ReadFile(filepath.Join(dir, e.Name(), "config.json"))
		if err != nil {
			continue
		}
		return traceOf(spec)
	}
	return ""
}

// hasAddress says whether a table of routes, as Linux prints it, has the
// address as one of its own.
func hasAddress(routes string, address netip.Addr) bool {
	lines := strings.Split(routes, "\n")
	for i, line := range lines[:len(lines)-1] {
		if strings.TrimSpace(line) == "|-- "+address.String() && strings.Contains(lines[i+1], "/32 host LOCAL") {
			return true
		}
	}
	return false
}

// traceOf reads the trace id from the description of a container. The engine
// adds its variable after those of the container, so the last one counts.
func traceOf(spec []byte) string {
	var container struct {
		Process struct{ Env []string }
	}
	if json.Unmarshal(spec, &container) != nil {
		return ""
	}
	trace := ""
	for _, kv := range container.Process.Env {
		if value, ok := strings.CutPrefix(kv, traceVariable+"="); ok {
			trace = ""
			if parts := strings.Split(value, "-"); len(parts) == 4 && isTrace(parts[1]) {
				trace = parts[1]
			}
		}
	}
	return trace
}

// isTrace says whether a text is a trace id. It becomes the name of a file.
func isTrace(s string) bool {
	return len(s) == 32 && strings.Trim(s, "0123456789abcdef") == ""
}

// PackageConn is a connection of a container that was given no address.
type PackageConn struct {
	*net.UnixConn
	once  sync.Once
	trace string
	err   error
}

// Trace is the trace id of the container. It is empty when the relay could
// not tell it. It is known after the first Read.
func (c *PackageConn) Trace() string { return c.trace }

// Read reads what the container sent. The relay writes a line with the trace
// id before it.
func (c *PackageConn) Read(p []byte) (int, error) {
	c.once.Do(func() {
		line, err := bufio.NewReaderSize(oneByOne{c.UnixConn}, 16).ReadString('\n')
		if c.err = err; err == nil {
			c.trace = strings.TrimSuffix(line, "\n")
		}
	})
	if c.err != nil {
		return 0, c.err
	}
	return c.UnixConn.Read(p)
}

// oneByOne hands out one byte at a time, so a reader takes no more than it needs.
type oneByOne struct{ io.Reader }

func (r oneByOne) Read(p []byte) (int, error) { return r.Reader.Read(p[:min(1, len(p))]) }

// packageListener gives connections that know their container.
type packageListener struct{ net.Listener }

func (l packageListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return &PackageConn{UnixConn: c.(*net.UnixConn)}, nil
}
