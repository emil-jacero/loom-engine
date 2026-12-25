package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// revisionsTopology has a step that writes plan.md, a gate that can send the
// run back to it, and a step that writes a report and two sources.
const revisionsTopology = `{
  "schema": "loom.workflow/v1",
  "name": "revisions",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "max_visits": 3, "on": {"done": "plan"}},
    "plan": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "write", "revise": "scope"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

const (
	firstPlan  = "# Plan\n\n1. Why is the sky blue?\n"
	secondPlan = "# Plan\n\n1. Why is the sky blue?\n2. Why is it red at dusk?\n"
	firstWhy   = "The first plan for the question."
	secondWhy  = "The plan was revised after the answer revise at the gate: narrower."
)

// revisionsEnv sets up a workflow folder whose modules answer from files,
// with the stand-in for dagger, a real SQLite file and a real artifact
// folder under LOOM_HOME. Each file is named MODULE.json, or MODULE.N.json
// for the Nth call of the step module MODULE only. It returns the folder of
// the artifacts.
func revisionsEnv(t *testing.T, files map[string]string) string {
	t.Helper()
	_, artifacts := moduleEnv(t, revisionsTopology, files)
	return artifacts
}

// moduleEnv sets up the workflow folder stub with this manifest and these
// files, as revisionsEnv does: MODULE.json is the run.json of the step
// module MODULE, and MODULE.N.json its run.N.json. Each step module that
// the manifest names gets a folder, also one with no file. It returns the
// workflow folder, where keptBundle reads the bundle that the stand-in kept
// for each step module, and the folder of the artifacts.
func moduleEnv(t *testing.T, manifest string, files map[string]string) (workflow, artifacts string) {
	t.Helper()
	root := fakeWorkflowsEnv(t)
	workflow = filepath.Join(root, "stub")
	modules := fakeModules{}
	var m struct {
		Steps map[string]struct {
			Module string `json:"module"`
		} `json:"steps"`
	}
	if err := json.Unmarshal([]byte(manifest), &m); err != nil {
		t.Fatalf("the manifest of the test is no JSON: %v", err)
	}
	for _, s := range m.Steps {
		if s.Module != "" {
			modules[filepath.Base(s.Module)] = map[string]string{}
		}
	}
	for name, content := range files {
		module, rest, _ := strings.Cut(name, ".")
		if modules[module] == nil {
			modules[module] = map[string]string{}
		}
		modules[module]["run."+rest] = content
	}
	writeFakeWorkflow(t, workflow, manifest, modules)
	return workflow, filepath.Join(os.Getenv("LOOM_HOME"), "artifacts")
}

// art is one artifact of an envelope. With noWhy, the envelope holds no
// field why for it. A memory that is not empty is the field memory.
type art struct {
	name, content, why, memory string
	noWhy                      bool
}

func quoted(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// envelope is a done envelope of the stand-in with these artifacts.
func envelope(arts ...art) string {
	var parts []string
	for _, a := range arts {
		p := `{"name": ` + quoted(a.name) + `, "media_type": "text/markdown", "content": ` + quoted(a.content)
		if !a.noWhy {
			p += `, "why": ` + quoted(a.why)
		}
		if a.memory != "" {
			p += `, "memory": ` + quoted(a.memory)
		}
		parts = append(parts, p+"}")
	}
	return `{"outcome": "done", "output": {"angles": []}, "artifacts": [` + strings.Join(parts, ", ") + `]}`
}

func plan(content, why string) string {
	return envelope(art{name: "plan.md", content: content, why: why})
}

// startToGate starts a run and serves it to its gate.
func startToGate(t *testing.T) string {
	t.Helper()
	id := strings.TrimSpace(loom(t, "start", "stub", "why is the sky blue?"))
	loom(t, "serve", "--drain")
	return id
}

// planTwice runs the step scope, sends the run back from the gate, and runs
// scope again, so the run returns plan.md twice: first, then second.
func planTwice(t *testing.T, first, firstWhy, second, secondWhy string) string {
	t.Helper()
	revisionsEnv(t, map[string]string{"scope.1.json": plan(first, firstWhy), "scope.2.json": plan(second, secondWhy)})
	id := startToGate(t)
	loom(t, "answer", id, "revise", "--comment", "narrower")
	loom(t, "serve", "--drain")
	return id
}

// revisionLines returns the lines of loom artifact list that start with a
// revision number. A header line, if the list has one, starts otherwise.
func revisionLines(list string) []string {
	var lines []string
	for line := range strings.SplitSeq(list, "\n") {
		if regexp.MustCompile(`^\s*[0-9]+\s`).MatchString(line) {
			lines = append(lines, line)
		}
	}
	return lines
}

// revisionNumber is the number that a line of the list starts with.
func revisionNumber(line string) string {
	return strings.Fields(line)[0]
}

func listOf(t *testing.T, name string, want int) []string {
	t.Helper()
	list := loom(t, "artifact", "list", name)
	lines := revisionLines(list)
	if len(lines) != want {
		t.Fatalf("loom artifact list %s shows %d revisions, want %d:\n%s", name, len(lines), want, list)
	}
	return lines
}

// A time as the store writes it, in RFC 3339.
var timeOfRevision = regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}`)

