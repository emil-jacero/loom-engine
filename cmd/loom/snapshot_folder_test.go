package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The tests of the snapshot folder: what the function of a step is handed
// beside the bundle (assumptions A7 and A8). They use the environment of the
// snapshot tests. Each step calls the function run of its own step module.
// The stand-in for dagger keeps a copy of each folder that a call is handed,
// as <step module>/folder-run/<argument>, and a call that is handed no
// folder leaves no folder-run (assumption A12).

// relearnModule is the workflow folder of recall-again. It reads a snapshot
// as the workflow recall does, and the answer revise at its gate sends the
// run back to the step distill, so one run launches that step twice.
const relearnModule = "relearn"

const relearnTopology = `{
  "schema": "loom.workflow/v1",
  "name": "recall-again",
  "entry": "distill",
  "snapshot": {"description": "The feedback on the runs of one workflow."},
  "memory": {"lessons": {"description": "The lessons that a run reads."}},
  "steps": {
    "distill": {"kind": "agent", "module": "./modules/distill", "snapshot": "records", "max_visits": 3, "on": {"done": "check"}},
    "check": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "publish", "revise": "distill"}},
    "publish": {"kind": "agent", "module": "./modules/publish", "on": {"done": "deliver"}}
  }
}`

// conversationReply is what the model said in the conversation of the
// scenario "The kernel passes a journal body unchanged". It holds a line
// break, quotation marks, <, > and &, and text that is not ASCII.
const conversationReply = "Rayleigh scattering: its strength is ∝ λ⁻⁴.\nSo \"blue\" <b>wins</b> & violet is absorbed. 空は青い。"

// conversationEnvelope is a done envelope with one conversation. The keys
// of the conversation are not in the order of the alphabet, and the count of
// output tokens is 2^53 + 1, which a float cannot hold: a copy that reads
// the body and writes it again changes both.
func conversationEnvelope() string {
	return `{"outcome": "done", "output": {"angles": []}, "artifacts": [],
  "conversations": [{"model": "stub", "system": "You are the scoper.", "tools": [],
    "messages": [{"role": "user", "content": "Why is the sky blue?"},
                 {"role": "assistant", "content": ` + jsonString(conversationReply) + `}],
    "usage": {"output": 9007199254740993, "input": 7}}]}`
}

// sourcePage is the source file of the scenario "An artifact that nothing
// points at is left out".
const sourcePage = "<html><body>Rayleigh scattering, in one page.</body></html>\n"

// setFile writes one file of a stand-in workflow folder: its manifest, as
// workflow.json, or what a step module returns from then on, as MODULE.json
// for every call of the step module MODULE, or MODULE.N.json for its Nth
// call. The declarations that the test does not write follow what the modules
// return at that moment (writeManifest).
func (w snapshotWorld) setFile(t *testing.T, workflow, name, content string) {
	t.Helper()
	dir := filepath.Join(w.workflows, workflow)
	if name == "workflow.json" {
		w.manifests[workflow] = content
	} else {
		module, rest, _ := strings.Cut(name, ".")
		writeFakeModule(t, filepath.Join(dir, "modules", module), map[string]string{"run." + rest: content})
	}
	if manifest, ok := w.manifests[workflow]; ok {
		writeManifest(t, dir, manifest)
	}
}

// addRelearn adds the workflow folder of relearnTopology, where every step
// returns done.
func (w snapshotWorld) addRelearn(t *testing.T) {
	t.Helper()
	for name, content := range map[string]string{"workflow.json": relearnTopology, "distill.json": done, "publish.json": done} {
		w.setFile(t, relearnModule, name, content)
	}
}

// calls returns the calls of the step module of a workflow folder that the
// stand-in logged, oldest first: each is the function run and then its
// arguments.
func (w snapshotWorld) calls(t *testing.T, workflow, module string) [][]string {
	t.Helper()
	log, err := os.ReadFile(filepath.Join(moduleOf(w.workflows, workflow, module), "calls.log"))
	if err != nil {
		t.Fatalf("the stand-in logged no call of the module %s: %v", module, err)
	}
	var calls [][]string
	for line := range strings.SplitSeq(string(log), "\n") {
		if f := strings.Fields(line); len(f) > 0 && f[0] == "run" {
			calls = append(calls, f)
		}
	}
	return calls
}

