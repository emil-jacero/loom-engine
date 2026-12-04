package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeStepModule(t *testing.T, dir, name, runJSON string) {
	t.Helper()
	writeTestFile(t, filepath.Join(dir, "dagger-module.toml"), "name = \""+name+"\"\nengine_version = \"v1.0.0-beta.28\"\n")
	if runJSON != "" {
		writeTestFile(t, filepath.Join(dir, "run.json"), runJSON)
	}
}

func writePageModule(t *testing.T, dir, name, postsJSON string) {
	t.Helper()
	writeTestFile(t, filepath.Join(dir, "dagger-module.toml"), "name = \""+name+"\"\nengine_version = \"v1.0.0-beta.28\"\n")
	writeTestFile(t, filepath.Join(dir, "page.json"), `{"posts": `+postsJSON+`}`)
}

func runCheck(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := run(context.Background(), append([]string{"check"}, args...), &out)
	return out.String(), err
}

func assertNoStateCreated(t *testing.T, home string) {
	t.Helper()
	dbPath := filepath.Join(home, "loom.db")
	if _, err := os.Stat(dbPath); !os.IsNotExist(err) {
		t.Errorf("loom.db exists at %s (err %v), want no store created", dbPath, err)
	}
	entries, err := os.ReadDir(home)
	if err != nil {
		t.Fatalf("read LOOM_HOME %s: %v", home, err)
	}
	if len(entries) != 0 {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("LOOM_HOME is not empty after loom check: %v", names)
	}
}

func hasAllowLLM(argv []string) bool {
	for _, a := range argv {
		if a == "--allow-llm" || strings.HasPrefix(a, "--allow-llm=") {
			return true
		}
	}
	return false
}

func hasModuleAndFunction(argv []string, module, function string) bool {
	for i := 0; i+2 < len(argv); i++ {
		if argv[i] == "-m" && argv[i+1] == module && argv[i+2] == function {
			return true
		}
	}
	return false
}

func createValidStubWorkflow(t *testing.T, wfDir string) {
	t.Helper()
	writeStepModule(t, filepath.Join(wfDir, "modules", "scope"), "scope",
		`{"outcome": "done", "output": {"angles": [{"question": "what?", "why": "because"}]}}`)
	writeStepModule(t, filepath.Join(wfDir, "modules", "research"), "research",
		`{"outcome": "done", "output": {"findings": []}}`)
	writeStepModule(t, filepath.Join(wfDir, "modules", "write"), "write",
		`{"outcome": "done", "output": {"title": "T"},
			"artifacts": [{"name": "report.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": "# The canned report\n"}]}`)
	manifest := `{
		"schema": "loom.workflow/v1",
		"name": "stub",
		"entry": "scope",
		"steps": {
			"scope": {
				"kind": "agent",
				"module": "./modules/scope",
				"max_visits": 3,
				"config": {"model": "claude-sonnet-5-5", "max_steps": 4},
				"on": {"done": "plan"}
			},
			"plan": {
				"kind": "gate",
				"answers": ["approve", "revise"],
				"on": {"approve": "research", "revise": "scope"}
			},
			"research": {
				"kind": "agent",
				"module": "./modules/research",
				"on": {"done": "write"}
			},
			"write": {
				"kind": "agent",
				"module": "./modules/write",
				"on": {"done": "deliver"}
			}
		}
	}`
	writeTestFile(t, filepath.Join(wfDir, "workflow.json"), manifest)
}

