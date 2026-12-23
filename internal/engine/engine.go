// Package engine keeps the Dagger engine that Loom starts for itself. The
// engine runs in a container with no network, so nothing that runs on it
// reaches an address outside. Its one way out is the door: a relay in the
// container that leads each connection to a socket file of a running loom
// process.
package engine

import (
	"bytes"
	"context"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	// DefaultName is the name of the container and of its volume.
	DefaultName = "loom-engine"

	image = "registry.dagger.io/engine:"

	// The label that marks what Loom made. Loom touches nothing without it.
	label = "loom.engine"
	// setupLabel holds a digest of how the container was made.
	setupLabel = "loom.engine.setup"

	// The network that the engine makes for its containers, inside its own
	// container. It is the default of Dagger, and it is given all the same,
	// because the addresses of the door rest on it.
	containerNet = "10.87.0.0/16"
	bridgeAddr   = "10.87.0.1"

	// RelayCommand is the hidden command of loom that runs the relay.
	RelayCommand = "engine-relay"
	doorsInside  = "/loom/door"
	relayVersion = "3" // a new one makes the container anew

	// engineConfig is the engine.json of the engine.
	//
	// No call may ask for the widest rights, with which a container could
	// leave the network that it was given.
	//
	// The cache may take 20 GB, and it shrinks when the disk has less than
	// 10 GB left. Dagger's own rule is to keep a fifth of the disk free. On a
	// fuller disk it empties the cache after each step, and the next step
	// reads its images and packages again.
	engineConfig = `{"security": {"insecureRootCapabilities": false},
 "gc": {"maxUsedSpace": 20000000000, "reservedSpace": 2000000000, "minFreeSpace": 10000000000}}
`
)

// Engine is the Dagger engine of Loom, by its name.
type Engine struct {
	Name    string // of the container and the volume; empty means DefaultName
	Dir     string // the folder on this computer that holds the sockets and the relay
	Dagger  string // the dagger program, which says the version; empty means "dagger"
	Docker  string // the docker program; empty means "docker"
	Program string // the loom program, which runs the relay; empty means this one

	// Say tells a person what takes time. Nil says nothing.
	Say func(string)
}

// DefaultDir is the folder of an engine in the state folder of the person.
func DefaultDir(name string) (string, error) {
	state := os.Getenv("XDG_STATE_HOME")
	if state == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		state = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(state, "loom", "engine", name), nil
}

func (e Engine) name() string {
	if e.Name == "" {
		return DefaultName
	}
	return e.Name
}

// Host is the value of DAGGER_ENGINE that leads the dagger command here.
func (e Engine) Host() string { return "container://" + e.name() }

func (e Engine) say(format string, args ...any) {
	if e.Say != nil {
		e.Say(fmt.Sprintf(format, args...))
	}
}