// Scenario: A run's own artifact is named by its run.
func TestArtifactOfARunIsNamedByItsRun(t *testing.T) {
	revisionsEnv(t, map[string]string{"scope.json": plan(firstPlan, firstWhy)})
	id := startToGate(t)
	lines := listOf(t, id+"/plan.md", 1)
	if n := revisionNumber(lines[0]); n != "1" {
		t.Errorf("the revision is %s, want 1: %q", n, lines[0])
	}
}

// Scenario: Two runs that write the same name have two artifacts.
func TestArtifactOfTwoRunsWithTheSameNameAreTwoArtifacts(t *testing.T) {
	revisionsEnv(t, map[string]string{"scope.json": plan(firstPlan, firstWhy)})
	one := strings.TrimSpace(loom(t, "start", "stub", "why is the sky blue?"))
	two := strings.TrimSpace(loom(t, "start", "stub", "why is the sea blue?"))
	loom(t, "serve", "--drain")
	for _, c := range []struct{ run, other string }{{one, two}, {two, one}} {
		lines := listOf(t, c.run+"/plan.md", 1)
		if revisionNumber(lines[0]) != "1" || !strings.Contains(lines[0], c.run) || strings.Contains(lines[0], c.other) {
			t.Errorf("%s/plan.md: want revision 1 made by run %s only: %q", c.run, c.run, lines[0])
		}
	}
}

// Scenario: A revision is never changed.
func TestArtifactRevisionIsNeverChanged(t *testing.T) {
	id := planTwice(t, firstPlan, firstWhy, secondPlan, secondWhy)
	if got := loom(t, "artifact", "show", id+"/plan.md@1"); got != firstPlan {
		t.Errorf("revision 1 after revision 2 was added is %q, want %q", got, firstPlan)
	}
}

// Scenario: A revision from a step names its run and its step. The list
// also shows the time and the digest of the revision.
func TestArtifactRevisionFromAStepNamesItsRunAndItsStep(t *testing.T) {
	revisionsEnv(t, map[string]string{"scope.json": plan(firstPlan, firstWhy)})
	id := startToGate(t)
	line := listOf(t, id+"/plan.md", 1)[0]
	mustContain(t, "revision 1", line, id, "scope", firstWhy, digestOf(firstPlan))
	if !timeOfRevision.MatchString(line) {
		t.Errorf("revision 1 shows no time: %q", line)
	}
}

// Scenario: Equal content is stored once.
func TestArtifactEqualContentIsStoredOnce(t *testing.T) {
	id := planTwice(t, firstPlan, firstWhy, firstPlan, secondWhy)
	for _, line := range listOf(t, id+"/plan.md", 2) {
		mustContain(t, "revision "+revisionNumber(line), line, digestOf(firstPlan))
	}
}

