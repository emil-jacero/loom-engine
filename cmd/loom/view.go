package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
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
// it makes a new random token, and the URL holds it as ?token=; the page
// keeps it in its tab and sends it with each request to the API. The Start of
// the viewer queues a run through start, with runner, as loom start does,
// its Abandon ends a run through the store, as loom abandon does, and its
// Answer answers a gate through the store with the method viewer. Its Page
// starts the review page of a gate (viewPage) and keeps it open until its
// result is saved or loom view stops; loom view stops each open page when
// it ends. Its PageError gives the error of a page that failed, or of a
// result that could not be saved, to the run document, while the run waits
// at the same wait of the gate whose page failed.
func serveView(ctx context.Context, store *kernel.SQLite, runner kernel.Dagger, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("view", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	addr := fs.String("addr", viewAddr, "the address to listen on, as host:port")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("view: %w\n%s", err, viewUsage)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("view: unexpected argument %q\n%s", fs.Arg(0), viewUsage)
	}
	v, err := openViewer("view", store, runner, *addr)
	if err != nil {
		return err
	}
	defer v.Close()
	return v.Serve(ctx, out)
}

// viewer is the viewer on its address, ready to serve.
type viewer struct {
	cmd   string // the command that serves it, for its errors
	url   string
	ln    net.Listener
	pages *viewPages
	srv   *http.Server
}

