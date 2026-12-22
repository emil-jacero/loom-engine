package kernel

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The description of the snapshot block in these tests.
const snapshotDescription = "The feedback on the runs of one workflow."

const snapshotBlock = `"snapshot":{"description":"` + snapshotDescription + `"}`

// A gate that names no snapshot argument.
const plainGate = `{"id":"review","kind":"gate","answers":["approve","revise"]}`

// snapshotTopology builds a topology from its steps and from the other
// members of its top level, such as a snapshot block.
func snapshotTopology(steps string, members ...string) []byte {
	return manifestOf(steps, members...)
}

// distillStep is an agent step with the id distill. It names the snapshot
// argument when the name is not empty.
func distillStep(argument string) string {
	if argument == "" {
		return `{"id":"distill","kind":"agent","module":"./modules/read_feedback"}`
	}
	return `{"id":"distill","kind":"agent","module":"./modules/read_feedback","snapshot":"` + argument + `"}`
}

// snapshotOf returns the snapshot argument that the step with the id names.
func snapshotOf(t *testing.T, topo Topology, id string) string {
	t.Helper()
	s, ok := topo.Step(id)
	if !ok {
		t.Fatalf("no step %q in %+v", id, topo.Steps)
	}
	return s.Snapshot
}

// refusesSnapshot checks that ParseManifest refuses the topology with an
// error that names each part, and returns no topology with the error.
func refusesSnapshot(t *testing.T, src []byte, parts ...string) {
	t.Helper()
	topo, err := ParseManifest(src)
	if err == nil {
		t.Fatalf("accepted %s", src)
	}
	for _, part := range parts {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("error %q does not name %q", err, part)
		}
	}
	if topo.Name != "" || len(topo.Steps) != 0 || topo.Snapshot != nil {
		t.Errorf("returned a topology with the error: %+v", topo)
	}
}

// Scenario: A workflow with a snapshot block starts.
func TestParseManifestReadsASnapshotBlockAndAStepThatNamesAnArgument(t *testing.T) {
	steps := distillStep("records") + `,{"id":"write","kind":"agent","module":"./modules/write_lessons"},` + plainGate
	topo, err := ParseManifest(snapshotTopology(steps, snapshotBlock))
	if err != nil {
		t.Fatalf("refused a well-formed snapshot declaration: %v", err)
	}
	if topo.Snapshot == nil {
		t.Fatalf("read no snapshot block, and the topology declares one")
	}
	if topo.Snapshot.Description != snapshotDescription {
		t.Errorf("description read as %q, want %q", topo.Snapshot.Description, snapshotDescription)
	}
	if got := snapshotOf(t, topo, "distill"); got != "records" {
		t.Errorf("step distill names the snapshot argument %q, want %q", got, "records")
	}
	if got := snapshotOf(t, topo, "write"); got != "" {
		t.Errorf("step write names the snapshot argument %q, and it names none", got)
	}
	if got := snapshotOf(t, topo, "review"); got != "" {
		t.Errorf("gate review names the snapshot argument %q, and it names none", got)
	}
}

// Scenario: A workflow with a snapshot block starts. A block that no step
// reads is allowed (assumption A1 of the design).
func TestParseManifestAcceptsASnapshotBlockThatNoStepReads(t *testing.T) {
	topo, err := ParseManifest(snapshotTopology(distillStep(""), snapshotBlock))
	if err != nil {
		t.Fatalf("refused a snapshot block that no step reads: %v", err)
	}
	if topo.Snapshot == nil {
		t.Fatalf("read no snapshot block, and the topology declares one")
	}
	if topo.Snapshot.Description != snapshotDescription {
		t.Errorf("description read as %q, want %q", topo.Snapshot.Description, snapshotDescription)
	}
	if got := snapshotOf(t, topo, "distill"); got != "" {
		t.Errorf("step distill names the snapshot argument %q, and it names none", got)
	}
}

// Guard, scenario: A workflow with no snapshot block starts as before.
func TestParseManifestAcceptsNoSnapshotBlock(t *testing.T) {
	steps := `{"id":"search","kind":"agent","module":"./modules/search","secrets":{"api_key":"ANTHROPIC_API_KEY"}},` + plainGate
	topo, err := ParseManifest(snapshotTopology(steps, `"memory":{"recall":{"description":"Lessons from feedback on earlier runs."}}`))
	if err != nil {
		t.Fatalf("refused a topology with no snapshot block: %v", err)
	}
	if topo.Snapshot != nil {
		t.Errorf("declares the snapshot %+v, want none", *topo.Snapshot)
	}
	if len(topo.Steps) != 2 {
		t.Fatalf("read %d steps, want 2: %+v", len(topo.Steps), topo.Steps)
	}
	for _, s := range topo.Steps {
		if s.Snapshot != "" {
			t.Errorf("step %q names the snapshot argument %q, and it names none", s.ID, s.Snapshot)
		}
	}
	search, _ := topo.Step("search")
	if got := search.Secrets["api_key"]; got != "ANTHROPIC_API_KEY" {
		t.Errorf("secret api_key of step search read as %q, want ANTHROPIC_API_KEY", got)
	}
}

