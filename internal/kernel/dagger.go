package kernel

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Dagger is the Runner that starts one `dagger api call` subprocess per
// launch (ADR 0001).
type Dagger struct {
	Bin string // the dagger binary; empty means "dagger" on the PATH

	// Proxy filters the tools of every model call (ADR 0007). Without it a
	// launch gets no model key, so a step cannot call a model unfiltered.
	Proxy *ModelProxy
	// BuiltinTools is the default for a step whose topology has no
	// builtin_tools list. The MVP's default is empty.
	BuiltinTools []string

	// Closed is the engine of Loom, whose network is closed. Nil means the
	// engine that the dagger command finds by itself, with an open network.
	Closed *ClosedEngine
	// Engines records on which engine a run was launched. Nil records nothing.
	Engines EngineJournal
}

var _ Runner = Dagger{}

// SettleBuiltinTools applies d.BuiltinTools to each agent step of t whose
// builtin_tools list is omitted (nil), preserves explicit empty and non-empty
// lists, does the same for the workflow of each workflow step, leaves gate
// steps untouched, and refuses any entry that is not a tool
// of Dagger's own (ADR 0007).
func (d Dagger) SettleBuiltinTools(t *Topology) error {
	for i, s := range t.Steps {
		if s.Inner != nil {
			if err := d.SettleBuiltinTools(&s.Inner.Topology); err != nil {
				return err
			}
		}
		if s.Kind != KindAgent {
			continue
		}
		if s.BuiltinTools == nil {
			t.Steps[i].BuiltinTools = append([]string{}, d.BuiltinTools...)
		}
		if err := t.Steps[i].checkBuiltinTools(); err != nil {
			return err
		}
	}
	return nil
}

// dangEval is the tool of Dagger that runs code which the model writes.
const dangEval = "DangEval"

func (s Step) checkBuiltinTools() error {
	if s.Kind != KindAgent {
		return nil
	}
	for _, name := range s.BuiltinTools {
		if !isBuiltinTool(name) {
			return fmt.Errorf("topology: step %s: builtin_tools names %q, which is not a tool of Dagger's own", s.ID, name)
		}
		if name == dangEval {
			return fmt.Errorf("topology: step %s: builtin_tools names %s, with which a model runs code of its own on Dagger's API, past the gateway", s.ID, name)
		}
	}
	return nil
}

// Prepare gets the engine ready before the kernel counts a launch. So an
// engine that cannot start costs no run its launches.
func (d Dagger) Prepare(ctx context.Context, run Run, s Step) error {
	if d.Closed == nil {
		return nil
	}
	if err := d.Closed.Open(ctx); err != nil {
		return fmt.Errorf("the engine of Loom: %w", err)
	}
	if d.Engines == nil || len(s.Grants) > 0 {
		return nil
	}
	// The steps of a run are copied when it starts, and the code of their
	// modules is not. So a run that started before its step got a grant, such
	// as one from before the network was closed, would be refused everything.
	now, err := LoadWorkflow(run.Module)
	if err != nil {
		// Nobody can tell. A run from before the closed engine rather waits.
		if before, err := d.Engines.BeganBeforeEngines(run.ID); err != nil || !before {
			return err
		}
	} else if step, ok := now.Topology.Step(s.ID); !ok || len(step.Grants) == 0 {
		return nil
	}
	return fmt.Errorf("%w: it began before its step %s got a grant for what it reads. "+
		"It waits. Finish it with LOOM_ENGINE=open loom serve, or give it up with loom abandon %s", ErrSkipRun, s.ID, run.ID)
}

var _ Preparer = Dagger{}