// Scenario: loom check succeeds on a valid workflow folder without creating state.
func TestCheckValidWorkflowFolderLeavesHomeEmptyAndSkipsDagger(t *testing.T) {
	t.Run("short_name_under_LOOM_WORKFLOWS", func(t *testing.T) {
		workflowsDir := t.TempDir()
		createValidStubWorkflow(t, filepath.Join(workflowsDir, "stub"))
		home := t.TempDir()

		t.Setenv("LOOM_HOME", home)
		t.Setenv("LOOM_WORKFLOWS", workflowsDir)
		t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))

		out, err := runCheck(t, "stub")
		if err != nil {
			t.Fatalf("loom check stub failed: %v", err)
		}
		if strings.TrimSpace(out) == "" {
			t.Errorf("loom check stub printed nothing, want confirmation that workflow is valid")
		}
		assertNoStateCreated(t, home)
	})

	t.Run("direct_folder_path", func(t *testing.T) {
		wfDir := filepath.Join(t.TempDir(), "custom-stub")
		createValidStubWorkflow(t, wfDir)
		home := t.TempDir()

		t.Setenv("LOOM_HOME", home)
		t.Setenv("LOOM_WORKFLOWS", t.TempDir())
		t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))

		out, err := runCheck(t, wfDir)
		if err != nil {
			t.Fatalf("loom check %s failed: %v", wfDir, err)
		}
		if strings.TrimSpace(out) == "" {
			t.Errorf("loom check %s printed nothing, want confirmation that workflow is valid", wfDir)
		}
		assertNoStateCreated(t, home)
	})

	t.Run("default_LOOM_WORKFLOWS_directory", func(t *testing.T) {
		root := t.TempDir()
		createValidStubWorkflow(t, filepath.Join(root, "workflows", "stub"))
		home := t.TempDir()

		t.Chdir(root)
		t.Setenv("LOOM_HOME", home)
		t.Setenv("LOOM_WORKFLOWS", "")
		t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))

		out, err := runCheck(t, "stub")
		if err != nil {
			t.Fatalf("loom check stub with default LOOM_WORKFLOWS failed: %v", err)
		}
		if strings.TrimSpace(out) == "" {
			t.Errorf("loom check stub printed nothing, want confirmation that workflow is valid")
		}
		assertNoStateCreated(t, home)
	})
}

// Scenario: loom check fails on an invalid manifest (dangling transition target).
func TestCheckFailsOnDanglingTransitionTargetWithoutCreatingState(t *testing.T) {
	wfDir := filepath.Join(t.TempDir(), "broken-target")
	writeStepModule(t, filepath.Join(wfDir, "modules", "scope"), "scope", "")
	writeTestFile(t, filepath.Join(wfDir, "workflow.json"), `{
		"schema": "loom.workflow/v1",
		"name": "broken-target",
		"entry": "scope",
		"steps": {
			"scope": {
				"kind": "agent",
				"module": "./modules/scope",
				"on": {"done": "ghost"}
			}
		}
	}`)
	home := t.TempDir()
	t.Setenv("LOOM_HOME", home)
	t.Setenv("LOOM_WORKFLOWS", t.TempDir())
	t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))

	_, err := runCheck(t, wfDir)
	if err == nil {
		t.Fatal("loom check succeeded on dangling transition target, want error")
	}
	if strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("loom check is not implemented yet: %v", firstLine(err.Error()))
	}
	if !strings.Contains(err.Error(), "ghost") {
		t.Errorf("error = %q, want dangling target %q named", err.Error(), "ghost")
	}
	assertNoStateCreated(t, home)
}

// Scenario: loom check fails on an invalid manifest (missing local module,
// missing dagger-module.toml, unpinned remote ref, OCI ref).
func TestCheckFailsOnMissingLocalModuleAndBadRefsWithoutCreatingState(t *testing.T) {
	cases := []struct {
		name      string
		setup     func(t *testing.T, wfDir string)
		moduleRef string
		wantParts []string
	}{
		{
			name:      "missing_local_module",
			setup:     func(*testing.T, string) {},
			moduleRef: "./modules/missing",
			wantParts: []string{"scope", "missing"},
		},
		{
			name: "missing_dagger_module_toml",
			setup: func(t *testing.T, wfDir string) {
				writeTestFile(t, filepath.Join(wfDir, "modules", "notoml", "src", "main.py"), "pass\n")
			},
			moduleRef: "./modules/notoml",
			wantParts: []string{"scope", "dagger-module.toml"},
		},
		{
			name:      "unpinned_remote_ref",
			setup:     func(*testing.T, string) {},
			moduleRef: "github.com/acme/loom-steps/scoper",
			wantParts: []string{"scope", "github.com/acme/loom-steps/scoper"},
		},
		{
			name:      "oci_ref",
			setup:     func(*testing.T, string) {},
			moduleRef: "oci://ghcr.io/acme/scoper:v1",
			wantParts: []string{"scope", "oci://ghcr.io/acme/scoper:v1"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wfDir := filepath.Join(t.TempDir(), tc.name)
			tc.setup(t, wfDir)
			writeTestFile(t, filepath.Join(wfDir, "workflow.json"), `{
				"schema": "loom.workflow/v1",
				"name": "`+tc.name+`",
				"entry": "scope",
				"steps": {
					"scope": {
						"kind": "agent",
						"module": "`+tc.moduleRef+`",
						"on": {"done": "deliver"}
					}
				}
			}`)
			home := t.TempDir()
			t.Setenv("LOOM_HOME", home)
			t.Setenv("LOOM_WORKFLOWS", t.TempDir())
			t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))

			_, err := runCheck(t, wfDir)
			if err == nil {
				t.Fatalf("loom check succeeded for %s, want error", tc.name)
			}
			if strings.Contains(err.Error(), "unknown command") {
				t.Fatalf("loom check is not implemented yet: %v", firstLine(err.Error()))
			}
			for _, part := range tc.wantParts {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("error = %q, want %q", err.Error(), part)
				}
			}
			assertNoStateCreated(t, home)
		})
	}
}