// Scenario: A plan that is written again is revision 2.
func TestArtifactPlanWrittenAgainIsRevision2(t *testing.T) {
	// Scenario: A plan that is written again is revision 2
	// Fails when: <run>/plan.md does not have the revisions 1 and 2, each
	// with its own why.
	// Guard of slice S2 of slot-to-memory: an artifact that names no memory
	// adds a revision of the run's own artifact, before and after the change.
	id := planTwice(t, firstPlan, firstWhy, secondPlan, secondWhy)
	lines := listOf(t, id+"/plan.md", 2)
	for i, c := range []struct{ number, why, not string }{{"1", firstWhy, secondWhy}, {"2", secondWhy, firstWhy}} {
		if revisionNumber(lines[i]) != c.number || !strings.Contains(lines[i], c.why) || strings.Contains(lines[i], c.not) {
			t.Errorf("line %d: want revision %s with the why %q only: %q", i+1, c.number, c.why, lines[i])
		}
	}
}

// Scenario: A step that returns several artifacts adds one revision for each.
func TestArtifactStepWithSeveralArtifactsAddsOneRevisionForEach(t *testing.T) {
	// Scenario: A step that returns several artifacts adds one revision for each
	// Fails when: one of the three artifacts of write has no revision 1.
	// Guard of slice S2 of slot-to-memory: an artifact that names no memory
	// adds a revision of the run's own artifact, before and after the change.
	revisionsEnv(t, map[string]string{
		"scope.json": plan(firstPlan, firstWhy),
		"write.json": envelope(
			art{name: "report.md", content: "# Report\n", why: "The report was written from 2 findings."},
			art{name: "sources/0123456789abcdef.md", content: "a source\n", why: "The search sky colour returned it."},
			art{name: "sources/fedcba9876543210.md", content: "another source\n", why: "The address https://example.org returned it."},
		),
	})
	id := startToGate(t)
	loom(t, "answer", id, "approve")
	loom(t, "serve", "--drain")
	for _, name := range []string{"report.md", "sources/0123456789abcdef.md", "sources/fedcba9876543210.md"} {
		if line := listOf(t, id+"/"+name, 1)[0]; revisionNumber(line) != "1" || !strings.Contains(line, "write") {
			t.Errorf("%s: want revision 1 made by the step write: %q", name, line)
		}
	}
}

// Scenario: Equal content still adds a revision.
func TestArtifactEqualContentStillAddsARevision(t *testing.T) {
	// Scenario: Equal content still adds a revision
	// Fails when: plan.md returned twice with the same content has fewer
	// than two revisions.
	// Guard of slice S2 of slot-to-memory: an artifact that names no memory
	// adds a revision of the run's own artifact, before and after the change.
	revisionsEnv(t, map[string]string{"scope.json": plan(firstPlan, firstWhy)})
	id := startToGate(t)
	loom(t, "answer", id, "revise")
	loom(t, "serve", "--drain")
	lines := listOf(t, id+"/plan.md", 2)
	if revisionNumber(lines[0]) != "1" || revisionNumber(lines[1]) != "2" {
		t.Errorf("the revisions are not 1 and 2:\n%s", strings.Join(lines, "\n"))
	}
}

// Scenario: A failed launch adds no revision. The first launch returns an
// envelope with an unknown outcome, and the second returns a valid one.
func TestArtifactFailedLaunchAddsNoRevision(t *testing.T) {
	// Scenario: A failed launch adds no revision
	// Fails when: the launch with no valid envelope adds a revision of
	// plan.md.
	// Guard of slice S2 of slot-to-memory: an artifact that names no memory
	// adds a revision of the run's own artifact, before and after the change.
	failed := `{"outcome": "success", "output": {}, "artifacts": [{"name": "plan.md", "media_type": "text/markdown",
		"content": "the draft of the failed launch", "why": "The launch fails."}]}`
	revisionsEnv(t, map[string]string{"scope.1.json": failed, "scope.2.json": plan(firstPlan, firstWhy)})
	id := startToGate(t)
	mustContain(t, "the status", loom(t, "status", id), "loom.retry scope")
	line := listOf(t, id+"/plan.md", 1)[0]
	mustContain(t, "revision 1", line, digestOf(firstPlan), firstWhy)
	if got := loom(t, "artifact", "show", id+"/plan.md@1"); got != firstPlan {
		t.Errorf("revision 1 is %q, want the plan of the valid launch %q", got, firstPlan)
	}
}