// Scenario: A block with no description is refused.
func TestParseManifestRefusesASnapshotBlockWithNoDescription(t *testing.T) {
	refusesSnapshot(t, snapshotTopology(distillStep(""), `"snapshot":{"description":""}`), "snapshot")
}

func TestParseManifestRefusesASnapshotBlockWithABlankDescription(t *testing.T) {
	refusesSnapshot(t, snapshotTopology(distillStep(""), `"snapshot":{"description":"   "}`), "snapshot")
}

func TestParseManifestRefusesASnapshotBlockWithNoDescriptionField(t *testing.T) {
	refusesSnapshot(t, snapshotTopology(distillStep(""), `"snapshot":{}`), "snapshot")
}

// Scenario: A step that names an argument with no block is refused.
func TestParseManifestRefusesAStepThatNamesASnapshotArgumentWithNoBlock(t *testing.T) {
	steps := `{"id":"write","kind":"agent","module":"./modules/write_lessons"},` + distillStep("records")
	refusesSnapshot(t, snapshotTopology(steps), "distill")
}

// Scenario: An argument name that breaks the rule is refused.
func TestParseManifestRefusesASnapshotArgumentNameThatBreaksTheRule(t *testing.T) {
	refusesSnapshot(t, snapshotTopology(distillStep("Records Folder"), snapshotBlock), "distill")
}

// The rule of the spec: lowercase letters, digits and underscores, a letter
// first, at most 64 characters.
func TestParseManifestSnapshotArgumentNameRule(t *testing.T) {
	long64 := "a" + strings.Repeat("b", 63)
	long65 := "a" + strings.Repeat("b", 64)
	for _, name := range []string{"records", "records_folder", "a", "r2", "feedback_2026", long64} {
		topo, err := ParseManifest(snapshotTopology(distillStep(name), snapshotBlock))
		if err != nil {
			t.Errorf("refused the argument name %q, which keeps the rule: %v", name, err)
			continue
		}
		if got := snapshotOf(t, topo, "distill"); got != name {
			t.Errorf("step distill names the snapshot argument %q, want %q", got, name)
		}
	}
	for _, name := range []string{"Records", "records folder", "records-folder", "2records", "_records", "records.d", "records/all", "récords", long65} {
		t.Run(name, func(t *testing.T) {
			refusesSnapshot(t, snapshotTopology(distillStep(name), snapshotBlock), "distill")
		})
	}
}

// Scenario: A gate that names an argument is refused.
func TestParseManifestRefusesAGateThatNamesASnapshotArgument(t *testing.T) {
	gate := `{"id":"review","kind":"gate","answers":["approve","revise"],"snapshot":"records"}`
	refusesSnapshot(t, snapshotTopology(distillStep("records")+`,`+gate, snapshotBlock), "review")
}

// Scenario: An argument that the step already uses is refused.
func TestParseManifestRefusesTheSnapshotArgumentBundle(t *testing.T) {
	refusesSnapshot(t, snapshotTopology(distillStep("bundle"), snapshotBlock), "distill", "bundle")
}

// Scenario: An argument that the step already uses is refused.
func TestParseManifestRefusesASnapshotArgumentThatIsASecretOfTheStep(t *testing.T) {
	step := `{"id":"distill","kind":"agent","module":"./modules/read_feedback","secrets":{"api_key":"ANTHROPIC_API_KEY","search_key":"BRAVE_API_KEY"},"snapshot":"search_key"}`
	refusesSnapshot(t, snapshotTopology(step, snapshotBlock), "distill", "search_key")
}

// Scenario: An argument that the step already uses is refused. The rule
// looks at the secrets of the same step only: a snapshot argument beside
// other secrets, and a secret of that name on another step, are allowed.
func TestParseManifestAcceptsASnapshotArgumentThatNoSecretOfTheStepUses(t *testing.T) {
	steps := `{"id":"fetch","kind":"agent","module":"./modules/fetch","secrets":{"records":"RECORDS_TOKEN"}},` +
		`{"id":"distill","kind":"agent","module":"./modules/read_feedback","secrets":{"api_key":"ANTHROPIC_API_KEY"},"snapshot":"records"}`
	topo, err := ParseManifest(snapshotTopology(steps, snapshotBlock))
	if err != nil {
		t.Fatalf("refused a snapshot argument that no secret of its step uses: %v", err)
	}
	if got := snapshotOf(t, topo, "distill"); got != "records" {
		t.Errorf("step distill names the snapshot argument %q, want %q", got, "records")
	}
	if got := snapshotOf(t, topo, "fetch"); got != "" {
		t.Errorf("step fetch names the snapshot argument %q, and it names none", got)
	}
}

