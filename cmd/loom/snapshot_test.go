package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The three stand-in workflow folders of the snapshot tests. Each folder has
// another name than its workflow: the question of a run with a snapshot
// names a workflow by the name in its manifest, which loom status prints in
// its WORKFLOW column, and never by its folder (assumption A2).
const (
	researchModule = "research" // the workflow deep-research, to learn from
	learnModule    = "learn"    // the workflow recall, which reads a snapshot
	scanModule     = "scan"     // the workflow advisories, another workflow
)

// researchTopology is the workflow to learn from. It declares the memory
// recall, so a run of it can be started with a memory. The step scope returns
// plan.md before the gate, and the step write returns report.md after it.
const researchTopology = `{
  "schema": "loom.workflow/v1",
  "name": "deep-research",
  "entry": "scope",
  "memory": {"recall": {"description": "The lessons from feedback on earlier runs."}},
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "plan"}},
    "plan": {"kind": "gate", "answers": ["approve", "reject"], "on": {"approve": "write"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// learnTopology is the stand-in workflow with a snapshot block. Its step
// distill names the snapshot argument records, and writes lessons.json
// through the memory lessons, which has write. A run of it waits at the gate
// check after that step.
const learnTopology = `{
  "schema": "loom.workflow/v1",
  "name": "recall",
  "entry": "distill",
  "snapshot": {"description": "The feedback on the runs of one workflow."},
  "memory": {"lessons": {"description": "The lessons that a run reads and writes.", "write": true}},
  "steps": {
    "distill": {"kind": "agent", "module": "./modules/distill", "snapshot": "records", "on": {"done": "check"}},
    "check": {"kind": "gate", "answers": ["approve", "reject"], "on": {"approve": "publish"}},
    "publish": {"kind": "agent", "module": "./modules/publish", "on": {"done": "deliver"}}
  }
}`

// scanTopology is a workflow that the snapshot tests never learn from.
const scanTopology = `{
  "schema": "loom.workflow/v1",
  "name": "advisories",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "plan"}},
    "plan": {"kind": "gate", "answers": ["approve", "reject"], "on": {"approve": "write"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

const (
	snapshotReport  = "# Report\n\nThe sky scatters blue light.\n"
	advisoriesQuery = "which advisories are open?"
	// A question that names no workflow.
	noWorkflowQuestion = "what did people say?"
)

// snapshotWorld is the environment of a snapshot test: three workflow
// folders whose step modules answer from files through the stand-in for
// dagger, a real SQLite file and a real artifact folder under LOOM_HOME.
type snapshotWorld struct {
	workflows string            // the folder of the workflow folders, LOOM_WORKFLOWS
	artifacts string            // the artifact folder
	manifests map[string]string // the manifest of each workflow folder, as its test wrote it
}

func snapshotEnv(t *testing.T) snapshotWorld {
	t.Helper()
	w := snapshotWorld{workflows: fakeWorkflowsEnv(t), manifests: map[string]string{}}
	w.artifacts = filepath.Join(os.Getenv("LOOM_HOME"), "artifacts")
	report := envelope(art{name: "report.md", content: snapshotReport, why: "The report was written from the plan."})
	for workflow, files := range map[string]map[string]string{
		researchModule: {"workflow.json": researchTopology, "scope.json": plan(firstPlan, firstWhy), "write.json": report},
		learnModule:    {"workflow.json": learnTopology, "distill.json": throughMemory("lessons"), "publish.json": done},
		scanModule:     {"workflow.json": scanTopology, "scope.json": plan(firstPlan, firstWhy), "write.json": report},
	} {
		for name, content := range files {
			w.setFile(t, workflow, name, content)
		}
	}
	return w
}

// atGate starts a run and serves it to its gate. The arguments are those of
// loom start.
func atGate(t *testing.T, args ...string) string {
	t.Helper()
	id := startRun(t, args...)
	loom(t, "serve", "--drain")
	if got := statusOf(t, id); got != "waiting" {
		t.Fatalf("the run %s is %s after its first step, want waiting", id, got)
	}
	return id
}

// deliver answers approve at the gate of a run and serves the run to its
// end. The answer is a feedback record of the run, on the gate.
func deliver(t *testing.T, id string) {
	t.Helper()
	loom(t, "answer", id, "approve")
	loom(t, "serve", "--drain")
	if got := statusOf(t, id); got != "delivered" {
		t.Fatalf("the run %s is %s after the answer approve, want delivered", id, got)
	}
}

// commentOn adds a comment of a person on an artifact of a run, and returns
// the id of the record.
func commentOn(t *testing.T, run, artifact, text string) string {
	t.Helper()
	return recordID(t, loom(t, "feedback", "comment", run, artifact, text))
}

// feedbackLines returns the lines of loom feedback list for a run, one for
// each record, in the order of storing.
func feedbackLines(t *testing.T, run string) []string {
	t.Helper()
	var lines []string
	for line := range strings.SplitSeq(loom(t, "feedback", "list", run), "\n") {
		if strings.HasPrefix(line, "f-") {
			lines = append(lines, line)
		}
	}
	return lines
}

// feedbackIDs returns the ids of the records of a run, as loom feedback
// list prints them, in the order of storing.
func feedbackIDs(t *testing.T, run string) []string {
	t.Helper()
	var ids []string
	for _, line := range feedbackLines(t, run) {
		ids = append(ids, strings.Fields(line)[0])
	}
	return ids
}

// lastJournalNumber returns the number of the last journal record of a run,
// as loom status prints it.
func lastJournalNumber(t *testing.T, id string) float64 {
	t.Helper()
	status := loom(t, "status", id)
	last := ""
	for line := range strings.SplitSeq(status, "\n") {
		if f := strings.Fields(line); len(f) >= 2 && f[0] == "journal" {
			last = f[1]
		}
	}
	n, err := strconv.Atoi(last)
	if err != nil {
		t.Fatalf("loom status %s prints no journal record with a number:\n%s", id, status)
	}
	return float64(n)
}

// snapshotLines returns the lines of loom status <run> that start with
// snapshot (assumption A9).
func snapshotLines(t *testing.T, id string) []string {
	t.Helper()
	var lines []string
	for line := range strings.SplitSeq(loom(t, "status", id), "\n") {
		if strings.HasPrefix(line, "snapshot") {
			lines = append(lines, line)
		}
	}
	return lines
}

// frozenFile is the frozen file of a run, found as a person finds it: by
// the snapshot line of loom status.
type frozenFile struct {
	line    string         // the snapshot line
	path    string         // the path that the line holds
	content string         // what the file at that path holds
	fields  map[string]any // the content, read as one JSON object
}

// frozen reads the frozen file of a run. It fails the test when loom status
// does not print exactly one snapshot line, when the line holds no path in
// the artifact folder, or when the file at that path is not a JSON object.
func (w snapshotWorld) frozen(t *testing.T, id string) frozenFile {
	t.Helper()
	lines := snapshotLines(t, id)
	if len(lines) != 1 {
		t.Fatalf("loom status %s prints %d lines that start with snapshot, want 1:\n%s", id, len(lines), loom(t, "status", id))
	}
	line := lines[0]
	at := strings.Index(line, w.artifacts)
	if at < 0 {
		t.Fatalf("the snapshot line holds no path in the artifact folder %s: %q", w.artifacts, line)
	}
	path := strings.TrimRight(strings.Fields(line[at:])[0], `,;:.)"'`)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the snapshot line %q names the file %s, which cannot be read: %v", line, path, err)
	}
	var fields map[string]any
	if err := json.Unmarshal(b, &fields); err != nil {
		t.Fatalf("the frozen file %s is not one JSON object: %v\n%s", path, err, b)
	}
	return frozenFile{line: line, path: path, content: string(b), fields: fields}
}

// mustBeStoredUnderItsDigest checks that the file is in the artifact folder
// under the digest of its content, as the artifact store names its files,
// and that the snapshot line holds that digest beside the path.
func (f frozenFile) mustBeStoredUnderItsDigest(t *testing.T, w snapshotWorld) string {
	t.Helper()
	digest := digestOf(f.content)
	if want := filepath.Join(w.artifacts, digest); f.path != want {
		t.Errorf("the frozen file is at %s, want it under the digest of its content, at %s", f.path, want)
	}
	if rest := strings.Replace(f.line, f.path, "", 1); !strings.Contains(rest, digest) {
		t.Errorf("the snapshot line does not hold the digest %s of the frozen file beside its path: %q", digest, f.line)
	}
	return digest
}

// mustLearnFrom checks the field workflow of the frozen file.
func (f frozenFile) mustLearnFrom(t *testing.T, workflow string) {
	t.Helper()
	if got := f.fields["workflow"]; got != workflow {
		t.Errorf("the frozen file names the workflow %#v, want %q", got, workflow)
	}
}

// objects reads a value of the frozen file as a list of objects.
func objects(t *testing.T, what string, v any) []map[string]any {
	t.Helper()
	list, ok := v.([]any)
	if !ok {
		t.Fatalf("%s is %#v, want a list", what, v)
	}
	out := make([]map[string]any, 0, len(list))
	for _, e := range list {
		object, ok := e.(map[string]any)
		if !ok {
			t.Fatalf("%s holds the entry %#v, want an object", what, e)
		}
		out = append(out, object)
	}
	return out
}

// runs returns the entries of the field runs.
func (f frozenFile) runs(t *testing.T) []map[string]any {
	t.Helper()
	return objects(t, "the field runs of the frozen file", f.fields["runs"])
}

// feedback returns the entries of the field feedback.
func (f frozenFile) feedback(t *testing.T) []map[string]any {
	t.Helper()
	return objects(t, "the field feedback of the frozen file", f.fields["feedback"])
}

// revisionsOf returns the list of revisions that the frozen file holds
// under the name of a project artifact. A name that the file does not hold,
// and a value that is no list, fail the test.
func (f frozenFile) revisionsOf(t *testing.T, name string) []map[string]any {
	t.Helper()
	byName, ok := f.fields["revisions"].(map[string]any)
	if !ok {
		t.Fatalf("the field revisions of the frozen file is %#v, want an object by the name of a project artifact", f.fields["revisions"])
	}
	list, ok := byName[name]
	if !ok {
		t.Fatalf("the field revisions of the frozen file does not name the project artifact %s: %v", name, byName)
	}
	return objects(t, "the revisions of "+name+" in the frozen file", list)
}

// idsOf returns the field id of each entry.
func idsOf(entries []map[string]any) []string {
	ids := make([]string, 0, len(entries))
	for _, e := range entries {
		id, _ := e["id"].(string)
		ids = append(ids, id)
	}
	return ids
}

// mustListRuns checks that the frozen file lists these runs and no other,
// in this order, which is the order of their creation.
func (f frozenFile) mustListRuns(t *testing.T, want ...string) {
	t.Helper()
	if got := idsOf(f.runs(t)); !slices.Equal(got, want) {
		t.Errorf("the frozen file lists the runs %q, want %q", got, want)
	}
}

// mustListRecords checks that the frozen file lists these feedback records
// and no other, in this order, which is the order of the store.
func (f frozenFile) mustListRecords(t *testing.T, want ...string) {
	t.Helper()
	if got := idsOf(f.feedback(t)); !slices.Equal(got, want) {
		t.Errorf("the frozen file lists the feedback records %q, want %q", got, want)
	}
}

// mustHold checks fields of one entry of the frozen file against values.
func mustHold(t *testing.T, what string, entry, want map[string]any) {
	t.Helper()
	for field, v := range want {
		if got, ok := entry[field]; !ok || !reflect.DeepEqual(got, v) {
			t.Errorf("%s holds the %s %#v, want %#v", what, field, got, v)
		}
	}
}

// timeOf returns a field of an entry that holds a time as the store writes
// it, in RFC 3339.
func timeOf(t *testing.T, what string, entry map[string]any, field string) string {
	t.Helper()
	text, _ := entry[field].(string)
	if _, err := time.Parse(time.RFC3339Nano, text); err != nil {
		t.Errorf("%s holds the %s %#v, want a time in RFC 3339", what, field, entry[field])
	}
	return text
}

// mustNameMaker checks that the field maker of a revision in the frozen
// file names its maker: the word person, or the id of the run. Assumption
// A5 names the field and not the form of its value, so the check reads the
// value as JSON text.
func mustNameMaker(t *testing.T, what string, entry map[string]any, maker string) {
	t.Helper()
	text, err := json.Marshal(entry["maker"])
	if _, ok := entry["maker"]; !ok || err != nil || !strings.Contains(string(text), maker) {
		t.Errorf("%s holds the maker %s, want one that names %s", what, text, maker)
	}
}

// mustBeRevision checks one revision of team-lessons in the frozen file:
// its number, its digest, its maker and its why, and that its time is the
// time that loom artifact list prints for that revision.
func mustBeRevision(t *testing.T, entry map[string]any, number int, digest, maker, why string) {
	t.Helper()
	what := "revision " + strconv.Itoa(number) + " of team-lessons in the frozen file"
	mustHold(t, what, entry, map[string]any{"revision": float64(number), "digest": digest, "why": why})
	mustNameMaker(t, what, entry, maker)
	at := timeOf(t, what, entry, "time")
	list := revisionLines(loom(t, "artifact", "list", "team-lessons"))
	if number > len(list) {
		t.Fatalf("loom artifact list team-lessons shows %d revisions, and the test checks revision %d", len(list), number)
	}
	if at != "" && !strings.Contains(list[number-1], at) {
		t.Errorf("%s holds the time %s, and loom artifact list prints another: %q", what, at, list[number-1])
	}
}

// mustListNoMoreRuns checks the number of runs that loom status lists.
func mustListNoMoreRuns(t *testing.T, want int) {
	t.Helper()
	if n := runCount(t); n != want {
		t.Errorf("loom status lists %d runs, want %d: the refused start created a run", n, want)
	}
}

// Scenario: A known workflow is taken. The store holds one run of
// deep-research. The new run is created, and it names deep-research as the
// workflow that it learns from, which only a run that read the question as
// a workflow name does.
func TestSnapshotKnownWorkflowIsTaken(t *testing.T) {
	w := snapshotEnv(t)
	listed := startRun(t, researchModule, skyQuestion)
	id := startRun(t, learnModule, "deep-research")
	mustContain(t, "loom status", loom(t, "status"), id)
	f := w.frozen(t, id)
	mustContain(t, "the snapshot line", f.line, "deep-research")
	f.mustLearnFrom(t, "deep-research")
	f.mustListRuns(t, listed)
}

// Scenario: An unknown workflow is refused. The store holds a run of
// deep-research, and no run of deep-reserch.
func TestSnapshotUnknownWorkflowIsRefused(t *testing.T) {
	snapshotEnv(t)
	startRun(t, researchModule, skyQuestion)
	got := loomFails(t, "start", learnModule, "deep-reserch")
	mustContain(t, "the error", got, "deep-reserch")
	mustListNoMoreRuns(t, 1)
}

// Scenario: A sentence is refused. The sentence holds the name of a
// workflow that has a run, and it is not that name. The error names the
// question (assumption A2).
func TestSnapshotSentenceIsRefused(t *testing.T) {
	const sentence = "learn from the deep-research runs"
	snapshotEnv(t)
	startRun(t, researchModule, skyQuestion)
	got := loomFails(t, "start", learnModule, sentence)
	mustContain(t, "the error", got, sentence)
	mustListNoMoreRuns(t, 1)
}

// Scenario: Spaces at the ends are ignored. The run learns from the
// workflow deep-research: the frozen file names it with no space, and lists
// its run.
func TestSnapshotSpacesAtTheEndsAreIgnored(t *testing.T) {
	w := snapshotEnv(t)
	listed := startRun(t, researchModule, skyQuestion)
	id := startRun(t, learnModule, " deep-research ")
	mustContain(t, "loom status", loom(t, "status"), id)
	f := w.frozen(t, id)
	mustContain(t, "the snapshot line", f.line, "deep-research")
	f.mustLearnFrom(t, "deep-research")
	f.mustListRuns(t, listed)
}

// Scenario: A workflow learns from its own runs. The first run of the
// workflow recall learns from deep-research. The second names recall, the
// name of its own workflow, as its question. Its frozen file lists the
// first run, and neither itself nor the run of deep-research.
func TestSnapshotWorkflowLearnsFromItsOwnRuns(t *testing.T) {
	w := snapshotEnv(t)
	startRun(t, researchModule, skyQuestion)
	first := startRun(t, learnModule, "deep-research")
	second := startRun(t, learnModule, "recall")
	mustContain(t, "loom status", loom(t, "status"), second)
	f := w.frozen(t, second)
	f.mustLearnFrom(t, "recall")
	f.mustListRuns(t, first)
}

// Scenario: A workflow with no snapshot takes any question. Guard: before
// this change every workflow takes any question. The store holds no run, so
// the question names no workflow in any reading.
func TestSnapshotWorkflowWithNoSnapshotTakesAnyQuestion(t *testing.T) {
	snapshotEnv(t)
	id := startRun(t, researchModule, "why is the sky blue?")
	if !strings.HasPrefix(id, "r-") {
		t.Fatalf("loom start printed no run id: %q", id)
	}
	mustContain(t, "loom status", loom(t, "status"), id, "deep-research")
	if n := runCount(t); n != 1 {
		t.Errorf("loom status lists %d runs, want the new run", n)
	}
}

// Scenario: The frozen file holds the feedback of the named workflow. The
// first run of deep-research is delivered: its answer approve at the gate
// plan is a record, and a person comments on its report. The second run
// waits at its gate, and a person comments on its plan. That is two runs
// and three records.
func TestSnapshotFrozenFileHoldsTheFeedbackOfTheNamedWorkflow(t *testing.T) {
	w := snapshotEnv(t)
	first := atGate(t, researchModule, skyQuestion)
	deliver(t, first)
	onReport := commentOn(t, first, "report.md", "too thin")
	second := atGate(t, researchModule, "why is the sea blue?")
	onPlan := commentOn(t, second, "plan.md", "too broad")
	ids := append(feedbackIDs(t, first), feedbackIDs(t, second)...)
	if len(ids) != 3 || ids[1] != onReport || ids[2] != onPlan {
		t.Fatalf("the two runs hold the records %q, want the answer, %s and %s", ids, onReport, onPlan)
	}
	lines := append(feedbackLines(t, first), feedbackLines(t, second)...)

	id := startRun(t, learnModule, "deep-research")
	f := w.frozen(t, id)
	f.mustLearnFrom(t, "deep-research")
	f.mustListRuns(t, first, second)
	f.mustListRecords(t, ids...)
	records := f.feedback(t)
	if len(records) != 3 {
		t.Fatalf("the frozen file lists %d feedback records, want 3", len(records))
	}
	for i, want := range []map[string]any{
		{"id": ids[0], "run": first, "step": "plan", "kind": "answer", "value": "approve"},
		{"id": onReport, "run": first, "step": "write", "kind": "comment", "value": "too thin"},
		{"id": onPlan, "run": second, "step": "scope", "kind": "comment", "value": "too broad"},
	} {
		what := "the record " + ids[i] + " in the frozen file"
		mustHold(t, what, records[i], want)
		if at := timeOf(t, what, records[i], "time"); at != "" && !strings.Contains(lines[i], at) {
			t.Errorf("%s holds the time %s, and loom feedback list prints another: %q", what, at, lines[i])
		}
	}
}

// Scenario: The feedback of another workflow is left out. The store holds a
// run of deep-research and a run of advisories, each with a comment on its
// plan. The frozen file lists the first run and its record, so the check on
// what is left out does not pass on an empty file.
func TestSnapshotFeedbackOfAnotherWorkflowIsLeftOut(t *testing.T) {
	w := snapshotEnv(t)
	listed := atGate(t, researchModule, skyQuestion)
	kept := commentOn(t, listed, "plan.md", "too broad")
	other := atGate(t, scanModule, advisoriesQuery)
	left := commentOn(t, other, "plan.md", "names no version")

	id := startRun(t, learnModule, "deep-research")
	f := w.frozen(t, id)
	f.mustListRuns(t, listed)
	f.mustListRecords(t, kept)
	if slices.Contains(idsOf(f.feedback(t)), left) {
		t.Errorf("the frozen file lists the record %s of the workflow advisories", left)
	}
	for _, part := range []string{other, "names no version", advisoriesQuery} {
		if strings.Contains(f.content, part) {
			t.Errorf("the frozen file holds %q of the run %s of the workflow advisories:\n%s", part, other, f.content)
		}
	}
}

// Scenario: A record on a gate is in the file. A person comments on the
// gate plan of a run of deep-research. The record points at the gate and at
// no artifact, and the frozen file lists it with its run and its step.
func TestSnapshotRecordOnAGateIsInTheFile(t *testing.T) {
	const text = "the plan misses the costs"
	w := snapshotEnv(t)
	listed := atGate(t, researchModule, skyQuestion)
	file := writeFile(t, `{"records": [
		{"target": {"run": "`+listed+`", "step": "plan"}, "kind": "comment", "value": "`+text+`", `+personAuthor+`}
	]}`)
	onGate := recordID(t, loom(t, "feedback", "import", listed, file))

	id := startRun(t, learnModule, "deep-research")
	f := w.frozen(t, id)
	f.mustListRecords(t, onGate)
	records := f.feedback(t)
	if len(records) != 1 {
		t.Fatalf("the frozen file lists %d feedback records, want 1", len(records))
	}
	mustHold(t, "the record on the gate in the frozen file", records[0],
		map[string]any{"id": onGate, "run": listed, "step": "plan", "kind": "comment", "value": text})
	if target, ok := records[0]["target"].(map[string]any); ok {
		if artifact, names := target["artifact"]; names && artifact != "" {
			t.Errorf("the record on the gate points at the artifact %#v in the frozen file, want none", artifact)
		}
	}
}

// Scenario: A record that arrives later is not in the file. A person adds a
// second comment to the listed run after the new run was created. The
// snapshot line still names the same digest and the same file, and the file
// holds what it held.
func TestSnapshotRecordThatArrivesLaterIsNotInTheFile(t *testing.T) {
	w := snapshotEnv(t)
	listed := atGate(t, researchModule, skyQuestion)
	before := commentOn(t, listed, "plan.md", "too broad")
	id := startRun(t, learnModule, "deep-research")
	first := w.frozen(t, id)
	digest := first.mustBeStoredUnderItsDigest(t, w)

	later := commentOn(t, listed, "plan.md", "still too broad")
	mustContain(t, "the feedback list of the listed run", loom(t, "feedback", "list", listed), later)

	after := w.frozen(t, id)
	if after.line != first.line {
		t.Errorf("the snapshot line changed after a later record:\nbefore: %q\nafter:  %q", first.line, after.line)
	}
	if after.content != first.content {
		t.Errorf("the frozen file changed after a later record:\nbefore:\n%s\nafter:\n%s", first.content, after.content)
	}
	if got := after.mustBeStoredUnderItsDigest(t, w); got != digest {
		t.Errorf("the run names the digest %s after a later record, want the same digest %s", got, digest)
	}
	after.mustListRecords(t, before)
	if strings.Contains(after.content, "still too broad") {
		t.Errorf("the frozen file holds the record %s, which arrived after the run was created:\n%s", later, after.content)
	}
}

// Scenario: A listed run names what it was started with. The run of
// deep-research binds its memory recall to revision 2 of team-lessons, and
// is delivered. The digest of a run is the digest of its workflow folder as
// loom start pins it, and nothing changes that folder between that read and
// the end of loom start, so the test pins the folder right after the
// command.
func TestSnapshotListedRunNamesWhatItWasStartedWith(t *testing.T) {
	// Scenario: A listed run names what it was started with
	// Fails when: the frozen file lists the delivered run with its bound
	// memory under the key slots, or under no key memory.
	w := snapshotEnv(t)
	teamLessons(t)
	listed := startRun(t, researchModule, "--memory", "recall=team-lessons@2", skyQuestion)
	pinned, err := kernel.LoadWorkflow(filepath.Join(w.workflows, researchModule))
	if err != nil {
		t.Fatal(err)
	}
	moduleDigest := pinned.Digest
	loom(t, "serve", "--drain")
	deliver(t, listed)
	end := lastJournalNumber(t, listed)

	id := startRun(t, learnModule, "deep-research")
	runs := w.frozen(t, id).runs(t)
	if len(runs) != 1 {
		t.Fatalf("the frozen file lists %d runs, want the delivered run only", len(runs))
	}
	const what = "the delivered run in the frozen file"
	mustHold(t, what, runs[0], map[string]any{
		"id":            listed,
		"status":        "delivered",
		"module_digest": moduleDigest,
		"input":         map[string]any{"question": skyQuestion, "today": kernel.Today(time.Now())},
		"memory": map[string]any{
			"recall": map[string]any{"artifact": "team-lessons", "revision": float64(2), "digest": secondTeamLessonsDigest},
		},
		"journal_end": end,
	})
	timeOf(t, what, runs[0], "created")
}

// Scenario: A run that has not ended is listed. The run of deep-research
// waits at its gate. The store numbers the journal records of all runs in
// one row, so a run of another workflow writes records before it and after
// it: the number of its last record is then neither the count of its
// records nor the number of the last record of the store.
func TestSnapshotRunThatHasNotEndedIsListed(t *testing.T) {
	// Scenario: A run that has not ended is listed
	// Fails when: the frozen file leaves out a run that waits at a gate, or
	// lists it with another status or another number of its last record.
	// Guard: the rename does not touch the status or the journal number.
	w := snapshotEnv(t)
	atGate(t, scanModule, advisoriesQuery)
	waiting := atGate(t, researchModule, skyQuestion)
	startRun(t, scanModule, advisoriesQuery)
	end := lastJournalNumber(t, waiting)

	id := startRun(t, learnModule, "deep-research")
	runs := w.frozen(t, id).runs(t)
	if len(runs) != 1 {
		t.Fatalf("the frozen file lists %d runs, want the waiting run only", len(runs))
	}
	mustHold(t, "the waiting run in the frozen file", runs[0],
		map[string]any{"id": waiting, "status": "waiting", "journal_end": end})
}

// Scenario: The revisions of a bound project artifact are listed. A person
// made the two revisions of team-lessons, and the new run binds its memory
// lessons to that project artifact.
func TestSnapshotRevisionsOfABoundProjectArtifactAreListed(t *testing.T) {
	// Scenario: The revisions of a bound project artifact are listed
	// Fails when: the frozen file lists fewer than the two revisions of the
	// project artifact that the new run bound through --memory, or a
	// revision without its number, digest, maker or why.
	// Guard: the rename does not touch the list of revisions.
	w := snapshotEnv(t)
	teamLessons(t)
	startRun(t, researchModule, skyQuestion)
	id := startRun(t, learnModule, "--memory", "lessons=team-lessons", "deep-research")
	revisions := w.frozen(t, id).revisionsOf(t, "team-lessons")
	if len(revisions) != 2 {
		t.Fatalf("the frozen file lists %d revisions of team-lessons, want 2", len(revisions))
	}
	mustBeRevision(t, revisions[0], 1, firstTeamLessonsDigest, "person", "The first lessons.")
	mustBeRevision(t, revisions[1], 2, secondTeamLessonsDigest, "person", "Added the lesson on primary sources.")
}

// Scenario: A draft of a run that has not ended is listed. An earlier run
// of recall binds its memory lessons to team-lessons, its step distill
// writes revision 3 through that memory, and the run waits at its gate. The new run
// binds the same project artifact, at revision 2, the newest that counts.
// Its frozen file lists revision 3 with the earlier run as its maker.
func TestSnapshotDraftOfARunThatHasNotEndedIsListed(t *testing.T) {
	// Scenario: A draft of a run that has not ended is listed
	// Fails when: the frozen file leaves out revision 3, which a waiting run
	// wrote through a memory, or names another maker for it.
	// Guard: the rename does not touch the list of revisions.
	w := snapshotEnv(t)
	teamLessons(t)
	atGate(t, researchModule, skyQuestion)
	writer := atGate(t, learnModule, "--memory", "lessons=team-lessons", "deep-research")
	mustContain(t, "revision 3 of team-lessons", listOf(t, "team-lessons", 3)[2], writer)

	id := startRun(t, learnModule, "--memory", "lessons=team-lessons", "deep-research")
	revisions := w.frozen(t, id).revisionsOf(t, "team-lessons")
	if len(revisions) != 3 {
		t.Fatalf("the frozen file lists %d revisions of team-lessons, want 3", len(revisions))
	}
	mustBeRevision(t, revisions[2], 3, digestOf(thirdTeamLessons), writer, writtenWhy)
}

// Scenario: A project artifact with no revision is listed with none. The
// memory lessons has write, and new-lessons has no revision. The frozen file
// names new-lessons with a list that is empty, and not with null.
func TestSnapshotProjectArtifactWithNoRevisionIsListedWithNone(t *testing.T) {
	// Scenario: A project artifact with no revision is listed with none
	// Fails when: the frozen file does not name new-lessons, which the new
	// run bound to a memory with write, or names it with revisions.
	// Guard: the rename does not touch the list of revisions.
	w := snapshotEnv(t)
	startRun(t, researchModule, skyQuestion)
	id := startRun(t, learnModule, "--memory", "lessons=new-lessons", "deep-research")
	if revisions := w.frozen(t, id).revisionsOf(t, "new-lessons"); len(revisions) != 0 {
		t.Errorf("the frozen file lists %d revisions of new-lessons, want an empty list: %v", len(revisions), revisions)
	}
}

// Scenario: The status names the snapshot. loom status prints one line that
// starts with snapshot (assumption A9). It holds deep-research, the digest
// of the frozen file and the path of that file, and the file at that path
// is the one that the artifact store holds under that digest.
func TestSnapshotStatusNamesTheSnapshot(t *testing.T) {
	w := snapshotEnv(t)
	startRun(t, researchModule, skyQuestion)
	id := startRun(t, learnModule, "deep-research")
	f := w.frozen(t, id)
	mustContain(t, "the snapshot line", f.line, "deep-research")
	f.mustBeStoredUnderItsDigest(t, w)
	f.mustLearnFrom(t, "deep-research")
}

// Scenario: A run with no snapshot prints no snapshot line. Guard: the
// status of today prints no line on a snapshot. The run is delivered, so
// its status prints every kind of line that a run of today has.
func TestSnapshotRunWithNoSnapshotPrintsNoSnapshotLine(t *testing.T) {
	snapshotEnv(t)
	id := atGate(t, researchModule, skyQuestion)
	deliver(t, id)
	status := loom(t, "status", id)
	mustContain(t, "loom status", status, id, "deep-research", "delivered", "report.md")
	// The first word of a line says what the line is about. The path of an
	// artifact may hold any word, so the rest of a line is not read.
	for line := range strings.SplitSeq(status, "\n") {
		if f := strings.Fields(line); len(f) > 0 && strings.Contains(strings.ToLower(f[0]), "snapshot") {
			t.Errorf("loom status prints a snapshot line for a run with no snapshot: %q", line)
		}
	}
}

// Scenario: A prompt does not name the workflow to learn from. The question
// names no workflow, and the prompt is the name of a workflow that has a
// run. The error names the question (assumption A2).
func TestSnapshotPromptDoesNotNameTheWorkflowToLearnFrom(t *testing.T) {
	snapshotEnv(t)
	startRun(t, researchModule, skyQuestion)
	got := loomFails(t, "start", learnModule, noWorkflowQuestion, "--prompt", "deep-research")
	mustContain(t, "the error", got, noWorkflowQuestion)
	mustListNoMoreRuns(t, 1)
}

// The Done when line of the slice: loom start of a stand-in workflow with a
// snapshot and the question deep-research creates a run whose loom status
// names the workflow, a digest and a file. That file lists the runs and the
// feedback records of deep-research only, and the revisions of the bound
// project artifact. A question that names no workflow fails with no run
// created.
func TestSnapshotOfDeepResearchIsFrozenAtTheStart(t *testing.T) {
	w := snapshotEnv(t)
	teamLessons(t)
	listed := atGate(t, researchModule, skyQuestion)
	deliver(t, listed)
	commentOn(t, listed, "report.md", "too thin")
	other := atGate(t, scanModule, advisoriesQuery)
	commentOn(t, other, "plan.md", "names no version")
	records := feedbackIDs(t, listed)
	if len(records) != 2 {
		t.Fatalf("the run of deep-research holds the records %q, want its answer and its comment", records)
	}

	id := startRun(t, learnModule, "--memory", "lessons=team-lessons", "deep-research")
	f := w.frozen(t, id)
	mustContain(t, "the snapshot line", f.line, "deep-research")
	f.mustBeStoredUnderItsDigest(t, w)
	f.mustLearnFrom(t, "deep-research")
	f.mustListRuns(t, listed)
	f.mustListRecords(t, records...)
	revisions := f.revisionsOf(t, "team-lessons")
	if len(revisions) != 2 {
		t.Fatalf("the frozen file lists %d revisions of team-lessons, want 2", len(revisions))
	}
	mustBeRevision(t, revisions[0], 1, firstTeamLessonsDigest, "person", "The first lessons.")
	mustBeRevision(t, revisions[1], 2, secondTeamLessonsDigest, "person", "Added the lesson on primary sources.")

	got := loomFails(t, "start", learnModule, noWorkflowQuestion)
	mustContain(t, "the error", got, noWorkflowQuestion)
	mustListNoMoreRuns(t, 3)
}
