package kernel

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/emil-jacero/loom-engine/internal/engine"
)

// ClosedEngine is the engine of Loom as the kernel uses it. The engine has no
// network, and the door of this process is its one way out. Three kinds of
// calls come through the door, and each goes through the gateway:
//
//   - the calls of a step and of its model, at the addresses that the kernel
//     gave the launch;
//   - what the engine itself reads, such as an image, from the hosts of
//     EngineHosts, and at times from those of SourceHosts;
//   - what a container reads that was given no address. A container that
//     builds a module may read from the hosts of PackageHosts. Any other is
//     refused.
//
// Each launch and each build has a trace id of its own, by which the relay
// knows its containers.
//
// A nil *ClosedEngine stands for the open engine. Its methods do nothing.
type ClosedEngine struct {
	Engine  engine.Engine
	Journal OutsideJournal
	// MoreHosts are hosts that the engine may read from beside EngineHosts.
	MoreHosts []string

	mu      sync.Mutex
	door    *engine.Door
	gateway *Gateway
	servers []*http.Server
	leaves  []*engineLeave   // those that are open, the newest last
	last    *engineLeave     // the one that ended last
	past    []*GatewayLaunch // the reads of the engine for launches that ended
	builds  []*GatewayLaunch // the reads of builds, while one goes on
	traces  map[string]*engineLeave
	guarded context.Context // it ends with the door
	unguard context.CancelFunc
	down    bool                 // the engine stopped, and nothing has started it again
	built   map[string]time.Time // when build last built modules, by folder and digest
}

// EngineHosts are the hosts that the engine itself reads images from. The code
// of a module can have it read there at any time.
var EngineHosts = []string{
	"registry-1.docker.io", "auth.docker.io", "production.cloudflare.docker.com", "production.cloudfront.docker.com",
	"docker-images-prod.6aa30f8b08e16409b46e0173d6de2f56.r2.cloudflarestorage.com", "mirror.gcr.io",
	"ghcr.io", "pkg-containers.githubusercontent.com", "registry.dagger.io",
}

// SourceHosts are the hosts that the engine reads modules and programs from:
// while it builds a module, for a page, and for a step whose module is not on
// this computer.
var SourceHosts = []string{
	"github.com", "codeload.github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com",
}

// PackageHosts are the hosts that the build of a module reads packages from.
var PackageHosts = []string{"pypi.org", "files.pythonhosted.org"}

// engineVariables lead the dagger command to an engine.
var engineVariables = []string{"DAGGER_ENGINE", "_EXPERIMENTAL_DAGGER_RUNNER_HOST"}

// environ leads a dagger command to the engine of Loom.
func (c *ClosedEngine) environ(environ []string) []string {
	if c == nil {
		return environ
	}
	env := slices.DeleteFunc(slices.Clone(environ), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.Contains(engineVariables, name)
	})
	return append(env, engineVariables[0]+"="+c.Engine.Host())
}

// errEngineStopped ends a launch and a page when their engine stops. Dagger
// itself would wait for an answer until the time limit of the launch.
var errEngineStopped = errors.New("the engine of Loom stopped during the launch")

// guard waits until the engine stops, and then ends what ran on it.
func (c *ClosedEngine) guard(ctx context.Context, door *engine.Door) {
	select {
	case <-door.Gone():
	case <-ctx.Done():
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.down = true
	for _, l := range c.leaves {
		l.cancel(errEngineStopped)
	}
}

// Open starts the engine when it has to, and opens the door. With the door
// open it does nothing, unless the engine has stopped since.
func (c *ClosedEngine) Open(ctx context.Context) error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.door != nil {
		if !c.down {
			return nil
		}
		if err := c.Engine.Reopen(ctx, c.door); err != nil {
			return err
		}
		c.down, c.built = false, nil
		go c.guard(c.guarded, c.door)
		return nil
	}
	door, err := c.Engine.OpenDoor(ctx)
	if err != nil {
		return err
	}
	c.guarded, c.unguard = context.WithCancel(context.Background())
	go c.guard(c.guarded, door)
	c.door, c.gateway, c.traces = door, NewGateway(c.Journal), map[string]*engineLeave{}
	c.gateway.address = door.Address
	engineReads := &http.Server{Handler: c.reads(c.engineRead), ReadHeaderTimeout: 30 * time.Second}
	packageReads := &http.Server{Handler: c.reads(c.packageRead), ReadHeaderTimeout: 30 * time.Second,
		ConnContext: func(ctx context.Context, conn net.Conn) context.Context {
			return context.WithValue(ctx, packageConn{}, conn)
		}}
	c.servers = []*http.Server{engineReads, packageReads}
	go engineReads.Serve(door.Engine)    //nolint:errcheck // it returns when Close is called
	go packageReads.Serve(door.Packages) //nolint:errcheck
	go func() {
		for try := range door.Tries {
			c.tried(try)
		}
	}()
	return nil
}

