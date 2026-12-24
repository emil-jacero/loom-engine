package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

const goOnUsage = `usage: loom go-on <run> <step> [--visit <number>]
         [--input <name>=<text>]... [--memory <memory>=<name>[@<revision>]]...
         [--thing <step>/<name>=<file>]... [--comment <gate>=<text>]...
         [--field <gate>/<name>=<value>]... [--with-changes]`

// goOnCommand is loom go-on: it creates a run that goes on from a step of a
// run that has ended, and prints its id. loom serve runs it.
func goOnCommand(store *kernel.SQLite, runner kernel.Runner, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("go-on", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var memory, inputs, things, comments, fields memoryFlags
	visit := fs.Int("visit", 0, "")
	withChanges := fs.Bool("with-changes", false, "")
	for name, into := range map[string]*memoryFlags{"memory": &memory, "input": &inputs, "thing": &things, "comment": &comments, "field": &fields} {
		fs.Var(into, name, "")
	}
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return fmt.Errorf("go-on: %w\n%s", err, goOnUsage)
	}
	if len(pos) != 2 || *visit < 0 {
		return errors.New(goOnUsage)
	}
	req := view.GoOnRequest{Step: pos[1], Visit: *visit, Memory: memory, WithChanges: *withChanges, Things: map[string]string{}}
	if req.Inputs, err = named("input", inputs); err != nil {
		return err
	}
	if req.Comments, err = named("comment", comments); err != nil {
		return err
	}
	files, err := named("thing", things)
	if err != nil {
		return err
	}
	for at, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("go-on: --thing %s: %w", at, err)
		}
		req.Things[at] = string(content)
	}
	values, err := named("field", fields)
	if err != nil {
		return err
	}
	if req.Fields, err = goOnFields(store, pos[0], values); err != nil {
		return err
	}
	id, err := goOn(store, runner, pos[0], req)
	var changed *kernel.ChangedWorkflow
	if errors.As(err, &changed) {
		return fmt.Errorf("%w, with --with-changes", err)
	}
	if err != nil {
		return err
	}
	fmt.Fprintln(out, id)
	// The id stands alone on the output, because a script reads it.
	run, _, err := store.Get(id)
	if err != nil {
		return err
	}
	for _, at := range slices.Sorted(maps.Keys(req.Things)) {
		if note := run.Topology.OnlyShown(req.Step, at); note != "" {
			fmt.Fprintf(os.Stderr, "loom: %s: %s\n", at, note)
		}
	}
	return nil
}

// named reads the values <name>=<value> of a flag, each name once.
func named(flag string, values []string) (map[string]string, error) {
	out := map[string]string{}
	for _, v := range values {
		name, value, ok := strings.Cut(v, "=")
		if !ok || name == "" {
			return nil, fmt.Errorf("go-on: --%s %q: give <name>=<value>\n%s", flag, v, goOnUsage)
		}
		if _, twice := out[name]; twice {
			return nil, fmt.Errorf("go-on: --%s names %s twice", flag, name)
		}
		out[name] = value
	}
	return out, nil
}

// goOnFields reads the values of --field by the types of the form that each
// one names, as <gate>/<name>.
func goOnFields(store *kernel.SQLite, run string, values map[string]string) (map[string]map[string]json.RawMessage, error) {
	if len(values) == 0 {
		return nil, nil
	}
	r, _, err := store.Get(run)
	if err != nil {
		return nil, err
	}
	fields := map[string]map[string]json.RawMessage{}
	for at, text := range values {
		id, name, ok := strings.Cut(at, "/")
		if !ok {
			return nil, fmt.Errorf("go-on: --field %s: give <gate>/<name>=<value>\n%s", at, goOnUsage)
		}
		gate, _ := r.Topology.Step(id)
		value, err := fieldValue(name, gate.Fields[name].Type, text)
		if err != nil {
			return nil, err
		}
		if fields[id] == nil {
			fields[id] = map[string]json.RawMessage{}
		}
		fields[id][name] = value
	}
	return fields, nil
}

// goOn creates the run that goes on from a step of the run, for the command
// line and for the viewer, and returns its id.
func goOn(store *kernel.SQLite, runner kernel.Runner, run string, req view.GoOnRequest) (string, error) {
	old, ok, err := store.Get(run)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("run %s: %w", run, kernel.ErrRunNotFound)
	}
	if _, err := os.Stat(filepath.Join(old.Module, "workflow.json")); err != nil {
		return "", fmt.Errorf("run %s: %w: its workflow is no longer at %s, and Loom keeps no copy of it", run, kernel.ErrCannotGoOn, old.Module)
	}
	wf, err := kernel.LoadWorkflow(old.Module)
	if err != nil {
		return "", fmt.Errorf("run %s: %w: %w", run, kernel.ErrCannotGoOn, err)
	}
	if err := settleTools(runner, &wf.Topology); err != nil {
		return "", err
	}
	bound, err := bindMemory(store, store.Artifacts, wf.Topology, req.Memory)
	if err != nil {
		return "", err
	}
	things := map[string][]byte{}
	for at, content := range req.Things {
		things[at] = []byte(content)
	}
	r, err := store.GoOnFrom(kernel.GoOn{
		Run: run, Step: req.Step, Visit: req.Visit, Inputs: req.Inputs, Memory: bound, Things: things,
		Comments: req.Comments, Fields: req.Fields, WithChanges: req.WithChanges,
	}, wf)
	if err != nil {
		return "", err
	}
	// The grants read the memory of the new run: what the old one was bound to,
	// or what the person binds now.
	granted, err := r.Topology.GrantsWithMemory(grantMemory(store, store.Artifacts, r.Memory))
	if err != nil {
		return "", fmt.Errorf("go-on: %w", err)
	}
	if err := granted.CheckGrants(); err != nil {
		return "", fmt.Errorf("go-on: %w", err)
	}
	r.Key = req.Key
	if req.StartedBy != nil {
		r.StartedBy = *req.StartedBy
	}
	return r.ID, store.CreateRun(r)
}

// viewGoOn gives the GoOn of the viewer.
func viewGoOn(store *kernel.SQLite, runner kernel.Runner) func(context.Context, string, view.GoOnRequest) (string, error) {
	return func(_ context.Context, run string, req view.GoOnRequest) (string, error) {
		return goOn(store, runner, run, req)
	}
}

// goOnLines prints from where a run goes on, what was changed, and each visit
// that it took over with the run that did it.
func goOnLines(store *kernel.SQLite, run kernel.Run, entries []kernel.Entry, out io.Writer) error {
	from := kernel.ReadFrom(entries)
	if from == nil {
		return nil
	}
	line := fmt.Sprintf("goes on   from %s, step %s, visit %d", from.Run, from.Step, from.Visit)
	if from.WithChanges {
		line += ", with a workflow that had changed"
	}
	fmt.Fprintln(out, line)
	changes, err := kernel.ReadChanges(run.ID, entries)
	if err != nil {
		return err
	}
	for _, c := range changes {
		fmt.Fprintf(out, "changed   %s\n", c.What)
	}
	visits, err := store.Visits(run.ID)
	if err != nil {
		return err
	}
	for _, v := range visits {
		if v.Run != run.ID {
			fmt.Fprintf(out, "taken     %s, visit %d, from %s: %s\n", v.Step, v.Number, v.Run, v.Result)
		}
	}
	return nil
}
