package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"
)

// The files of one door. Each is a socket but the last four. They are there
// while the process waits for the relay, launches something, or builds a
// module. The last begins the name of a file for each trace id that the
// process gave out.
const (
	stepsSocket    = "steps.sock"
	engineSocket   = "engine.sock"
	packagesSocket = "packages.sock"
	noticeSocket   = "notice.sock"
	askFile        = "ask"
	busyFile       = "busy"
	buildingFile   = "building"
	tracePrefix    = "trace-"
)

// maxSocketPath is how long the path of a socket can be on Linux.
const maxSocketPath = 107

// Door is the way out of the engine to this process, as long as it is open.
type Door struct {
	// Address is where the engine and its containers reach Steps.
	Address string

	Steps    net.Listener // the calls of the steps and their models
	Engine   net.Listener // what the engine itself reads, such as images
	Packages net.Listener // what a container reads that was given no address; each connection is a *PackageConn

	// Tries tells of each try to get out past the door.
	Tries <-chan Try

	dir     string
	notices *http.Server
	hello   chan struct{} // the relay says that the port of the door is open
	gone    chan struct{} // the relay ended
}

// Try is a try of a container to reach the outside past the door. It got no
// answer.
type Try struct {
	Name    string `json:"name,omitempty"`    // a name that it asked for
	Address string `json:"address,omitempty"` // or an address and a port
	Network string `json:"network,omitempty"` // tcp, udp or icmp
	Trace   string `json:"trace,omitempty"`   // the trace id of the container, when it is one of this door
}

// OpenDoor starts the engine when it has to, and opens a door of this process.
func (e Engine) OpenDoor(ctx context.Context) (*Door, error) {
	if err := e.Start(ctx); err != nil {
		return nil, err
	}
	d, err := e.newDoor()
	if err != nil {
		return nil, err
	}
	if err := e.reach(ctx, d, 15*time.Second); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

// Reopen starts the engine again after it stopped, with the same door.
func (e Engine) Reopen(ctx context.Context, d *Door) error {
	// Docker says for a moment longer that a container runs.
	for tries := 5; ; tries-- {
		if err := e.Start(ctx); err != nil {
			return err
		}
		if err := e.reach(ctx, d, 5*time.Second); err == nil || tries == 1 || ctx.Err() != nil {
			return err
		}
	}
}

// reach waits until the relay has opened the port of the door.
func (e Engine) reach(ctx context.Context, d *Door, limit time.Duration) error {
	for _, earlier := range []chan struct{}{d.hello, d.gone} {
		select {
		case <-earlier:
		default:
		}
	}
	if err := d.mark(askFile, true); err != nil {
		return err
	}
	defer d.mark(askFile, false) //nolint:errcheck // the relay only says hello again
	select {
	case <-d.hello:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(limit):
	}
	err := fmt.Errorf("the relay in the engine %s does not answer. `docker logs %s` says more, and `docker restart %s` starts it again", e.name(), e.name(), e.name())
	if needsLibraries(filepath.Join(e.Dir, "bin", "loom")) {
		err = fmt.Errorf("%w. This loom needs libraries of the computer that it was built on. Build it with CGO_ENABLED=0, run `loom engine remove`, and try again", err)
	}
	return err
}

// newDoor makes the sockets of a door. The relay finds them by their folder,
// whose name is the port that it opens for them.
func (e Engine) newDoor() (*Door, error) {
	unlock, err := e.lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	live := liveDoors(e.doors())
	removeDead(e.doors(), live)
	port := 0
	for port == 0 || slices.Contains(live, port) {
		port = 20000 + rand.IntN(10000) // below the ports that a system gives out
	}
	name := strconv.Itoa(port)
	// The relay looks only at names that are a number, so it never sees a door that is half made.
	fresh := filepath.Join(e.doors(), "new-"+name)
	if longest := filepath.Join(fresh, packagesSocket); len(longest) > maxSocketPath {
		return nil, fmt.Errorf("the path %s is %d letters long, and Linux takes at most %d for a socket. Set XDG_STATE_HOME to a shorter folder", longest, len(longest), maxSocketPath)
	}
	if err := os.RemoveAll(fresh); err != nil {
		return nil, err
	}
	if err := os.Mkdir(fresh, 0o700); err != nil {
		return nil, err
	}
	var opened []net.Listener
	fail := func(err error) (*Door, error) {
		for _, l := range opened {
			l.Close()
		}
		os.RemoveAll(fresh)
		return nil, err
	}
	for _, socket := range []string{stepsSocket, engineSocket, packagesSocket, noticeSocket} {
		l, err := net.Listen("unix", filepath.Join(fresh, socket))
		if err != nil {
			return fail(fmt.Errorf("the door of the engine: %w", err))
		}
		l.(*net.UnixListener).SetUnlinkOnClose(false) // Close removes the folder
		opened = append(opened, l)
	}
	dir := filepath.Join(e.doors(), name)
	if err := os.Rename(fresh, dir); err != nil {
		return fail(err)
	}
	tries := make(chan Try, 256)
	hello, gone := make(chan struct{}, 1), make(chan struct{}, 1)
	d := &Door{Address: net.JoinHostPort(bridgeAddr, name), Steps: opened[0], Engine: opened[1], Packages: packageListener{opened[2]}, Tries: tries, dir: dir, hello: hello, gone: gone}
	mux := http.NewServeMux()
	tell := func(c chan struct{}) {
		select {
		case c <- struct{}{}:
		default:
		}
	}
	mux.HandleFunc("POST /hello", func(http.ResponseWriter, *http.Request) { tell(hello) })
	mux.HandleFunc("POST /stay", func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		tell(gone)
	})
	mux.HandleFunc("POST /try", func(w http.ResponseWriter, r *http.Request) {
		var t Try
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&t); err != nil {
			http.Error(w, "no try", http.StatusBadRequest)
			return
		}
		select {
		case tries <- t:
		default: // many at once: the first ones tell enough
		}
	})
	d.notices = &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go d.notices.Serve(opened[3]) //nolint:errcheck // it returns when Close is called
	return d, nil
}