// ModelProxy starts the model proxy behind the door, with the gateway beside
// it. The engine has to be open.
func (c *ClosedEngine) ModelProxy(upstream string, calls CallJournal) (*ModelProxy, error) {
	p, err := newModelProxy(c.door.Steps, c.door.Address, upstream, calls)
	if err != nil {
		return nil, err
	}
	p.Serve(c.gateway)
	return p, nil
}

// Close shuts the door. The engine goes on, with no way out.
func (c *ClosedEngine) Close() error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	door, past := c.door, c.past
	c.door = nil
	c.mu.Unlock()
	if door == nil {
		return nil
	}
	c.unguard()
	err := door.Retire()
	// Two processes that need the same image share one read of it, and it goes
	// through the door of the first. So a read that is under way for another
	// process ends before the door shuts.
	for until := time.Now().Add(maxHandOver); time.Now().Before(until) && moving(past) && !door.Alone(); {
		time.Sleep(50 * time.Millisecond)
	}
	for _, reads := range past {
		err = errors.Join(err, reads.Close())
	}
	err = errors.Join(err, door.Close())
	for _, s := range c.servers {
		err = errors.Join(err, s.Close())
	}
	return err
}

const (
	// maxHandOver is how long a process that ends waits for the reads that
	// another one may need.
	maxHandOver = 30 * time.Second
	// still is how long no byte has to come for a read to count as over. The
	// engine keeps a connection open for a while after its last read.
	still = 500 * time.Millisecond
)

// moving says whether bytes still come for one of the leaves.
func moving(leaves []*GatewayLaunch) bool {
	return slices.ContainsFunc(leaves, func(l *GatewayLaunch) bool {
		return time.Since(time.Unix(0, l.moved.Load())) < still
	})
}

// engineLeave is the leave of what the engine does for one launch, or for one
// page: its own reads, those of the build of the module, and the tries of the
// step to get out.
type engineLeave struct {
	of     *ClosedEngine
	caller LaunchCaller // the launch

	images  *GatewayLaunch // the engine's own reads
	sources *GatewayLaunch // the same, while it may read modules and programs too
	build   *GatewayLaunch // the packages of a build
	step    *GatewayLaunch // the reads of a container with no address, which have no grant

	trace, buildTrace string // the trace ids of the launch and of its build

	ctx    context.Context // it ends when the engine stops
	cancel context.CancelCauseFunc

	// Under the lock of the closed engine:
	building bool
	fetches  bool // it needs the hosts of SourceHosts after the build too
	ended    time.Time
	tried    map[engine.Try]bool
}

// pageCaller is who opens the page of a gate. A page belongs to no launch.
var pageCaller = LaunchCaller{Actor: LocalPerson}

// begin opens a leave, and the engine when it is not open yet.
func (c *ClosedEngine) begin(ctx context.Context, caller LaunchCaller) (*engineLeave, error) {
	if c == nil {
		return nil, nil
	}
	if err := c.Open(ctx); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.door == nil {
		return nil, errors.New("the engine of Loom is closing")
	}
	if c.down { // since Open, a moment ago
		return nil, errEngineStopped
	}
	start := caller.Actor.startOf()
	byEngine := caller
	byEngine.Actor = Actor{Kind: ActorProgram, Name: "engine", For: &start}
	l := &engineLeave{of: c, caller: caller, tried: map[engine.Try]bool{}, trace: newTrace(), buildTrace: newTrace()}
	images := slices.Concat(EngineHosts, c.MoreHosts)
	for _, leave := range []struct {
		to     **GatewayLaunch
		caller LaunchCaller
		grants []Grant
	}{
		{&l.images, byEngine, []Grant{{Hosts: images}}},
		{&l.sources, byEngine, []Grant{{Hosts: slices.Concat(images, SourceHosts)}}},
		{&l.build, byEngine, []Grant{{Hosts: PackageHosts}}},
		{&l.step, caller, nil},
	} {
		var err error
		if *leave.to, err = c.gateway.open(leave.caller, leave.grants, nil); err != nil {
			return nil, err
		}
	}
	for _, trace := range []string{l.trace, l.buildTrace} {
		if err := c.door.Claim(trace); err != nil {
			return nil, err
		}
		c.traces[trace] = l
	}
	if err := c.door.Busy(true); err != nil {
		return nil, err
	}
	l.ctx, l.cancel = context.WithCancelCause(ctx)
	c.leaves = append(c.leaves, l)
	return l, nil
}

