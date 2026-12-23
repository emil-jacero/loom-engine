package kernel

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/manifesttest"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeLocalModule(t *testing.T, dir, name, src string) {
	t.Helper()
	writeFile(t, filepath.Join(dir, "dagger-module.toml"), "name = \""+name+"\"\nengine_version = \"v1.0.0-beta.28\"\n")
	writeFile(t, filepath.Join(dir, "src", "main.py"), src)
}

func assertHexSHA256(t *testing.T, digest string) {
	t.Helper()
	if len(digest) != 64 {
		t.Fatalf("digest %q has length %d, want 64 hex chars", digest, len(digest))
	}
	if _, err := hex.DecodeString(digest); err != nil {
		t.Fatalf("digest %q is not valid hex: %v", digest, err)
	}
}

func openTestSQLite(t *testing.T) *SQLite {
	t.Helper()
	store, err := OpenSQLite(filepath.Join(t.TempDir(), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func runStartEntry(t *testing.T, store *SQLite, runID string) Entry {
	t.Helper()
	entries, err := store.Journal(runID)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Event == EventRunStart {
			return e
		}
	}
	t.Fatalf("run %s has no %s entry in journal", runID, EventRunStart)
	return Entry{}
}

func findPinnedByRef(modules map[string]PinnedModule, ref string) (string, PinnedModule, bool) {
	for k, m := range modules {
		if m.Ref == ref {
			return k, m, true
		}
	}
	return "", PinnedModule{}, false
}

// Scenario: Local relative module paths resolve and pin at start.
func TestLoadWorkflowResolvesLocalPathsAndPinsRunStart(t *testing.T) {
	root := t.TempDir()
	wfDir := filepath.Join(root, "workflows", "sample")
	scopeDir := filepath.Join(wfDir, "modules", "scope")
	plannotatorDir := filepath.Join(root, "modules", "plannotator")

	writeLocalModule(t, scopeDir, "scope", "def run(): return 'scope v1'\n")
	writeLocalModule(t, plannotatorDir, "plannotator", "def annotate(): return 'page v1'\n")

	manifest := `{
		"schema": "loom.workflow/v1",
		"name": "sample",
		"entry": "scope",
		"feedback": {
			"artifacts": {
				"report.md": {
					"methods": [
						{"kind": "annotate", "module": "../../modules/plannotator"}
					]
				}
			}
		},
		"steps": {
			"scope": {
				"kind": "agent",
				"module": "./modules/scope",
				"max_visits": 2,
				"on": {"done": "plan"}
			},
			"plan": {
				"kind": "gate",
				"answers": ["approve", "revise"],
				"gate_kind": "review",
				"shows": ["plan.md"],
				"page": {"module": "../../modules/plannotator", "results": {"approve": "approve", "feedback": "revise"}},
				"on": {"approve": "deliver", "revise": "scope"}
			}
		}
	}`
	writeFile(t, filepath.Join(wfDir, "workflow.json"), manifesttest.Declare(manifest, nil))

	wf, err := LoadWorkflow(wfDir)
	if err != nil {
		t.Fatalf("LoadWorkflow failed: %v", err)
	}

	absWFDir, err := filepath.Abs(wfDir)
	if err != nil {
		t.Fatal(err)
	}
	absScope, err := filepath.Abs(scopeDir)
	if err != nil {
		t.Fatal(err)
	}
	absPlannotator, err := filepath.Abs(plannotatorDir)
	if err != nil {
		t.Fatal(err)
	}
	wantScopeDigest, err := DirDigest(absScope)
	if err != nil {
		t.Fatal(err)
	}
	wantPlannotatorDigest, err := DirDigest(absPlannotator)
	if err != nil {
		t.Fatal(err)
	}

	if wf.Dir != absWFDir {
		t.Errorf("wf.Dir = %q, want %q", wf.Dir, absWFDir)
	}
	assertHexSHA256(t, wf.Digest)

	scope, ok := wf.Topology.Step("scope")
	if !ok {
		t.Fatalf("missing step scope in loaded topology")
	}
	if !filepath.IsAbs(scope.Module) || scope.Module != absScope {
		t.Errorf("scope.Module = %q, want absolute path %q", scope.Module, absScope)
	}

	plan, ok := wf.Topology.Step("plan")
	if !ok {
		t.Fatalf("missing step plan in loaded topology")
	}
	page, ok := plan.GatePage()
	if !ok || !filepath.IsAbs(page.Module) || page.Module != absPlannotator {
		t.Errorf("plan page = %+v (found=%v), want module at the absolute path %q", page, ok, absPlannotator)
	}

	artMethods := wf.Topology.Feedback.Artifacts["report.md"].Methods
	if len(artMethods) != 1 || artMethods[0].Module != absPlannotator {
		t.Errorf("feedback artifact annotate method = %+v, want module %q", artMethods, absPlannotator)
	}

	pinnedScope, ok := wf.Modules["scope"]
	if !ok {
		t.Fatalf("wf.Modules missing step %q: %+v", "scope", wf.Modules)
	}
	if pinnedScope.Ref != absScope || pinnedScope.Digest != wantScopeDigest {
		t.Errorf("wf.Modules[scope] = %+v, want {Ref:%q Digest:%q}", pinnedScope, absScope, wantScopeDigest)
	}
	if _, pinnedAnnotate, ok := findPinnedByRef(wf.Modules, absPlannotator); !ok || pinnedAnnotate.Digest != wantPlannotatorDigest {
		t.Errorf("wf.Modules missing pinned plannotator %q with digest %q: %+v", absPlannotator, wantPlannotatorDigest, wf.Modules)
	}

	// Verify SQLite.CreateRun stores combined digest and per-step refs/digests in loom.run.start.
	store := openTestSQLite(t)
	r := NewRun(NewRunID(), wf.Dir, wf.Digest, wf.Topology, []byte(`{"question":"q"}`))
	r.Modules = wf.Modules
	if err := store.CreateRun(r); err != nil {
		t.Fatalf("CreateRun failed: %v", err)
	}

	stored, found, err := store.Get(r.ID)
	if err != nil || !found {
		t.Fatalf("Get(%s): found=%v err=%v", r.ID, found, err)
	}
	if stored.ModuleDigest != wf.Digest {
		t.Errorf("stored ModuleDigest = %q, want %q", stored.ModuleDigest, wf.Digest)
	}

	start := runStartEntry(t, store, r.ID)
	var attrs struct {
		ModuleDigest string `json:"module_digest"`
	}
	if err := json.Unmarshal(start.Attrs, &attrs); err != nil {
		t.Fatalf("unmarshal start attrs: %v", err)
	}
	if attrs.ModuleDigest != wf.Digest {
		t.Errorf("loom.run.start attrs.module_digest = %q, want %q", attrs.ModuleDigest, wf.Digest)
	}

	var body struct {
		Modules map[string]PinnedModule `json:"modules"`
	}
	if err := json.Unmarshal(start.Body, &body); err != nil {
		t.Fatalf("unmarshal start body: %v", err)
	}
	if got := body.Modules["scope"]; got.Ref != absScope || got.Digest != wantScopeDigest {
		t.Errorf("loom.run.start body.modules[scope] = %+v, want {Ref:%q Digest:%q}", got, absScope, wantScopeDigest)
	}
	if _, got, ok := findPinnedByRef(body.Modules, absPlannotator); !ok || got.Digest != wantPlannotatorDigest {
		t.Errorf("loom.run.start body.modules missing plannotator %q with digest %q: %+v", absPlannotator, wantPlannotatorDigest, body.Modules)
	}
}

// Scenario: A missing local module or missing dagger-module.toml is refused.
func TestLoadWorkflowRefusesMissingLocalModule(t *testing.T) {
	cases := []struct {
		name      string
		manifest  string
		setup     func(t *testing.T, wfDir string)
		wantParts []string
	}{
		{
			name: "missing_agent_dir",
			manifest: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"steps": {
					"scope": {"kind": "agent", "module": "./modules/missing", "on": {"done": "deliver"}}
				}
			}`,
			wantParts: []string{"scope", "modules/missing"},
		},
		{
			name: "agent_dir_missing_dagger_module_toml",
			manifest: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"steps": {
					"scope": {"kind": "agent", "module": "./modules/no-toml", "on": {"done": "deliver"}}
				}
			}`,
			setup: func(t *testing.T, wfDir string) {
				writeFile(t, filepath.Join(wfDir, "modules", "no-toml", "src", "main.py"), "pass\n")
			},
			wantParts: []string{"scope", "no-toml"},
		},
		{
			name: "missing_gate_page_module",
			manifest: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"steps": {
					"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "plan"}},
					"plan": {
						"kind": "gate",
						"answers": ["approve", "revise"],
						"gate_kind": "review",
				"shows": ["plan.md"],
				"page": {"module": "./modules/missing-page", "results": {"approve": "approve", "feedback": "revise"}},
						"on": {"approve": "deliver", "revise": "abandon"}
					}
				}
			}`,
			setup: func(t *testing.T, wfDir string) {
				writeLocalModule(t, filepath.Join(wfDir, "modules", "scope"), "scope", "pass\n")
			},
			wantParts: []string{"plan", "missing-page"},
		},
		{
			name: "gate_page_missing_dagger_module_toml",
			manifest: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"steps": {
					"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "plan"}},
					"plan": {
						"kind": "gate",
						"answers": ["approve", "revise"],
						"gate_kind": "review",
				"shows": ["plan.md"],
				"page": {"module": "./modules/no-toml", "results": {"approve": "approve", "feedback": "revise"}},
						"on": {"approve": "deliver", "revise": "abandon"}
					}
				}
			}`,
			setup: func(t *testing.T, wfDir string) {
				writeLocalModule(t, filepath.Join(wfDir, "modules", "scope"), "scope", "pass\n")
				writeFile(t, filepath.Join(wfDir, "modules", "no-toml", "src", "main.py"), "pass\n")
			},
			wantParts: []string{"plan", "no-toml"},
		},
		{
			name: "missing_feedback_annotate_module",
			manifest: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"feedback": {
					"artifacts": {
						"report.md": {
							"methods": [{"kind": "annotate", "module": "./modules/missing-review"}]
						}
					}
				},
				"steps": {
					"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}}
				}
			}`,
			setup: func(t *testing.T, wfDir string) {
				writeLocalModule(t, filepath.Join(wfDir, "modules", "scope"), "scope", "pass\n")
			},
			wantParts: []string{"report.md", "missing-review"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wfDir := t.TempDir()
			if tc.setup != nil {
				tc.setup(t, wfDir)
			}
			writeFile(t, filepath.Join(wfDir, "workflow.json"), manifesttest.Declare(tc.manifest, nil))

			wf, err := LoadWorkflow(wfDir)
			if err == nil {
				t.Fatalf("LoadWorkflow accepted missing/invalid local module: %+v", wf)
			}
			for _, part := range tc.wantParts {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("error %q does not name %q", err, part)
				}
			}
			if wf.Digest != "" || wf.Topology.Name != "" || len(wf.Modules) != 0 {
				t.Errorf("returned non-zero LoadedWorkflow on error: %+v", wf)
			}
		})
	}
}

// Scenario: A remote Git reference with an explicit version ref is accepted.
func TestLoadWorkflowAcceptsPinnedRemoteGitRef(t *testing.T) {
	const remoteStep = "github.com/acme/loom-steps/scoper@v1.0.0"
	const remoteStepNext = "github.com/acme/loom-steps/scoper@v1.0.1"
	const remoteAnnotate = "github.com/acme/loom-pages/plannotator@v2.1.0"

	makeManifest := func(stepRef string) string {
		return `{
			"schema": "loom.workflow/v1",
			"name": "remote-toy",
			"entry": "scoper",
			"steps": {
				"scoper": {
					"kind": "agent",
					"module": "` + stepRef + `",
					"on": {"done": "plan"}
				},
				"plan": {
					"kind": "gate",
					"answers": ["approve", "revise"],
					"gate_kind": "review",
				"shows": ["plan.md"],
				"page": {"module": "` + remoteAnnotate + `", "results": {"approve": "approve", "feedback": "revise"}},
					"on": {"approve": "deliver", "revise": "abandon"}
				}
			}
		}`
	}

	wfDir := t.TempDir()
	writeFile(t, filepath.Join(wfDir, "workflow.json"), manifesttest.Declare(makeManifest(remoteStep), nil))

	wf, err := LoadWorkflow(wfDir)
	if err != nil {
		t.Fatalf("LoadWorkflow refused pinned remote Git ref: %v", err)
	}
	assertHexSHA256(t, wf.Digest)

	scoper, ok := wf.Topology.Step("scoper")
	if !ok || scoper.Module != remoteStep {
		t.Errorf("scoper.Module = %q (found=%v), want %q", scoper.Module, ok, remoteStep)
	}
	plan, ok := wf.Topology.Step("plan")
	if !ok {
		t.Fatalf("missing step plan in loaded topology")
	}
	if page, ok := plan.GatePage(); !ok || page.Module != remoteAnnotate {
		t.Errorf("plan page = %+v (found=%v), want module %q", page, ok, remoteAnnotate)
	}
	if got := wf.Modules["scoper"]; got.Ref != remoteStep {
		t.Errorf("wf.Modules[scoper] = %+v, want Ref %q", got, remoteStep)
	}
	if _, got, ok := findPinnedByRef(wf.Modules, remoteAnnotate); !ok {
		t.Errorf("wf.Modules missing remote annotate ref %q: %+v", remoteAnnotate, wf.Modules)
	} else if got.Digest != "" {
		t.Errorf("remote annotate module has unexpected local digest %q", got.Digest)
	}

	// Recording the run puts the pinned remote reference into loom.run.start.
	store := openTestSQLite(t)
	r := NewRun(NewRunID(), wf.Dir, wf.Digest, wf.Topology, []byte(`{"question":"q"}`))
	r.Modules = wf.Modules
	if err := store.CreateRun(r); err != nil {
		t.Fatalf("CreateRun failed: %v", err)
	}
	start := runStartEntry(t, store, r.ID)
	var body struct {
		Modules map[string]PinnedModule `json:"modules"`
	}
	if err := json.Unmarshal(start.Body, &body); err != nil {
		t.Fatalf("unmarshal start body: %v", err)
	}
	if got := body.Modules["scoper"]; got.Ref != remoteStep {
		t.Errorf("loom.run.start body.modules[scoper] = %+v, want Ref %q", got, remoteStep)
	}

	// Changing the pinned remote version ref changes module_digest.
	writeFile(t, filepath.Join(wfDir, "workflow.json"), manifesttest.Declare(makeManifest(remoteStepNext), nil))
	wfNext, err := LoadWorkflow(wfDir)
	if err != nil {
		t.Fatalf("LoadWorkflow failed after ref bump: %v", err)
	}
	if wfNext.Digest == wf.Digest {
		t.Errorf("changing remote ref from %s to %s did not change module_digest (%s)", remoteStep, remoteStepNext, wf.Digest)
	}
}

// Scenario: An unpinned remote reference or OCI reference is refused.
func TestLoadWorkflowRefusesUnpinnedRemoteAndOCIRefs(t *testing.T) {
	cases := []struct {
		name      string
		manifest  string
		setup     func(t *testing.T, wfDir string)
		wantParts []string
	}{
		{
			name: "unpinned_github_agent",
			manifest: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scoper",
				"steps": {
					"scoper": {"kind": "agent", "module": "github.com/acme/loom-steps/scoper", "on": {"done": "deliver"}}
				}
			}`,
			wantParts: []string{"scoper", "github.com/acme/loom-steps/scoper"},
		},
		{
			name: "empty_at_ref_agent",
			manifest: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scoper",
				"steps": {
					"scoper": {"kind": "agent", "module": "github.com/acme/loom-steps/scoper@", "on": {"done": "deliver"}}
				}
			}`,
			wantParts: []string{"scoper", "github.com/acme/loom-steps/scoper@"},
		},
		{
			name: "oci_scheme_agent",
			manifest: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scoper",
				"steps": {
					"scoper": {"kind": "agent", "module": "oci://ghcr.io/acme/scoper:v1", "on": {"done": "deliver"}}
				}
			}`,
			wantParts: []string{"scoper", "oci://ghcr.io/acme/scoper:v1"},
		},
		{
			name: "unpinned_https_agent",
			manifest: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scoper",
				"steps": {
					"scoper": {"kind": "agent", "module": "https://github.com/acme/loom-steps/scoper", "on": {"done": "deliver"}}
				}
			}`,
			wantParts: []string{"scoper", "https://github.com/acme/loom-steps/scoper"},
		},
		{
			name: "unpinned_gate_page",
			manifest: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"steps": {
					"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "plan"}},
					"plan": {
						"kind": "gate",
						"answers": ["approve", "revise"],
						"gate_kind": "review",
				"shows": ["plan.md"],
				"page": {"module": "github.com/acme/loom-pages/plannotator", "results": {"approve": "approve", "feedback": "revise"}},
						"on": {"approve": "deliver", "revise": "abandon"}
					}
				}
			}`,
			setup: func(t *testing.T, wfDir string) {
				writeLocalModule(t, filepath.Join(wfDir, "modules", "scope"), "scope", "pass\n")
			},
			wantParts: []string{"plan", "github.com/acme/loom-pages/plannotator"},
		},
		{
			name: "oci_gate_page",
			manifest: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"steps": {
					"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "plan"}},
					"plan": {
						"kind": "gate",
						"answers": ["approve", "revise"],
						"gate_kind": "review",
				"shows": ["plan.md"],
				"page": {"module": "oci://ghcr.io/acme/plannotator:v1", "results": {"approve": "approve", "feedback": "revise"}},
						"on": {"approve": "deliver", "revise": "abandon"}
					}
				}
			}`,
			setup: func(t *testing.T, wfDir string) {
				writeLocalModule(t, filepath.Join(wfDir, "modules", "scope"), "scope", "pass\n")
			},
			wantParts: []string{"plan", "oci://ghcr.io/acme/plannotator:v1"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wfDir := t.TempDir()
			if tc.setup != nil {
				tc.setup(t, wfDir)
			}
			writeFile(t, filepath.Join(wfDir, "workflow.json"), manifesttest.Declare(tc.manifest, nil))

			wf, err := LoadWorkflow(wfDir)
			if err == nil {
				t.Fatalf("LoadWorkflow accepted invalid remote/OCI ref: %+v", wf)
			}
			for _, part := range tc.wantParts {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("error %q does not name %q", err, part)
				}
			}
			if wf.Digest != "" || wf.Topology.Name != "" || len(wf.Modules) != 0 {
				t.Errorf("returned non-zero LoadedWorkflow on error: %+v", wf)
			}
		})
	}
}

// Scenario: Editing a referenced local module changes module_digest.
func TestLoadWorkflowEditingLocalModuleChangesDigest(t *testing.T) {
	root := t.TempDir()
	wfDir := filepath.Join(root, "workflows", "sample")
	scopeDir := filepath.Join(wfDir, "modules", "scope")
	plannotatorDir := filepath.Join(root, "modules", "plannotator")

	writeLocalModule(t, scopeDir, "scope", "def run(): return 'v1'\n")
	writeLocalModule(t, plannotatorDir, "plannotator", "def annotate(): return 'p1'\n")

	manifest := `{
		"schema": "loom.workflow/v1",
		"name": "sample",
		"entry": "scope",
		"steps": {
			"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "plan"}},
			"plan": {
				"kind": "gate",
				"answers": ["approve", "revise"],
				"gate_kind": "review",
				"shows": ["plan.md"],
				"page": {"module": "../../modules/plannotator", "results": {"approve": "approve", "feedback": "revise"}},
				"on": {"approve": "deliver", "revise": "abandon"}
			}
		}
	}`
	writeFile(t, filepath.Join(wfDir, "workflow.json"), manifesttest.Declare(manifest, nil))

	wf1, err := LoadWorkflow(wfDir)
	if err != nil {
		t.Fatalf("first LoadWorkflow failed: %v", err)
	}
	wf2, err := LoadWorkflow(wfDir)
	if err != nil {
		t.Fatalf("second LoadWorkflow failed: %v", err)
	}
	if wf1.Digest != wf2.Digest {
		t.Fatalf("digest is not deterministic: %s vs %s", wf1.Digest, wf2.Digest)
	}

	// Generated files inside a local module are ignored, matching DirDigest.
	writeFile(t, filepath.Join(scopeDir, "sdk", "generated.py"), "x = 1\n")
	writeFile(t, filepath.Join(scopeDir, "src", "__pycache__", "main.pyc"), "bytecode")
	wfGen, err := LoadWorkflow(wfDir)
	if err != nil {
		t.Fatalf("LoadWorkflow after generated files failed: %v", err)
	}
	if wfGen.Digest != wf1.Digest {
		t.Errorf("generated files changed module_digest: %s -> %s", wf1.Digest, wfGen.Digest)
	}

	// Editing a source file inside a local step module changes module_digest and the step digest.
	writeFile(t, filepath.Join(scopeDir, "src", "main.py"), "def run(): return 'v2'\n")
	wf3, err := LoadWorkflow(wfDir)
	if err != nil {
		t.Fatalf("LoadWorkflow after scope edit failed: %v", err)
	}
	if wf3.Digest == wf1.Digest {
		t.Errorf("editing local step module did not change module_digest (%s)", wf1.Digest)
	}
	if wf3.Modules["scope"].Digest == wf1.Modules["scope"].Digest {
		t.Errorf("editing local step module did not change step digest (%s)", wf1.Modules["scope"].Digest)
	}

	// Editing a referenced local page module also changes module_digest.
	writeFile(t, filepath.Join(plannotatorDir, "src", "main.py"), "def annotate(): return 'p2'\n")
	wf4, err := LoadWorkflow(wfDir)
	if err != nil {
		t.Fatalf("LoadWorkflow after plannotator edit failed: %v", err)
	}
	if wf4.Digest == wf3.Digest {
		t.Errorf("editing referenced annotate module did not change module_digest (%s)", wf3.Digest)
	}

	// Editing workflow.json also changes module_digest.
	editedManifest := strings.Replace(manifest, `"name": "sample"`, `"name": "sample-v2"`, 1)
	writeFile(t, filepath.Join(wfDir, "workflow.json"), manifesttest.Declare(editedManifest, nil))
	wf5, err := LoadWorkflow(wfDir)
	if err != nil {
		t.Fatalf("LoadWorkflow after workflow.json edit failed: %v", err)
	}
	if wf5.Digest == wf4.Digest {
		t.Errorf("editing workflow.json did not change module_digest (%s)", wf4.Digest)
	}
}

// Design C3: editing modules/role referenced by a local Python module's
// pyproject.toml changes module_digest, while unrelated modules do not.
func TestLoadWorkflowEditingReferencedRoleModuleChangesDigest(t *testing.T) {
	root := t.TempDir()
	wfDir := filepath.Join(root, "workflows", "sample")
	scopeDir := filepath.Join(wfDir, "modules", "scope")
	roleDir := filepath.Join(root, "modules", "role")
	unrelatedDir := filepath.Join(root, "modules", "unrelated")

	writeLocalModule(t, scopeDir, "scope", "def run(): return 'v1'\n")
	writeFile(t, filepath.Join(scopeDir, "pyproject.toml"), `[project]
