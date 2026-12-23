package engine

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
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
	for address, socket := range map[string]string{engineReads: engineSocket, ":" + packagesPort: packagesSocket} {
		l, err := net.Listen("tcp", address)
		if err != nil {
			return err
		}
		go r.serve(l, func() string { return r.choose(socket) })
	}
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
			continue
		}
		l, err := net.Listen("tcp", ":"+strconv.Itoa(port))
		if err != nil {
			fmt.Fprintln(os.Stderr, "loom relay:", err)
			continue
		}
		r.open[port] = l
		go r.serve(l, func() string { return r.socket(port, stepsSocket) })
		go r.post(port, "/hello", nil)
	}
}

func (r *relay) socket(port int, name string) string {
	return filepath.Join(r.dir, strconv.Itoa(port), name)
}

// choose picks the door for a connection that names none: for a package one
// that builds a module, then one that launches something, then the newest.
func (r *relay) choose(socket string) string {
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
	if len(doors) == 0 {
		return ""
	}
	best := slices.MaxFunc(doors, func(a, b door) int { return cmp.Or(cmp.Compare(a.rank, b.rank), a.made.Compare(b.made)) })
	return r.socket(best.port, socket)
}

func (r *relay) serve(l net.Listener, to func() string) {
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go lead(c, to)
	}
}

// lead copies both ways between a connection and a socket of a door.
func lead(from net.Conn, choose func() string) {
	defer from.Close()
	to, err := net.Dial("unix", choose())
	for range 5 {
		if err == nil {
			break
		}
		// The process of that door may just have ended, and another is there.
		time.Sleep(20 * time.Millisecond)
		to, err = net.Dial("unix", choose())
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

// tell tells every door of a try. The process that launches something knows
// what to do with it.
func (r *relay) tell(t Try) {
	body, err := json.Marshal(t)
	if err != nil {
		return
	}
	for _, port := range doorPorts(r.dir) {
		r.post(port, "/try", body)
	}
}

func (r *relay) post(port int, path string, body []byte) {
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{DisableKeepAlives: true,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", r.socket(port, noticeSocket))
		}}}
	resp, err := client.Post("http://door"+path, "application/json", bytes.NewReader(body))
	if err == nil {
		resp.Body.Close()
	}
}
