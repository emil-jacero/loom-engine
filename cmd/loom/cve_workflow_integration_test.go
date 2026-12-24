//go:build integration

package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// These tests start a run of the workflow folder workflows/cve, as loom start
// does on a local machine (change migrate-workflows-to-manifests, slice S2).
// They never serve it, as in feedback_fields_integration_test.go, so no step
// is launched and no model is called. The launch of the step rate on the
// local Dagger engine is tested in internal/kernel/cve_integration_test.go.
//
// The helpers workflowFoldersEnv, mustBeOneStepManifest and
// mustBeGoneWithItsScope serve the tender tests too.

// tokens splits a line into its words, so that a single token is found as
// a value and not as a part of a word.
func tokens(line string) []string {
	return regexp.MustCompile(`[A-Za-z0-9_.-]+`).FindAllString(line, -1)
}

// cveQuestion is a question of the form that the CVE workflow takes: one
// JSON object with the id, the title and the text of one CVE.
const cveQuestion = `{"id": "CVE-2026-1234", "title": "libexample: heap overflow in the parser of headers", "text": "A flaw was found in libexample. A crafted header can overflow a buffer on the heap of the parser."}`

// repoRoot returns the root of the repo, which holds workflows/ and modules/.
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// workflowFoldersEnv points loom at the workflow folders of the repo, so
// that a short name resolves to a folder under workflows/. The current
// folder is the root of the repo, so that a path such as workflows/cve
// resolves as a person at the root types it.
func workflowFoldersEnv(t *testing.T) {
	t.Helper()
	root := repoRoot(t)
	t.Chdir(root)
	t.Setenv("LOOM_HOME", t.TempDir())
	t.Setenv("LOOM_WORKFLOWS", filepath.Join(root, "workflows"))
	t.Setenv("LOOM_DAGGER", "dagger")
	onTestEngine(t)
	t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
}

// oneStepManifest is the part of workflow.json that the requirements of the
// cve and tender workflows name.
type oneStepManifest struct {
	Schema string `json:"schema"`
	Name   string `json:"name"`
	Entry  string `json:"entry"`
	Steps  map[string]struct {
		Kind   string            `json:"kind"`
		Module string            `json:"module"`
		On     map[string]string `json:"on"`
	} `json:"steps"`
	Memory map[string]struct {
		Description string `json:"description"`
	} `json:"memory"`
}

// mustBeOneStepManifest checks that workflows/<folder>/workflow.json is a
// loom.workflow/v1 manifest with the name, whose entry is the one agent step
// on ./modules/<step> that goes on done to deliver, with no gate, and that
// declares the one memory recall with a description.
func mustBeOneStepManifest(t *testing.T, folder, name, step string) {
	t.Helper()
	path := filepath.Join(repoRoot(t), "workflows", folder, "workflow.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the workflow folder workflows/%s has no manifest: %v", folder, err)
	}
	var m oneStepManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("workflows/%s/workflow.json is no JSON object: %v", folder, err)
	}
	if m.Schema != "loom.workflow/v1" || m.Name != name || m.Entry != step {
		t.Errorf("the manifest has schema %q, name %q and entry %q, want loom.workflow/v1, %s and %s", m.Schema, m.Name, m.Entry, name, step)
	}
	ids := slices.Sorted(maps.Keys(m.Steps))
	if !slices.Equal(ids, []string{step}) {
		t.Fatalf("the manifest has the steps %v, want the one step %s and no gate", ids, step)
	}
	s := m.Steps[step]
	if s.Kind != "agent" || s.Module != "./modules/"+step {
		t.Errorf("the step %s has kind %q and module %q, want agent and ./modules/%s", step, s.Kind, s.Module, step)
	}
	if want := map[string]string{"done": "deliver"}; !maps.Equal(s.On, want) {
		t.Errorf("the step %s goes on %v, want %v", step, s.On, want)
	}
	recall, ok := m.Memory["recall"]
	if !ok || len(m.Memory) != 1 {
		t.Fatalf("the manifest declares the memory %v, want the one memory recall", m.Memory)
	}
	if strings.TrimSpace(recall.Description) == "" {
		t.Errorf("the memory recall has no description")
	}
}

// mustBeGoneWithItsScope checks that modules/<name> is gone, and that
// dagger.toml names no scope for it.
func mustBeGoneWithItsScope(t *testing.T, name string) {
	t.Helper()
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "modules", name)); !os.IsNotExist(err) {
		t.Errorf("modules/%s still exists (stat error %v), want it gone", name, err)
	}
	toml, err := os.ReadFile(filepath.Join(root, "dagger.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(toml), `"modules/`+name+`"`) {
		t.Errorf("dagger.toml still names the scope modules/%s", name)
	}
}

// statusLineOf returns the line of loom status that lists the run.
func statusLineOf(t *testing.T, id string) string {
	t.Helper()
	status := loom(t, "status")
	var line string
	for l := range strings.SplitSeq(status, "\n") {
		if strings.HasPrefix(l, id) {
			line = l
		}
	}
	if line == "" {
		t.Fatalf("loom status does not list the run %s:\n%s", id, status)
	}
	return line
}