// Delivers / Done when: manifest folder loading in loom start (by short name
// under LOOM_WORKFLOWS, by direct folder path, and default workflows/),
// per-step Dagger run launch with bundle.config, pinned modules in
// loom.run.start, and refusing broken manifests without creating a run.
func TestStartAndServeManifestWorkflowRunsPerStepModulesWithConfig(t *testing.T) {
	fakeDagger, err := filepath.Abs("../../internal/kernel/testdata/fake-dagger.sh")
	if err != nil {
		t.Fatal(err)
	}

	workflowsDir := t.TempDir()
	wfDir := filepath.Join(workflowsDir, "stub")
	createValidStubWorkflow(t, wfDir)
	home := t.TempDir()

	t.Setenv("LOOM_HOME", home)
	t.Setenv("LOOM_WORKFLOWS", workflowsDir)
	t.Setenv("LOOM_MODULES", t.TempDir()) // empty: must resolve from LOOM_WORKFLOWS, not LOOM_MODULES
	t.Setenv("LOOM_DAGGER", fakeDagger)
	t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")

	id := strings.TrimSpace(loom(t, "start", "stub", "why is the sky blue?"))

	// Verify loom.run.start recorded resolved per-step module refs and digests.
	store, err := kernel.OpenSQLite(filepath.Join(home, "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := store.Journal(id)
	store.Close()
	if err != nil {
		t.Fatal(err)
	}
	var startBody struct {
		Modules map[string]kernel.PinnedModule `json:"modules"`
	}
	foundStart := false
	for _, e := range entries {
		if e.Event == kernel.EventRunStart {
			foundStart = true
			if err := json.Unmarshal(e.Body, &startBody); err != nil {
				t.Fatalf("unmarshal loom.run.start: %v", err)
			}
		}
	}
	if !foundStart {
		t.Fatalf("run %s has no loom.run.start entry", id)
	}
	for _, stepName := range []string{"scope", "research", "write"} {
		wantDir, _ := filepath.Abs(filepath.Join(wfDir, "modules", stepName))
		got, ok := startBody.Modules[stepName]
		if !ok {
			t.Fatalf("loom.run.start modules missing %q: %+v", stepName, startBody.Modules)
		}
		if got.Ref != wantDir || len(got.Digest) != 64 {
			t.Errorf("pinned %s = %+v, want ref %s with 64-char digest", stepName, got, wantDir)
		}
	}

	// Serve through scope -> gate plan -> approve -> research -> write -> delivered.
	loom(t, "serve", "--drain")
	if got := loom(t, "status", id); !strings.Contains(got, "waiting") || !strings.Contains(got, "approve, revise") {
		t.Fatalf("status at plan gate:\n%s", got)
	}

	// scope ran its own module's run function and received bundle.config verbatim.
	scopeBundleBytes, err := os.ReadFile(filepath.Join(wfDir, "modules", "scope", "bundle-run.json"))
	if err != nil {
		t.Fatalf("read scope/bundle-run.json: %v", err)
	}
	var scopeBundle map[string]any
	if err := json.Unmarshal(scopeBundleBytes, &scopeBundle); err != nil {
		t.Fatalf("unmarshal scope bundle: %v", err)
	}
	wantConfig := map[string]any{"model": "claude-sonnet-5-5", "max_steps": float64(4)}
	if !reflect.DeepEqual(scopeBundle["config"], wantConfig) {
		t.Errorf("scope bundle.config = %#v, want %#v", scopeBundle["config"], wantConfig)
	}

	loom(t, "answer", id, "approve")
	loom(t, "serve", "--drain")

	status := loom(t, "status", id)
	if !strings.Contains(status, "delivered") {
		t.Fatalf("manifest run did not deliver:\n%s", status)
	}
	// research had no config, so its bundle omits "config".
	researchBundleBytes, err := os.ReadFile(filepath.Join(wfDir, "modules", "research", "bundle-run.json"))
	if err != nil {
		t.Fatalf("read research/bundle-run.json: %v", err)
	}
	var researchBundle map[string]json.RawMessage
	if err := json.Unmarshal(researchBundleBytes, &researchBundle); err != nil {
		t.Fatalf("unmarshal research bundle: %v", err)
	}
	if rawCfg, exists := researchBundle["config"]; exists {
		t.Errorf("research bundle unexpectedly carries config: %s", rawCfg)
	}
	// Each step module recorded its own `run` invocation.
	for _, stepName := range []string{"scope", "research", "write"} {
		logBytes, err := os.ReadFile(filepath.Join(wfDir, "modules", stepName, "calls.log"))
		if err != nil {
			t.Fatalf("read %s/calls.log: %v", stepName, err)
		}
		if !strings.HasPrefix(string(logBytes), "run ") {
			t.Errorf("%s/calls.log = %q, want invocation of fixed entry function \"run\"", stepName, logBytes)
		}
	}

	// Direct folder path also starts a run cleanly.
	directID := strings.TrimSpace(loom(t, "start", wfDir, "direct path question"))
	if directID == "" {
		t.Fatal("loom start <direct-path> returned empty run id")
	}

	// Default LOOM_WORKFLOWS ("workflows") resolves relative to cwd.
	t.Run("default_LOOM_WORKFLOWS", func(t *testing.T) {
		root := t.TempDir()
		createValidStubWorkflow(t, filepath.Join(root, "workflows", "stub"))
		t.Chdir(root)
		t.Setenv("LOOM_HOME", t.TempDir())
		t.Setenv("LOOM_WORKFLOWS", "")
		t.Setenv("LOOM_MODULES", t.TempDir())
		t.Setenv("LOOM_DAGGER", fakeDagger)
		t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")

		defaultID := strings.TrimSpace(loom(t, "start", "stub", "default workflows dir?"))
		if defaultID == "" {
			t.Fatal("loom start stub with default LOOM_WORKFLOWS returned empty run id")
		}
	})

	// Broken manifest in loom start fails, names step and path, and creates no run.
	t.Run("broken_manifest_creates_no_run", func(t *testing.T) {
		brokenDir := filepath.Join(t.TempDir(), "broken")
		writeTestFile(t, filepath.Join(brokenDir, "workflow.json"), `{
			"schema": "loom.workflow/v1",
			"name": "broken",
			"entry": "scope",
			"steps": {
				"scope": {
					"kind": "agent",
					"module": "./modules/missing",
					"on": {"done": "deliver"}
				}
			}
		}`)
		brokenHome := t.TempDir()
		t.Setenv("LOOM_HOME", brokenHome)
		t.Setenv("LOOM_WORKFLOWS", t.TempDir())
		t.Setenv("LOOM_MODULES", t.TempDir())

		var out bytes.Buffer
		err := run(context.Background(), []string{"start", brokenDir, "why?"}, &out)
		if err == nil {
			t.Fatalf("loom start succeeded on broken manifest, printed: %s", out.String())
		}
		if !strings.Contains(err.Error(), "scope") || !strings.Contains(err.Error(), "missing") {
			t.Errorf("error = %q, want step %q and path %q named", err.Error(), "scope", "missing")
		}
		list := loom(t, "status")
		if strings.Contains(list, "broken") {
			t.Errorf("failed loom start created a run:\n%s", list)
		}
	})
}

// Scenario: An annotate page module never receives --allow-llm, and manifest
// loading in loom open uses the resolved annotate module (local absolute path
// or remote Git ref) with function defaulted to "annotate".
func TestOpenManifestWorkflowUsesResolvedAnnotateModuleWithoutAllowLLM(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs("../../internal/kernel/testdata/fake-dagger.sh")
	if err != nil {
		t.Fatal(err)
	}
	writeEnv := `{"outcome": "done", "output": {"title": "T"}, "artifacts": [
		{"name": "report.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": ` + jsonString(reportText) + `}]}`

	t.Run("local_annotate_module", func(t *testing.T) {
		root := t.TempDir()
		wfDir := filepath.Join(root, "workflows", "review-wf")
		pageDir := filepath.Join(root, "modules", "plannotator")

		writeStepModule(t, filepath.Join(wfDir, "modules", "write"), "write", writeEnv)
		writeStepModule(t, filepath.Join(wfDir, "modules", "publish"), "publish", `{"outcome": "done", "output": {}}`)
		writePageModule(t, pageDir, "plannotator", posts(result("approve", "looks good")))

		writeTestFile(t, filepath.Join(wfDir, "workflow.json"), `{
			"schema": "loom.workflow/v1",
			"name": "review-wf",
			"entry": "write",
			"feedback": {
				"artifacts": {"report.md": {}}
			},
			"steps": {
				"write": {
					"kind": "agent",
					"module": "./modules/write",
					"max_visits": 3,
					"on": {"done": "review"}
				},
				"review": {
					"kind": "gate",
					"answers": ["approve", "revise"],
					"methods": [
						{"kind": "command"},
						{
							"kind": "annotate",
							"module": "../../modules/plannotator",
							"inputs": ["report.md"],
							"results": {"approve": "approve", "feedback": "revise"}
						}
					],
					"on": {"approve": "publish", "revise": "write"}
				},
				"publish": {
					"kind": "agent",
					"module": "./modules/publish",
					"on": {"done": "deliver"}
				}
			}
		}`)

		t.Setenv("LOOM_HOME", t.TempDir())
		t.Setenv("LOOM_WORKFLOWS", filepath.Join(root, "workflows"))
		t.Setenv("LOOM_MODULES", t.TempDir()) // unrelated empty dir: open must use resolved path
		t.Setenv("LOOM_DAGGER", bin)
		t.Setenv(fakeScriptEnv, script)
		t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")

		id := strings.TrimSpace(loom(t, "start", "review-wf", "why is the sky blue?"))
		loom(t, "serve", "--drain")
		openSucceeds(t, id)

		calls := readLines[pageCall](t, filepath.Join(pageDir, "page-calls.jsonl"))
		if len(calls) != 1 {
			t.Fatalf("page was called %d times, want 1", len(calls))
		}
		if calls[0].Function != "annotate" {
			t.Errorf("page function = %q, want default %q", calls[0].Function, "annotate")
		}
		if hasAllowLLM(calls[0].DaggerArgs) {
			t.Errorf("local annotate page received --allow-llm: %q", calls[0].DaggerArgs)
		}
		absPage, _ := filepath.Abs(pageDir)
		if !hasModuleAndFunction(calls[0].DaggerArgs, absPage, "annotate") {
			t.Errorf("dagger args = %q, want -m %s annotate", calls[0].DaggerArgs, absPage)
		}
	})

	t.Run("remote_annotate_module", func(t *testing.T) {
		root := t.TempDir()
		wfDir := filepath.Join(root, "workflows", "remote-open-wf")
		remoteRef := "github.com/acme/loom-pages/plannotator@v1.0.0"
		remoteFakeDir := t.TempDir()

		writeStepModule(t, filepath.Join(wfDir, "modules", "write"), "write", writeEnv)
		writeStepModule(t, filepath.Join(wfDir, "modules", "publish"), "publish", `{"outcome": "done", "output": {}}`)
		writePageModule(t, remoteFakeDir, "plannotator", posts(result("approve", "remote ok")))

		writeTestFile(t, filepath.Join(wfDir, "workflow.json"), `{
			"schema": "loom.workflow/v1",
			"name": "remote-open-wf",
			"entry": "write",
			"feedback": {
				"artifacts": {"report.md": {}}
			},
			"steps": {
				"write": {
					"kind": "agent",
					"module": "./modules/write",
					"max_visits": 3,
					"on": {"done": "review"}
				},
				"review": {
					"kind": "gate",
					"answers": ["approve", "revise"],
					"methods": [
						{
							"kind": "annotate",
							"module": "`+remoteRef+`",
							"inputs": ["report.md"],
							"results": {"approve": "approve", "feedback": "revise"}
						}
					],
					"on": {"approve": "publish", "revise": "write"}
				},
				"publish": {
					"kind": "agent",
					"module": "./modules/publish",
					"on": {"done": "deliver"}
				}
			}
		}`)

		t.Setenv("LOOM_HOME", t.TempDir())
		t.Setenv("LOOM_WORKFLOWS", filepath.Join(root, "workflows"))
		t.Setenv("LOOM_MODULES", t.TempDir())
		t.Setenv("LOOM_DAGGER", bin)
		t.Setenv(fakeScriptEnv, script)
		t.Setenv(remotePageRefEnv, remoteRef)
		t.Setenv(remotePageDirEnv, remoteFakeDir)
		t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")

		id := strings.TrimSpace(loom(t, "start", "remote-open-wf", "why is the sky blue?"))
		loom(t, "serve", "--drain")
		openSucceeds(t, id)

		calls := readLines[pageCall](t, filepath.Join(remoteFakeDir, "page-calls.jsonl"))
		if len(calls) != 1 {
			t.Fatalf("remote page was called %d times, want 1", len(calls))
		}
		if calls[0].Function != "annotate" {
			t.Errorf("remote page function = %q, want default %q", calls[0].Function, "annotate")
		}
		if hasAllowLLM(calls[0].DaggerArgs) {
			t.Errorf("remote annotate page received --allow-llm: %q", calls[0].DaggerArgs)
		}
		if !hasModuleAndFunction(calls[0].DaggerArgs, remoteRef, "annotate") {
			t.Errorf("dagger args = %q, want -m %s annotate", calls[0].DaggerArgs, remoteRef)
		}
	})
}

// Scenario: An annotate page module never receives --allow-llm, and manifest
// loading in loom review uses the resolved annotate module (local absolute path
// or remote Git ref) with function defaulted to "annotate".
func TestReviewManifestWorkflowUsesResolvedAnnotateModuleWithoutAllowLLM(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs("../../internal/kernel/testdata/fake-dagger.sh")
	if err != nil {
		t.Fatal(err)
	}
	writeEnv := `{"outcome": "done", "output": {"title": "T"}, "artifacts": [
		{"name": "report.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": ` + jsonString(reportText) + `}]}`

	t.Run("local_annotate_module", func(t *testing.T) {
		root := t.TempDir()
		wfDir := filepath.Join(root, "workflows", "artifact-review-wf")
		pageDir := filepath.Join(root, "modules", "plannotator")

		writeStepModule(t, filepath.Join(wfDir, "modules", "write"), "write", writeEnv)
		writePageModule(t, pageDir, "plannotator", posts(result("approve", "")))

		writeTestFile(t, filepath.Join(wfDir, "workflow.json"), `{
			"schema": "loom.workflow/v1",
			"name": "artifact-review-wf",
			"entry": "write",
			"feedback": {
				"artifacts": {
					"report.md": {
						"methods": [
							{"kind": "command"},
							{"kind": "annotate", "module": "../../modules/plannotator"}
						]
					}
				}
			},
			"steps": {
				"write": {
					"kind": "agent",
					"module": "./modules/write",
					"on": {"done": "deliver"}
				}
			}
		}`)

		t.Setenv("LOOM_HOME", t.TempDir())
		t.Setenv("LOOM_WORKFLOWS", filepath.Join(root, "workflows"))
		t.Setenv("LOOM_MODULES", t.TempDir()) // unrelated empty dir: review must use resolved path
		t.Setenv("LOOM_DAGGER", bin)
		t.Setenv(fakeScriptEnv, script)
		t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")

		id := strings.TrimSpace(loom(t, "start", "artifact-review-wf", "why is the sky blue?"))
		loom(t, "serve", "--drain")
		if statusOf(t, id) != "delivered" {
			t.Fatalf("run %s not delivered:\n%s", id, loom(t, "status", id))
		}
		reviewSucceeds(t, id, "report.md")

		calls := readLines[pageCall](t, filepath.Join(pageDir, "page-calls.jsonl"))
		if len(calls) != 1 {
			t.Fatalf("page was called %d times, want 1", len(calls))
		}
		if calls[0].Function != "annotate" {
			t.Errorf("page function = %q, want default %q", calls[0].Function, "annotate")
		}
		if hasAllowLLM(calls[0].DaggerArgs) {
			t.Errorf("local review annotate page received --allow-llm: %q", calls[0].DaggerArgs)
		}
		absPage, _ := filepath.Abs(pageDir)
		if !hasModuleAndFunction(calls[0].DaggerArgs, absPage, "annotate") {
			t.Errorf("dagger args = %q, want -m %s annotate", calls[0].DaggerArgs, absPage)
		}
		if accepts := kindLines(loom(t, "feedback", "list", id), "accept"); len(accepts) != 1 {
			t.Errorf("expected 1 accept feedback record, got %d", len(accepts))
		}
	})

	t.Run("remote_annotate_module", func(t *testing.T) {
		root := t.TempDir()
		wfDir := filepath.Join(root, "workflows", "remote-review-wf")
		remoteRef := "github.com/acme/loom-pages/plannotator@v1.0.0"
		remoteFakeDir := t.TempDir()

		writeStepModule(t, filepath.Join(wfDir, "modules", "write"), "write", writeEnv)
		writePageModule(t, remoteFakeDir, "plannotator", posts(result("approve", "")))

		writeTestFile(t, filepath.Join(wfDir, "workflow.json"), `{
			"schema": "loom.workflow/v1",
			"name": "remote-review-wf",
			"entry": "write",
			"feedback": {
				"artifacts": {
					"report.md": {
						"methods": [
							{"kind": "annotate", "module": "`+remoteRef+`"}
						]
					}
				}
			},
			"steps": {
				"write": {
					"kind": "agent",
					"module": "./modules/write",
					"on": {"done": "deliver"}
				}
			}
		}`)

		t.Setenv("LOOM_HOME", t.TempDir())
		t.Setenv("LOOM_WORKFLOWS", filepath.Join(root, "workflows"))
		t.Setenv("LOOM_MODULES", t.TempDir())
		t.Setenv("LOOM_DAGGER", bin)
		t.Setenv(fakeScriptEnv, script)
		t.Setenv(remotePageRefEnv, remoteRef)
		t.Setenv(remotePageDirEnv, remoteFakeDir)
		t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")

		id := strings.TrimSpace(loom(t, "start", "remote-review-wf", "why is the sky blue?"))
		loom(t, "serve", "--drain")
		if statusOf(t, id) != "delivered" {
			t.Fatalf("run %s not delivered:\n%s", id, loom(t, "status", id))
		}
		reviewSucceeds(t, id, "report.md")

		calls := readLines[pageCall](t, filepath.Join(remoteFakeDir, "page-calls.jsonl"))
		if len(calls) != 1 {
			t.Fatalf("remote review page was called %d times, want 1", len(calls))
		}
		if calls[0].Function != "annotate" {
			t.Errorf("remote review page function = %q, want default %q", calls[0].Function, "annotate")
		}
		if hasAllowLLM(calls[0].DaggerArgs) {
			t.Errorf("remote review annotate page received --allow-llm: %q", calls[0].DaggerArgs)
		}
		if !hasModuleAndFunction(calls[0].DaggerArgs, remoteRef, "annotate") {
			t.Errorf("dagger args = %q, want -m %s annotate", calls[0].DaggerArgs, remoteRef)
		}
	})
}

// Guard — Done when: legacy workflow() fallback in loom start when <arg> is not
// a workflow folder.
func TestStartFallsBackToLegacyModuleWhenNoWorkflowFolderExists(t *testing.T) {
	fakeDagger, err := filepath.Abs("../../internal/kernel/testdata/fake-dagger.sh")
	if err != nil {
		t.Fatal(err)
	}
	modulesDir := t.TempDir()
	legacyMod := filepath.Join(modulesDir, "legacy-toy")
	writeTestFile(t, filepath.Join(legacyMod, "workflow.json"), `{
		"name": "legacy-toy",
		"steps": [
			{"id": "scope", "kind": "agent", "function": "scope"},
			{"id": "write", "kind": "agent", "function": "write"}
		]
	}`)
	writeTestFile(t, filepath.Join(legacyMod, "scope.json"), `{"outcome": "done", "output": {"ok": true}}`)
	writeTestFile(t, filepath.Join(legacyMod, "write.json"), `{"outcome": "done", "output": {"title": "Legacy"}}`)

	t.Setenv("LOOM_HOME", t.TempDir())
	t.Setenv("LOOM_WORKFLOWS", t.TempDir()) // empty: no workflow folder for legacy-toy
	t.Setenv("LOOM_MODULES", modulesDir)
	t.Setenv("LOOM_DAGGER", fakeDagger)
	t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")

	id := strings.TrimSpace(loom(t, "start", "legacy-toy", "why?"))
	loom(t, "serve", "--drain")

	if got := loom(t, "status", id); !strings.Contains(got, "delivered") {
		t.Fatalf("legacy fallback run did not deliver:\n%s", got)
	}
	logBytes, err := os.ReadFile(filepath.Join(legacyMod, "calls.log"))
	if err != nil {
		t.Fatalf("read legacy calls.log: %v", err)
	}
	var funcs []string
	for _, line := range strings.Split(strings.TrimSpace(string(logBytes)), "\n") {
		fn, _, _ := strings.Cut(line, " ")
		funcs = append(funcs, fn)
	}
	wantFuncs := []string{"workflow", "scope", "write"}
	if !slices.Equal(funcs, wantFuncs) {
		t.Errorf("legacy module calls = %v, want %v", funcs, wantFuncs)
	}
}

// ADR 0007 (Decided 3 and 4): Starting a manifest workflow applies the Dagger
// runner's default BuiltinTools to agent steps that omit builtin_tools, keeps
// explicit empty and non-empty lists unchanged, leaves gate steps without
// builtin_tools, stores the settled lists on the run so later default changes
// do not alter it, and refuses invalid non-uppercase default entries without
// creating a run.
func TestStartManifestSettlesBuiltinTools(t *testing.T) {
	wfDir := filepath.Join(t.TempDir(), "tools-wf")
	writeStepModule(t, filepath.Join(wfDir, "modules", "step"), "step", "")
	writeTestFile(t, filepath.Join(wfDir, "workflow.json"), `{
		"schema": "loom.workflow/v1",
		"name": "tools-wf",
		"entry": "default",
		"steps": {
			"default": {
				"kind": "agent",
				"module": "./modules/step",
				"on": {"done": "none"}
			},
			"none": {
				"kind": "agent",
				"module": "./modules/step",
				"builtin_tools": [],
				"on": {"done": "own"}
			},
			"own": {
				"kind": "agent",
				"module": "./modules/step",
				"builtin_tools": ["FindSpans"],
				"on": {"done": "gate"}
			},
			"gate": {
				"kind": "gate",
				"answers": ["ok"],
				"on": {"ok": "deliver"}
			}
		}
	}`)

	t.Setenv("LOOM_WORKFLOWS", t.TempDir())
	t.Setenv("LOOM_MODULES", t.TempDir())
	noDagger := filepath.Join(t.TempDir(), "dagger-must-not-run")

	t.Run("applies_default_and_preserves_explicit_lists", func(t *testing.T) {
		store, err := kernel.OpenSQLite(filepath.Join(t.TempDir(), "loom.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()

		runner := kernel.Dagger{Bin: noDagger, BuiltinTools: []string{"ReadLogs"}}
		var out bytes.Buffer
		if err := start(context.Background(), store, runner, []string{wfDir, "why?"}, &out); err != nil {
			t.Fatalf("start manifest workflow failed: %v", err)
		}
		id1 := strings.TrimSpace(out.String())

		// Changing the runner's default affects new runs, not the stored run.
		runner.BuiltinTools[0] = "ReadTrace"
		out.Reset()
		if err := start(context.Background(), store, runner, []string{wfDir, "why again?"}, &out); err != nil {
			t.Fatalf("second start manifest workflow failed: %v", err)
		}
		id2 := strings.TrimSpace(out.String())

		run1, ok, err := store.Get(id1)
		if err != nil || !ok {
			t.Fatalf("store.Get(%q): found=%v err=%v", id1, ok, err)
		}
		want1 := map[string][]string{"default": {"ReadLogs"}, "none": {}, "own": {"FindSpans"}, "gate": nil}
		for _, id := range []string{"default", "none", "own", "gate"} {
			s, found := run1.Topology.Step(id)
			if !found {
				t.Fatalf("run %s missing step %q", id1, id)
			}
			if !slices.Equal(s.BuiltinTools, want1[id]) {
				t.Errorf("run1 step %s has builtin_tools %v, want %v", id, s.BuiltinTools, want1[id])
			}
		}

		run2, ok, err := store.Get(id2)
		if err != nil || !ok {
			t.Fatalf("store.Get(%q): found=%v err=%v", id2, ok, err)
		}
		want2 := map[string][]string{"default": {"ReadTrace"}, "none": {}, "own": {"FindSpans"}, "gate": nil}
		for _, id := range []string{"default", "none", "own", "gate"} {
			s, found := run2.Topology.Step(id)
			if !found {
				t.Fatalf("run %s missing step %q", id2, id)
			}
			if !slices.Equal(s.BuiltinTools, want2[id]) {
				t.Errorf("run2 step %s has builtin_tools %v, want %v", id, s.BuiltinTools, want2[id])
			}
		}
	})

	t.Run("refuses_invalid_default_builtin_tools", func(t *testing.T) {
		cases := []struct {
			name    string
			tools   []string
			wantBad string
		}{
			{name: "lowercase", tools: []string{"readLogs"}, wantBad: "readLogs"},
			{name: "empty", tools: []string{""}, wantBad: ""},
			{name: "mixed", tools: []string{"ReadLogs", "readTrace"}, wantBad: "readTrace"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				store, err := kernel.OpenSQLite(filepath.Join(t.TempDir(), "loom.db"))
				if err != nil {
					t.Fatal(err)
				}
				defer store.Close()

				runner := kernel.Dagger{Bin: noDagger, BuiltinTools: tc.tools}
				var out bytes.Buffer
				err = start(context.Background(), store, runner, []string{wfDir, "why?"}, &out)
				if err == nil {
					t.Fatalf("start accepted invalid default builtin_tools %q (run %q), want error", tc.tools, strings.TrimSpace(out.String()))
				}
				if !strings.Contains(strings.ToLower(err.Error()), "builtin_tools") {
					t.Errorf("error %q does not mention builtin_tools", err)
				}
				if tc.wantBad != "" && !strings.Contains(err.Error(), tc.wantBad) {
					t.Errorf("error %q does not name invalid tool %q", err, tc.wantBad)
				}
				runs, err := store.List()
				if err != nil {
					t.Fatal(err)
				}
				if len(runs) != 0 {
					t.Errorf("failed start created %d run(s), want 0", len(runs))
				}
			})
		}
	})
}
