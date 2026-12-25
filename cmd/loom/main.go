// Command loom checks workflow folders, starts runs, shows them, answers their
// gates on the command line or on a page, abandons them, reads the revisions
// of artifacts, runs the kernel loop, and serves the viewer of the runs and its
// web API.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"text/tabwriter"
	"unicode/utf8"

	"github.com/emil-jacero/loom-engine/internal/engine"
	"github.com/emil-jacero/loom-engine/internal/kernel"
)

const usage = `usage:
  loom check <workflow>                validate a workflow folder without
                                       starting a run or touching LOOM_HOME
  loom start <workflow> "<question>" [--memory <memory>=<name>[@<revision>]]...
                                     [--prompt "<text>"] [--without <gate>]...
                                       start a run and print its id. A
                                       workflow is a folder holding
                                       workflow.json (by path or under
                                       LOOM_WORKFLOWS). Each --memory binds
                                       a memory of the workflow to a revision
                                       of a project artifact, by default the
                                       newest that counts: made by a person,
                                       or by a delivered run. A memory with
                                       write also takes a name with no
                                       revision yet. --prompt adds a text of
                                       the person to the input of the run,
                                       beside the question, and each step
                                       that takes the prompt receives it. For
                                       a workflow that reads a snapshot, the
                                       question is the name of the workflow
                                       to learn from, as loom status lists it,
                                       and a run of that workflow has to exist
                                       Each --without switches an optional
                                       gate of the workflow off for this run,
                                       which then goes on with the answer
                                       that the workflow names for it. A gate
                                       of an inner run is <step>/<gate>
  loom status [run]                    list the runs, or show one
  loom calls [--last 20]               list the calls to the outside of
                                       programs that are no step, such as an
                                       automation: who asked, for whom, and
                                       what came of it
  loom answer <run> <answer> [--comment "..."] [--feedback <file>]
               [--field <name>=<value>]...
                                       answer a waiting gate. A form takes
                                       its fields with --field, once for
                                       each field: a number for a number
                                       field, true or false for a boolean,
                                       and the text as it is for the rest
  loom abandon <run> [--reason "<text>"]
                                       end a ready or waiting run for good
                                       as abandoned, at its state, or set a
                                       running run to stopping, which loom
                                       serve ends; the journal names the
                                       command line as who asked, and the
                                       reason
  loom go-on <run> <step> [--visit <number>]
             [--input <name>=<text>]... [--memory <memory>=<name>]...
             [--thing <step>/<name>=<file>]... [--comment <gate>=<text>]...
             [--field <gate>/<name>=<value>]... [--with-changes]
                                       start a run that goes on from a step of
                                       a run that has ended, with something
                                       changed, and print its id. The steps
                                       before are not run again. --with-changes
                                       takes a workflow that has changed since
  loom open <run>                      open the page of a waiting review
                                       gate on the artifact it shows, and
                                       save the answer it hands in
  loom review <run> <artifact>         open the page of an artifact, and
                                       store the feedback it hands in
  loom feedback comment <run> <artifact> [flags] "<text>"
  loom feedback rate <run> <artifact> <rating> <value> [flags]
  loom feedback correct <run> <artifact> [flags] "<new value>"
  loom feedback accept <run> <artifact> [flags]
  loom feedback list <run>             list the records of a run
  loom feedback import <run> <file>    store a file of records, all or none
  loom feedback fields <run>           list the fields the workflow declares
` + feedbackFlagsUsage + `
  loom artifact add <name> <source> -m "<why>" [--fact <name>=<value>]...
                                       add a file, a copy of a web page
                                       that Loom keeps, or a pointer to a
                                       git commit or to an OCI artifact, as
                                       the next revision of a project
                                       artifact, and print its address and
                                       number
  loom artifact facts <name>           print the address, the revision
                                       and the facts of the newest revision
  loom artifact edit <name> -m "<why>"  open the newest revision that
                                       counts of a project artifact in
                                       EDITOR, and save
                                       a changed file as the next revision
  loom artifact show <name>[@<revision>]  print a revision of an artifact,
                                       the newest by default
  loom artifact list [<name>]          list the revisions of an artifact,
                                       or with no name the project artifacts.
                                       A run's own artifact is <run>/<name>.
                                       Show, list and facts take an address,
                                       loom:<name>, where they take a name
  loom artifact list --run <run>       list what a run took in when it
                                       started and each revision it wrote
  loom serve [--drain] [--poll 1s] [--timeout 30m] [--parallel 4]
                                       launch the steps of ready runs, up to
                                       --parallel at the same time, each of
                                       another run. Every
                                       --poll it looks for a ready run, and
                                       reads the status of each run whose step
                                       is launched: it cuts the launch of a
                                       stopping run and ends the run as
                                       abandoned. At its start it ends each
                                       stopping run as abandoned
  loom view [--addr <host:port>]       serve the viewer of the runs of
                                       LOOM_HOME on http://127.0.0.1:7420/,
                                       or on --addr, until it is stopped.
                                       On an address that is not loopback,
                                       the URL it prints holds a new token,
                                       and each request to the API needs it,
                                       in the header Authorization: Bearer
                                       or in ?token=
  loom up [--addr <host:port>] [--poll 1s] [--timeout 30m] [--parallel 4]
                                       loom serve and loom view in one
                                       process: run the steps, and serve the
                                       viewer and the web API that a program
                                       drives Loom with

  loom engine [start|remove]           show the Dagger engine that Loom starts
                                       for itself, start it, or take it away
                                       with its volume. It has no network, and
                                       its one way out is the gateway of a
                                       running loom

environment:
  LOOM_HOME       where loom.db and artifacts/ are (default .loom)
  LOOM_WORKFLOWS  where workflow folders are (default workflows)
  LOOM_DAGGER     the dagger binary (default dagger)
  EDITOR          the editor that loom artifact edit starts, with arguments
  LOOM_ENGINE     closed (default): run the steps on Loom's own engine, which
                  has no network. open: run them on the engine that Dagger
                  uses, with an open network; each run then says so
  LOOM_ENGINE_NAME  the name of Loom's own engine (default loom-engine)
  LOOM_ENGINE_HOSTS  more hosts that the engine may read images and modules
                  from, with commas, such as quay.io,*.quay.io
  LOOM_PROXY_ADDR  with the open engine, where serve and up listen for the
                  engine's model calls
                  (default: the Docker bridge address, any port)
  LOOM_CONNECTIONS  the file of your connections to outside services, which a
                   step reaches without holding a key (default
                   loom/connections.json in your folder for settings)
  LOOM_MAX_FILE_MB  how many megabytes a picture, a video or another file may
                   have that a step takes or gives (default 100)
  ANTHROPIC_API_KEY, and the keys a step names, are read from here too
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "loom:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("no command\n" + usage)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "check":
		return checkWorkflow(rest, out)
	case "engine":
		return engineCommand(ctx, rest, out)
	case engine.RelayCommand: // Loom runs it in the container of its engine
		if len(rest) != 1 {
			return errors.New("the relay takes the folder of the doors")
		}
		return engine.Relay(ctx, rest[0])
	case kernel.CalledCommand: // Loom runs it in a container while it builds
		if len(rest) != 1 {
			return errors.New("the build of called modules takes their description")
		}
		return kernel.BuildCalled(ctx, rest[0])
	}
	home := env("LOOM_HOME", ".loom")
	if err := os.MkdirAll(home, 0o755); err != nil {
		return err
	}
	store, err := kernel.OpenSQLite(filepath.Join(home, "loom.db"))
	if err != nil {
		return err
	}
	defer store.Close()
	if store.Artifacts.MaxFile, err = maxFile(); err != nil {
		return err
	}
	artifacts := kernel.Artifacts{Dir: filepath.Join(home, "artifacts"), MaxFile: store.Artifacts.MaxFile}
	runner, err := newRunner(store)
	if err != nil {
		return err
	}
	defer runner.Closed.Close()

	switch cmd {
	case "start":
		return start(ctx, store, runner, rest, out)
	case "status":
		return status(store, artifacts, rest, out)
	case "calls":
		return calls(store, rest, out)
	case "answer":
		return answer(store, rest, out)
	case "abandon":
		return abandon(store, rest, out)
	case "go-on":
		return goOnCommand(store, runner, rest, out)
	case "open":
		return open(ctx, store, runner, rest, out)
	case "review":
		return review(ctx, store, runner, rest, out)
	case "serve":
		return serve(ctx, store, runner, artifacts, rest)
	case "view":
		return serveView(ctx, store, runner, rest, out)
	case "up":
		return up(ctx, store, runner, artifacts, rest, out)
	case "feedback":
		return feedback(store, rest, out)
	case "artifact":
		return artifact(ctx, store, artifacts, rest, out)
	case "help", "-h", "--help":
		fmt.Fprint(out, usage)
		return nil
	default:
		return fmt.Errorf("unknown command %q\n%s", cmd, usage)
	}
}

// maxFile returns how many bytes a file may have that a step takes or gives,
// from LOOM_MAX_FILE_MB, and 0 when the person chose nothing.
func maxFile() (int64, error) {
	text := os.Getenv("LOOM_MAX_FILE_MB")
	if text == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(text)
	if err != nil || n < 1 || n > 1_000_000 {
		return 0, fmt.Errorf("LOOM_MAX_FILE_MB is %q, and it is a number of megabytes, such as 500", text)
	}
	return int64(n) * 1_000_000, nil
}

// checkWorkflow validates a workflow folder (CUE schema, graph rules, and
// module references) without touching LOOM_HOME or invoking Dagger.
func checkWorkflow(args []string, out io.Writer) error {
	if len(args) != 1 {
		return errors.New("usage: loom check <workflow>")
	}
	dir, err := workflowDir(args[0])
	if err != nil {
		return err
	}
	wf, err := kernel.LoadWorkflow(dir)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s: valid\n", wf.Topology.Name)
	for _, line := range wf.Topology.UnboundMemory() {
		fmt.Fprintf(out, "note: %s\n", line)
	}
	return nil
}

const startUsage = `usage: loom start <workflow> "<question>" [--memory <memory>=<name>[@<revision>]]... [--prompt "<text>"] [--without <gate>]...`

// memoryFlags collects the values of --memory, once for each flag.
type memoryFlags []string

func (f *memoryFlags) String() string     { return strings.Join(*f, " ") }
func (f *memoryFlags) Set(v string) error { *f = append(*f, v); return nil }

// gateFlags collects the values of --without, once for each flag.
type gateFlags []string

func (f *gateFlags) String() string     { return strings.Join(*f, " ") }
func (f *gateFlags) Set(v string) error { *f = append(*f, v); return nil }

// oldSlotFlag notes --slot, the old name of --memory, so that start refuses
// it with the new name. It reads as a boolean flag, so that --slot with a
// value, with an equals sign, or with no value at all each reach Set.
type oldSlotFlag struct{ given bool }

func (f *oldSlotFlag) String() string   { return "" }
func (f *oldSlotFlag) Set(string) error { f.given = true; return nil }
func (f *oldSlotFlag) IsBoolFlag() bool { return true }

// promptFlag holds the text of --prompt and counts the flags, so that a
// second flag is refused and a flag with an empty text is told from no flag.
type promptFlag struct {
	text  string
	count int
}

func (f *promptFlag) String() string     { return f.text }
func (f *promptFlag) Set(v string) error { f.text, f.count = v, f.count+1; return nil }

// check refuses a second --prompt, and a text that is empty, that holds only
// spaces, or that the input of the run cannot hold unchanged. It never
// changes the text.
func (f *promptFlag) check() error {
	switch {
	case f.count == 0:
		return nil
	case f.count > 1:
		return errors.New("start: --prompt is given twice; give one --prompt for a run")
	case f.text == "":
		return errors.New("start: the text of --prompt is empty; give a text")
	case strings.TrimSpace(f.text) == "":
		return errors.New("start: the text of --prompt holds only spaces; give a text")
	case !utf8.ValidString(f.text):
		return errors.New("start: the text of --prompt is not valid UTF-8, so the input of the run cannot hold it unchanged")
	}
	return nil
}

// start creates a run. Each --memory, before or after the question, is
// resolved to one revision of a project artifact before the run is created.
// The text of --prompt, before or after the question, goes into the input of
// the run unchanged, as prompt beside the question. A flag that is refused
// creates no run. The flag --slot, the old name of --memory, is refused with
// the new name.
//
// For a topology with a snapshot block, the question names the workflow to
// learn from, with the spaces at its ends removed (docs/snapshots.md). The frozen
// file of that workflow is stored before the run is created, and the run
// start record names it. A name that no run in the store has creates no run.
// The prompt is never read as a name.
//
// The question, and the prompt when one is given, become the artifacts
// <run>/question and <run>/prompt of the new run, each with the text as the
// person gave it. Their contents are stored after each check that can refuse
// the start. The frozen file of a run with a snapshot, which is stored
// already, becomes the artifact <run>/snapshot. The revisions are added
// together with the run.
func start(ctx context.Context, store *kernel.SQLite, runner kernel.Runner, args []string, out io.Writer) error {
	return startWith(ctx, store, runner, args, out, workflowDir, startedAs{})
}

// startedAs is what a start over the web API says and loom start does not:
// who starts the run, and the key of the start.
type startedAs struct {
	by  kernel.Actor
	key string
}

// startWith is start with the workflow folder resolved by resolve: loom
// start takes a path or a short name, the viewer only a name of its list. as
// says who starts the run, and is empty for loom start.
func startWith(ctx context.Context, store *kernel.SQLite, runner kernel.Runner, args []string, out io.Writer, resolve func(string) (string, error), as startedAs) error {
	fs := flag.NewFlagSet("start", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var memory memoryFlags
	fs.Var(&memory, "memory", "")
	var prompt promptFlag
	fs.Var(&prompt, "prompt", "")
	var without gateFlags
	fs.Var(&without, "without", "")
	var slot oldSlotFlag
	fs.Var(&slot, "slot", "")
	pos, err := parseInterspersed(fs, args)
	if slot.given {
		return fmt.Errorf("start: the flag --slot is now --memory; give --memory <memory>=<name>[@<revision>]\n%s", startUsage)
	}
	if err != nil {
		return fmt.Errorf("start: %w\n%s", err, startUsage)
	}
	if len(pos) != 2 {
		return errors.New(startUsage)
	}
	if err := prompt.check(); err != nil {
		return err
	}
	wfDir, err := resolve(pos[0])
	if err != nil {
		return err
	}
	wf, err := kernel.LoadWorkflow(wfDir)
	if err != nil {
		return err
	}
	if err := settleTools(runner, &wf.Topology); err != nil {
		return err
	}
	for _, gate := range without {
		if err := wf.Topology.SwitchOff(gate); err != nil {
			return fmt.Errorf("start: --without: %w", err)
		}
	}
	module, digest, topology, pinned := wf.Dir, wf.Digest, wf.Topology, wf.Modules
	artifacts := kernel.Artifacts{Dir: filepath.Join(env("LOOM_HOME", ".loom"), "artifacts")}
	bound, err := bindMemory(store, artifacts, topology, memory)
	if err != nil {
		return err
	}
	granted, err := topology.GrantsWithMemory(grantMemory(store, artifacts, bound))
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}
	if err := granted.CheckGrants(); err != nil {
		return fmt.Errorf("start: %w", err)
	}
	fields := map[string]string{kernel.InputQuestion: pos[1], kernel.InputToday: kernel.Today(store.Now())}
	if prompt.count > 0 {
		fields["prompt"] = prompt.text
	}
	input, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	r := kernel.NewRun(kernel.NewRunID(), module, digest, topology, input)
	r.Memory = bound
	r.Modules = pinned
	r.StartedBy, r.Key = as.by, as.key
	if topology.Snapshot != nil {
		name := strings.TrimSpace(pos[1])
		frozen, found, err := store.Freeze(name, bound)
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("start: the question %q names no workflow that has a run; the workflow %s reads a snapshot, so its question is the name of the workflow to learn from, as loom status lists it", name, topology.Name)
		}
		r.Snapshot = &frozen
	}
	giver := "person"
	if by := r.Starter(); by.Kind != kernel.ActorPerson {
		giver = by.Kind + " " + by.Name
	}
	takeIn := func(name, text string) error {
		digest, err := store.Artifacts.Put([]byte(text))
		if err != nil {
			return err
		}
		r.TookIn = append(r.TookIn, kernel.ArtifactRef{Name: name, MediaType: "text/plain", Digest: digest,
			Why: "The " + name + " of the run, as the " + giver + " gave it."})
		return nil
	}
	if err := takeIn(kernel.QuestionName, pos[1]); err != nil {
		return err
	}
	if prompt.count > 0 {
		if err := takeIn(kernel.PromptName, prompt.text); err != nil {
			return err
		}
	}
	if r.Snapshot != nil {
		r.TookIn = append(r.TookIn, kernel.ArtifactRef{Name: kernel.SnapshotName, MediaType: "application/json", Digest: r.Snapshot.Digest,
			Why: "The snapshot of the run, frozen to learn from the workflow " + r.Snapshot.Workflow + "."})
	}
	if err := store.CreateRun(r); err != nil {
		return err
	}
	fmt.Fprintln(out, r.ID)
	return nil
}

// settleTools writes the tools of the runner's own into a topology, as they
// are when a run starts.
func settleTools(runner kernel.Runner, t *kernel.Topology) error {
	switch d := runner.(type) {
	case kernel.Dagger:
		return d.SettleBuiltinTools(t)
	case *kernel.Dagger:
		if d != nil {
			return d.SettleBuiltinTools(t)
		}
	}
	return nil
}

// bindMemory resolves each value of --memory, <memory>=<name> or
// <memory>=<name>@<revision>, to one revision: the named one, or the newest
// that counts. A memory with write takes a name with no revision that
// counts, and then holds no revision. A memory named twice is refused.
// An @ that is not followed by digits only is part of the name, which the
// name rule then refuses. A pointer is refused, as BindMemory does, before
// any run is created. A bound revision must be text in UTF-8, whatever
// its media type or file name says, unless the workflow declares the media
// type of a file for the memory: a revision that is not text is refused, and
// no run is created.
func bindMemory(store *kernel.SQLite, artifacts kernel.Artifacts, t kernel.Topology, values []string) (map[string]kernel.BoundMemory, error) {
	if len(values) == 0 {
		return nil, nil
	}
	bound := map[string]kernel.BoundMemory{}
	for _, v := range values {
		memory, name, ok := strings.Cut(v, "=")
		if !ok {
			return nil, fmt.Errorf("start: --memory %q: give <memory>=<name> or <memory>=<name>@<revision>\n%s", v, startUsage)
		}
		if _, twice := bound[memory]; twice {
			return nil, fmt.Errorf("start: memory %s is named twice; give one --memory for each memory", memory)
		}
		revision := 0
		if i := strings.LastIndex(name, "@"); i >= 0 && isDigits(name[i+1:]) {
			n, err := strconv.Atoi(name[i+1:])
			if err != nil || n == 0 {
				return nil, fmt.Errorf("memory %s: the project artifact %s has no revision %s", memory, name[:i], name[i+1:])
			}
			name, revision = name[:i], n
		}
		m, err := store.BindMemory(t, memory, name, revision)
		if err != nil {
			return nil, err
		}
		if !m.Empty() && !t.Memory[memory].TravelsAsFile() {
			content, err := os.ReadFile(artifacts.Path(m.Digest))
			if err != nil {
				return nil, fmt.Errorf("memory %s: the project artifact %s@%d: %w", memory, m.Artifact, m.Revision, err)
			}
			if !utf8.Valid(content) {
				return nil, fmt.Errorf("start: memory %s: revision %d of the project artifact %s is not text in UTF-8, and this memory of the workflow takes only text; name a revision that is text with %s@<revision>, or a workflow whose memory declares the media_type of the file", memory, m.Revision, m.Artifact, m.Artifact)
			}
		}
		bound[memory] = m
	}
	return bound, nil
}

// workflowDir resolves arg as a workflow folder: a folder that holds
// workflow.json, by path or by short name under LOOM_WORKFLOWS (default
// "workflows"). Any other argument is refused, and the error names
// workflow.json.
func workflowDir(arg string) (string, error) {
	workflowsRoot := env("LOOM_WORKFLOWS", "workflows")
	if arg != "" {
		for _, dir := range []string{arg, filepath.Join(workflowsRoot, arg)} {
			if info, err := os.Stat(filepath.Join(dir, "workflow.json")); err == nil && !info.IsDir() {
				return filepath.Abs(dir)
			}
		}
	}
	return "", noWorkflow(arg, workflowsRoot)
}

// noWorkflow is the error of a workflow that names no workflow folder.
func noWorkflow(arg, workflowsRoot string) error {
	return fmt.Errorf("no workflow %q: give a folder that holds workflow.json, by path or as a short name under %s", arg, workflowsRoot)
}

func status(store *kernel.SQLite, artifacts kernel.Artifacts, args []string, out io.Writer) error {
	if len(args) > 1 {
		return errors.New("usage: loom status [run]")
	}
	if len(args) == 0 {
		runs, err := store.List()
		if err != nil {
			return err
		}
		w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "RUN\tWORKFLOW\tSTATUS\tSTATE")
		for _, r := range runs {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", r.ID, r.Workflow, r.Status, r.State)
		}
		return w.Flush()
	}

	r, ok, err := store.Get(args[0])
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("run %s: not found", args[0])
	}
	entries, err := store.Journal(r.ID)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "run       %s\nworkflow  %s\nstatus    %s\nstate     %s\n", r.ID, r.Workflow, r.Status, r.State)
	gateLines(r.Topology, out)
	if err := innerLines(store, r, entries, out); err != nil {
		return err
	}
	if err := goOnLines(store, r, entries, out); err != nil {
		return err
	}
	// One line for each bound memory: the revision that every step reads. A
	// memory with write that is bound to a name with no revision says so.
	bound, err := kernel.ReadBoundMemory(entries)
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(bound)) {
		m := bound[name]
		if m.Empty() {
			fmt.Fprintf(out, "memory    %s: %s, no revision yet\n", name, m.Artifact)
			continue
		}
		fmt.Fprintf(out, "memory    %s: %s@%d, digest %s\n", name, m.Artifact, m.Revision, m.Digest)
	}
	// One line for the snapshot of a run that learns from a workflow: the
	// workflow, the digest of the frozen file and the file that holds it.
	frozen, found, err := kernel.FrozenSnapshot(entries)
	if err != nil {
		return err
	}
	if found {
		fmt.Fprintf(out, "snapshot  %s, digest %s: %s\n", frozen.Workflow, frozen.Digest, artifacts.Path(frozen.Digest))
	}
	if step, ok := r.WaitsAt(); ok {
		if err := printQuestion(store, r.ID, step, out); err != nil {
			return err
		}
		// The gate kind of the waiting gate, and the methods that serve it.
		fmt.Fprintf(out, "answers   %s\n", strings.Join(step.Answers, ", "))
		fmt.Fprintf(out, "gate      %s\n", step.GateKindOf())
		fmt.Fprintf(out, "methods   %s\n", strings.Join(step.GateMethods(), ", "))
	}

	// Whether the network of the steps was closed. One launch on an open
	// engine is enough to say that it was not.
	var used *kernel.EngineUse
	for _, e := range entries {
		if e.Event != kernel.EventEngine || used != nil && used.Network == kernel.NetworkOpen {
			continue
		}
		u, err := kernel.ReadEngineUse(e)
		if err != nil {
			return err
		}
		used = &u
	}
	if used != nil {
		fmt.Fprintf(out, "network   %s\n", used)
	}
	// What the run cost, for a run that called a model.
	if cost, _, err := store.Costs(kernel.CostQuery{Run: r.ID}); err != nil {
		return err
	} else if cost.Calls+cost.Open > 0 {
		fmt.Fprintf(out, "cost      %s\n", cost)
	}

	// The last step that ended shows what a gate asks about, or why a run
	// was abandoned. Every artifact is listed with the file that holds it.
	var last *kernel.Entry
	for i, e := range entries {
		if e.Event != kernel.EventStepEnd {
			continue
		}
		last = &entries[i]
		var body struct {
			Artifacts []kernel.ArtifactRef `json:"artifacts"`
		}
		if err := json.Unmarshal(e.Body, &body); err != nil {
			return fmt.Errorf("journal %d: %w", e.Seq, err)
		}
		for _, a := range body.Artifacts {
			// A member of the output of a step is an artifact too. It gets a
			// word of its own, so that the files stay easy to find.
			word := "artifact"
			if a.Data {
				word = "data"
			}
			fmt.Fprintf(out, "%-8s  %s (%s): %s\n", word, a.Name, e.Step, artifacts.Path(a.Digest))
		}
	}
	for _, e := range entries {
		line := fmt.Sprintf("journal   %d %s %s", e.Seq, e.Event, e.Step)
		if e.Event == kernel.EventOutsideCall {
			c, err := kernel.ReadOutsideCall(e)
			if err != nil {
				return err
			}
			if c.Actor.Kind == kernel.ActorProgram { // not the step, but the engine for it
				line += " (" + c.Actor.Name + ")"
			}
			line += " " + c.String()
		}
		if e.Event == kernel.EventEngine {
			used, err := kernel.ReadEngineUse(e)
			if err != nil {
				return err
			}
			line += " " + used.String()
		}
		fmt.Fprintln(out, line)
	}
	if last != nil {
		var attrs struct {
			Outcome string `json:"outcome"`
			Error   string `json:"error"`
		}
		var body struct {
			Output json.RawMessage `json:"output"`
		}
		if err := json.Unmarshal(last.Attrs, &attrs); err != nil {
			return fmt.Errorf("journal %d: %w", last.Seq, err)
		}
		if err := json.Unmarshal(last.Body, &body); err != nil {
			return fmt.Errorf("journal %d: %w", last.Seq, err)
		}
		fmt.Fprintf(out, "last step %s ended as %s", last.Step, attrs.Outcome)
		if attrs.Error != "" {
			fmt.Fprintf(out, ": %s", attrs.Error)
		}
		fmt.Fprintln(out)
		if attrs.Outcome == string(kernel.Invalid) {
			if err := printLastFailure(entries, *last, out); err != nil {
				return err
			}
		}
		if len(body.Output) > 0 && string(body.Output) != "null" {
			var pretty bytes.Buffer
			if json.Indent(&pretty, body.Output, "", "  ") == nil {
				fmt.Fprintf(out, "output:\n%s\n", pretty.String())
			}
		}
	}
	return nil
}

// printLastFailure says why the last launch of a step failed that ended with no
// valid envelope. The end of the step only counts the launches.
func printLastFailure(entries []kernel.Entry, end kernel.Entry, out io.Writer) error {
	for _, e := range slices.Backward(entries) {
		if e.Seq >= end.Seq || e.Step != end.Step {
			continue
		}
		if e.Event == kernel.EventStepEnd { // that was an earlier visit
			return nil
		}
		if e.Event != kernel.EventRetry {
			continue
		}
		var body struct {
			Reason string `json:"reason"`
		}
		if err := json.Unmarshal(e.Body, &body); err != nil {
			return fmt.Errorf("journal %d: %w", e.Seq, err)
		}
		if body.Reason != "" {
			fmt.Fprintf(out, "last launch failed: %s\n", reasonInShort(body.Reason))
		}
		return nil
	}
	return nil
}

// traceNote is what Dagger adds to an error for its own user interface.
var traceNote = regexp.MustCompile(`\s*\[traceparent:[^\]]*\]`)

// reasonInShort gives a reason as one line that a person can read. Of a long one
// it keeps the start, which says what failed, and the end: there stands the
// error itself when the reason is the output of a program.
func reasonInShort(reason string) string {
	const start, end = 80, 200
	line := []rune(strings.Join(strings.Fields(traceNote.ReplaceAllString(reason, "")), " "))
	if len(line) <= start+end {
		return string(line)
	}
	return string(line[:start]) + " [...] " + string(line[len(line)-end:]) + " (in short, the viewer has it whole)"
}

func answer(store *kernel.SQLite, args []string, out io.Writer) error {
	// The comment flag may come after the positional arguments, which the
	// flag package does not allow.
	var pos []string
	var fieldFlags []string
	comment, file := "", ""
	for i := 0; i < len(args); i++ {
		name, isFlag := strings.TrimLeft(args[i], "-"), strings.HasPrefix(args[i], "-")
		switch {
		case isFlag && name == "comment" && i+1 < len(args):
			i++
			comment = args[i]
		case isFlag && strings.HasPrefix(name, "comment="):
			comment = strings.TrimPrefix(name, "comment=")
		case isFlag && name == "feedback" && i+1 < len(args):
			i++
			file = args[i]
		case isFlag && strings.HasPrefix(name, "feedback="):
			file = strings.TrimPrefix(name, "feedback=")
		case isFlag && name == "field" && i+1 < len(args):
			i++
			fieldFlags = append(fieldFlags, args[i])
		case isFlag && strings.HasPrefix(name, "field="):
			fieldFlags = append(fieldFlags, strings.TrimPrefix(name, "field="))
		default:
			pos = append(pos, args[i])
		}
	}
	if len(pos) != 2 {
		return errors.New(`usage: loom answer <run> <answer> [--comment "..."] [--feedback <file>] [--field <name>=<value>]...`)
	}
	fields, err := readFieldFlags(store, pos[0], fieldFlags)
	if err != nil {
		return err
	}
	var rows []kernel.FeedbackRow
	if file != "" {
		var err error
		if _, rows, err = loadRecordFile(store, pos[0], file, "answer"); err != nil {
			return err
		}
	}
	_, err = store.AnswerGate(pos[0], kernel.GateAnswer{Method: kernel.MethodCommand, Answer: pos[1], Comment: comment, Fields: fields, Rows: rows})
	if err != nil {
		var refused *kernel.RefusedRow
		if errors.As(err, &refused) {
			return fmt.Errorf("feedback record: %w", refused)
		}
		return err
	}
	r, _, err := store.Get(pos[0])
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s: %s at %s\n", r.ID, r.Status, r.State)
	return nil
}

// readFieldFlags reads each --field name=value, split on the first equals
// sign, by the type of the field in the form at which the run waits: a number
// for a number, true or false for a boolean, and the text as it is for the
// rest. A name that the gate does not declare, or a run that waits at no
// form, keeps the value as text, and AnswerGate refuses it with its own
// message.
func readFieldFlags(store *kernel.SQLite, run string, flags []string) (map[string]json.RawMessage, error) {
	if len(flags) == 0 {
		return nil, nil
	}
	var declared map[string]kernel.Field
	if r, _, err := store.Get(run); err == nil {
		if step, ok := r.Topology.Step(r.State); ok {
			declared = step.Fields
		}
	}
	out := map[string]json.RawMessage{}
	for _, flag := range flags {
		name, value, ok := strings.Cut(flag, "=")
		if !ok || name == "" {
			return nil, errors.New("a field takes <name>=<value>")
		}
		raw, err := fieldValue(name, declared[name].Type, value)
		if err != nil {
			return nil, err
		}
		out[name] = raw
	}
	return out, nil
}

// fieldValue reads the text of a field of a form by the type of the field.
func fieldValue(name, kind, value string) (json.RawMessage, error) {
	var v any = value
	switch kind {
	case kernel.FieldNumber:
		n, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, fmt.Errorf("the field %q is a number and %q does not read as one", name, value)
		}
		v = n
	case kernel.FieldBoolean:
		switch value {
		case "true":
			v = true
		case "false":
			v = false
		default:
			return nil, fmt.Errorf("the field %q is a boolean and %q is not true or false", name, value)
		}
	}
	return json.Marshal(v)
}

func serve(ctx context.Context, store *kernel.SQLite, runner kernel.Dagger, artifacts kernel.Artifacts, args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	drain := fs.Bool("drain", false, "stop when no run is ready")
	poll := fs.Duration("poll", defaultPoll, "how often to look for a ready run, and to read the status of a launched run")
	timeout := fs.Duration("timeout", defaultTimeout, "the time limit of one launch")
	parallel := fs.Int("parallel", defaultParallel, parallelUsage)
	if err := fs.Parse(args); err != nil {
		return err
	}
	l, err := openLoop(ctx, store, runner, artifacts, *poll, *timeout, *parallel)
	if err != nil {
		return err
	}
	defer l.Close()
	return l.Serve(ctx, *poll, *drain)
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