// docker runs one docker command and returns what it printed.
func (e Engine) docker(ctx context.Context, args ...string) (string, error) {
	bin := e.Docker
	if bin == "" {
		bin = "docker"
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("docker %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

// Status is what there is of the engine.
type Status struct {
	Name      string
	Container bool
	Running   bool
	Image     string
	Since     time.Time // when it last started
	Volume    bool
	Users     int // the loom processes that have their door open

	setup string
	doors string // the folder that the container has its doors in
}

// ErrNotOurs is the error for a container or a volume that has the name of the
// engine and that Loom did not make.
var ErrNotOurs = errors.New("Loom did not make it, so Loom does not touch it")

// Status looks at the engine and changes nothing.
func (e Engine) Status(ctx context.Context) (Status, error) {
	s := Status{Name: e.name()}
	out, err := e.docker(ctx, "ps", "--all", "--no-trunc", "--filter", "name=^/?"+e.name()+"$", "--format", "{{.ID}}")
	if err != nil {
		return s, err
	}
	if out != "" {
		out, err = e.docker(ctx, "container", "inspect", out)
		if err != nil {
			return s, err
		}
		var found []struct {
			Config struct {
				Image  string
				Labels map[string]string
			}
			State struct {
				Running   bool
				StartedAt time.Time
			}
			Mounts []struct{ Source, Destination string }
		}
		if err := json.Unmarshal([]byte(out), &found); err != nil || len(found) != 1 {
			return s, fmt.Errorf("docker container inspect %s: the answer cannot be read", e.name())
		}
		c := found[0]
		if c.Config.Labels[label] != e.name() {
			return s, fmt.Errorf("there is a container %s: %w", e.name(), ErrNotOurs)
		}
		s.Container, s.Running, s.Image, s.Since, s.setup = true, c.State.Running, c.Config.Image, c.State.StartedAt, c.Config.Labels[setupLabel]
		for _, m := range c.Mounts {
			if m.Destination == doorsInside {
				s.doors = m.Source
			}
		}
	}
	out, err = e.docker(ctx, "volume", "ls", "--filter", "name=^"+e.name()+"$", "--format", "{{.Name}}")
	if err != nil {
		return s, err
	}
	if out != "" {
		of, err := e.docker(ctx, "volume", "inspect", e.name(), "--format", `{{index .Labels "`+label+`"}}`)
		if err != nil {
			return s, err
		}
		if of != e.name() {
			return s, fmt.Errorf("there is a volume %s: %w", e.name(), ErrNotOurs)
		}
		s.Volume = true
	}
	s.Users = len(liveDoors(e.doors()))
	if s.doors != "" && !sameFolder(s.doors, e.doors()) {
		s.Users += len(liveDoors(s.doors)) // of a loom with another folder for its state
	}
	return s, nil
}

func sameFolder(a, b string) bool {
	one, err := os.Stat(a)
	if err != nil {
		return a == b
	}
	other, err := os.Stat(b)
	return err == nil && os.SameFile(one, other)
}

func (e Engine) doors() string { return filepath.Join(e.Dir, "door") }

// lock keeps two loom processes from changing the engine at the same time.
func (e Engine) lock() (unlock func(), err error) {
	if err := os.MkdirAll(e.doors(), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(e.Dir, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() { f.Close() }, nil
}

// Start finds the engine, and starts or makes it when it has to. An engine
// that was made in another way than this version of Loom makes it is made
// anew. Its volume, with everything that it built, stays.
func (e Engine) Start(ctx context.Context) error {
	unlock, err := e.lock()
	if err != nil {
		return err
	}
	defer unlock()
	s, err := e.Status(ctx)
	if err != nil {
		return err
	}
	version, err := e.version(ctx)
	if err != nil {
		return err
	}
	args := e.runArgs(version)
	sum := sha256.Sum256([]byte(strings.Join(args, "\x00") + "\x00" + engineConfig))
	setup := hex.EncodeToString(sum[:])
	switch {
	case s.Container && s.setup == setup && s.Running:
		return nil
	case s.Container && s.setup != setup:
		if s.Users > 0 {
			return fmt.Errorf("the engine %s was made by another version of Loom or Dagger, and %d loom process(es) use it: stop them first", e.name(), s.Users)
		}
		e.say("the engine %s was made by another version of Loom or Dagger, so it is made anew", e.name())
		if _, err := e.docker(ctx, "rm", "--force", e.name()); err != nil {
			return err
		}
		s.Container = false
	}
	if err := e.writeFiles(); err != nil {
		return err
	}
	if s.Container {
		e.say("starting the engine %s", e.name())
		if _, err := e.docker(ctx, "start", e.name()); err != nil {
			return err
		}
		return e.wait(ctx)
	}
	if !s.Volume {
		if _, err := e.docker(ctx, "volume", "create", "--label", label+"="+e.name(), e.name()); err != nil {
			return err
		}
	}
	e.say("making the engine %s, a container with no network", e.name())
	run := append([]string{"run", "--detach", "--label", label + "=" + e.name(), "--label", setupLabel + "=" + setup}, args...)
	if _, err := e.docker(ctx, run...); err != nil {
		return err
	}
	return e.wait(ctx)
}

// runArgs is how the container is made.
func (e Engine) runArgs(version string) []string {
	return []string{
		"--name", e.name(),
		// This closes the engine. Everything below only opens the door.
		"--network", "none",
		"--privileged", // the engine starts containers of its own
		"--volume", e.name() + ":/var/lib/dagger",
		"--volume", filepath.Join(e.Dir, "bin") + ":/loom/bin:ro",
		"--volume", e.doors() + ":" + doorsInside,
		"--volume", filepath.Join(e.Dir, "engine.json") + ":/etc/dagger/engine.json:ro",
		"--volume", filepath.Join(e.Dir, "resolv.conf") + ":/etc/resolv.conf:ro",
		"--env", "DO_NOT_TRACK=1",
		// The engine's own reads, such as images. Dagger hands a container
		// only the variables in upper case, and this address is one that no
		// container reaches.
		"--env", "http_proxy=http://" + engineReads,
		"--env", "https_proxy=http://" + engineReads,
		"--env", "no_proxy=" + bridgeAddr,
		// What a container uses that sets no proxy of its own. It is for the
		// build of a module, and the kernel opens it only for that time. Go
		// does not know this variable, so the engine does not use it.
		"--env", "ALL_PROXY=http://" + packageReads,
		"--env", "NO_PROXY=" + bridgeAddr + ",localhost,127.0.0.1",
		"--env", "LOOM_RELAY=" + relayVersion,
		"--entrypoint", "/bin/sh",
		image + version,
		"-c", `/loom/bin/loom ` + RelayCommand + ` ` + doorsInside + ` & exec dagger-entrypoint.sh "$@"`, "loom",
		"--network-cidr", containerNet,
	}
}

// version is the version of the dagger command. The engine has to have the same.
func (e Engine) version(ctx context.Context) (string, error) {
	bin := e.Dagger
	if bin == "" {
		bin = "dagger"
	}
	out, err := exec.CommandContext(ctx, bin, "version").Output()
	if err != nil {
		return "", fmt.Errorf("%s version: %w", bin, err)
	}
	for line := range strings.Lines(string(out)) {
		f := strings.Fields(line)
		if len(f) >= 2 && f[0] == "version:" {
			return f[1], nil
		}
		if len(f) >= 2 && f[0] == "dagger" { // the form of the versions before 1.0
			return f[1], nil
		}
	}
	return "", fmt.Errorf("%s version does not say its version", bin)
}

// writeFiles writes what the container takes from this computer.
func (e Engine) writeFiles() error {
	for name, text := range map[string]string{
		"engine.json": engineConfig,
		// With no server named, a question for a name outside is refused at
		// once, and no name leaves.
		"resolv.conf": "# The engine of Loom resolves no name outside.\n",
	} {
		if err := os.WriteFile(filepath.Join(e.Dir, name), []byte(text), 0o644); err != nil {
			return err
		}
	}
	program := e.Program
	if program == "" {
		var err error
		if program, err = os.Executable(); err != nil {
			return err
		}
	}
	return copyProgram(program, filepath.Join(e.Dir, "bin", "loom"))
}

// copyProgram copies the program beside the old one and then in its place, so
// that a relay that still runs from the old one is not disturbed.
func copyProgram(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	out, err := os.CreateTemp(filepath.Dir(to), "loom-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name()) // it is gone when all went well
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := errors.Join(out.Chmod(0o755), out.Close()); err != nil {
		return err
	}
	return os.Rename(out.Name(), to)
}

// needsLibraries reports whether a program needs the libraries of the
// computer that it was built on. The container may not have them.
func needsLibraries(program string) bool {
	f, err := elf.Open(program)
	if err != nil {
		return false
	}
	defer f.Close()
	for _, p := range f.Progs {
		if p.Type == elf.PT_INTERP {
			return true
		}
	}
	return false
}

// startTime is how long the engine may take to start.
const startTime = 60 * time.Second

// wait returns when the engine takes calls.
func (e Engine) wait(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, startTime)
	defer cancel()
	for {
		_, err := e.docker(ctx, "exec", e.name(), "test", "-S", "/run/dagger/engine.sock")
		if err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("the engine %s did not start within %s; `docker logs %s` says more", e.name(), startTime, e.name())
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// Ended waits until the engine stops, or until ctx ends.
func (e Engine) Ended(ctx context.Context) error {
	for {
		_, waited := e.docker(ctx, "container", "wait", e.name())
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// When docker itself stopped answering, the engine may still run.
		if s, err := e.Status(ctx); waited == nil || err == nil && !s.Running {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

// Remove takes the engine away: the container, the volume with everything
// that it built, and its folder. It refuses while a loom process uses it.
func (e Engine) Remove(ctx context.Context) (s Status, err error) {
	if _, before := os.Stat(e.Dir); errors.Is(before, os.ErrNotExist) {
		defer func() {
			if err != nil {
				os.RemoveAll(e.Dir) //nolint:errcheck // it holds only the lock
			}
		}()
	}
	unlock, err := e.lock()
	if err != nil {
		return Status{}, err
	}
	defer unlock()
	s, err = e.Status(ctx)
	if err != nil {
		return s, err
	}
	if s.Users > 0 {
		return s, fmt.Errorf("%d loom process(es) use the engine %s: stop them first", s.Users, e.name())
	}
	if s.Container {
		if _, err := e.docker(ctx, "rm", "--force", e.name()); err != nil {
			return s, err
		}
	}
	if s.Volume {
		if _, err := e.docker(ctx, "volume", "rm", e.name()); err != nil {
			return s, err
		}
	}
	for _, name := range []string{"bin", "door", "engine.json", "resolv.conf", "lock"} {
		if err := os.RemoveAll(filepath.Join(e.Dir, name)); err != nil {
			return s, err
		}
	}
	os.Remove(e.Dir) //nolint:errcheck // something else in it stays
	return s, nil
}