// context is ctx, and it ends as well when the engine stops.
func (l *engineLeave) context(ctx context.Context) context.Context {
	if l == nil {
		return ctx
	}
	return l.ctx
}

// why returns err, or the reason that is behind it when the engine stopped.
func (l *engineLeave) why(err error) error {
	if l != nil && err != nil && errors.Is(context.Cause(l.ctx), errEngineStopped) {
		return errEngineStopped
	}
	return err
}

// newTrace returns a trace id that nobody can guess.
func newTrace() string {
	raw := make([]byte, 16)
	rand.Read(raw) //nolint:errcheck // it never fails
	return hex.EncodeToString(raw)
}

// environ marks the containers of a dagger command as those of the launch, or
// of its build.
func (l *engineLeave) environ(environ []string, build bool) []string {
	if l == nil {
		return environ
	}
	trace := l.trace
	if build {
		trace = l.buildTrace
	}
	return append(slices.DeleteFunc(slices.Clone(environ), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return name == "TRACEPARENT" || name == "TRACESTATE"
	}), engine.Traceparent(trace))
}

// fetch says whether the engine may read modules and programs after the build
// too.
func (l *engineLeave) fetch(on bool) error {
	if l == nil {
		return nil
	}
	l.of.mu.Lock()
	defer l.of.mu.Unlock()
	l.fetches = on
	return l.of.order()
}

// order tells the relay whether the engine's own reads should come to this
// door first. The caller holds the lock.
func (c *ClosedEngine) order() error {
	if c.door == nil {
		return errors.New("the engine of Loom is closing")
	}
	return c.door.Building(slices.ContainsFunc(c.leaves, func(l *engineLeave) bool { return l.building || l.fetches }))
}

// forget drops the trace ids of a leave that ended a while ago.
func (l *engineLeave) forget() {
	c := l.of
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, trace := range []string{l.trace, l.buildTrace} {
		delete(c.traces, trace)
		if c.door != nil {
			c.door.Disclaim(trace) //nolint:errcheck // the file goes with the door
		}
	}
}

// end closes the leave, and returns an error when a call of it is not on
// record.
func (l *engineLeave) end() error {
	if l == nil {
		return nil
	}
	l.cancel(nil)
	c := l.of
	c.mu.Lock()
	c.leaves = slices.DeleteFunc(c.leaves, func(other *engineLeave) bool { return other == l })
	l.ended, c.last = time.Now(), l
	// The engine shares its reads between launches, so those that this launch
	// began go on. They end with the door.
	l.images.let()
	l.sources.let()
	l.build.let()
	c.past = append(c.past, l.images, l.sources)
	time.AfterFunc(afterLaunch, l.forget)
	if c.door != nil {
		c.order() //nolint:errcheck // it only orders the doors
		if len(c.leaves) == 0 {
			c.door.Busy(false) //nolint:errcheck // the same
		}
	}
	c.mu.Unlock()
	// Outside the lock: a call that ends here may still ask for its leave.
	return l.step.Close()
}

// setBuilding opens or closes the way to the packages.
func (l *engineLeave) setBuilding(on bool) error {
	c := l.of
	c.mu.Lock()
	defer c.mu.Unlock()
	l.building = on
	building := slices.ContainsFunc(c.leaves, func(l *engineLeave) bool { return l.building })
	if on {
		c.builds = append(c.builds, l.build)
	} else if !building {
		// A way to the packages that a container opened ends with the build.
		for _, reads := range c.builds {
			reads.cancel()
		}
		c.past, c.builds = append(c.past, c.builds...), nil
	}
	return c.order()
}

// packageConn is the key of the connection in the context of a request.
type packageConn struct{}

