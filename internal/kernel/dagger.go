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
}

var _ Runner = Dagger{}

// Workflow calls the module's workflow() function and hashes the module's
// files.
func (d Dagger) Workflow(ctx context.Context, module string) (Topology, string, error) {
	out, err := d.call(ctx, module, "workflow")
	if err != nil {
		return Topology{}, "", err
	}
	t, err := ParseTopology(out)
	if err != nil {
		return Topology{}, "", err
	}
	digest, err := DirDigest(module)
	if err != nil {
		return Topology{}, "", err
	}
	return t, digest, nil
}

// Launch writes the bundle to a file and passes it to the step's function. A
// file has no size limit. One command-line argument holds at most 128 KB.
func (d Dagger) Launch(ctx context.Context, module string, s Step, bundle []byte) ([]byte, error) {
	dir, err := os.MkdirTemp("", "loom-launch-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "bundle.json")
	if err := os.WriteFile(path, bundle, 0o600); err != nil {
		return nil, err
	}

	args := []string{"--bundle", path}
	for _, arg := range slices.Sorted(maps.Keys(s.Secrets)) {
		// The key stays in the kernel's environment. Dagger reads it there
		// and hands it to the function as a secret.
		args = append(args, "--"+strings.ReplaceAll(arg, "_", "-"), "env://"+s.Secrets[arg])
	}
	return d.call(ctx, module, s.Function, args...)
}

// call runs `dagger api call` on one function and returns its standard output.
func (d Dagger) call(ctx context.Context, module, function string, args ...string) ([]byte, error) {
	bin := d.Bin
	if bin == "" {
		bin = "dagger"
	}
	argv := append([]string{"api", "call", "--silent", "-m", module, strings.ReplaceAll(function, "_", "-")}, args...)
	cmd := exec.CommandContext(ctx, bin, argv...)

	// The subprocess gets its own process group, so the kernel can end the
	// CLI and everything it started. It is also killed if the kernel dies
	// without the chance to do that. A step must not outlive the kernel,
	// because it keeps paying for model calls.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second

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

// DirDigest returns a SHA-256 over the names and contents of a module's
// files. It skips what Dagger and Python generate.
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