name = "scope"
version = "0.1.0"
dependencies = ["loom-role"]

[tool.uv.sources]
loom-role = { path = "../../../../modules/role" }
`)
	writeFile(t, filepath.Join(roleDir, "src", "loom_role", "role.py"), "ROLE = 'v1'\n")
	writeFile(t, filepath.Join(unrelatedDir, "src", "main.py"), "OTHER = 'v1'\n")

	manifest := `{
		"schema": "loom.workflow/v1",
		"name": "sample",
		"entry": "scope",
		"steps": {
			"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}}
		}
	}`
	writeFile(t, filepath.Join(wfDir, "workflow.json"), manifesttest.Declare(manifest, nil))

	wf1, err := LoadWorkflow(wfDir)
	if err != nil {
		t.Fatalf("LoadWorkflow failed: %v", err)
	}

	// Changing an unreferenced sibling directory does not change module_digest.
	writeFile(t, filepath.Join(unrelatedDir, "src", "main.py"), "OTHER = 'v2'\n")
	wfUnrelated, err := LoadWorkflow(wfDir)
	if err != nil {
		t.Fatalf("LoadWorkflow after unrelated edit failed: %v", err)
	}
	if wfUnrelated.Digest != wf1.Digest {
		t.Errorf("editing unreferenced directory changed module_digest: %s -> %s", wf1.Digest, wfUnrelated.Digest)
	}

	// Changing the referenced modules/role library changes module_digest.
	writeFile(t, filepath.Join(roleDir, "src", "loom_role", "role.py"), "ROLE = 'v2'\n")
	wf2, err := LoadWorkflow(wfDir)
	if err != nil {
		t.Fatalf("LoadWorkflow after role edit failed: %v", err)
	}
	if wf2.Digest == wf1.Digest {
		t.Errorf("editing referenced modules/role did not change module_digest (%s)", wf1.Digest)
	}
}

func TestLoadWorkflowRefusesMissingOrInvalidManifest(t *testing.T) {
	t.Run("missing_workflow_json", func(t *testing.T) {
		wfDir := t.TempDir()
		_, err := LoadWorkflow(wfDir)
		if err == nil {
			t.Fatal("LoadWorkflow accepted folder with no workflow.json")
		}
		if !strings.Contains(err.Error(), "workflow.json") {
			t.Errorf("error %q does not name workflow.json", err)
		}
	})

	t.Run("invalid_manifest_graph", func(t *testing.T) {
		wfDir := t.TempDir()
		writeLocalModule(t, filepath.Join(wfDir, "modules", "scope"), "scope", "pass\n")
		writeFile(t, filepath.Join(wfDir, "workflow.json"), `{
			"schema": "loom.workflow/v1",
			"name": "toy",
			"entry": "scope",
			"steps": {
				"scope": {"kind": "agent", "module": "./modules/scope", "takes": [], "gives": [], "on": {"done": "ghost"}}
			}
		}`)
		_, err := LoadWorkflow(wfDir)
		if err == nil {
			t.Fatal("LoadWorkflow accepted manifest with dangling target ghost")
		}
		if !strings.Contains(err.Error(), "ghost") {
			t.Errorf("error %q does not name dangling target ghost", err)
		}
	})
}

// Seam: SQLite.CreateRun records per-step pinned modules in loom.run.start.
func TestCreateRunRecordsPinnedModulesInRunStart(t *testing.T) {
	top, err := parseManifest([]byte(`{
		"schema": "loom.workflow/v1",
		"name": "toy",
		"entry": "scope",
		"steps": {
			"scope": {"kind": "agent", "module": "/abs/workflows/toy/modules/scope", "on": {"done": "write"}},
			"write": {"kind": "agent", "module": "github.com/acme/loom-steps/writer@v1.0.0", "on": {"done": "deliver"}}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}

	store := openTestSQLite(t)
	r := NewRun(NewRunID(), "/abs/workflows/toy", strings.Repeat("a", 64), top, []byte(`{"question":"why?"}`))
	r.Modules = map[string]PinnedModule{
		"scope": {Ref: "/abs/workflows/toy/modules/scope", Digest: strings.Repeat("b", 64)},
		"write": {Ref: "github.com/acme/loom-steps/writer@v1.0.0"},
	}
	if err := store.CreateRun(r); err != nil {
		t.Fatalf("CreateRun failed: %v", err)
	}

	start := runStartEntry(t, store, r.ID)
	var rawBody map[string]json.RawMessage
	if err := json.Unmarshal(start.Body, &rawBody); err != nil {
		t.Fatal(err)
	}
	rawModules, ok := rawBody["modules"]
	if !ok {
		t.Fatalf("loom.run.start body has no \"modules\" key: %s", start.Body)
	}
	var got map[string]PinnedModule
	if err := json.Unmarshal(rawModules, &got); err != nil {
		t.Fatalf("unmarshal modules: %v", err)
	}
	if got["scope"] != r.Modules["scope"] {
		t.Errorf("recorded modules[scope] = %+v, want %+v", got["scope"], r.Modules["scope"])
	}
	if got["write"] != r.Modules["write"] {
		t.Errorf("recorded modules[write] = %+v, want %+v", got["write"], r.Modules["write"])
	}
}

