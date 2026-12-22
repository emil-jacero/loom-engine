package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// viewAddr is the default address of loom view: the loopback address, so
// no other machine reaches the prompts of the store (ADR 0023).
const viewAddr = "127.0.0.1:7420"

// viewUsage is the usage line of loom view.
const viewUsage = "usage: loom view [--addr <host:port>]"

// serveView serves the viewer until ctx ends: loom view. It prints the URL
// of the page once it listens. On an --addr that is not a loopback address
// it makes a new random token, and the URL holds it as ?token=. The Start of
// the viewer queues a run through start, with runner, as loom start does,
// its Abandon ends a run through the store, as loom abandon does, and its
// Answer answers a gate through the store with the method viewer.
func serveView(ctx context.Context, store *kernel.SQLite, runner kernel.Runner, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("view", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	addr := fs.String("addr", viewAddr, "the address to listen on, as host:port")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("view: %w\n%s", err, viewUsage)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("view: unexpected argument %q\n%s", fs.Arg(0), viewUsage)
	}
	url := "http://" + *addr + "/"
	var token string
	if !view.IsLoopback(*addr) {
		token = rand.Text()
		url += "?token=" + token
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return fmt.Errorf("view: cannot listen on %s: %w", *addr, err)
	}
	srv := &http.Server{
		Handler: view.Server{
			Store: store, Workflows: env("LOOM_WORKFLOWS", "workflows"), Addr: *addr, Token: token,
			Start: viewStart(store, runner), Abandon: viewAbandon(store), Answer: viewAnswer(store),
		}.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		// Each request lives in ctx, so that the stream of a live run ends
		// when loom view stops, and Shutdown waits for no stream.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	fmt.Fprintln(out, url)

	select {
	case err := <-served:
		return fmt.Errorf("view: %w", err)
	case <-ctx.Done():
	}
	shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shut); err != nil {
		// A request that is still open after the wait is cut.
		srv.Close()
	}
	return nil
}

// viewStart gives the Start of the viewer: it calls start with the
// arguments of loom start, so that a start from the viewer is checked and
// created as one on the command line, and refused with the same error. A
// --memory comes for each memory value, and a --prompt only for a prompt
// that is not empty; the prompt goes in unchanged, so start's own check
// refuses one of only spaces. Each flag holds its value after =, and -- comes
// before the workflow and the question, so that no value is read as a flag.
// The workflow is only a name of the viewer's list, a folder right under
// LOOM_WORKFLOWS, and never a path or a folder of the working folder; an
// unknown name gets the message of loom start. start only creates the run:
// loom serve runs it.
func viewStart(store *kernel.SQLite, runner kernel.Runner) func(context.Context, view.StartRequest) (string, error) {
	return func(ctx context.Context, req view.StartRequest) (string, error) {
		args := make([]string, 0, len(req.Memory)+4)
		for _, m := range req.Memory {
			args = append(args, "--memory="+m)
		}
		if req.Prompt != "" {
			args = append(args, "--prompt="+req.Prompt)
		}
		args = append(args, "--", req.Workflow, req.Question)
		var out bytes.Buffer
		if err := startWith(ctx, store, runner, args, &out, listedWorkflowDir); err != nil {
			return "", err
		}
		return strings.TrimSpace(out.String()), nil
	}
}

// viewAbandon gives the Abandon of the viewer: it ends the run through the
// store, as loom abandon does, with who asked viewer, and answers the run's
// new status. A refusal of the store is its error, unchanged, so that the
// viewer can tell an unknown run from an ended one.
func viewAbandon(store *kernel.SQLite) func(context.Context, string, string) (string, error) {
	return func(_ context.Context, run, reason string) (string, error) {
		status, err := store.Abandon(run, kernel.ByViewer, reason)
		return string(status), err
	}
}

// viewAnswer gives the Answer of the viewer: it answers the gate at which
// the run waits through the store's AnswerGate, as loom answer does, with
// the method that the viewer sets, and answers the run's new status and
// state. A refusal of the store is its error, unchanged, so that the viewer
// can tell an unknown run, a run that does not wait and a refused answer
// apart.
func viewAnswer(store *kernel.SQLite) func(context.Context, string, kernel.GateAnswer) (string, string, error) {
	return func(_ context.Context, run string, a kernel.GateAnswer) (string, string, error) {
		if _, err := store.AnswerGate(run, a); err != nil {
			return "", "", err
		}
		r, _, err := store.Get(run)
		if err != nil {
			return "", "", err
		}
		return string(r.Status), r.State, nil
	}
}

// listedWorkflowDir resolves name only as a short name under LOOM_WORKFLOWS,
// never as a path, so that it names only a workflow of the viewer's list
// (view.IsWorkflowName). Any other name is refused with the error of
// workflowDir.
func listedWorkflowDir(name string) (string, error) {
	workflowsRoot := env("LOOM_WORKFLOWS", "workflows")
	if view.IsWorkflowName(name) {
		dir := filepath.Join(workflowsRoot, name)
		if info, err := os.Stat(filepath.Join(dir, "workflow.json")); err == nil && !info.IsDir() {
			return filepath.Abs(dir)
		}
	}
	return "", noWorkflow(name, workflowsRoot)
}