// Scenario: Feedback by name reaches the newest delivery.
func TestArtifactFeedbackByNameReachesTheNewestDelivery(t *testing.T) {
	// Scenario: Feedback by name reaches the newest delivery
	// Fails when: a comment on plan.md by name holds the digest of
	// revision 1, or not the digest of revision 2.
	// Guard of slice S2 of slot-to-memory: an artifact that names no memory
	// adds a revision of the run's own artifact, before and after the change.
	id := planTwice(t, firstPlan, firstWhy, secondPlan, secondWhy)
	second := listOf(t, id+"/plan.md", 2)[1]
	mustContain(t, "revision 2", second, digestOf(secondPlan))
	loom(t, "feedback", "comment", id, "plan.md", "a remark")
	list := loom(t, "feedback", "list", id)
	mustContain(t, "the feedback list", list, digestOf(secondPlan))
	if strings.Contains(list, digestOf(firstPlan)) {
		t.Errorf("the record holds the digest of revision 1:\n%s", list)
	}
}

// Scenario: An artifact with a why is stored with it.
func TestArtifactWithAWhyIsStoredWithIt(t *testing.T) {
	revisionsEnv(t, map[string]string{"scope.json": plan(firstPlan, "The first plan for the question.")})
	id := startToGate(t)
	mustContain(t, "revision 1", listOf(t, id+"/plan.md", 1)[0], "The first plan for the question.")
}

// Scenario: An artifact with no why fails the launch. The envelope of the
// first launch also holds notes.md with a why, and neither file is stored.
// The reason of the failed launch is tested at ParseEnvelope, because no
// command prints it.
func TestArtifactWithNoWhyFailsTheLaunch(t *testing.T) {
	const draft, notes = "the draft with no why\n", "the notes of the draft\n"
	dir := revisionsEnv(t, map[string]string{
		"scope.1.json": envelope(art{name: "plan.md", content: draft, noWhy: true}, art{name: "notes.md", content: notes, why: "Notes of the draft."}),
		"scope.2.json": plan(firstPlan, firstWhy),
	})
	id := startToGate(t)
	mustContain(t, "the status", loom(t, "status", id), "loom.retry scope")
	for _, content := range []string{draft, notes} {
		if _, err := os.Stat(filepath.Join(dir, digestOf(content))); err == nil {
			t.Errorf("the artifact folder holds %q of the failed envelope", content)
		}
	}
	mustContain(t, "the error", loomFails(t, "artifact", "list", id+"/notes.md"), id+"/notes.md")
	mustContain(t, "revision 1", listOf(t, id+"/plan.md", 1)[0], digestOf(firstPlan))
}

// Scenario: An empty why fails the launch.
func TestArtifactWithAnEmptyWhyFailsTheLaunch(t *testing.T) {
	revisionsEnv(t, map[string]string{"scope.1.json": plan(firstPlan, "   "), "scope.2.json": plan(secondPlan, secondWhy)})
	id := startToGate(t)
	mustContain(t, "the status", loom(t, "status", id), "loom.retry scope")
	mustContain(t, "revision 1", listOf(t, id+"/plan.md", 1)[0], digestOf(secondPlan), secondWhy)
}

// Scenario: A second launch with no why ends the step as invalid. It is the
// last part of the Done when line of the slice.
func TestArtifactSecondLaunchWithNoWhyEndsTheStepAsInvalid(t *testing.T) {
	revisionsEnv(t, map[string]string{"scope.json": envelope(art{name: "plan.md", content: firstPlan, noWhy: true})})
	id := startToGate(t)
	mustContain(t, "the status", loom(t, "status", id), "last step scope ended as invalid: 2 launches returned no valid envelope\nlast launch failed: ", "plan.md", "why")
}

