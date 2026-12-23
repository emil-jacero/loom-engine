package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/emil-jacero/loom-engine/internal/engine"
	"github.com/emil-jacero/loom-engine/internal/kernel"
)

const engineUsage = "usage: loom engine [start|remove]"

var engineNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]*$`)

// relayProgram is the program that runs the relay in the engine. Empty means
// this one. A test names another, because a test is no loom.
var relayProgram string

// closedEngine is the engine that Loom starts for itself. The second result
// is false when the person chose the open engine with LOOM_ENGINE=open.
func closedEngine() (engine.Engine, bool, error) {
	switch choice := os.Getenv("LOOM_ENGINE"); choice {
	case "", "closed":
	case "open":
		return engine.Engine{}, false, nil
	default:
		return engine.Engine{}, false, fmt.Errorf("LOOM_ENGINE is %q, and it can be closed or open", choice)
	}
	name := env("LOOM_ENGINE_NAME", engine.DefaultName)
	if !engineNamePattern.MatchString(name) {
		return engine.Engine{}, false, fmt.Errorf("LOOM_ENGINE_NAME is %q, which is no name of a container in lowercase", name)
	}
	dir, err := engine.DefaultDir(name)
	if err != nil {
		return engine.Engine{}, false, err
	}
	return engine.Engine{Name: name, Dir: dir, Dagger: env("LOOM_DAGGER", "dagger"), Program: relayProgram,
		Say: func(line string) { fmt.Fprintln(os.Stderr, "loom:", line) }}, true, nil
}

// newRunner returns the runner of the engine that the person chose. The engine
// itself starts with the first launch or page.
func newRunner(store *kernel.SQLite) (kernel.Dagger, error) {
	runner := kernel.Dagger{Bin: env("LOOM_DAGGER", "dagger"), Engines: store}
	e, closed, err := closedEngine()
	if err != nil || !closed {
		return runner, err
	}
	runner.Closed = &kernel.ClosedEngine{Engine: e, Journal: store}
	for host := range strings.SplitSeq(os.Getenv("LOOM_ENGINE_HOSTS"), ",") {
		if host = strings.TrimSpace(host); host == "" {
			continue
		}
		if err := kernel.CheckHost(host); err != nil {
			return runner, fmt.Errorf("LOOM_ENGINE_HOSTS names %q, which %w", host, err)
		}
		runner.Closed.MoreHosts = append(runner.Closed.MoreHosts, host)
	}
	return runner, nil
}

// sayEngine tells the person once which network the steps and the pages get,
// when it may not be the one that they expect.
func sayEngine(runner kernel.Dagger) {
	engineSaid.Do(func() {
		if runner.Closed == nil {
			fmt.Fprintln(os.Stderr, "loom: LOOM_ENGINE is open: the network of the steps and the pages is not closed, so a step can reach any address")
		} else if host := os.Getenv("DAGGER_ENGINE"); host != "" {
			fmt.Fprintf(os.Stderr, "loom: DAGGER_ENGINE is %s, and Loom does not use it: the steps and the pages run on %s, whose network is closed. LOOM_ENGINE=open takes the other one\n", host, runner.Closed.Engine.Host())
		}
	})
}

var engineSaid sync.Once

// startProxy starts the proxy for the model calls of the steps, with the
// gateway for every other call to the outside on the same listener.
func startProxy(ctx context.Context, store *kernel.SQLite, runner kernel.Dagger) (*kernel.ModelProxy, error) {
	sayEngine(runner)
	upstream := os.Getenv("ANTHROPIC_BASE_URL")
	if runner.Closed != nil {
		if err := runner.Closed.Open(ctx); err != nil {
			return nil, fmt.Errorf("the engine of Loom: %w (LOOM_ENGINE=open runs the steps on the engine that Dagger uses, with an open network)", err)
		}
		return runner.Closed.ModelProxy(upstream, store)
	}
	proxy, err := kernel.StartModelProxy(os.Getenv("LOOM_PROXY_ADDR"), upstream, store)
	if err != nil {
		return nil, err
	}
	proxy.Serve(kernel.NewGateway(store))
	return proxy, nil
}

// engineCommand shows, starts or removes the engine of Loom.
func engineCommand(ctx context.Context, args []string, out io.Writer) error {
	e, closed, err := closedEngine()
	if err != nil {
		return err
	}
	if !closed {
		return errors.New("LOOM_ENGINE is open, so Loom uses the engine that Dagger uses, and has none of its own here")
	}
	if len(args) > 1 {
		return errors.New(engineUsage)
	}
	if len(args) == 0 {
		return showEngine(ctx, e, out)
	}
	switch args[0] {
	case "start":
		if err := e.Start(ctx); err != nil {
			return err
		}
		return showEngine(ctx, e, out)
	case "remove":
		s, err := e.Remove(ctx)
		if err != nil {
			return err
		}
		if !s.Container && !s.Volume {
			fmt.Fprintf(out, "there is no engine %s\n", s.Name)
			return nil
		}
		fmt.Fprintf(out, "removed the engine %s, with its container and its volume\n", s.Name)
		return nil
	}
	return errors.New(engineUsage)
}

func showEngine(ctx context.Context, e engine.Engine, out io.Writer) error {
	s, err := e.Status(ctx)
	if err != nil {
		return err
	}
	state := "not there; loom serve makes it, or loom engine start"
	switch {
	case s.Running:
		state = "running since " + s.Since.Local().Format(time.DateTime)
	case s.Container:
		state = "stopped; loom serve starts it, or loom engine start"
	}
	fmt.Fprintf(out, "engine    %s\nstate     %s\n", s.Name, state)
	if s.Container {
		fmt.Fprintf(out, "image     %s\nnetwork   none; the one way out is the gateway of a running loom\n", s.Image)
	}
	if s.Volume {
		fmt.Fprintf(out, "volume    %s\n", s.Name)
	}
	fmt.Fprintf(out, "in use    by %d loom process(es)\n", s.Users)
	return nil
}