// openViewer listens on addr. It answers no request before Serve.
func openViewer(cmd string, store *kernel.SQLite, runner kernel.Dagger, addr string) (*viewer, error) {
	url := "http://" + addr + "/"
	var token string
	if !view.IsLoopback(addr) {
		token = rand.Text()
		url += "?token=" + token
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("%s: cannot listen on %s: %w", cmd, addr, err)
	}
	pages := viewPage(store, runner)
	srv := &http.Server{
		Handler: view.Server{
			Store: store, Workflows: env("LOOM_WORKFLOWS", "workflows"), Addr: addr, Token: token,
			Start: viewStart(store, runner), GoOn: viewGoOn(store, runner), Abandon: viewAbandon(store), Answer: viewAnswer(store), Page: pages.Open, PageError: pages.PageError,
			Pointer: func(ctx context.Context, v kernel.Revision) ([]byte, error) {
				return storageKinds[v.StorageKind].Read(ctx, v.Place, v.Digest)
			},
			Outside: kernel.NewGateway(store).Call,
		}.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	return &viewer{cmd: cmd, url: url, ln: ln, pages: pages, srv: srv}, nil
}

// Serve prints the URL and answers requests until ctx ends.
func (v *viewer) Serve(ctx context.Context, out io.Writer) error {
	// Each request lives in ctx, so that a stream ends when the viewer stops,
	// and Shutdown waits for no stream.
	v.srv.BaseContext = func(net.Listener) context.Context { return ctx }
	served := make(chan error, 1)
	go func() { served <- v.srv.Serve(v.ln) }()
	fmt.Fprintln(out, v.url)

	select {
	case err := <-served:
		return fmt.Errorf("%s: %w", v.cmd, err)
	case <-ctx.Done():
	}
	shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := v.srv.Shutdown(shut); err != nil {
		// A request that is still open after the wait is cut.
		v.srv.Close()
	}
	return nil
}

// Close stops each open page and gives the address back.
func (v *viewer) Close() {
	v.pages.Close()
	v.ln.Close() //nolint:errcheck // Serve may have closed it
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
		args := make([]string, 0, len(req.Memory)+len(req.Without)+4)
		for _, m := range req.Memory {
			args = append(args, "--memory="+m)
		}
		if req.Prompt != "" {
			args = append(args, "--prompt="+req.Prompt)
		}
		for _, gate := range req.Without {
			args = append(args, "--without="+gate)
		}
		args = append(args, "--", req.Workflow, req.Question)
		as := startedAs{key: req.Key}
		if req.StartedBy != nil {
			as.by = *req.StartedBy
		}
		var out bytes.Buffer
		if err := startWith(ctx, store, runner, args, &out, listedWorkflowDir, as); err != nil {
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

// viewPages keeps the review pages that the viewer opened, one for each
// run. A page stays open until its result is saved, until the gate it
// shows no longer waits, until it ends on its own, and until Close.
type viewPages struct {
	store  *kernel.SQLite
	runner kernel.Dagger
	// ctx is the life of the open pages: Close ends it. A page must not live
	// in the context of the request that opened it, which ends with the
	// answer.
	ctx    context.Context
	cancel context.CancelFunc
	// poll is how often a page looks for its gate still waiting.
	poll time.Duration
	logf func(format string, args ...any)

	mu     sync.Mutex
	open   map[string]*viewPageEntry // by run id
	errs   map[string]viewPageError  // the error of the last page of each run, by run id
	closed bool
	wg     sync.WaitGroup
}

// viewPageError is the error of a page with the wait it belongs to: the gate
// and its visit count, which grows each time the run enters the gate, so the
// same gate waiting again after a revise is another wait.
type viewPageError struct {
	gate  string
	visit int
	text  string
	// unread marks an error of the store: the viewer could not read the run.
	// The page of the run shows it, and it ends when the run can be read.
	unread bool
}

// viewPageEntry is one page of the viewer. ready is closed once the page has
// started or failed; addr and err are set before.
type viewPageEntry struct {
	gate, digest string // the gate that the page serves and the artifact it shows
	visit        int    // the visit of the gate that the page serves: its wait
	ready        chan struct{}
	page         *kernel.Page
	err          error
	stop         context.CancelFunc // ends the wait for its result
}

// viewPage gives the pages of the viewer: its Open is the Page of the
// viewer. It starts the review page of the gate at which a run waits, as
// loom open does, answers its address on the host of the request, and keeps
// one open page for each run: a second call for the same gate answers the
// same address and starts no second page, also when the calls come at once.
// It saves the result of the page in the background through AnswerGate with
// the method annotate, then stops the page. The result none saves nothing
// and stops the page. A page also stops when its gate no longer waits, when
// it ends on its own, and when Close is called.
func viewPage(store *kernel.SQLite, runner kernel.Dagger) *viewPages {
	ctx, cancel := context.WithCancel(context.Background())
	return &viewPages{
		store: store, runner: runner, ctx: ctx, cancel: cancel, poll: time.Second,
		logf: func(format string, args ...any) { fmt.Fprintf(os.Stderr, format+"\n", args...) },
		open: map[string]*viewPageEntry{}, errs: map[string]viewPageError{},
	}
}

// Open starts the page of the run's waiting review gate, or gives the page
// that is open for it, and answers its address on host.
func (v *viewPages) Open(_ context.Context, run, host string) (string, error) {
	target, err := reviewTargetOf(v.store, run)
	if err != nil {
		return "", err
	}
	key := target.step.ID
	digest := target.shown.ref.Digest

	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return "", errors.New("loom view is stopping")
	}
	op := v.open[run]
	var stale *viewPageEntry
	if op != nil && (op.gate != key || op.digest != digest) {
		// The run waits at another gate, or at the same gate for another
		// artifact: the open page is for what no longer waits.
		stale, op = op, nil
		delete(v.open, run)
	}
	starting := false
	if op == nil {
		op = &viewPageEntry{gate: key, digest: digest, visit: target.fr.run.Visits[key], ready: make(chan struct{})}
		v.open[run] = op
		delete(v.errs, run) // a new page of the run clears the error of the last
		starting = true
		v.wg.Add(1)
	}
	v.mu.Unlock()
	if stale != nil {
		v.stopPage(stale)
	}

	if starting {
		v.startPage(run, target, op)
	} else {
		<-op.ready
	}
	if op.err != nil {
		return "", op.err
	}
	_, port, err := net.SplitHostPort(op.page.Addr)
	if err != nil {
		return "", err
	}
	return net.JoinHostPort(hostOf(host), port), nil
}

// hostOf is host without a port.
func hostOf(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		return h
	}
	return strings.Trim(host, "[]")
}

// startPage starts the page of op, and on success hands it to a goroutine
// that waits for its result. The caller holds one count of wg for op.
func (v *viewPages) startPage(run string, target reviewTarget, op *viewPageEntry) {
	page, err := target.start(v.ctx, v.store, v.runner)
	if err != nil {
		op.err = err
		v.mu.Lock()
		if v.open[run] == op {
			delete(v.open, run)
		}
		v.mu.Unlock()
		close(op.ready)
		v.wg.Done()
		return
	}
	pctx, stop := context.WithCancel(v.ctx)
	op.page, op.stop = page, stop
	close(op.ready)
	go func() {
		defer v.wg.Done()
		defer stop()
		v.finish(pctx, run, target, op)
	}()
}

// finish waits for the one result of the page of op, saves it, and stops the
// page and forgets it.
func (v *viewPages) finish(ctx context.Context, run string, target reviewTarget, op *viewPageEntry) {
	defer func() {
		op.page.Close()
		v.mu.Lock()
		if v.open[run] == op {
			delete(v.open, run)
		}
		v.mu.Unlock()
	}()
	go v.watch(ctx, run, op)
	res, rows, err := target.fr.waitPage(ctx, op.page, target.shown)
	if err != nil {
		if ctx.Err() == nil {
			v.fail(run, op, fmt.Sprintf("the page of run %s: %v; nothing is saved", run, err))
		}
		return
	}
	if res.Result == kernel.PageNone {
		return
	}
	if _, err := v.store.AnswerGate(run, kernel.GateAnswer{
		Method: kernel.MethodAnnotate, Answer: target.page.Results[res.Result], Comment: res.Comment, Rows: rows,
	}); err != nil {
		v.fail(run, op, fmt.Sprintf("the page of run %s: the result is not saved: %v", run, err))
	}
}

// fail logs the error of the page of op and keeps it for the run document,
// unless a newer page of the run has opened since, or the run no longer
// waits at the wait of op: the error is its own, and it lasts only while that
// wait goes on.
func (v *viewPages) fail(run string, op *viewPageEntry, text string) {
	v.logf("%s", text)
	waits, err := v.waitsAt(run, op.gate, op.visit)
	if err != nil {
		// The run cannot be read, so the page error of the run says so, with
		// the error of the page.
		text = fmt.Sprintf("%s; %s", text, unreadText(run, err))
		v.logf("%s", unreadText(run, err))
		waits = true
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if cur, ok := v.open[run]; (ok && cur != op) || !waits {
		return
	}
	v.errs[run] = viewPageError{gate: op.gate, visit: op.visit, text: text}
}

// unreadText is the page error of a run that the viewer cannot read.
func unreadText(run string, err error) string {
	return fmt.Sprintf("the viewer cannot read run %s: %v", run, err)
}

// waitsAt reports whether the run waits at the visit of the gate. It gives
// the error of the store when the run cannot be read, in place of a guess.
func (v *viewPages) waitsAt(run, gate string, visit int) (bool, error) {
	r, ok, err := v.store.Get(run)
	if err != nil {
		return false, err
	}
	if !ok {
		return false, nil
	}
	step, _ := r.Topology.Step(r.State)
	return r.Status == kernel.Waiting && step.ID == gate && r.Visits[gate] == visit, nil
}

// forget drops the error of the run when it belongs to the visit of the gate.
func (v *viewPages) forget(run, gate string, visit int) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if e, ok := v.errs[run]; ok && e.gate == gate && e.visit == visit {
		delete(v.errs, run)
	}
}

// PageError gives the error of the last page that the viewer opened for the
// run, when that page failed or its result could not be saved, and "" when
// there is none, when a new page of the run has opened since, or when the
// run no longer waits at the wait of the gate whose page failed. It drops
// an error that no longer applies. It is the PageError of the viewer.
func (v *viewPages) PageError(run string) string {
	v.mu.Lock()
	e, ok := v.errs[run]
	v.mu.Unlock()
	if !ok {
		return ""
	}
	waits, err := v.waitsAt(run, e.gate, e.visit)
	if err != nil {
		return e.text + "; " + unreadText(run, err)
	}
	if !waits {
		v.forget(run, e.gate, e.visit)
		return ""
	}
	return e.text
}

// watch ends the wait for the page's result when the run no longer waits
// at the gate the page serves, and when the page's result was taken.
func (v *viewPages) watch(ctx context.Context, run string, op *viewPageEntry) {
	tick := time.NewTicker(v.poll)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		r, ok, err := v.store.Get(run)
		if err != nil {
			v.unread(run, op, err)
			continue
		}
		v.readable(run, op)
		step, _ := r.Topology.Step(r.State)
		if !ok || r.Status != kernel.Waiting || step.ID != op.gate {
			v.forget(run, op.gate, op.visit) // the wait of the gate is over
			op.stop()
			return
		}
	}
}