// The model call of the snapshot tests below: one call of a listed run,
// recorded through the CallJournal of the store with real request and reply
// bytes. Each body holds a marker that no journal entry holds, so a search
// of the folder for the marker finds a body that was written in any part.
const (
	snapshotCallID   = "c-5eed01"
	snapshotCallStep = "scope"

	requestMarker = "REQUEST-BODY-MARKER-4b1d"
	replyMarker   = "REPLY-BODY-MARKER-9e07"

	snapshotCallRequest = `{"model":"claude-opus-5-5","max_tokens":1024,"stream":false,` +
		`"system":"Answer briefly. ` + requestMarker + `",` +
		`"messages":[{"role":"user","content":"Why is the sky blue? ` + requestMarker + `"}]}`

	snapshotCallReply = `{"id":"msg_` + replyMarker + `","type":"message","role":"assistant","model":"claude-opus-5-5",` +
		`"content":[{"type":"thinking","thinking":"The sky scatters blue light most.","signature":"` + replyMarker + `"},` +
		`{"type":"text","text":"Rayleigh scattering."}],` +
		`"stop_reason":"end_turn","stop_sequence":null,"usage":{"input_tokens":12,"output_tokens":34}}`
)

// snapshotOfACall is a snapshot folder of a run that made one model call
// before the freeze.
type snapshotOfACall struct {
	dir    string // the snapshot folder
	listed string // the id of the listed run that made the call
}

// freezeACall records one model call of a run of deep-research through the
// store's CallJournal, freezes the snapshot of deep-research for a new run,
// and writes the snapshot folder of that new run, as a launch of a step
// that names a snapshot argument gets it.
func freezeACall(t *testing.T) snapshotOfACall {
	t.Helper()
	store := callStore(t)
	listed := NewRun(NewRunID(), "module", "digest", topology(t, gatedManifest), []byte(`{"question": "why?"}`))
	if err := store.CreateRun(listed); err != nil {
		t.Fatal(err)
	}
	var calls CallJournal = store
	start := ModelCallStart{Run: listed.ID, Step: snapshotCallStep, Call: snapshotCallID, Model: "claude-opus-5-5"}
	if err := calls.CallStart(start, []byte(snapshotCallRequest)); err != nil {
		t.Fatal(err)
	}
	end := ModelCallEnd{
		Run: listed.ID, Step: snapshotCallStep, Call: snapshotCallID,
		Status: CallOK, HTTPStatus: 200, RequestID: "req_snap1", StopReason: "end_turn", DurationMS: 840,
		Usage:    json.RawMessage(`{"input_tokens":12,"output_tokens":34}`),
		Thinking: []Thinking{{Text: "The sky scatters blue light most."}},
		Text:     []string{"Rayleigh scattering."},
	}
	if err := calls.CallEnd(end, []byte(snapshotCallReply)); err != nil {
		t.Fatal(err)
	}

	ref, found, err := store.Freeze("deep-research", nil)
	if err != nil || !found {
		t.Fatalf("Freeze: found %v, err %v", found, err)
	}
	reader := NewRun(NewRunID(), "module", "digest", topology(t, gatedManifest), []byte(`{"question": "what did we learn?"}`))
	reader.Snapshot = &ref
	if err := store.CreateRun(reader); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "snapshot")
	if err := store.WriteSnapshotFolder(reader, dir); err != nil {
		t.Fatalf("WriteSnapshotFolder: %v", err)
	}
	return snapshotOfACall{dir: dir, listed: listed.ID}
}

// snapshotLine is one line of a journal file of a snapshot folder.
type snapshotLine struct {
	Event string          `json:"event"`
	Step  string          `json:"step"`
	Attrs json.RawMessage `json:"attrs"`
}

// lineOf returns the one line of event in the journal file of the listed
// run, and fails the test when there is not exactly one.
func (s snapshotOfACall) lineOf(t *testing.T, event string) snapshotLine {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(s.dir, "journals", s.listed+".jsonl"))
	if err != nil {
		t.Fatalf("the folder holds no journal file of the listed run: %v", err)
	}
	var found []snapshotLine
	for _, raw := range strings.Split(strings.TrimSpace(string(text)), "\n") {
		line := decode[snapshotLine](t, json.RawMessage(raw))
		if line.Event == event {
			found = append(found, line)
		}
	}
	if len(found) != 1 {
		t.Fatalf("the journal file of %s holds %d %s lines, want 1:\n%s", s.listed, len(found), event, text)
	}
	return found[0]
}