// fieldValues returns the values that loom feedback fields lists for the
// field under the artifact. It fails the test when the output names no such
// artifact or no such field under it.
func fieldValues(t *testing.T, got, artifact, field string) []string {
	t.Helper()
	art := strings.Index(got, artifact)
	if art < 0 {
		t.Fatalf("loom feedback fields does not name %s:\n%s", artifact, got)
	}
	under := got[art+len(artifact):]
	// The lines under the artifact end where the next artifact starts.
	if n := strings.Index(under, "\nartifact "); n >= 0 {
		under = under[:n]
	}
	for l := range strings.SplitSeq(under, "\n") {
		w := tokens(l)
		if at := slices.Index(w, field); at >= 0 {
			values := slices.Clone(w[at+1:])
			slices.Sort(values)
			return values
		}
	}
	t.Fatalf("loom feedback fields names no field %s under %s:\n%s", field, artifact, got)
	return nil
}

// startCVERun starts a run of the CVE workflow, named as workflow, and
// returns its id. It fails the test when loom start prints no run id.
func startCVERun(t *testing.T, workflow string, args ...string) string {
	t.Helper()
	id := startRun(t, append(append([]string{workflow}, args...), cveQuestion)...)
	if !strings.HasPrefix(id, "r-") {
		t.Fatalf("loom start of %s printed no run id: %q", workflow, id)
	}
	return id
}

// Done when: loom check cve passes.
// Requirement: The CVE workflow declares one step, its rating and its memory.
func TestCVEWorkflowPassesLoomCheck(t *testing.T) {
	// Scenario: A run of the CVE workflow starts
	// Fails when: loom check refuses workflows/cve, whose manifest says
	// memory.
	// Guard: loom check cve passes before and after the rename.
	workflowFoldersEnv(t)
	t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))
	out, err := runCheck(t, "cve")
	if err != nil {
		t.Fatalf("loom check cve failed: %v", err)
	}
	if !slices.Contains(tokens(out), "cve-severity") {
		t.Errorf("loom check cve does not name the workflow cve-severity: %q", out)
	}
}

// Requirement: The CVE workflow declares one step, its rating and its memory.
// workflows/cve/workflow.json is a loom.workflow/v1 manifest named
// cve-severity, with the entry rate, one agent step rate on ./modules/rate
// that goes on done to deliver, no gate, and the memory recall with a
// description.
func TestCVEWorkflowManifestDeclaresOneStepAndTheMemoryRecall(t *testing.T) {
	// Scenario: A run binds the memory recall
	// Fails when: workflows/cve/workflow.json declares no memory recall
	// with a description under the key memory.
	mustBeOneStepManifest(t, "cve", "cve-severity", "rate")
}

// Scenario: A run of the CVE workflow starts.
// Done when: on a local engine, loom start cve and loom start workflows/cve
// each create a run, and loom status shows it with the workflow cve-severity.
func TestCVEWorkflowRunStarts(t *testing.T) {
	// Scenario: A run of the CVE workflow starts
	// Fails when: loom start cve or loom start workflows/cve creates no run
	// of cve-severity.
	// Guard: the run starts before and after the rename.
	for _, workflow := range []string{"cve", "workflows/cve"} {
		t.Run(strings.ReplaceAll(workflow, "/", "_"), func(t *testing.T) {
			workflowFoldersEnv(t)
			id := startCVERun(t, workflow)
			line := statusLineOf(t, id)
			if !slices.Contains(tokens(line), "cve-severity") {
				t.Errorf("loom status does not show the run %s with the workflow cve-severity: %q", id, line)
			}
		})
	}
}

// Scenario: The field of the severity is listed.
// Done when: loom feedback fields lists the field severity of rating.json
// with its four values.
func TestCVEWorkflowFieldOfTheSeverityIsListed(t *testing.T) {
	// Scenario: The field of the severity is listed
	// Fails when: loom feedback fields of a run of cve does not list the
	// four values of severity.
	// Guard: the field is listed before and after the rename.
	workflowFoldersEnv(t)
	id := startCVERun(t, "cve")
	got := loom(t, "feedback", "fields", id)
	values := fieldValues(t, got, "rating.json", "severity")
	if want := []string{"critical", "important", "low", "moderate"}; !slices.Equal(values, want) {
		t.Errorf("the field severity has the values %v, want %v:\n%s", values, want, got)
	}
}

// The project artifact team-lessons has one revision by a person, which
// counts, so the run binds revision 1 with its digest.
func TestCVEWorkflowRunBindsTheMemoryRecall(t *testing.T) {
	// Scenario: A run binds the memory recall
	// Fails when: loom start cve does not take --memory recall=team-lessons,
	// or loom status names no memory recall with revision 1 and its digest.
	workflowFoldersEnv(t)
	byPerson(t, "team-lessons", firstTeamLessons, "The first lessons.")
	id := startCVERun(t, "cve", "--memory", "recall=team-lessons")
	mustNameRevision(t, memoryLine(t, id, "team-lessons"), "1", firstTeamLessonsDigest)
}

// Done when: modules/cve is gone, and dagger.toml names no scope for it.
func TestCVEWorkflowLegacyModuleIsGone(t *testing.T) {
	mustBeGoneWithItsScope(t, "cve")
}