// unread keeps the store error of a run whose page is open as the page error
// of the run, and logs it once, unless the run has another error or a newer
// page.
func (v *viewPages) unread(run string, op *viewPageEntry, err error) {
	text := unreadText(run, err)
	v.mu.Lock()
	defer v.mu.Unlock()
	if cur, ok := v.open[run]; !ok || cur != op {
		return
	}
	if e, ok := v.errs[run]; ok && !e.unread {
		return
	}
	if e, ok := v.errs[run]; !ok || e.text != text {
		v.logf("%s", text)
	}
	v.errs[run] = viewPageError{gate: op.gate, visit: op.visit, text: text, unread: true}
}

// readable ends the store error of the run, once the run can be read.
func (v *viewPages) readable(run string, op *viewPageEntry) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if e, ok := v.errs[run]; ok && e.unread && e.gate == op.gate && e.visit == op.visit {
		delete(v.errs, run)
	}
}

// stopPage ends the wait of a page that has started and waits until it is
// gone. A page that failed to start has nothing to stop.
func (v *viewPages) stopPage(op *viewPageEntry) {
	<-op.ready
	if op.stop != nil {
		op.stop()
	}
}

// Close stops each open page and waits until each is gone. loom view calls
// it when it stops. A page that has handed in no result stores nothing.
func (v *viewPages) Close() {
	v.mu.Lock()
	v.closed = true
	v.mu.Unlock()
	v.cancel()
	v.wg.Wait()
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
