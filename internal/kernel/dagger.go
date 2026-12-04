package kernel

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	// Modules is the directory that holds the workflow modules and the
	// modules they use. A step also runs the code and the prompts of the
	// modules it uses, such as the tools. So the digest of a workflow module
	// in this directory covers the whole directory. Empty, or a module
	// elsewhere, gives the digest of the workflow module alone.
	Modules string
}

var _ Runner = Dagger{}

// Workflow calls the module's workflow() function and hashes the files that
// its steps run from (see Modules).
func (d Dagger) Workflow(ctx context.Context, module string) (Topology, string, error) {
	dir, err := os.MkdirTemp("", "loom-workflow-*")
	if err != nil {
		return Topology{}, "", err
	}
	defer os.RemoveAll(dir)
	out, err := d.call(ctx, dir, modelEnv(os.Environ(), ""), module, "workflow")
	if err != nil {
		return Topology{}, "", err
	}
	t, err := ParseTopology(out)
	if err != nil {
		return Topology{}, "", err
	}
	// The default is settled here and stored with the run, so a run keeps
	// its tools when the default changes.
	if err := d.SettleBuiltinTools(&t); err != nil {
		return Topology{}, "", err
	}
	digest, err := DirDigest(d.digestDir(module))
	if err != nil {
		return Topology{}, "", err
	}
	return t, digest, nil
}

// SettleBuiltinTools applies d.BuiltinTools to each agent step of t whose
// builtin_tools list is omitted (nil), preserves explicit empty and non-empty
// lists, leaves gate steps untouched, and refuses any entry that is not a tool
// of Dagger's own (ADR 0007).
func (d Dagger) SettleBuiltinTools(t *Topology) error {
	for i, s := range t.Steps {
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

func (s Step) checkBuiltinTools() error {
	if s.Kind != KindAgent {
		return nil
	}
	for _, name := range s.BuiltinTools {
		if !isBuiltinTool(name) {
			return fmt.Errorf("topology: step %s: builtin_tools names %q, which is not a tool of Dagger's own", s.ID, name)
		}
	}
	return nil
}

// digestDir returns the directory that a run's digest covers: Modules when
// the workflow module is inside it, and the module itself otherwise.
func (d Dagger) digestDir(module string) string {
	if d.Modules == "" {
		return module
	}
	root, err := filepath.Abs(d.Modules)
	if err != nil {
		return module
	}
	inside, err := filepath.Abs(module)
	if err != nil {
		return module
	}
	if rel, err := filepath.Rel(root, inside); err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return module
	}
	return root
}

// Launch writes the bundle to a file and passes it to the step's function. A
// file has no size limit. One command-line argument holds at most 128 KB.
// For a manifest agent step (s.Module != ""), Launch invokes the fixed entry
// function "run" on s.Module and passes --allow-llm <ref> only when s.Module
// is a remote Git reference. For a legacy step, Launch invokes s.Function on
// module without --allow-llm.
// A step that names a snapshot argument also gets the snapshot folder that
// the kernel wrote, as --<argument> <folder>, with each underscore of the
// argument written as a hyphen (docs/snapshots.md, stage 5). The kernel owns that
// folder: Launch reads its path and changes nothing in it.
func (d Dagger) Launch(ctx context.Context, module string, s Step, bundle []byte, snapshotFolder string) ([]byte, error) {
	dir, err := os.MkdirTemp("", "loom-launch-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "bundle.json")
	if err := os.WriteFile(path, bundle, 0o600); err != nil {
		return nil, err
	}

	targetModule := module
	fn := s.Function
	allowLLM := false
	if s.Module != "" {
		targetModule = s.Module
		fn = "run"
		allowLLM = IsRemoteModuleRef(s.Module)
	}

	args := []string{"--bundle", path}
	if s.Snapshot != "" && snapshotFolder != "" {
		// The subprocess runs in dir, so the path must not depend on the
		// directory of the kernel.
		folder, err := filepath.Abs(snapshotFolder)
		if err != nil {
			return nil, err
		}
		args = append(args, "--"+strings.ReplaceAll(s.Snapshot, "_", "-"), folder)
	}
	for _, arg := range slices.Sorted(maps.Keys(s.Secrets)) {
		// The key stays in the kernel's environment. Dagger reads it there
		// and hands it to the function as a secret.
		args = append(args, "--"+strings.ReplaceAll(arg, "_", "-"), "env://"+s.Secrets[arg])
	}
	if d.Proxy == nil {
		return d.callModule(ctx, dir, modelEnv(os.Environ(), ""), targetModule, fn, allowLLM, args...)
	}

	launch, err := d.Proxy.Open(s.BuiltinTools)
	if err != nil {
		return nil, err
	}
	out, err := d.callModule(ctx, dir, modelEnv(os.Environ(), launch.URL), targetModule, fn, allowLLM, args...)
	if tool := launch.Close(); tool != "" {
		// The proxy did not pass the call on, so the step's result is not
		// what the model meant. The launch has failed whatever it printed.
		return nil, fmt.Errorf("dagger api call %s: %s", fn, refusal(tool))
	}
	return out, err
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
	bin := d.Bin
	if bin == "" {
		bin = "dagger"
	}
	var err error
	if strings.ContainsRune(bin, filepath.Separator) {
		if bin, err = filepath.Abs(bin); err != nil {
			return nil, err
		}
	}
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
	cmd := exec.CommandContext(ctx, bin, argv...)
	cmd.Dir, cmd.Env = dir, env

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