// Launch writes the bundle to a file and passes it to the step's function. A
// file has no size limit. One command-line argument holds at most 128 KB.
// Launch invokes the fixed entry function "run" on s.Module and passes
// --allow-llm <ref> only when s.Module is a remote Git reference.
// A step that names a snapshot argument also gets the snapshot folder that
// the kernel wrote, as --<argument> <folder>, with each underscore of the
// argument written as a hyphen (docs/snapshots.md, stage 5). The kernel owns that
// folder: Launch reads its path and changes nothing in it. A step that takes a
// file gets the folder with it in the same way, as --files <folder>, and what
// a step that gives a file returns is written into folders.Return.
//
// A process step gets no way to a model: no address of the proxy, no key of a
// provider and no --allow-llm. A module that asks for a model fails there.
func (d Dagger) Launch(ctx context.Context, module string, s Step, bundle []byte, folders Folders) ([]byte, error) {
	dir, err := os.MkdirTemp("", "loom-launch-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "bundle.json")
	if err := os.WriteFile(path, bundle, 0o600); err != nil {
		return nil, err
	}

	targetModule := s.Module
	fn := "run"
	withModel := s.Kind != KindProcess
	allowLLM := withModel && IsRemoteModuleRef(s.Module)

	args := []string{"--bundle", path}
	if s.Snapshot != "" && folders.Snapshot != "" {
		// The subprocess runs in dir, so the path must not depend on the
		// directory of the kernel.
		folder, err := filepath.Abs(folders.Snapshot)
		if err != nil {
			return nil, err
		}
		args = append(args, "--"+strings.ReplaceAll(s.Snapshot, "_", "-"), folder)
	}
	if folders.Files != "" {
		folder, err := filepath.Abs(folders.Files)
		if err != nil {
			return nil, err
		}
		args = append(args, "--"+filesArgument, folder)
	}
	for _, arg := range slices.Sorted(maps.Keys(s.Secrets)) {
		// The key stays in the kernel's environment. Dagger reads it there
		// and hands it to the function as a secret.
		args = append(args, "--"+strings.ReplaceAll(arg, "_", "-"), "env://"+s.Secrets[arg])
	}
	// The proxy and the gateway record the calls of the launch under the run
	// and the step of its bundle.
	var ids struct {
		Run  string `json:"run"`
		Step string `json:"step"`
	}
	if err := json.Unmarshal(bundle, &ids); err != nil && (d.Proxy != nil || d.Closed != nil) {
		return nil, fmt.Errorf("bundle: %w", err)
	}
	if d.Engines != nil {
		if err := d.Engines.EngineUsed(ids.Run, ids.Step, d.engineUse()); err != nil {
			return nil, err
		}
	}
	leave, err := d.Closed.begin(ctx, launchCaller(ctx, ids.Run, ids.Step))
	if err != nil {
		return nil, err
	}
	ctx = leave.context(ctx)
	if err := d.build(ctx, dir, leave, targetModule); err != nil {
		return nil, errors.Join(leave.why(err), leave.end())
	}
	out, err := d.launch(ctx, dir, s, leave, ids.Run, ids.Step, targetModule, fn, allowLLM, args, folders.Return)
	if err == nil && folders.Return != "" {
		if out, err = readEnvelopeFile(folders.Return); err != nil {
			err = fmt.Errorf("dagger api call %s: %w", fn, err)
		}
	}
	if err != nil {
		d.settle(ctx, dir, leave)
		err = leave.why(err)
	}
	if unrecorded := leave.end(); err == nil && unrecorded != nil {
		return nil, fmt.Errorf("dagger api call %s: %w", fn, unrecorded)
	}
	return out, err
}

// settle waits after a failed launch until it is known whether the engine
// still works. An engine that was told to stop ends its launches first and
// goes some seconds later, and the next launch must not run into that.
func (d Dagger) settle(ctx context.Context, dir string, leave *engineLeave) {
	if leave == nil || ctx.Err() != nil {
		return
	}
	d.Closed.forgetBuilds() // the engine may have dropped one
	asked, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if d.construct(asked, dir, leave, nil) == nil { // a session that does nothing
		return
	}
	select {
	case <-ctx.Done(): // it ends when the engine is gone
	case <-time.After(30 * time.Second):
	}
}

// launch calls the function of the step, with its model calls and its calls
// to the outside behind the proxy.
func (d Dagger) launch(ctx context.Context, dir string, s Step, leave *engineLeave, run, step, targetModule, fn string, allowLLM bool, args []string, returned string) ([]byte, error) {
	withModel := s.Kind != KindProcess
	if d.Proxy == nil {
		if len(s.Grants) > 0 {
			return nil, fmt.Errorf("step %s has grants, and this runner has no gateway", s.ID)
		}
		environ := modelEnv(os.Environ(), "")
		if !withModel {
			environ = processEnv(os.Environ())
		}
		return d.callModule(ctx, dir, leave.environ(environ, false), targetModule, fn, allowLLM, export(args, returned)...)
	}
	outside, err := d.openOutside(ctx, s, run, step)
	if err != nil {
		return nil, err
	}
	environ := outside.environ(os.Environ(), s)
	args = export(append(args, outside.args...), returned)
	if !withModel {
		out, err := d.callModule(ctx, dir, leave.environ(processEnv(environ), false), targetModule, fn, allowLLM, args...)
		unrecorded := outside.close()
		if err == nil && unrecorded != nil {
			err = fmt.Errorf("dagger api call %s: %w", fn, unrecorded)
		}
		if err != nil {
			return nil, err
		}
		return out, nil
	}
	launch, err := d.Proxy.Open(s.BuiltinTools, run, step)
	if err != nil {
		outside.close() //nolint:errcheck // no call has come
		return nil, err
	}
	out, err := d.callModule(ctx, dir, leave.environ(modelEnv(environ, launch.URL), false), targetModule, fn, allowLLM, args...)
	tool := launch.Close()
	outsideUnrecorded := outside.close()
	// Launch returns only after the launch's calls that still pass through
	// the proxy have ended, however the launch ended, so each end entry
	// lands before the kernel records the launch's end or its retry. A
	// kernel that stops does not wait: a call cut that way keeps only its
	// start entry.
	unrecorded := waitForCalls(ctx, launch)
	if tool != "" {
		// The proxy did not pass the call on, so the step's result is not
		// what the model meant. The launch has failed whatever it printed.
		return nil, fmt.Errorf("dagger api call %s: %s", fn, refusal(tool))
	}
	if err != nil {
		return nil, err
	}
	if unrecorded != nil {
		// A model call of the launch is not on record, so the launch has
		// failed whatever it printed, and the kernel launches it again.
		return nil, fmt.Errorf("dagger api call %s: %w", fn, unrecorded)
	}
	if outsideUnrecorded != nil {
		// The same holds for a call to the outside.
		return nil, fmt.Errorf("dagger api call %s: %w", fn, outsideUnrecorded)
	}
	return out, nil
}

// export adds to the arguments of a function that returns a folder what writes
// that folder to the path returned.
func export(args []string, returned string) []string {
	if returned == "" {
		return args
	}
	return append(args, "export", "--path", returned)
}

// waitForCalls waits for the calls of a closed launch that still pass
// through the proxy, as Unrecorded does, or until ctx is done.
func waitForCalls(ctx context.Context, launch *ProxyLaunch) error {
	ended := make(chan error, 1)
	go func() { ended <- launch.Unrecorded() }()
	select {
	case err := <-ended:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// otherProviders are the variables that route Dagger's model calls to a
// provider the proxy does not filter.
var otherProviders = []string{"OPENAI_", "OPENROUTER_", "GEMINI_", "LOCAL_API_KEY=", "LOCAL_BASE_URL=", "LOCAL_MODEL=", "LOCAL_SMALL_MODEL=", "LOCAL_API_COMPAT="}

// modelEnv returns the environment of a dagger subprocess. Model calls go to
// proxyURL and to no other provider. With no proxy the subprocess gets no
// model key at all.
func modelEnv(environ []string, proxyURL string) []string {
	drop := append([]string{"ANTHROPIC_BASE_URL="}, otherProviders...)
	if proxyURL == "" {
		drop = append(drop, "ANTHROPIC_API_KEY=", "ANTHROPIC_AUTH_TOKEN")
	}
	env := make([]string, 0, len(environ)+1)
	for _, kv := range environ {
		if !slices.ContainsFunc(drop, func(prefix string) bool { return strings.HasPrefix(kv, prefix) }) {
			env = append(env, kv)
		}
	}
	if proxyURL != "" {
		env = append(env, "ANTHROPIC_BASE_URL="+proxyURL)
	}
	return env
}

// noModelURL stands in the place of the model API for a process step. The name
// never resolves (RFC 2606), and an error that holds it says what is wrong.
const noModelURL = "http://a-process-step-has-no-model.invalid"

// processEnv returns the environment of the dagger command of a process step.
// It holds no key and no setting of any provider. Dagger also looks for a
// login in the files of the person, so the address of the API leads nowhere.
func processEnv(environ []string) []string {
	env := slices.DeleteFunc(modelEnv(environ, ""), func(kv string) bool { return strings.HasPrefix(kv, "ANTHROPIC_") })
	return append(env, "ANTHROPIC_BASE_URL="+noModelURL)
}

// call runs `dagger api call` on one function without --allow-llm and returns
// its standard output.
func (d Dagger) call(ctx context.Context, dir string, env []string, module, function string, args ...string) ([]byte, error) {
	return d.callModule(ctx, dir, env, module, function, false, args...)
}

// callModule runs `dagger api call` on one function and returns its standard
// output. It runs in dir, which holds no .env file: Dagger reads model
// settings from a .env in its working directory, and those would go past the
// proxy.
func (d Dagger) callModule(ctx context.Context, dir string, env []string, module, function string, allowLLM bool, args ...string) ([]byte, error) {
	cmd, err := d.commandModule(ctx, dir, env, module, function, allowLLM, args...)
	if err != nil {
		return nil, err
	}
	var stdout bytes.Buffer
	stderr := &tail{max: 4096}
	cmd.Stdout, cmd.Stderr = &stdout, stderr

	// Pdeathsig follows the thread that started the child, so this goroutine
	// keeps its thread until the child has ended.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return nil, fmt.Errorf("dagger api call %s: %w: %s", function, err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

// command builds `dagger api call --silent -m <module> <function> args...`
// without --allow-llm, in its own process group.
func (d Dagger) command(ctx context.Context, dir string, env []string, module, function string, args ...string) (*exec.Cmd, error) {
	return d.commandModule(ctx, dir, env, module, function, false, args...)
}

// commandModule builds `dagger api call --silent [--allow-llm <module>] -m
// <module> <function> args...` in its own process group. Local module paths
// are resolved to absolute paths; remote module references are passed
// verbatim.
func (d Dagger) commandModule(ctx context.Context, dir string, env []string, module, function string, allowLLM bool, args ...string) (*exec.Cmd, error) {
	var err error
	if !IsRemoteModuleRef(module) {
		if module, err = filepath.Abs(module); err != nil {
			return nil, err
		}
	}
	argv := []string{"api", "call", "--silent"}
	if allowLLM {
		argv = append(argv, "--allow-llm", module)
	}
	argv = append(argv, "-m", module, strings.ReplaceAll(function, "_", "-"))
	argv = append(argv, args...)
	return d.process(ctx, dir, env, argv...)
}

// process builds a dagger command in its own process group, against the
// engine that this runner uses.
func (d Dagger) process(ctx context.Context, dir string, env []string, argv ...string) (*exec.Cmd, error) {
	bin := d.Bin
	if bin == "" {
		bin = "dagger"
	}
	if strings.ContainsRune(bin, filepath.Separator) {
		var err error
		if bin, err = filepath.Abs(bin); err != nil {
			return nil, err
		}
	}
	cmd := exec.CommandContext(ctx, bin, argv...)
	cmd.Dir, cmd.Env = dir, d.Closed.environ(env)

	// The subprocess gets its own process group, so the kernel can end the
	// CLI and everything it started. It is also killed if the kernel dies
	// without the chance to do that. A step must not outlive the kernel,
	// because it keeps paying for model calls, and a page must not outlive
	// the command that opened it (ADR 0010).
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	return cmd, nil
}

// DirDigest returns a SHA-256 over the names and contents of the files in a
// module, or in a directory of modules. It skips what Dagger and Python
// generate.
func DirDigest(dir string) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := e.Name()
		if e.IsDir() {
			if path != dir && (strings.HasPrefix(name, ".") || name == "__pycache__" || name == "sdk") {
				return filepath.SkipDir
			}
			return nil
		}
		if !e.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		fileSum := sha256.New()
		if _, err := io.Copy(fileSum, f); err != nil {
			return err
		}
		fmt.Fprintf(h, "%s\x00%x\n", filepath.ToSlash(rel), fileSum.Sum(nil))
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("module %s: %w", dir, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// tail keeps the last max bytes written to it.
type tail struct {
	max int
	buf []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.buf = append(t.buf, p...)
	if len(t.buf) > t.max {
		t.buf = t.buf[len(t.buf)-t.max:]
	}
	return len(p), nil
}

func (t *tail) String() string { return string(t.buf) }
