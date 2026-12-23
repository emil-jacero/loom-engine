package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// upUsage is the usage line of loom up.
const upUsage = "usage: loom up [--addr <host:port>] [--poll 1s] [--timeout 30m] [--parallel 4]"

// up runs the kernel loop and serves the viewer with its web API, in one
// process and until ctx ends: loom up. It is loom serve and loom view
// together, on one store. It prints the URL once both are up. When one of the
// two fails, the other stops too, and up returns the error.
func up(ctx context.Context, store *kernel.SQLite, runner kernel.Dagger, artifacts kernel.Artifacts, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("up", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	addr := fs.String("addr", viewAddr, "the address of the viewer and its web API, as host:port")
	poll := fs.Duration("poll", defaultPoll, "how often to look for a ready run, and to read the status of a launched run")
	timeout := fs.Duration("timeout", defaultTimeout, "the time limit of one launch")
	parallel := fs.Int("parallel", defaultParallel, parallelUsage)
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("up: %w\n%s", err, upUsage)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("up: unexpected argument %q\n%s", fs.Arg(0), upUsage)
	}
	// Both are made ready before either begins, so that a taken address ends
	// up before the loop has touched a run.
	viewer, err := openViewer("up", store, runner, *addr)
	if err != nil {
		return err
	}
	defer viewer.Close()
	loop, err := openLoop(store, runner, artifacts, *poll, *timeout, *parallel)
	if err != nil {
		return err
	}
	defer loop.Close()

	ctx, stop := context.WithCancel(ctx)
	defer stop()
	ended := make(chan error, 2)
	go func() { ended <- loop.Serve(ctx, *poll, false) }()
	go func() { ended <- viewer.Serve(ctx, out) }()
	first := <-ended
	stop()
	return errors.Join(first, <-ended)
}

// The defaults of the loop, for loom serve and loom up.
const (
	defaultPoll    = time.Second
	defaultTimeout = 30 * time.Minute
	// How many runs are at work at the same time.
	defaultParallel = 4
	parallelUsage   = "how many steps of different runs to launch at the same time"
)

// loop is the kernel loop with the proxy of its steps, ready to serve.
type loop struct {
	kernel.Kernel
	proxy  *kernel.ModelProxy
	unlock func()
}

// openLoop makes the loop ready. It fails when another process runs the loop
// of the same store.
func openLoop(store *kernel.SQLite, runner kernel.Dagger, artifacts kernel.Artifacts, poll, timeout time.Duration, parallel int) (*loop, error) {
	if parallel < 1 {
		return nil, errors.New("--parallel is how many steps to launch at the same time, 1 or more")
	}
	unlock, err := lockLoop(env("LOOM_HOME", ".loom"))
	if err != nil {
		return nil, err
	}
	// Every model call of a step goes through the proxy, which sets the
	// step's tool list (ADR 0007) and records the call in the store's
	// journal (ADR 0021).
	proxy, err := kernel.StartModelProxy(os.Getenv("LOOM_PROXY_ADDR"), os.Getenv("ANTHROPIC_BASE_URL"), store)
	if err != nil {
		unlock()
		return nil, err
	}
	// Every other call of a step to the outside goes through the gateway, on
	// the same listener.
	proxy.Serve(kernel.NewGateway(store))
	runner.Proxy = proxy
	return &loop{
		Kernel: kernel.Kernel{Store: store, Runner: runner, Artifacts: artifacts, Timeout: timeout, Poll: poll, Parallel: parallel},
		proxy:  proxy, unlock: unlock,
	}, nil
}

func (l *loop) Close() {
	l.proxy.Close() //nolint:errcheck // the loop has ended
	l.unlock()
}

// lockLoop takes the lock of the loop of one home, and returns what gives it
// back. A loop takes up at its start each run that a stopped one left
// running. So a second loop beside the first would launch each running step
// again. The system gives the lock back when the process ends in any way.
func lockLoop(home string) (func(), error) {
	f, err := os.OpenFile(filepath.Join(home, "serve.lock"), os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		holder, _ := io.ReadAll(io.LimitReader(f, 20))
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf("another loom serve or loom up already runs the steps of %s (process %s)", home, strings.TrimSpace(string(holder)))
		}
		return nil, fmt.Errorf("lock %s: %w", f.Name(), err)
	}
	// The process id is only for the message above.
	f.Truncate(0)                     //nolint:errcheck
	fmt.Fprintf(f, "%d", os.Getpid()) //nolint:errcheck
	return func() { f.Close() }, nil
}