// packageRead is the leave for a read of a container that was given no
// address, and what the journal adds to a refusal. The caller holds the lock.
func (c *ClosedEngine) packageRead(r *http.Request) (*GatewayLaunch, string) {
	trace := ""
	if conn, ok := r.Context().Value(packageConn{}).(*engine.PackageConn); ok {
		trace = conn.Trace()
	}
	l := c.traces[trace]
	switch {
	case l == nil:
		// The container is of no launch that this process knows.
		if l = c.current(); l == nil {
			return nil, ""
		}
		return l.step, c.doubt()
	case trace == l.buildTrace && l.build.ctx.Err() == nil:
		return l.build, ""
	}
	return l.step, ""
}

// engineRead is the leave for a read of the engine itself. The engine does not
// say for which launch it reads. The caller holds the lock.
func (c *ClosedEngine) engineRead(*http.Request) (*GatewayLaunch, string) {
	l := c.current()
	switch {
	case l == nil:
		return nil, ""
	case l.building || l.fetches:
		return l.sources, c.doubt()
	}
	return l.images, c.doubt()
}

// current is the leave that a call at this moment is counted to when it does
// not say whose it is: one that builds, then one that fetches, and otherwise
// the newest. The caller holds the lock.
func (c *ClosedEngine) current() *engineLeave {
	for _, first := range []func(*engineLeave) bool{
		func(l *engineLeave) bool { return l.building },
		func(l *engineLeave) bool { return l.fetches },
	} {
		if i := slices.IndexFunc(c.leaves, first); i >= 0 {
			return c.leaves[i]
		}
	}
	if len(c.leaves) > 0 {
		return c.leaves[len(c.leaves)-1]
	}
	return nil
}

// doubt is what the journal adds to a refusal when it is not known whose call
// it was, and more than one launch may have made it. The caller holds the lock.
func (c *ClosedEngine) doubt() string {
	if len(c.leaves) > 1 || c.door != nil && !c.door.Alone() {
		return "; other launches used the engine at that moment, and it may have been one of those"
	}
	return ""
}

// reads serves the calls that carry no address of a launch.
func (c *ClosedEngine) reads(of func(*http.Request) (*GatewayLaunch, string)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect && !r.URL.IsAbs() {
			http.Error(w, "loom: this address is a web proxy", http.StatusBadRequest)
			return
		}
		c.mu.Lock()
		launch, note := of(r)
		c.mu.Unlock()
		if launch == nil {
			http.Error(w, "loom: nothing is launched, so nothing leaves this engine", http.StatusServiceUnavailable)
			return
		}
		launch, open := c.gateway.enter(launch.token)
		c.gateway.serveReadOf(launch, open, note, w, r)
	})
}

const (
	// maxTries is how many tries of one launch the journal holds. A step
	// chooses the names, so it could fill the journal with them.
	maxTries = 100
	// afterLaunch is how long a try is still counted to a launch that ended,
	// because the news of it takes a moment.
	afterLaunch = 5 * time.Second
)

// tried records a try to get out past the door. Nothing had answered it. The
// same try is recorded once for a launch.
func (c *ClosedEngine) tried(t engine.Try) {
	c.mu.Lock()
	trace, note := t.Trace, ""
	t.Trace = "" // the same try is the same one in every container
	l := c.traces[trace]
	if l == nil {
		l, note = c.current(), c.doubt()
	}
	if l == nil && c.last != nil && time.Since(c.last.ended) < afterLaunch {
		l = c.last
	}
	if l == nil || l.tried[t] || len(l.tried) > maxTries {
		c.mu.Unlock()
		return
	}
	l.tried[t] = true
	full := len(l.tried) > maxTries
	by := l.caller
	if trace == l.buildTrace || trace == "" && l.building {
		by = l.build.caller
	}
	c.mu.Unlock()

	call := OutsideCall{Run: by.Run, Step: by.Step, Actor: by.Actor, Call: newOutsideCallID(), Outcome: OutsideRefused}
	switch {
	case full:
		call.Method = "any"
		call.Reason = fmt.Sprintf("the step tried more than %d addresses outside, and the rest is not listed", maxTries)
	case t.Name != "":
		call.Method, call.Host, call.Acts = "DNS", t.Name, []Act{{Name: "look up", On: t.Name}}
		call.Reason = "the engine has no network and asks for no name outside; a step reaches the outside only through the gateway"
	default:
		call.Method, call.Host, call.Acts = strings.ToUpper(t.Network), t.Address, []Act{{Name: "connect", On: t.Address}}
		call.Reason = "the engine has no network; a step reaches the outside only through the gateway"
	}
	call.Reason += note
	if err := c.Journal.OutsideEnd(call, nil); err != nil {
		l.step.notRecorded(call.Call, err)
	}
}