// Socket is the file at which this computer reaches Steps.
func (d *Door) Socket() string { return filepath.Join(d.dir, stepsSocket) }

// Gone tells when the engine has stopped, once for each time.
func (d *Door) Gone() <-chan struct{} { return d.gone }

// Busy says whether this process launches something on the engine. When
// several processes use the engine, the relay leads the engine's own reads to
// one that does.
func (d *Door) Busy(on bool) error { return d.mark(busyFile, on) }

// Building says whether this process builds a module on the engine, or has it
// fetch one.
func (d *Door) Building(on bool) error { return d.mark(buildingFile, on) }

// Claim says that the containers with a trace id run for this process. The
// tries and the package reads of them come to this door and to no other.
func (d *Door) Claim(trace string) error { return d.mark(tracePrefix+trace, true) }

// Disclaim takes a Claim back.
func (d *Door) Disclaim(trace string) error { return d.mark(tracePrefix+trace, false) }

func (d *Door) mark(name string, on bool) error {
	path := filepath.Join(d.dir, name)
	if on {
		return os.WriteFile(path, nil, 0o600)
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Retire keeps the door for what goes through it already. The relay leads the
// next read of the engine to the door of another process.
func (d *Door) Retire() error {
	var all error
	for _, name := range []string{busyFile, buildingFile, engineSocket, packagesSocket} {
		if err := os.Remove(filepath.Join(d.dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			all = errors.Join(all, err)
		}
	}
	return all
}

// Alone says whether no other process has a door at this engine.
func (d *Door) Alone() bool {
	here := filepath.Base(d.dir)
	return !slices.ContainsFunc(liveDoors(filepath.Dir(d.dir)), func(port int) bool { return strconv.Itoa(port) != here })
}

// Close shuts the door. With no door open the engine has no way out.
func (d *Door) Close() error {
	err := os.RemoveAll(d.dir)
	for _, l := range []net.Listener{d.Steps, d.Engine, d.Packages} {
		l.Close()
	}
	return errors.Join(err, d.notices.Close())
}

// doorPorts returns the ports of the doors in a folder.
func doorPorts(dir string) []int {
	entries, _ := os.ReadDir(dir) //nolint:errcheck // no folder has no doors
	var ports []int
	for _, e := range entries {
		if port, err := strconv.Atoi(e.Name()); err == nil && e.IsDir() {
			ports = append(ports, port)
		}
	}
	return ports
}

// liveDoors returns the ports of the doors behind which a process answers.
func liveDoors(dir string) []int {
	return slices.DeleteFunc(doorPorts(dir), func(port int) bool {
		c, err := net.DialTimeout("unix", filepath.Join(dir, strconv.Itoa(port), noticeSocket), time.Second)
		if err != nil {
			return true
		}
		c.Close()
		return false
	})
}

// removeDead removes the doors of processes that were killed.
func removeDead(dir string, live []int) {
	for _, port := range doorPorts(dir) {
		if !slices.Contains(live, port) {
			os.RemoveAll(filepath.Join(dir, strconv.Itoa(port))) //nolint:errcheck // the next one tries again
		}
	}
}
