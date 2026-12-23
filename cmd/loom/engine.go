package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"time"

	"github.com/emil-jacero/loom-engine/internal/engine"
)

const engineUsage = "usage: loom engine [start|remove]"

var engineNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]*$`)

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
	return engine.Engine{Name: name, Dir: dir, Dagger: env("LOOM_DAGGER", "dagger"),
		Say: func(line string) { fmt.Fprintln(os.Stderr, "loom:", line) }}, true, nil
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
