package kernel

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// recordingDagger writes a tiny stand-in script for the dagger CLI that
// records every argument verbatim (one per line), copies the --bundle file if
// given, and prints response to stdout. When response is empty, the script
// exits 1 after recording so OpenPage returns immediately without waiting on
// a port.
func recordingDagger(t *testing.T, response string) (Dagger, string, string) {
	t.Helper()
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args.txt")
	bundleFile := filepath.Join(dir, "bundle.json")
	respFile := filepath.Join(dir, "response.json")
	if response != "" {
		if err := os.WriteFile(respFile, []byte(response), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	script := `#!/bin/sh
set -eu
printf '%s\n' "$@" > ` + shellQuote(argsFile) + `
prev=""
for a in "$@"; do
	if [ "$prev" = "--bundle" ]; then
		cp "$a" ` + shellQuote(bundleFile) + `
		break
	fi
	prev="$a"
done
if [ -f ` + shellQuote(respFile) + ` ]; then
	cat ` + shellQuote(respFile) + `
	exit 0
fi
echo "recorded-and-stopped" >&2
exit 1
`
	bin := filepath.Join(dir, "record-dagger.sh")
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return Dagger{Bin: bin}, argsFile, bundleFile
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func readRecordedArgs(t *testing.T, path string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read recorded args %s: %v", path, err)
	}
	text := strings.TrimSuffix(string(raw), "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

func hasAllowLLMFlag(argv []string) bool {
	for _, a := range argv {
		if a == "--allow-llm" || strings.HasPrefix(a, "--allow-llm=") {
			return true
		}
	}
	return false
}

// Scenario: A local manifest step launches run on its own module without --allow-llm.
func TestDaggerLaunchLocalManifestStepRunsFixedEntryWithoutAllowLLM(t *testing.T) {
	wfDir := t.TempDir()
	scopeDir := filepath.Join(wfDir, "modules", "scope")
	if err := os.MkdirAll(scopeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	snapDir := t.TempDir()
	bundle := []byte(`{"run":"r-1","config":{"model":"claude-sonnet-5-5"}}`)
	step := Step{
		ID:       "scope",
		Kind:     KindAgent,
		Module:   scopeDir,
		Snapshot: "prior_runs",
		Secrets:  map[string]string{"search_key": "BRAVE_API_KEY"},
	}

	d, argsFile, bundleFile := recordingDagger(t, `{"outcome": "done", "output": {"ok": true}}`)
	out, err := d.Launch(context.Background(), wfDir, step, bundle, snapDir)
	if err != nil {
		t.Fatalf("Launch(local manifest step) failed: %v", err)
	}
	if _, err := ParseEnvelope(out); err != nil {
		t.Fatalf("output did not parse as envelope: %v", err)
	}

	argv := readRecordedArgs(t, argsFile)
	if hasAllowLLMFlag(argv) {
		t.Errorf("local manifest step passed --allow-llm: %q", argv)
	}
	wantPrefix := []string{"api", "call", "--silent", "-m", scopeDir, "run", "--bundle"}
	if len(argv) < len(wantPrefix)+1 || !slices.Equal(argv[:len(wantPrefix)], wantPrefix) {
		t.Fatalf("argv = %q, want prefix %q followed by bundle path", argv, wantPrefix)
	}
	wantTail := []string{"--prior-runs", snapDir, "--search-key", "env://BRAVE_API_KEY"}
	gotTail := argv[len(wantPrefix)+1:]
	if !slices.Equal(gotTail, wantTail) {
		t.Errorf("argv tail = %q, want %q (full argv: %q)", gotTail, wantTail, argv)
	}

	seenBundle, err := os.ReadFile(bundleFile)
	if err != nil || string(seenBundle) != string(bundle) {
		t.Errorf("bundle seen = %q (err %v), want %q", seenBundle, err, bundle)
	}

	// Verify the proxy branch of Launch also uses step.Module and run without --allow-llm.
	t.Setenv("ANTHROPIC_API_KEY", "stand-in-key")
	dProxy, proxyArgsFile, _ := recordingDagger(t, `{"outcome": "done", "output": {}}`)
	dProxy.Proxy = startProxy(t, "http://127.0.0.1:1")
	if _, err := dProxy.Launch(context.Background(), wfDir, Step{ID: "scope", Kind: KindAgent, Module: scopeDir}, bundle, ""); err != nil {
		t.Fatalf("Launch(local manifest step with proxy) failed: %v", err)
	}
	proxyArgv := readRecordedArgs(t, proxyArgsFile)
	if hasAllowLLMFlag(proxyArgv) {
		t.Errorf("local manifest step with proxy passed --allow-llm: %q", proxyArgv)
	}
	if len(proxyArgv) < len(wantPrefix)+1 || !slices.Equal(proxyArgv[:len(wantPrefix)], wantPrefix) {
		t.Errorf("proxy argv = %q, want prefix %q", proxyArgv, wantPrefix)
	}

	// Verify compatibility with internal/kernel/testdata/fake-dagger.sh:
	// fake-dagger.sh reads run.json from scopeDir (not wfDir) and writes bundle-run.json there.
	fakeBin, err := filepath.Abs("testdata/fake-dagger.sh")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scopeDir, "run.json"), []byte(`{"outcome": "done", "output": {"from": "scope"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	fakeOut, err := (Dagger{Bin: fakeBin}).Launch(context.Background(), wfDir, Step{ID: "scope", Kind: KindAgent, Module: scopeDir}, bundle, "")
	if err != nil {
		t.Fatalf("fake-dagger.sh Launch(local manifest step) failed: %v", err)
	}
	if _, err := ParseEnvelope(fakeOut); err != nil {
		t.Fatalf("fake-dagger.sh output did not parse: %v", err)
	}
	fakeBundle, err := os.ReadFile(filepath.Join(scopeDir, "bundle-run.json"))
	if err != nil || string(fakeBundle) != string(bundle) {
		t.Errorf("scopeDir/bundle-run.json = %q (err %v), want %q", fakeBundle, err, bundle)
	}
	if _, err := os.Stat(filepath.Join(wfDir, "calls.log")); !os.IsNotExist(err) {
		t.Errorf("workflow dir unexpectedly received calls.log (err %v); Launch should target step.Module", err)
	}
}

// Scenario: A remote Git manifest step launches run with --allow-llm.
func TestDaggerLaunchRemoteManifestStepPassesAllowLLM(t *testing.T) {
	wfDir := t.TempDir()
	remoteRef := "github.com/acme/loom-steps/scoper@v1.0.0"
	bundle := []byte(`{"run":"r-2","config":{"depth":2}}`)
	step := Step{
		ID:      "scope",
		Kind:    KindAgent,
		Module:  remoteRef,
		Secrets: map[string]string{"search_key": "BRAVE_API_KEY"},
	}

	d, argsFile, bundleFile := recordingDagger(t, `{"outcome": "done", "output": {}}`)
	out, err := d.Launch(context.Background(), wfDir, step, bundle, "")
	if err != nil {
		t.Fatalf("Launch(remote manifest step) failed: %v", err)
	}
	if _, err := ParseEnvelope(out); err != nil {
		t.Fatalf("output did not parse as envelope: %v", err)
	}

	argv := readRecordedArgs(t, argsFile)
	wantPrefix := []string{
		"api", "call", "--silent",
		"--allow-llm", remoteRef,
		"-m", remoteRef,
		"run", "--bundle",
	}
	if len(argv) < len(wantPrefix)+1 || !slices.Equal(argv[:len(wantPrefix)], wantPrefix) {
		t.Fatalf("argv = %q, want prefix %q followed by bundle path", argv, wantPrefix)
	}
	wantTail := []string{"--search-key", "env://BRAVE_API_KEY"}
	gotTail := argv[len(wantPrefix)+1:]
	if !slices.Equal(gotTail, wantTail) {
		t.Errorf("argv tail = %q, want %q (full argv: %q)", gotTail, wantTail, argv)
	}

	seenBundle, err := os.ReadFile(bundleFile)
	if err != nil || string(seenBundle) != string(bundle) {
		t.Errorf("bundle seen = %q (err %v), want %q", seenBundle, err, bundle)
	}

	// Verify the proxy branch also passes --allow-llm <ref> -m <ref> run.
	t.Setenv("ANTHROPIC_API_KEY", "stand-in-key")
	dProxy, proxyArgsFile, _ := recordingDagger(t, `{"outcome": "done", "output": {}}`)
	dProxy.Proxy = startProxy(t, "http://127.0.0.1:1")
	if _, err := dProxy.Launch(context.Background(), wfDir, Step{ID: "scope", Kind: KindAgent, Module: remoteRef}, bundle, ""); err != nil {
		t.Fatalf("Launch(remote manifest step with proxy) failed: %v", err)
	}
	proxyArgv := readRecordedArgs(t, proxyArgsFile)
	if len(proxyArgv) < len(wantPrefix)+1 || !slices.Equal(proxyArgv[:len(wantPrefix)], wantPrefix) {
		t.Errorf("proxy argv = %q, want prefix %q", proxyArgv, wantPrefix)
	}
}

// Scenario: An annotate page module never receives --allow-llm.
func TestDaggerOpenPageNeverPassesAllowLLM(t *testing.T) {
	artifact := filepath.Join(t.TempDir(), "plan.md")
	if err := os.WriteFile(artifact, []byte("# Plan\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("local_annotate_module", func(t *testing.T) {
		pageDir := t.TempDir()
		d, argsFile, _ := recordingDagger(t, "")
		_, err := d.OpenPage(context.Background(), PageRequest{
			Module:   pageDir,
			Function: "annotate",
			Artifact: artifact,
			Name:     "plan.md",
		})
		if err == nil {
			t.Fatal("expected recording stub to exit before opening a port")
		}
		argv := readRecordedArgs(t, argsFile)
		if hasAllowLLMFlag(argv) {
			t.Errorf("local annotate page passed --allow-llm: %q", argv)
		}
		wantPrefix := []string{"api", "call", "--silent", "-m", pageDir, "annotate"}
		if len(argv) < len(wantPrefix) || !slices.Equal(argv[:len(wantPrefix)], wantPrefix) {
			t.Errorf("argv = %q, want prefix %q", argv, wantPrefix)
		}
	})

	t.Run("remote_annotate_module", func(t *testing.T) {
		remotePage := "github.com/acme/loom-pages/plannotator@v1.0.0"
		d, argsFile, _ := recordingDagger(t, "")
		_, err := d.OpenPage(context.Background(), PageRequest{
			Module:   remotePage,
			Function: "annotate",
			Artifact: artifact,
			Name:     "plan.md",
		})
		if err == nil {
			t.Fatal("expected recording stub to exit before opening a port")
		}
		argv := readRecordedArgs(t, argsFile)
		if hasAllowLLMFlag(argv) {
			t.Errorf("remote annotate page passed --allow-llm: %q", argv)
		}
		wantPrefix := []string{"api", "call", "--silent", "-m", remotePage, "annotate"}
		if len(argv) < len(wantPrefix) || !slices.Equal(argv[:len(wantPrefix)], wantPrefix) {
			t.Errorf("argv = %q, want prefix %q", argv, wantPrefix)
		}
	})
}

// Guard — Requirement: For a legacy run loaded via workflow(), the runner SHALL
// continue invoking step.Function on run.Module without --allow-llm.
func TestDaggerLaunchLegacyStepInvokesStepFunctionOnRunModule(t *testing.T) {
	runModule := t.TempDir()
	bundle := []byte(`{"run":"r-legacy"}`)
	step := Step{ID: "scope", Kind: KindAgent, Function: "scope_step"}

	d, argsFile, bundleFile := recordingDagger(t, `{"outcome": "done", "output": {}}`)
	out, err := d.Launch(context.Background(), runModule, step, bundle, "")
	if err != nil {
		t.Fatalf("Launch(legacy step) failed: %v", err)
	}
	if _, err := ParseEnvelope(out); err != nil {
		t.Fatalf("output did not parse as envelope: %v", err)
	}

	argv := readRecordedArgs(t, argsFile)
	if hasAllowLLMFlag(argv) {
		t.Errorf("legacy step passed --allow-llm: %q", argv)
	}
	wantPrefix := []string{"api", "call", "--silent", "-m", runModule, "scope-step", "--bundle"}
	if len(argv) != len(wantPrefix)+1 || !slices.Equal(argv[:len(wantPrefix)], wantPrefix) {
		t.Errorf("argv = %q, want %q followed by bundle path", argv, wantPrefix)
	}
	seenBundle, err := os.ReadFile(bundleFile)
	if err != nil || string(seenBundle) != string(bundle) {
		t.Errorf("bundle seen = %q (err %v), want %q", seenBundle, err, bundle)
	}
}
