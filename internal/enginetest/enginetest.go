// Package enginetest gives the integration tests an engine of Loom. All of
// them share it. It has a name of its own, so the tests touch no engine that
// a person uses, and it stays after the tests, so the next ones find it warm.
// `LOOM_ENGINE_NAME=loom-test-engine loom engine remove` takes it away.
package enginetest

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/engine"
)

const name = "loom-test-engine"

// Name is the name of the engine. LOOM_ENGINE_NAME names another one.
func Name() string {
	if other := os.Getenv("LOOM_ENGINE_NAME"); other != "" {
		return other
	}
	return name
}

var program = sync.OnceValues(func() (string, error) {
	dir, err := os.MkdirTemp("", "loom-program-*")
	if err != nil {
		return "", err
	}
	_, here, _, _ := runtime.Caller(0)
	built := filepath.Join(dir, "loom")
	cmd := exec.Command("go", "build", "-o", built, "./cmd/loom")
	cmd.Dir = filepath.Join(filepath.Dir(here), "..", "..")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		os.Stderr.Write(out) //nolint:errcheck
		return "", err
	}
	return built, nil
})

// Program builds the loom program, which runs the relay in the engine.
func Program(t *testing.T) string {
	t.Helper()
	built, err := program()
	if err != nil {
		t.Fatalf("the loom program does not build: %v", err)
	}
	return built
}

// Share holds the engine for a test beside other tests.
func Share(t *testing.T) { hold(t, syscall.LOCK_SH) }

// Alone holds the engine for a test that no other test may disturb, in this
// process or in another. The engine does not say for which launch it reads
// something itself, so only then does the journal name the right one for sure.
func Alone(t *testing.T) { hold(t, syscall.LOCK_EX) }

func hold(t *testing.T, how int) {
	t.Helper()
	dir, err := engine.DefaultDir(Name())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(dir+".tests", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(f.Fd()), how); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
}