// The reason of a launch can be a page of output. The status is one line of it,
// with the error at the end of the page.
func TestTheReasonOfALaunchInShort(t *testing.T) {
	const trace = " [traceparent:00000000000000000000000000000000-0000000000000000]"
	long := "launch: dagger api call run: exit status 2" + trace + trace + "\n\n  Traceback:\n" + strings.Repeat("  File x\n", 200) + "QueryError: 401 Unauthorized: the token has been revoked" + trace
	got := reasonInShort(long)
	if !strings.HasPrefix(got, "launch: dagger api call run: exit status 2 Traceback: File x") || strings.ContainsAny(got, "\n") {
		t.Errorf("the reason is %q", got)
	}
	if n := len([]rune(got)); n > 330 || !strings.HasSuffix(got, "QueryError: 401 Unauthorized: the token has been revoked (in short, the viewer has it whole)") {
		t.Errorf("%d characters: %q", n, got)
	}
	if got := reasonInShort("step: no why"); got != "step: no why" {
		t.Errorf("a short reason became %q", got)
	}
}

// Scenario: The newest revision is printed.
func TestArtifactShowPrintsTheNewestRevision(t *testing.T) {
	id := planTwice(t, firstPlan, firstWhy, secondPlan, secondWhy)
	if got := loom(t, "artifact", "show", id+"/plan.md"); got != secondPlan {
		t.Errorf("loom artifact show printed %q, want revision 2 %q", got, secondPlan)
	}
}

// Scenario: A named revision is printed.
func TestArtifactShowPrintsANamedRevision(t *testing.T) {
	id := planTwice(t, firstPlan, firstWhy, secondPlan, secondWhy)
	if got := loom(t, "artifact", "show", id+"/plan.md@1"); got != firstPlan {
		t.Errorf("loom artifact show @1 printed %q, want revision 1 %q", got, firstPlan)
	}
}

// Scenario: An unknown name fails (show), for a run's own artifact and for
// a project artifact.
func TestArtifactShowOfAnUnknownNameFails(t *testing.T) {
	revisionsEnv(t, map[string]string{"scope.json": plan(firstPlan, firstWhy)})
	id := startToGate(t)
	for _, name := range []string{id + "/missing.md", "lessons"} {
		mustContain(t, "the error", loomFails(t, "artifact", "show", name), name)
	}
}

// Scenario: An unknown revision fails.
func TestArtifactShowOfAnUnknownRevisionFails(t *testing.T) {
	id := planTwice(t, firstPlan, firstWhy, secondPlan, secondWhy)
	got := loomFails(t, "artifact", "show", id+"/plan.md@7")
	if !strings.Contains(got, "@7") && !strings.Contains(got, "revision 7") {
		t.Errorf("the error does not name revision 7: %s", got)
	}
}

// Scenario: The revisions of a run's own artifact are listed.
func TestArtifactListPrintsTheRevisionsOldestFirst(t *testing.T) {
	id := planTwice(t, firstPlan, firstWhy, secondPlan, secondWhy)
	lines := listOf(t, id+"/plan.md", 2)
	for i, c := range []struct{ number, why string }{{"1", firstWhy}, {"2", secondWhy}} {
		if revisionNumber(lines[i]) != c.number {
			t.Errorf("line %d is not revision %s: %q", i+1, c.number, lines[i])
		}
		mustContain(t, "revision "+c.number, lines[i], id, "scope", c.why)
	}
}

// Scenario: An unknown name fails (list), for a run's own artifact and for
// a project artifact.
func TestArtifactListOfAnUnknownNameFails(t *testing.T) {
	revisionsEnv(t, map[string]string{"scope.json": plan(firstPlan, firstWhy)})
	id := startToGate(t)
	for _, name := range []string{id + "/missing.md", "lessons"} {
		mustContain(t, "the error", loomFails(t, "artifact", "list", name), name)
	}
}

// The Done when line of the slice: a run whose step returns plan.md twice
// shows two revisions with their whys, and @1 prints the first content. The
// step that ends as invalid is TestArtifactSecondLaunchWithNoWhyEndsTheStepAsInvalid.
func TestArtifactRevisionsOfAPlanWrittenTwice(t *testing.T) {
	id := planTwice(t, firstPlan, firstWhy, secondPlan, secondWhy)
	lines := listOf(t, id+"/plan.md", 2)
	mustContain(t, "revision 1", lines[0], firstWhy)
	mustContain(t, "revision 2", lines[1], secondWhy)
	if got := loom(t, "artifact", "show", id+"/plan.md@1"); got != firstPlan {
		t.Errorf("loom artifact show @1 printed %q, want %q", got, firstPlan)
	}
}