// handedFolders returns the arguments under which the last call of the step
// module of a workflow folder was handed a folder, by name sorted. It is
// empty for a call that was handed no folder.
func (w snapshotWorld) handedFolders(t *testing.T, workflow, module string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(moduleOf(w.workflows, workflow, module), "folder-run"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var arguments []string
	for _, e := range entries {
		arguments = append(arguments, e.Name())
	}
	return arguments
}

// handedFolder is the folder that a call was handed: the content of each
// file in it, by its path in the folder, with / between the parts.
type handedFolder map[string]string

// folderOf reads the folder that the last call of a function was handed
// under an argument. It fails the test when the call was handed no folder,
// a folder under another argument, more than one folder, or a folder with
// no file. A link in the folder is an error: the function of a step runs in
// a container, which gets the folder and not what a link points at
// (assumption A8: the kernel copies each file).
func (w snapshotWorld) folderOf(t *testing.T, workflow, function, argument string) handedFolder {
	t.Helper()
	if got := w.handedFolders(t, workflow, function); !slices.Equal(got, []string{argument}) {
		t.Fatalf("the last call of %s was handed a folder under the arguments %q, want one folder, under %s", function, got, argument)
	}
	root := filepath.Join(moduleOf(w.workflows, workflow, function), "folder-run", argument)
	folder := handedFolder{}
	err := filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !e.Type().IsRegular() {
			t.Errorf("the folder under %s holds %s, which is no file with a content of its own (%s)", argument, rel, e.Type())
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		folder[rel] = string(content)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(folder) == 0 {
		t.Fatalf("the folder that %s was handed under %s holds no file", function, argument)
	}
	return folder
}

// paths returns the paths of all files in the folder, sorted.
func (f handedFolder) paths() []string {
	return slices.Sorted(maps.Keys(f))
}

// file returns the content of one file of the folder, and fails the test
// when the folder does not hold it.
func (f handedFolder) file(t *testing.T, path string) string {
	t.Helper()
	content, ok := f[path]
	if !ok {
		t.Fatalf("the folder holds no file %s; it holds %q", path, f.paths())
	}
	return content
}

// under returns what the folder holds under one of its folders, sorted:
// the path of each file from there.
func (f handedFolder) under(dir string) []string {
	names := []string{}
	for _, path := range f.paths() {
		if rest, ok := strings.CutPrefix(path, dir+"/"); ok {
			names = append(names, rest)
		}
	}
	return names
}

// mustHoldOnly checks that the folder holds these files under one of its
// folders, and no other file there.
func (f handedFolder) mustHoldOnly(t *testing.T, dir string, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := f.under(dir); !slices.Equal(got, want) {
		t.Errorf("the folder holds under %s the files\n%q\nwant\n%q", dir, got, want)
	}
}

// mustBeSameFolder checks that two folders hold the same files with the
// same content.
func mustBeSameFolder(t *testing.T, first, second handedFolder) {
	t.Helper()
	if !slices.Equal(first.paths(), second.paths()) {
		t.Errorf("the folder of the second launch holds other files than the folder of the first:\nfirst:  %q\nsecond: %q", first.paths(), second.paths())
	}
	for _, path := range first.paths() {
		if after, ok := second[path]; ok && after != first[path] {
			t.Errorf("the file %s changed between the two launches:\nfirst:\n%s\nsecond:\n%s", path, first[path], after)
		}
	}
}

// journalLine is one line of a journal file of the folder: the JSON text of
// each field of the object on that line, as the file holds it.
type journalLine map[string]json.RawMessage

// journal reads the journal file of a run in the folder. It fails the test
// when the folder holds no such file, or when a line is not one JSON object.
func (f handedFolder) journal(t *testing.T, run string) []journalLine {
	t.Helper()
	path := "journals/" + run + ".jsonl"
	content := strings.TrimSuffix(f.file(t, path), "\n")
	if content == "" {
		return nil
	}
	var lines []journalLine
	for i, text := range strings.Split(content, "\n") {
		var line journalLine
		if err := json.Unmarshal([]byte(text), &line); err != nil {
			t.Fatalf("line %d of %s is not one JSON object: %v\n%s", i+1, path, err, text)
		}
		lines = append(lines, line)
	}
	return lines
}

// seq returns the journal number of a line, or -1 for a line that holds
// none.
func (l journalLine) seq() int64 {
	var seq int64
	if raw, ok := l["seq"]; !ok || json.Unmarshal(raw, &seq) != nil {
		return -1
	}
	return seq
}

// text returns a field of a line that holds a JSON string. A field that is
// missing or holds another value gives a text that no record has.
func (l journalLine) text(field string) string {
	var text string
	if raw, ok := l[field]; !ok || json.Unmarshal(raw, &text) != nil {
		return "<no text: " + string(l[field]) + ">"
	}
	return text
}

// seqsOf returns the journal number of each line.
func seqsOf(lines []journalLine) []int64 {
	seqs := make([]int64, 0, len(lines))
	for _, l := range lines {
		seqs = append(seqs, l.seq())
	}
	return seqs
}

// sameJSON reports whether two JSON texts hold the same value. Numbers are
// compared by their digits.
func sameJSON(a, b []byte) bool {
	read := func(text []byte) (any, bool) {
		dec := json.NewDecoder(bytes.NewReader(text))
		dec.UseNumber()
		var v any
		return v, dec.Decode(&v) == nil
	}
	x, okX := read(a)
	y, okY := read(b)
	return okX && okY && reflect.DeepEqual(x, y)
}

// mustBeRecord checks one line of a journal file against the journal record
// that the store holds: the line has the six fields of assumption A7 and no
// other, with the number, the time, the event, the step, the attributes and
// the body of the record.
func mustBeRecord(t *testing.T, what string, line journalLine, record kernel.Entry) {
	t.Helper()
	fields := []string{"attrs", "body", "event", "seq", "step", "time"}
	if got := slices.Sorted(maps.Keys(line)); !slices.Equal(got, fields) {
		t.Errorf("%s holds the fields %q, want %q", what, got, fields)
	}
	if got := line.seq(); got != record.Seq {
		t.Errorf("%s holds the number %d, want %d", what, got, record.Seq)
	}
	for field, want := range map[string]string{"time": record.Time, "event": record.Event, "step": record.Step} {
		if got := line.text(field); got != want {
			t.Errorf("%s holds the %s %q, want %q", what, field, got, want)
		}
	}
	if !sameJSON(line["attrs"], record.Attrs) {
		t.Errorf("%s holds the attributes\n%s\nwant those of the record in the store\n%s", what, line["attrs"], record.Attrs)
	}
	if !sameJSON(line["body"], record.Body) {
		t.Errorf("%s holds the body\n%s\nwant that of the record in the store\n%s", what, line["body"], record.Body)
	}
}

// journalOf returns the journal records of a run, in the order of the
// journal. No command prints the time, the attributes and the body of a
// record, so the test reads the journal through the store that loom uses.
func journalOf(t *testing.T, id string) []kernel.Entry {
	t.Helper()
	store, err := kernel.OpenSQLite(filepath.Join(os.Getenv("LOOM_HOME"), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	entries, err := store.Journal(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatalf("the store holds no journal record of the run %s", id)
	}
	return entries
}

// journalEnd returns the journal_end of a run in the frozen file: the
// number of its last journal record at the freeze.
func (f frozenFile) journalEnd(t *testing.T, run string) int64 {
	t.Helper()
	for _, r := range f.runs(t) {
		if r["id"] != run {
			continue
		}
		end, ok := r["journal_end"].(float64)
		if !ok {
			t.Fatalf("the run %s holds the journal_end %#v in the frozen file, want a number", run, r["journal_end"])
		}
		return int64(end)
	}
	t.Fatalf("the frozen file does not list the run %s", run)
	return 0
}

// assistantReply returns what the model said last in the first conversation
// of the body of a step end record.
func assistantReply(t *testing.T, what string, body []byte) string {
	t.Helper()
	var b struct {
		Conversations []struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		} `json:"conversations"`
	}
	if err := json.Unmarshal(body, &b); err != nil {
		t.Fatalf("%s is not a JSON object: %v\n%s", what, err, body)
	}
	if len(b.Conversations) == 0 || len(b.Conversations[0].Messages) == 0 {
		t.Fatalf("%s holds no conversation with a message:\n%s", what, body)
	}
	messages := b.Conversations[0].Messages
	return messages[len(messages)-1].Content
}

// Scenario: The step receives the frozen file. The step distill of the
// workflow recall names the argument records. The stand-in is handed one
// folder, under records, and its snapshot.json is, byte for byte, the file
// that loom status names.
func TestSnapshotFolderStepReceivesTheFrozenFile(t *testing.T) {
	w := snapshotEnv(t)
	listed := atGate(t, researchModule, skyQuestion)
	commentOn(t, listed, "plan.md", "too broad")
	id := atGate(t, learnModule, "--memory", "lessons=new-lessons", "deep-research")
	f := w.frozen(t, id)

	folder := w.folderOf(t, learnModule, "distill", "records")
	if got := folder.file(t, "snapshot.json"); got != f.content {
		t.Errorf("snapshot.json in the folder is\n%s\nwant the frozen file that loom status names, %s:\n%s", got, f.path, f.content)
	}
}

// Scenario: A step with no snapshot argument gets the bundle only. Guard:
// before this change every step is handed the bundle and nothing else. The
// step publish of the workflow recall names no snapshot argument and no
// secret, and its run has a snapshot.
func TestSnapshotFolderStepWithNoArgumentGetsTheBundleOnly(t *testing.T) {
	w := snapshotEnv(t)
	atGate(t, researchModule, skyQuestion)
	id := atGate(t, learnModule, "--memory", "lessons=new-lessons", "deep-research")
	w.frozen(t, id)
	deliver(t, id)

	bundle := keptBundle(t, filepath.Join(w.workflows, learnModule), "publish")
	if bundle["run"] != id || bundle["step"] != "publish" {
		t.Errorf("the bundle of publish names the run %#v and the step %#v, want %s and publish", bundle["run"], bundle["step"], id)
	}
	if got := w.handedFolders(t, learnModule, "publish"); len(got) != 0 {
		t.Errorf("the step publish names no snapshot argument, and it was handed a folder under %q", got)
	}
	calls := w.calls(t, learnModule, "publish")
	if len(calls) != 1 {
		t.Fatalf("the stand-in logged %d calls of publish, want 1: %q", len(calls), calls)
	}
	if call := calls[0]; len(call) != 3 || call[1] != "--bundle" {
		t.Errorf("the call of publish is %q, want the function run, --bundle and the file of the bundle, and nothing else", call)
	}
}

// Scenario: A later launch gets the same content. The run of recall-again
// launches distill, and the answer revise at its gate launches it again.
// Between the two launches a person comments on the plan of the listed run,
// which no record pointed at before, and answers its gate. The listed run is
// then delivered, and a person comments on its report. So the store holds
// new feedback records, a new artifact that a record points at and a longer
// journal of the listed run when the step is launched again.
func TestSnapshotFolderLaterLaunchGetsTheSameContent(t *testing.T) {
	w := snapshotEnv(t)
	w.addRelearn(t)
	listed := atGate(t, researchModule, skyQuestion)
	id := atGate(t, relearnModule, "deep-research")
	first := w.folderOf(t, relearnModule, "distill", "records")

	onPlan := commentOn(t, listed, "plan.md", "too broad")
	deliver(t, listed)
	onReport := commentOn(t, listed, "report.md", "too thin")
	mustContain(t, "the feedback list of the listed run", loom(t, "feedback", "list", listed), onPlan, onReport)

	loom(t, "answer", id, "revise")
	loom(t, "serve", "--drain")
	if calls := w.calls(t, relearnModule, "distill"); len(calls) != 2 {
		t.Fatalf("the stand-in logged %d calls of distill, want 2: %q", len(calls), calls)
	}
	second := w.folderOf(t, relearnModule, "distill", "records")
	mustBeSameFolder(t, first, second)
}

// Scenario: The folder holds one journal file for each listed run. The
// first run of deep-research is delivered and the second waits at its gate.
// A run of another workflow writes journal records between theirs, so the
// numbers of a listed run do not count from 1 with no gap. Nothing writes to
// the journal of a listed run after the freeze, so each file holds the
// whole journal that the store holds for its run.
func TestSnapshotFolderHoldsOneJournalFileForEachListedRun(t *testing.T) {
	w := snapshotEnv(t)
	first := atGate(t, researchModule, skyQuestion)
	atGate(t, scanModule, advisoriesQuery)
	deliver(t, first)
	second := atGate(t, researchModule, "why is the sea blue?")
	id := atGate(t, learnModule, "--memory", "lessons=new-lessons", "deep-research")
	f := w.frozen(t, id)
	f.mustListRuns(t, first, second)

	folder := w.folderOf(t, learnModule, "distill", "records")
	folder.mustHoldOnly(t, "journals", first+".jsonl", second+".jsonl")
	for _, run := range []string{first, second} {
		records := journalOf(t, run)
		if last, end := records[len(records)-1].Seq, f.journalEnd(t, run); last != end {
			t.Fatalf("the journal of %s ends with the record %d, and the frozen file names %d: a record was written after the freeze", run, last, end)
		}
		lines := folder.journal(t, run)
		if len(lines) != len(records) {
			t.Errorf("the journal file of %s holds %d lines, want one for each of the %d journal records of the run", run, len(lines), len(records))
			continue
		}
		for i, line := range lines {
			mustBeRecord(t, "line "+strconv.Itoa(i+1)+" of the journal file of "+run, line, records[i])
		}
	}
}

// Scenario: A journal record that is written later is not in the folder.
// The listed run waits at its gate when the run of recall is created, which
// is when the snapshot is frozen. A person answers the gate before the step
// distill is launched, and the listed run goes on to its end. The journal
// file ends with the record that the frozen file names, and holds the
// records of the freeze and no other.
func TestSnapshotFolderJournalRecordWrittenLaterIsNotInTheFolder(t *testing.T) {
	w := snapshotEnv(t)
	atGate(t, scanModule, advisoriesQuery)
	listed := atGate(t, researchModule, skyQuestion)
	atFreeze := journalOf(t, listed)
	id := startRun(t, learnModule, "--memory", "lessons=new-lessons", "deep-research")
	end := w.frozen(t, id).journalEnd(t, listed)
	if last := atFreeze[len(atFreeze)-1].Seq; last != end {
		t.Fatalf("the frozen file names the record %d as the journal end of %s, and the journal ended with %d at the freeze", end, listed, last)
	}

	loom(t, "answer", listed, "approve")
	loom(t, "serve", "--drain")
	later := journalOf(t, listed)
	if len(later) <= len(atFreeze) || later[len(atFreeze)].Event != kernel.EventGateAnswer {
		t.Fatalf("the answer wrote no journal record of %s after the record %d", listed, end)
	}

	lines := w.folderOf(t, learnModule, "distill", "records").journal(t, listed)
	if len(lines) == 0 {
		t.Fatalf("the journal file of %s holds no line", listed)
	}
	if got := lines[len(lines)-1].seq(); got != end {
		t.Errorf("the journal file of %s ends with the record %d, want the record %d that the frozen file names", listed, got, end)
	}
	var want []int64
	for _, record := range atFreeze {
		want = append(want, record.Seq)
	}
	if got := seqsOf(lines); !slices.Equal(got, want) {
		t.Errorf("the journal file of %s holds the records %v, want the records of the freeze, %v", listed, got, want)
	}
	for _, line := range lines {
		if line.text("event") == kernel.EventGateAnswer {
			t.Errorf("the journal file of %s holds the answer at the gate, which was written after the freeze: record %d", listed, line.seq())
		}
	}
}

// Scenario: The kernel passes a journal body unchanged. The step scope of
// the listed run returns a conversation, and the body of its step end
// record holds it. The journal file holds, for that record, the JSON text
// of the body that the store holds, character for character, and the reply
// of the model in it is the text that the stand-in returned.
func TestSnapshotFolderKernelPassesAJournalBodyUnchanged(t *testing.T) {
	w := snapshotEnv(t)
	w.setFile(t, researchModule, "scope.json", conversationEnvelope())
	listed := atGate(t, researchModule, skyQuestion)
	var stored *kernel.Entry
	for _, record := range journalOf(t, listed) {
		if record.Event == kernel.EventStepEnd && record.Step == "scope" {
			stored = &record
		}
	}
	if stored == nil {
		t.Fatalf("the journal of %s holds no step end record of scope", listed)
	}
	if said := assistantReply(t, "the body in the store", stored.Body); said != conversationReply {
		t.Fatalf("the body in the store holds the reply %q, want the reply that the stand-in returned, %q", said, conversationReply)
	}
	atGate(t, learnModule, "--memory", "lessons=new-lessons", "deep-research")

	lines := w.folderOf(t, learnModule, "distill", "records").journal(t, listed)
	at := slices.IndexFunc(lines, func(l journalLine) bool { return l.seq() == stored.Seq })
	if at < 0 {
		t.Fatalf("the journal file of %s holds no record %d, the step end record of scope; it holds %v", listed, stored.Seq, seqsOf(lines))
	}
	body := lines[at]["body"]
	if len(body) == 0 {
		t.Fatalf("the record %d in the journal file holds no body", stored.Seq)
	}
	if string(body) != string(stored.Body) {
		t.Errorf("the journal file changed the body of the record %d:\nfile:\n%s\nstore:\n%s", stored.Seq, body, stored.Body)
	}
	if said := assistantReply(t, "the body in the journal file", body); said != conversationReply {
		t.Errorf("the body in the journal file holds the reply\n%q\nwant, character for character,\n%q", said, conversationReply)
	}
}

// Scenario: The folder holds the artifact that a record points at. The
// listed run is delivered, and a person comments on its report. The frozen
// file names the report in the target of that record as sha256:<digest>,
// and the folder holds the report under that digest.
func TestSnapshotFolderHoldsTheArtifactThatARecordPointsAt(t *testing.T) {
	w := snapshotEnv(t)
	listed := atGate(t, researchModule, skyQuestion)
	deliver(t, listed)
	onReport := commentOn(t, listed, "report.md", "too thin")
	id := atGate(t, learnModule, "--memory", "lessons=new-lessons", "deep-research")
	digest := digestOf(snapshotReport)
	records := w.frozen(t, id).feedback(t)
	at := slices.IndexFunc(records, func(r map[string]any) bool { return r["id"] == onReport })
	if at < 0 {
		t.Fatalf("the frozen file does not list the record %s on the report", onReport)
	}
	if target, _ := records[at]["target"].(map[string]any); target["artifact"] != "sha256:"+digest {
		t.Fatalf("the record %s points at %#v in the frozen file, want the report, sha256:%s", onReport, records[at]["target"], digest)
	}

	folder := w.folderOf(t, learnModule, "distill", "records")
	if got := folder.file(t, "artifacts/"+digest); got != snapshotReport {
		t.Errorf("the file artifacts/%s holds\n%q\nwant the content of the report\n%q", digest, got, snapshotReport)
	}
}

// Scenario: The folder holds the content of each listed revision. A person
// made the two revisions of team-lessons, and the run of recall binds its
// slot lessons to that project artifact. No feedback record points at an
// artifact, so the two revisions are all that the folder holds under
// artifacts.
func TestSnapshotFolderHoldsTheContentOfEachListedRevision(t *testing.T) {
	w := snapshotEnv(t)
	teamLessons(t)
	atGate(t, researchModule, skyQuestion)
	id := atGate(t, learnModule, "--memory", "lessons=team-lessons", "deep-research")
	if revisions := w.frozen(t, id).revisionsOf(t, "team-lessons"); len(revisions) != 2 {
		t.Fatalf("the frozen file lists %d revisions of team-lessons, want 2", len(revisions))
	}

	folder := w.folderOf(t, learnModule, "distill", "records")
	folder.mustHoldOnly(t, "artifacts", firstTeamLessonsDigest, secondTeamLessonsDigest)
	for digest, content := range map[string]string{
		firstTeamLessonsDigest:  firstTeamLessons,
		secondTeamLessonsDigest: secondTeamLessons(t),
	} {
		if got := folder.file(t, "artifacts/"+digest); got != content {
			t.Errorf("the file artifacts/%s holds\n%q\nwant the content of the revision\n%q", digest, got, content)
		}
	}
}

// Scenario: An artifact that nothing points at is left out. The step write
// of the listed run stores a report and a source file, and a person
// comments on the report only. The artifact store holds the source file,
// and the journal of the listed run names its digest. The folder holds the
// report under artifacts, and neither the source file nor the plan of the
// run, which no record points at either.
func TestSnapshotFolderLeavesOutAnArtifactThatNothingPointsAt(t *testing.T) {
	w := snapshotEnv(t)
	w.setFile(t, researchModule, "write.json", envelope(
		art{name: "report.md", content: snapshotReport, why: "The report was written from the plan."},
		art{name: "source-1.html", content: sourcePage, why: "The page that the report cites."},
	))
	listed := atGate(t, researchModule, skyQuestion)
	deliver(t, listed)
	commentOn(t, listed, "report.md", "too thin")
	source := digestOf(sourcePage)
	if got, err := os.ReadFile(filepath.Join(w.artifacts, source)); err != nil || string(got) != sourcePage {
		t.Fatalf("the artifact store does not hold the source file under %s: %q (err %v)", source, got, err)
	}
	named := slices.ContainsFunc(journalOf(t, listed), func(record kernel.Entry) bool {
		return record.Event == kernel.EventStepEnd && strings.Contains(string(record.Body), source)
	})
	if !named {
		t.Fatalf("no step end record of %s names the source file %s", listed, source)
	}
	atGate(t, learnModule, "--memory", "lessons=new-lessons", "deep-research")

	folder := w.folderOf(t, learnModule, "distill", "records")
	if _, held := folder["artifacts/"+source]; held {
		t.Errorf("the folder holds the source file artifacts/%s, which no listed record and no listed revision points at", source)
	}
	folder.mustHoldOnly(t, "artifacts", digestOf(snapshotReport))
}

// The Done when line of the slice: the stand-in is handed a folder whose
// snapshot.json equals the frozen file, with one journal file for each
// listed run that ends at the named record and one artifact file for each
// digest that a record or a revision points at. A second launch gets the
// same content after a new feedback record, and a step with no snapshot
// argument is handed no folder.
func TestSnapshotFolderIsHandedToTheStepThatNamesTheArgument(t *testing.T) {
	w := snapshotEnv(t)
	w.addRelearn(t)
	teamLessons(t)
	first := atGate(t, researchModule, skyQuestion)
	deliver(t, first)
	commentOn(t, first, "report.md", "too thin")
	second := atGate(t, researchModule, "why is the sea blue?")
	ends := map[string]int64{}
	for _, run := range []string{first, second} {
		records := journalOf(t, run)
		ends[run] = records[len(records)-1].Seq
	}

	id := atGate(t, relearnModule, "--memory", "lessons=team-lessons", "deep-research")
	f := w.frozen(t, id)
	f.mustListRuns(t, first, second)
	folder := w.folderOf(t, relearnModule, "distill", "records")
	if got := folder.file(t, "snapshot.json"); got != f.content {
		t.Errorf("snapshot.json in the folder is\n%s\nwant the frozen file that loom status names, %s:\n%s", got, f.path, f.content)
	}
	folder.mustHoldOnly(t, "journals", first+".jsonl", second+".jsonl")
	for run, end := range ends {
		if named := f.journalEnd(t, run); named != end {
			t.Fatalf("the frozen file names the record %d as the journal end of %s, and the journal ended with %d at the freeze", named, run, end)
		}
		lines := folder.journal(t, run)
		if len(lines) == 0 || lines[len(lines)-1].seq() != end {
			t.Errorf("the journal file of %s holds the records %v, want it to end with the record %d that the frozen file names", run, seqsOf(lines), end)
		}
	}
	report := digestOf(snapshotReport)
	folder.mustHoldOnly(t, "artifacts", report, firstTeamLessonsDigest, secondTeamLessonsDigest)
	for digest, content := range map[string]string{
		report:                  snapshotReport,
		firstTeamLessonsDigest:  firstTeamLessons,
		secondTeamLessonsDigest: secondTeamLessons(t),
	} {
		if got := folder.file(t, "artifacts/"+digest); got != content {
			t.Errorf("the file artifacts/%s holds\n%q\nwant\n%q", digest, got, content)
		}
	}

	// A new feedback record on a listed run, on an artifact that no record
	// pointed at before, and then the second launch of distill.
	commentOn(t, second, "plan.md", "too broad")
	loom(t, "answer", id, "revise")
	loom(t, "serve", "--drain")
	if calls := w.calls(t, relearnModule, "distill"); len(calls) != 2 {
		t.Fatalf("the stand-in logged %d calls of distill, want 2: %q", len(calls), calls)
	}
	mustBeSameFolder(t, folder, w.folderOf(t, relearnModule, "distill", "records"))

	// The step publish names no snapshot argument.
	deliver(t, id)
	if calls := w.calls(t, relearnModule, "publish"); len(calls) != 1 {
		t.Fatalf("the stand-in logged %d calls of publish, want 1: %q", len(calls), calls)
	}
	if got := w.handedFolders(t, relearnModule, "publish"); len(got) != 0 {
		t.Errorf("the step publish names no snapshot argument, and it was handed a folder under %q", got)
	}
}