// Guard: a run with no pinned modules omits "modules" from loom.run.start.
func TestCreateRunOmitsModulesWhenEmpty(t *testing.T) {
	top := topology(t, toy)
	store := openTestSQLite(t)
	r := NewRun(NewRunID(), "/abs/modules/toy", strings.Repeat("c", 64), top, []byte(`{"question":"why?"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatalf("CreateRun failed: %v", err)
	}

	start := runStartEntry(t, store, r.ID)
	var rawBody map[string]json.RawMessage
	if err := json.Unmarshal(start.Body, &rawBody); err != nil {
		t.Fatal(err)
	}
	if _, hasModules := rawBody["modules"]; hasModules {
		t.Errorf("run start body unexpectedly has \"modules\": %s", start.Body)
	}
}

func TestIsRemoteModuleRef(t *testing.T) {
	localRefs := []string{
		"./modules/scope",
		"../../modules/plannotator",
		"/abs/path/to/scope",
	}
	for _, ref := range localRefs {
		if IsRemoteModuleRef(ref) {
			t.Errorf("IsRemoteModuleRef(%q) = true, want false", ref)
		}
	}

	remoteRefs := []string{
		"github.com/acme/loom-steps/scoper@v1.0.0",
		"gitlab.com/org/repo@deadbeef",
		"https://github.com/acme/loom-steps/scoper@v1.0.0",
	}
	for _, ref := range remoteRefs {
		if !IsRemoteModuleRef(ref) {
			t.Errorf("IsRemoteModuleRef(%q) = false, want true", ref)
		}
	}
}
