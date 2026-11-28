// Command loom starts runs, shows them, answers their gates on the command
// line or on a page, reads the revisions of artifacts, and runs the kernel
// loop.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

const usage = `usage:
  loom start <module> "<question>"     start a run and print its id
  loom status [run]                    list the runs, or show one
  loom answer <run> <answer> [--comment "..."] [--feedback <file>]
  loom open <run>                      open the page of a waiting gate, and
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
  loom artifact edit <name> -m "<why>"  open the newest revision of a
                                       project artifact in EDITOR, and save
                                       a changed file as the next revision
  loom artifact show <name>[@<revision>]  print a revision of an artifact,
                                       the newest by default
  loom artifact list [<name>]          list the revisions of an artifact,
                                       or with no name the project artifacts.
                                       A run's own artifact is <run>/<name>
  loom serve [--drain] [--poll 1s] [--timeout 30m]

environment:
  LOOM_HOME     where loom.db and artifacts/ are (default .loom)
  LOOM_MODULES  where the workflow modules are (default modules). A run's
                digest covers every module in it
  LOOM_DAGGER   the dagger binary (default dagger)
  EDITOR        the editor that loom artifact edit starts, with arguments
  LOOM_PROXY_ADDR  where serve listens for the engine's model calls
                   (default: the Docker bridge address, any port)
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
	home := env("LOOM_HOME", ".loom")
	if err := os.MkdirAll(home, 0o755); err != nil {
		return err
	}
	store, err := kernel.OpenSQLite(filepath.Join(home, "loom.db"))
	if err != nil {
		return err
	}
	defer store.Close()
	artifacts := kernel.Artifacts{Dir: filepath.Join(home, "artifacts")}
	runner := kernel.Dagger{Bin: env("LOOM_DAGGER", "dagger"), Modules: env("LOOM_MODULES", "modules")}

	switch cmd, rest := args[0], args[1:]; cmd {
	case "start":
		return start(ctx, store, runner, rest, out)
	case "status":
		return status(store, artifacts, rest, out)
	case "answer":
		return answer(store, rest, out)
	case "open":
		return open(ctx, store, runner, rest, out)
	case "review":
		return review(ctx, store, runner, rest, out)
	case "serve":
		return serve(ctx, store, runner, artifacts, rest)
	case "feedback":
		return feedback(store, rest, out)
	case "artifact":
		return artifact(store, artifacts, rest, out)
	case "help", "-h", "--help":
		fmt.Fprint(out, usage)
		return nil
	default:
		return fmt.Errorf("unknown command %q\n%s", cmd, usage)
	}
}

func start(ctx context.Context, store *kernel.SQLite, runner kernel.Runner, args []string, out io.Writer) error {
	if len(args) != 2 {
		return errors.New(`usage: loom start <module> "<question>"`)
	}
	module, err := modulePath(args[0])
	if err != nil {
		return err
	}
	topology, digest, err := runner.Workflow(ctx, module)
	if err != nil {
		return err
	}
	input, err := json.Marshal(map[string]string{"question": args[1]})
	if err != nil {
		return err
	}
	r := kernel.NewRun(kernel.NewRunID(), module, digest, topology, input)
	if err := store.CreateRun(r); err != nil {
		return err
	}
	fmt.Fprintln(out, r.ID)
	return nil
}

// modulePath finds a module by path, or by name in LOOM_MODULES.
func modulePath(arg string) (string, error) {
	for _, dir := range []string{arg, filepath.Join(env("LOOM_MODULES", "modules"), arg)} {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return filepath.Abs(dir)
		}
	}
	return "", fmt.Errorf("no module %q, as a path or in %s", arg, env("LOOM_MODULES", "modules"))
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
	if step, _ := r.Topology.Step(r.State); r.Status == kernel.Waiting {
		fmt.Fprintf(out, "answers   %s\n", strings.Join(step.Answers, ", "))
		fmt.Fprintf(out, "methods   %s\n", strings.Join(kernel.MethodKinds(step.Methods), ", "))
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
			fmt.Fprintf(out, "artifact  %s (%s): %s\n", a.Name, e.Step, artifacts.Path(a.Digest))
		}
	}
	for _, e := range entries {
		fmt.Fprintf(out, "journal   %d %s %s\n", e.Seq, e.Event, e.Step)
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
		if len(body.Output) > 0 && string(body.Output) != "null" {
			var pretty bytes.Buffer
			if json.Indent(&pretty, body.Output, "", "  ") == nil {
				fmt.Fprintf(out, "output:\n%s\n", pretty.String())
			}
		}
	}
	return nil
}

func answer(store *kernel.SQLite, args []string, out io.Writer) error {
	// The comment flag may come after the positional arguments, which the
	// flag package does not allow.
	var pos []string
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
		default:
			pos = append(pos, args[i])
		}
	}
	if len(pos) != 2 {
		return errors.New(`usage: loom answer <run> <answer> [--comment "..."] [--feedback <file>]`)
	}
	var rows []kernel.FeedbackRow
	if file != "" {
		var err error
		if _, rows, err = loadRecordFile(store, pos[0], file, "answer"); err != nil {
			return err
		}
	}
	if err := store.Answer(pos[0], pos[1], comment, rows...); err != nil {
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

func serve(ctx context.Context, store *kernel.SQLite, runner kernel.Dagger, artifacts kernel.Artifacts, args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	drain := fs.Bool("drain", false, "stop when no run is ready")
	poll := fs.Duration("poll", time.Second, "how often to look for a ready run")
	timeout := fs.Duration("timeout", 30*time.Minute, "the time limit of one launch")
	if err := fs.Parse(args); err != nil {
		return err
	}
	// Every model call of a step goes through the proxy, which sets the
	// step's tool list (ADR 0007).
	proxy, err := kernel.StartModelProxy(os.Getenv("LOOM_PROXY_ADDR"), os.Getenv("ANTHROPIC_BASE_URL"))
	if err != nil {
		return err
	}
	defer proxy.Close()
	runner.Proxy = proxy
	k := kernel.Kernel{Store: store, Runner: runner, Artifacts: artifacts, Timeout: *timeout}
	return k.Serve(ctx, *poll, *drain)
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
