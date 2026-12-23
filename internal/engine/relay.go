package engine

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"
)

// Where the relay listens inside the container of the engine.
const (
	engineReads  = "127.0.0.1:3128"     // the engine itself; no container reaches it
	packageReads = bridgeAddr + ":3129" // a container that was given no address
)

// Relay runs in the container of the engine. It opens a port for each door
// in dir and leads each connection there to the socket of the door. It has no
// rules of its own: what may pass, the loom process behind the door decides.
// It also tells each door of the tries to get out past it.
func Relay(ctx context.Context, dir string) error {
	r := &relay{dir: dir, open: map[int]net.Listener{}}
	// The bridge has no address before the first container runs, so the port
	// for the packages listens on every address of this network.
	_, packagesPort, err := net.SplitHostPort(packageReads)
	if err != nil {
		return err
	}
	reads, err := net.Listen("tcp", engineReads)
	if err != nil {
		return err
	}
	go r.serve(reads, func(net.Conn) ([]string, string) { return r.choose(engineSocket), "" })
	packages, err := net.Listen("tcp", ":"+packagesPort)
	if err != nil {
		return err
	}
	go r.serve(packages, r.packages)
	go watch(ctx, r.tell)
	for {
		r.look()
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(100 * time.Millisecond):
		}
	}
}

type relay struct {
	dir string

	mu   sync.Mutex
	open map[int]net.Listener // by the port of the door
}

// look opens a port for each new door and closes that of a door that is gone.
func (r *relay) look() {
	ports := doorPorts(r.dir)
	r.mu.Lock()
	defer r.mu.Unlock()
	for port, l := range r.open {
		if !slices.Contains(ports, port) {
			l.Close()
			delete(r.open, port)
		}
	}
	for _, port := range ports {
		if r.open[port] != nil {
			r.greet(port)
			continue
		}
		l, err := net.Listen("tcp", ":"+strconv.Itoa(port))
		if err != nil {
			fmt.Fprintln(os.Stderr, "loom relay:", err)
			continue
		}
		r.open[port] = l
		go r.serve(l, func(net.Conn) ([]string, string) { return []string{r.socket(port, stepsSocket)}, "" })
		go r.stay(port)
		r.greet(port)
	}
}

// stay holds a connection to a door until one of the two is gone. So the door
// knows at once when the engine stops, because the relay ends with it.
func (r *relay) stay(port int) {
	client := r.client(port)
	if resp, err := client.Post("http://door/stay", "", nil); err == nil {
		io.Copy(io.Discard, resp.Body) //nolint:errcheck // it ends with the door
		resp.Body.Close()
	}
}

// greet tells a door that asks for it that its port is open.
func (r *relay) greet(port int) {
	if _, err := os.Stat(r.socket(port, askFile)); err == nil {
		go r.post(port, "/hello", nil)
	}
}

func (r *relay) socket(port int, name string) string {
	return filepath.Join(r.dir, strconv.Itoa(port), name)
}

// packages leads a container that was given no address to the door of the
// process that it runs for, and tells the door whose container it is. When
// that is not known, some door refuses it and says so in its journal.
func (r *relay) packages(from net.Conn) (sockets []string, preface string) {
	trace := ""
	if at, err := netip.ParseAddrPort(from.RemoteAddr().String()); err == nil {
		trace = traceAt(containersDir, "/proc", at.Addr().Unmap())
	}
	if port, ok := r.owner(trace); ok {
		return []string{r.socket(port, packagesSocket)}, trace + "\n"
	}
	return r.choose(packagesSocket), "\n"
}

// owner finds the door of the process that gave out a trace id.
func (r *relay) owner(trace string) (int, bool) {
	if trace == "" {
		return 0, false
	}
	for _, port := range doorPorts(r.dir) {
		if _, err := os.Stat(r.socket(port, tracePrefix+trace)); err == nil {
			return port, true
		}
	}
	return 0, false
}

// choose orders the doors for a connection that says nothing of its process:
// one that builds a module or fetches one, then one that launches something,
// then the newest.
func (r *relay) choose(socket string) []string {
	type door struct {
		port, rank int
		made       time.Time
	}
	there := func(port int, name string) bool {
		_, err := os.Stat(r.socket(port, name))
		return err == nil
	}
	var doors []door
	for _, port := range doorPorts(r.dir) {
		info, err := os.Stat(r.socket(port, socket))
		if err != nil {
			continue
		}
		d := door{port: port, made: info.ModTime()}
		switch {
		case there(port, buildingFile):
			d.rank = 2
		case there(port, busyFile):
			d.rank = 1
		}
		doors = append(doors, d)
	}
	slices.SortFunc(doors, func(a, b door) int { return cmp.Or(cmp.Compare(b.rank, a.rank), b.made.Compare(a.made)) })
	sockets := make([]string, len(doors))
	for i, d := range doors {
		sockets[i] = r.socket(d.port, socket)
	}
	return sockets
}

// serve leads each connection to the first of the sockets that to names behind
// which a process answers. The folder of a process that was killed stays for a
// while. The preface goes there before what the connection says.
func (r *relay) serve(l net.Listener, to func(net.Conn) (sockets []string, preface string)) {
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go lead(c, to)
	}
}

// lead copies both ways between a connection and a socket of a door.
func lead(from net.Conn, choose func(net.Conn) (sockets []string, preface string)) {
	defer from.Close()
	dial := func() (net.Conn, error) {
		sockets, preface := choose(from)
		for _, socket := range sockets {
			to, err := net.Dial("unix", socket)
			if err != nil {
				continue
			}
			if _, err := io.WriteString(to, preface); err != nil {
				to.Close()
				continue
			}
			return to, nil
		}
		return nil, errors.New("no process answers")
	}
	to, err := dial()
	for range 5 {
		if err == nil {
			break
		}
		// The process of that door may just have ended, and another is there.
		time.Sleep(20 * time.Millisecond)
		to, err = dial()
	}
	if err != nil {
		io.WriteString(from, "HTTP/1.1 503 Service Unavailable\r\nConnection: close\r\nContent-Type: text/plain\r\n\r\nloom: no loom process has its door open, so nothing leaves this engine\n") //nolint:errcheck
		return
	}
	defer to.Close()
	var both sync.WaitGroup
	pass := func(w, r net.Conn) {
		io.Copy(w, r) //nolint:errcheck // the other side sees the end
		if half, ok := w.(interface{ CloseWrite() error }); ok {
			half.CloseWrite() //nolint:errcheck
		}
	}
	both.Go(func() { pass(to, from) })
	both.Go(func() { pass(from, to) })
	both.Wait()
}

// tell tells of a try of the container with an address. The door of its
// process hears of it, and every door when that process is not known.
func (r *relay) tell(from netip.Addr, t Try) {
	ports := doorPorts(r.dir)
	trace := traceAt(containersDir, "/proc", from)
	if port, ok := r.owner(trace); ok {
		t.Trace, ports = trace, []int{port}
	}
	body, err := json.Marshal(t)
	if err != nil {
		return
	}
	for _, port := range ports {
		r.post(port, "/try", body)
	}
}

// client reaches a door for what the relay has to say.
func (r *relay) client(port int) *http.Client {
	return &http.Client{Transport: &http.Transport{DisableKeepAlives: true,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", r.socket(port, noticeSocket))
		}}}
}

func (r *relay) post(port int, path string, body []byte) {
	client := r.client(port)
	client.Timeout = 5 * time.Second
	resp, err := client.Post("http://door"+path, "application/json", bytes.NewReader(body))
	if err == nil {
		resp.Body.Close()
	}
}