// files returns every file of the folder by its path in the folder, with
// its content. It fails the test when the folder lacks the journal file of
// the listed run, so a search of an empty folder cannot pass.
func (s snapshotOfACall) files(t *testing.T) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(s.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(s.dir, path)
		if err != nil {
			return err
		}
		files[rel], err = os.ReadFile(path)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := files[filepath.Join("journals", s.listed+".jsonl")]; !ok {
		t.Fatalf("the folder holds no journal file of the listed run: %v", namesOf(files))
	}
	return files
}

func namesOf(files map[string][]byte) []string {
	var names []string
	for name := range files {
		names = append(names, name)
	}
	return names
}

// mustHoldNoBody checks that no file of the folder holds the bytes of the
// body or its marker, and that no file is named after the digest of the
// body, which a copy of the body table, compressed or not, would be.
func (s snapshotOfACall) mustHoldNoBody(t *testing.T, what, body, marker string) {
	t.Helper()
	digest := sha256Hex([]byte(body))
	for name, content := range s.files(t) {
		if bytes.Contains(content, []byte(body)) {
			t.Errorf("the file %s of the snapshot folder holds the %s body", name, what)
		} else if bytes.Contains(content, []byte(marker)) {
			t.Errorf("the file %s of the snapshot folder holds a part of the %s body (its marker %s)", name, what, marker)
		}
		if strings.Contains(filepath.Base(name), digest) {
			t.Errorf("the file %s of the snapshot folder is named after the digest of the %s body", name, what)
		}
	}
}

// Scenario: The call entries are in the snapshot without their bodies.
func TestASnapshotJournalFileHoldsTheCallEntriesWithTheDigestsOfTheirBodies(t *testing.T) {
	// Scenario: The call entries are in the snapshot without their bodies
	// Fails when: the journal file of a listed run in a snapshot folder
	// leaves out the loom.model_call.start or loom.model_call.end entry of a
	// call made before the freeze, or gives either entry no call id, or not
	// the SHA-256 digest and the size of its request or reply body.
	s := freezeACall(t)

	start := s.lineOf(t, EventModelCallStart)
	if start.Step != snapshotCallStep {
		t.Errorf("the start entry names the step %q, want %q", start.Step, snapshotCallStep)
	}
	sa := decode[startAttrs](t, start.Attrs)
	if sa.Call != snapshotCallID {
		t.Errorf("the start entry names the call %q, want %q", sa.Call, snapshotCallID)
	}
	if sa.Request == nil {
		t.Fatalf("the start entry names no request body: %s", start.Attrs)
	}
	if want := sha256Hex([]byte(snapshotCallRequest)); sa.Request.Digest != want {
		t.Errorf("the start entry names the request digest %q, want %q", sa.Request.Digest, want)
	}
	if want := int64(len(snapshotCallRequest)); sa.Request.Size != want {
		t.Errorf("the start entry names the request size %d, want %d", sa.Request.Size, want)
	}

	end := s.lineOf(t, EventModelCallEnd)
	if end.Step != snapshotCallStep {
		t.Errorf("the end entry names the step %q, want %q", end.Step, snapshotCallStep)
	}
	ea := decode[endAttrs](t, end.Attrs)
	if ea.Call != snapshotCallID {
		t.Errorf("the end entry names the call %q, want %q", ea.Call, snapshotCallID)
	}
	if ea.Reply == nil {
		t.Fatalf("the end entry names no reply body: %s", end.Attrs)
	}
	if want := sha256Hex([]byte(snapshotCallReply)); ea.Reply.Digest != want {
		t.Errorf("the end entry names the reply digest %q, want %q", ea.Reply.Digest, want)
	}
	if want := int64(len(snapshotCallReply)); ea.Reply.Size != want {
		t.Errorf("the end entry names the reply size %d, want %d", ea.Reply.Size, want)
	}
}

// Scenario: The call entries are in the snapshot without their bodies.
func TestASnapshotFolderHoldsNoRequestBodyOfAModelCall(t *testing.T) {
	// Scenario: The call entries are in the snapshot without their bodies
	// Fails when: a file of the snapshot folder holds the request body of a
	// model call, whole or in part, or is named after its digest.
	freezeACall(t).mustHoldNoBody(t, "request", snapshotCallRequest, requestMarker)
}

// Scenario: The call entries are in the snapshot without their bodies.
func TestASnapshotFolderHoldsNoReplyBodyOfAModelCall(t *testing.T) {
	// Scenario: The call entries are in the snapshot without their bodies
	// Fails when: a file of the snapshot folder holds the reply body of a
	// model call, whole or in part, or is named after its digest.
	freezeACall(t).mustHoldNoBody(t, "reply", snapshotCallReply, replyMarker)
}
