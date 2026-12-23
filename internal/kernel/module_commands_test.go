package kernel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAStepModuleWhoseCommandCanCallDaggerIsRefused(t *testing.T) {
	for name, c := range map[string]struct {
		file, source, refused string
	}{
		"a command with the API":       {"src/m/__init__.py", "a = 1\nbox.with_exec([\"sh\", \"-c\", script])\n", "__init__.py:2"},
		"a command without it":         {"src/m/__init__.py", "box.with_exec([\"sh\"], disable_dagger_in_dagger=True)\n", ""},
		"over several lines":           {"src/m/__init__.py", "box.with_exec(\n  [\"sh\", \"-c\", \")\"],\n  disable_dagger_in_dagger=True,\n)\n", ""},
		"the argument of another call": {"src/m/__init__.py", "box.with_exec([\"a\"]).with_exec([\"b\"], disable_dagger_in_dagger=True)\n", "__init__.py:1"},
		"a service":                    {"src/m/__init__.py", "box.as_service(args=[\"x\"])\n", "__init__.py:1"},
		"turned on in words":           {"src/m/__init__.py", "box.with_exec([\"a\"], disable_dagger_in_dagger=False)\n", "__init__.py:1"},
		"in Go":                        {"main.go", "ctr.WithExec([]string{\"a\"})\n", "main.go:1"},
		"in Go without it":             {"main.go", "ctr.WithExec([]string{\"a\"}, dagger.ContainerWithExecOpts{DisableDaggerInDagger: true})\n", ""},
		"in TypeScript":                {"src/index.ts", "ctr.withExec([\"a\"])\n", "index.ts:1"},
		"in a test":                    {"tests/test_a.py", "box.with_exec([\"a\"])\n", ""},
		"in what Dagger generates":     {"sdk/src/a.py", "box.with_exec([\"a\"])\n", ""},
	} {
		dir := t.TempDir()
		path := filepath.Join(dir, c.file)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(c.source), 0o600); err != nil {
			t.Fatal(err)
		}
		err := checkCommands("build", dir)
		if (err != nil) != (c.refused != "") || err != nil && (!strings.Contains(err.Error(), c.refused) || !strings.Contains(err.Error(), `step "build"`)) {
			t.Errorf("%s: %v, want an error with %q", name, err, c.refused)
		}
	}
}

func TestAModelGetsNoToolThatRunsCodeOnDagger(t *testing.T) {
	s := Step{ID: "build", Kind: KindAgent, BuiltinTools: []string{"ReadLogs", "DangEval"}}
	if err := s.checkBuiltinTools(); err == nil || !strings.Contains(err.Error(), "DangEval") {
		t.Errorf("DangEval gives %v", err)
	}
	s.BuiltinTools = s.BuiltinTools[:1]
	if err := s.checkBuiltinTools(); err != nil {
		t.Error(err)
	}
}
