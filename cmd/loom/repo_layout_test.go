package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The tests of the requirement "Every workflow of the repo is a workflow
// folder" (change migrate-workflows-to-manifests, slice S5). They read the
// folders of the repo and call no Dagger.

// repoFolders returns the names of the folders in a folder of the repo, by
// name sorted.
func repoFolders(t *testing.T, rel string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join("../..", rel))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	return names
}

// The workflow folders of the repo, by name sorted.
var repoWorkflows = []string{"advisories", "cve", "deep-research", "fix-bug", "recall", "stub", "stub-files", "stub-item", "stub-list", "tender"}

// Scenario: Every workflow folder passes loom check. sh scripts/check.sh runs
// loom check on each folder under workflows/, so the folders under
// workflows/ are these workflows, and loom check passes on each.
// Guard: the five migrated workflows and the stub are workflow folders since
// slices S1 to S4.
func TestEveryWorkflowOfTheRepoIsAWorkflowFolderThatPassesLoomCheck(t *testing.T) {
	if got := repoFolders(t, "workflows"); !slices.Equal(got, repoWorkflows) {
		t.Errorf("workflows/ holds the folders %v, want %v", got, repoWorkflows)
	}
	home := t.TempDir()
	t.Setenv("LOOM_HOME", home)
	for _, name := range repoWorkflows {
		if _, err := runCheck(t, filepath.Join("../../workflows", name)); err != nil {
			t.Errorf("loom check workflows/%s: %v", name, err)
		}
	}
	assertNoStateCreated(t, home)
}

// Scenario: The root modules folder holds only shared modules: code, code-fetch, code-build, code-check, tools,
// snapshot, plannotator and role.
func TestRootModulesFolderHoldsOnlySharedModules(t *testing.T) {
	want := []string{"code", "code-build", "code-check", "code-fetch", "plannotator", "role", "snapshot", "tools"}
	if got := repoFolders(t, "modules"); !slices.Equal(got, want) {
		t.Errorf("modules/ holds the folders %v, want only the shared modules %v", got, want)
	}
}

// Scenario: The root modules folder holds only shared modules. The one module
// there that is an agent step is code-build, which every workflow that works
// on code can name.
func TestOnlyASharedAgentStepIsARootModule(t *testing.T) {
	root, err := filepath.Abs("../../modules")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range repoWorkflows {
		wf, err := kernel.LoadWorkflow(filepath.Join("../../workflows", name))
		if err != nil {
			t.Fatalf("workflows/%s: %v", name, err)
		}
		for _, s := range wf.Topology.Steps {
			if s.Kind != kernel.KindAgent {
				continue
			}
			if rel, err := filepath.Rel(root, s.Module); err == nil && !strings.HasPrefix(rel, "..") && rel != "code-build" {
				t.Errorf("the step %s of workflows/%s runs the module %s, which is in the root modules folder", s.ID, name, s.Module)
			}
		}
	}
}

// Done when: modules/stub is gone, with its scope in dagger.toml.
func TestStubModuleIsGoneWithItsScope(t *testing.T) {
	if _, err := os.Stat("../../modules/stub"); !os.IsNotExist(err) {
		t.Errorf("modules/stub still exists (stat error %v), want it gone", err)
	}
	toml, err := os.ReadFile("../../dagger.toml")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(toml), `"modules/stub"`) {
		t.Errorf("dagger.toml still names the scope modules/stub")
	}
}

// Requirement: the test helper modules stand under test/modules. Each is a
// Dagger module with its scope in dagger.toml, so that dagger generate -y
// writes its code and the integration tests can call it.
func TestTestHelperModulesStandUnderTestModules(t *testing.T) {
	toml, err := os.ReadFile("../../dagger.toml")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"stub-page", "read-snapshot", "probe"} {
		folder := "test/modules/" + name
		if info, err := os.Stat(filepath.Join("../..", folder, "dagger-module.toml")); err != nil || info.IsDir() {
			t.Errorf("%s holds no dagger-module.toml (stat error %v)", folder, err)
		}
		if !strings.Contains(string(toml), `[sdks.python.scopes."`+folder+`"]`) {
			t.Errorf("dagger.toml names no scope %s", folder)
		}
	}
}

// Requirement: loom start accepts only workflow folders, and loom reads no
// LOOM_MODULES. The usage that loom prints names neither LOOM_MODULES nor a
// legacy module.
func TestUsageNamesNoLoomModulesAndNoLegacyModule(t *testing.T) {
	t.Setenv("LOOM_HOME", t.TempDir())
	usage := loom(t, "help")
	for _, word := range []string{"LOOM_MODULES", "legacy"} {
		if strings.Contains(usage, word) {
			t.Errorf("the usage names %q:\n%s", word, usage)
		}
	}
	mustContain(t, "the usage", usage, "workflow.json", "LOOM_WORKFLOWS")
}
