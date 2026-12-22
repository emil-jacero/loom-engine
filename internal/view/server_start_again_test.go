package view_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The viewer server tests of Start again and of who ended a run (run-actions,
// slice S4; design.md, Interface sheet, Viewer server): the fields input,
// workflow_dir and end of the run in the run document of GET /api/runs/{id},
// of a replay with ?at=<seq> and of the stream. The store is filled through
// the kernel's store, and a run is abandoned with the store's own Abandon, as
// loom abandon does. Each workflow folder is written to a temp folder, and
// Workflows of the server is the folder of LOOM_WORKFLOWS.

// stubFlow is the workflow of a folder named stub. Its manifest name,
// deep-research, is not the folder name, as with workflows/stub of the
// repo, so a test can tell the folder name from the manifest name. It starts
// at its gate, so a new run waits and an abandon ends it at once, and it
// declares the memory notes.
const stubFlow = `{
  "schema": "loom.workflow/v1",
  "name": "deep-research",
  "entry": "plan",
  "steps": {
    "plan": {
      "kind": "gate",
      "answers": ["approve", "revise"],
      "methods": [{"kind": "command"}],
      "on": {"approve": "write", "revise": "abandon"}
    },
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  },
  "memory": {
    "notes": {"description": "Notes that a person keeps."}
  }
}`

// The inputs of the run of the scenario "The run document gives the
// inputs": a question, a prompt, and the memory notes bound to revision 2
// of the project artifact team-notes.
const (
	againQuestion = "Why is the sky blue?"
	againPrompt   = "Answer for a child of six."
	againInput    = `{"question":"Why is the sky blue?","prompt":"Answer for a child of six."}`
	notesDigest   = "sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
)

// notesAt2 binds the memory notes to revision 2 of team-notes.
var notesAt2 = map[string]kernel.BoundMemory{
	"notes": {Artifact: "team-notes", Revision: 2, Digest: notesDigest},
}

// noLongerNeeded is the reason of loom abandon in the scenario "An
// abandoned run shows who ended it and why".
const noLongerNeeded = "no longer needed"

// againMemory is one memory of run.input.memory.
type againMemory struct {
	Name     string `json:"name"`
	Artifact string `json:"artifact"`
	Revision int    `json:"revision"`
}

// againEnd is run.end. Reason is nil when the key is left out.
type againEnd struct {
	By     string  `json:"by"`
	Reason *string `json:"reason"`
}

// againDoc is the view document as JSON, with the keys that Start again and
// the header of an ended run read. A pointer is nil when its key is left
// out of the document.
type againDoc struct {
	Run struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		Input  *struct {
			Question string         `json:"question"`
			Prompt   string         `json:"prompt"`
			Memory   *[]againMemory `json:"memory"`
		} `json:"input"`
		WorkflowDir *string   `json:"workflow_dir"`
		End         *againEnd `json:"end"`
	} `json:"run"`
}

// readAgain reads a view document from its JSON.
func readAgain(t *testing.T, raw []byte) againDoc {
	t.Helper()
	var d againDoc
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatalf("the view document %s: %v", raw, err)
	}
	return d
}

// againDocOf gets the view document at path (GET /api/runs/{id}, with or
// without ?at=) from the viewer, and fails unless it answers 200.
func againDocOf(t *testing.T, h http.Handler, path string) (againDoc, []byte) {
	t.Helper()
	status, raw := fetch(t, h, path)
	if status != http.StatusOK {
		t.Fatalf("GET %s: status %d, %s", path, status, raw)
	}
	return readAgain(t, raw), raw
}

// startedFrom creates a run of the workflow folder dir in the store, as
// loom start does: the row holds the absolute folder and the input, and the
// run start entry holds the bound memory.
func startedFrom(t *testing.T, store *kernel.SQLite, dir, input string, memory map[string]kernel.BoundMemory) kernel.Run {
	t.Helper()
	wf, err := kernel.LoadWorkflow(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := kernel.NewRun(kernel.NewRunID(), wf.Dir, wf.Digest, wf.Topology, json.RawMessage(input))
	r.Memory = memory
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	return r
}

// stubRun is a store with one run of the folder stub right under root, the
// folder of LOOM_WORKFLOWS, started with againInput and notesAt2. The run
// waits at its gate plan.
func stubRun(t *testing.T) (*kernel.SQLite, string, kernel.Run) {
	t.Helper()
	root := t.TempDir()
	dir := workflowFolder(t, root, "stub", stubFlow, "write")
	store := emptyStore(t)
	return store, root, startedFrom(t, store, dir, againInput, notesAt2)
}

// onRoot is the handler of a viewer on loopbackAddr over the store, whose
// Workflows is root.
func onRoot(store *kernel.SQLite, root string) http.Handler {
	return view.Server{Store: store, Workflows: root, Addr: loopbackAddr}.Handler()
}

// abandonedBy abandons the run through the store with who asked and the
// reason, as loom abandon does, and fails unless the run ends abandoned.
func abandonedBy(t *testing.T, store *kernel.SQLite, id, by, reason string) {
	t.Helper()
	if status, err := store.Abandon(id, by, reason); err != nil || status != kernel.Abandoned {
		t.Fatalf("the test needs an abandoned run: Abandon returned %q, %v, want abandoned and no error", status, err)
	}
}

// mustShowEnd checks that the document holds run.end with who asked by and
// the reason. An empty reason wants the reason left out or empty.
func mustShowEnd(t *testing.T, d againDoc, raw []byte, by, reason string) {
	t.Helper()
	if d.Run.End == nil {
		t.Fatalf("the run document holds no run.end, want who asked %q and the reason %q: %s", by, reason, raw)
	}
	var got string
	if d.Run.End.Reason != nil {
		got = *d.Run.End.Reason
	}
	if d.Run.End.By != by || got != reason {
		t.Fatalf("run.end gives who asked %q and the reason %q, want %q and %q: %s", d.Run.End.By, got, by, reason, raw)
	}
}

// mustShowWorkflowDir checks that the document holds run.workflow_dir with
// the value want.
func mustShowWorkflowDir(t *testing.T, d againDoc, raw []byte, want string) {
	t.Helper()
	if d.Run.WorkflowDir == nil {
		t.Fatalf("the run document holds no run.workflow_dir, want %q: %s", want, raw)
	}
	if *d.Run.WorkflowDir != want {
		t.Fatalf("run.workflow_dir is %q, want %q: %s", *d.Run.WorkflowDir, want, raw)
	}
}

// mustShowInputs checks that the document holds the question, the prompt
// and the memory of the run of stubRun.
func mustShowInputs(t *testing.T, d againDoc, raw []byte) {
	t.Helper()
	in := d.Run.Input
	if in == nil {
		t.Fatalf("the run document holds no run.input: %s", raw)
	}
	if in.Question != againQuestion || in.Prompt != againPrompt {
		t.Errorf("run.input gives the question %q and the prompt %q, want %q and %q: %s", in.Question, in.Prompt, againQuestion, againPrompt, raw)
	}
	want := []againMemory{{Name: "notes", Artifact: "team-notes", Revision: 2}}
	if in.Memory == nil || !reflect.DeepEqual(*in.Memory, want) {
		t.Errorf("run.input.memory is not %+v: %s", want, raw)
	}
}

// --- Who ended a run and why ---

func TestARunAbandonedWithAReasonShowsWhoAskedAndTheReason(t *testing.T) {
	// Scenario: An abandoned run shows who ended it and why
	// Fails when: GET /api/runs/{id} of a waiting run abandoned with loom abandon --reason "no longer needed" gives no run.end, or one with another who asked than cli or another reason, as when the fold drops the attrs by and reason of loom.run.end
	store, root, r := stubRun(t)
	abandonedBy(t, store, r.ID, kernel.ByCLI, noLongerNeeded)
	d, raw := againDocOf(t, onRoot(store, root), "/api/runs/"+r.ID)
	mustShowEnd(t, d, raw, "cli", noLongerNeeded)
}

func TestARunAbandonedWithNoReasonShowsWhoAskedAndNoReason(t *testing.T) {
	// Scenario: An abandoned run shows who ended it and why
	// Fails when: GET /api/runs/{id} of a waiting run abandoned with no reason gives no run.end, a who asked other than cli, or a reason that is not empty, as when run.end is shown only for an end entry that holds a reason
	store, root, r := stubRun(t)
	abandonedBy(t, store, r.ID, kernel.ByCLI, "")
	d, raw := againDocOf(t, onRoot(store, root), "/api/runs/"+r.ID)
	mustShowEnd(t, d, raw, "cli", "")
}

func TestARunAbandonedFromThePageShowsTheViewerAndTheReason(t *testing.T) {
	// Scenario: An abandoned run shows who ended it and why
	// Fails when: after POST /api/runs/{id}/abandon with the reason wrong memory, GET /api/runs/{id} gives no run.end, or one with another who asked than viewer or another reason, as when run.end takes a fixed who asked instead of the attr by of the end entry
	store, root, r := stubRun(t)
	a := &abandons{store: store}
	h := view.Server{Store: store, Workflows: root, Addr: loopbackAddr, Abandon: a.abandon}.Handler()
	mustBeAbandoned(t, serve(h, postAbandonOf(r.ID, wrongMemory)))
	d, raw := againDocOf(t, h, "/api/runs/"+r.ID)
	mustShowEnd(t, d, raw, "viewer", "wrong memory")
}

func TestAStoppedRunShowsWhoAskedForTheStopAndTheReason(t *testing.T) {
	// Scenario: An abandoned run shows who ended it and why
	// Fails when: GET /api/runs/{id} of a running run that got a stop request from loom abandon with the reason wrong question and was then ended by loom serve (EndStopped) gives no run.end, or one with another who asked than cli or another reason
	store := emptyStore(t)
	r := created(t, store, oneStep)
	begun(t, store, r)
	stopped(t, store, r.ID)
	if err := store.EndStopped(r.ID); err != nil {
		t.Fatalf("the test needs a run that loom serve ended after its stop request: EndStopped: %v", err)
	}
	d, raw := againDocOf(t, viewer(t, store), "/api/runs/"+r.ID)
	mustShowEnd(t, d, raw, "cli", "wrong question")
}

func TestARunEndedByItsWorkflowShowsNoOneWhoAsked(t *testing.T) {
	// Scenario: A run ended by its workflow shows no one
	// Guard: passes before S4 by design, since the run document has no run.end yet; it guards that run.end stays absent for an end entry that holds the status only, the one that Next writes
	// Fails when: GET /api/runs/{id} of a run whose step ended invalid with no way on, so that the kernel ended it as abandoned, gives a run.end, as an empty who asked or a who asked taken from elsewhere
	store := emptyStore(t)
	r := created(t, store, oneStep)
	begun(t, store, r)
	finished(t, store, r, kernel.Invalid)
	d, raw := againDocOf(t, viewer(t, store), "/api/runs/"+r.ID)
	if d.Run.Status != "abandoned" {
		t.Fatalf("the test needs a run that its workflow ended as abandoned, the document gives %q: %s", d.Run.Status, raw)
	}
	if d.Run.End != nil {
		t.Fatalf("the run document of a run ended by its workflow holds run.end %+v, want none: %s", *d.Run.End, raw)
	}
}

func TestTheReplayShowsWhoEndedTheRunOnlyFromItsEndEntry(t *testing.T) {
	// Scenario: An abandoned run shows who ended it and why
	// Fails when: GET /api/runs/{id}?at=<seq> at the loom.run.end entry of a run abandoned with a reason gives no run.end with who asked cli and the reason, or ?at= at the run start entry before it already gives a run.end, as when run.end is taken from the whole journal or the row and not from the entries up to seq
	store, root, r := stubRun(t)
	abandonedBy(t, store, r.ID, kernel.ByCLI, noLongerNeeded)
	entries, err := store.Journal(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Event != kernel.EventRunStart || entries[1].Event != kernel.EventRunEnd {
		t.Fatalf("the journal of the abandoned run is not its start and its end: %+v", entries)
	}
	h := onRoot(store, root)
	before, raw := againDocOf(t, h, fmt.Sprintf("/api/runs/%s?at=%d", r.ID, entries[0].Seq))
	if before.Run.End != nil {
		t.Errorf("the document at the run start entry holds run.end %+v, want none: %s", *before.Run.End, raw)
	}
	at, raw := againDocOf(t, h, fmt.Sprintf("/api/runs/%s?at=%d", r.ID, entries[1].Seq))
	mustShowEnd(t, at, raw, "cli", noLongerNeeded)
}

// --- The inputs and the workflow name ---

func TestTheRunDocumentGivesTheQuestionThePromptAndTheMemory(t *testing.T) {
	// Scenario: The run document gives the inputs
	// Fails when: GET /api/runs/{id} of a run started with a question, a prompt and the memory notes bound to revision 2 of team-notes leaves out the question or the prompt, or gives no run.input.memory list of that one memory with its name, artifact and revision 2, as the input of the row alone
	store, root, r := stubRun(t)
	d, raw := againDocOf(t, onRoot(store, root), "/api/runs/"+r.ID)
	mustShowInputs(t, d, raw)
}

func TestTheRunDocumentOfARunWithNoMemoryGivesAnEmptyMemoryList(t *testing.T) {
	// Scenario: The run document gives the inputs
	// Fails when: GET /api/runs/{id} of a run that bound no memory leaves out run.input.memory, or gives null or a list that is not empty
	root := t.TempDir()
	dir := workflowFolder(t, root, "stub", stubFlow, "write")
	store := emptyStore(t)
	r := startedFrom(t, store, dir, againInput, nil)
	d, raw := againDocOf(t, onRoot(store, root), "/api/runs/"+r.ID)
	if d.Run.Input == nil || d.Run.Input.Memory == nil || len(*d.Run.Input.Memory) != 0 {
		t.Fatalf("run.input.memory of a run with no bound memory is not an empty list: %s", raw)
	}
}

func TestTheRunDocumentGivesTheNameOfTheWorkflowFolder(t *testing.T) {
	// Scenario: The run document gives the inputs
	// Fails when: GET /api/runs/{id} of a run of the folder stub right under LOOM_WORKFLOWS gives no run.workflow_dir stub, as when it is left out or gives the manifest name deep-research or the whole path of the folder
	store, root, r := stubRun(t)
	d, raw := againDocOf(t, onRoot(store, root), "/api/runs/"+r.ID)
	mustShowWorkflowDir(t, d, raw, "stub")
}

func TestTheWorkflowNameIsFoundUnderARelativeWorkflowsFolder(t *testing.T) {
	// Scenario: The run document gives the inputs
	// Fails when: with Workflows the relative folder workflows, as the default of LOOM_WORKFLOWS, GET /api/runs/{id} of a run whose absolute folder is workflows/stub gives no run.workflow_dir stub, as when the absolute folder of the run is matched against the relative path as it is
	parent := t.TempDir()
	dir := workflowFolder(t, filepath.Join(parent, "workflows"), "stub", stubFlow, "write")
	store := emptyStore(t)
	r := startedFrom(t, store, dir, againInput, notesAt2)
	t.Chdir(parent)
	d, raw := againDocOf(t, onRoot(store, "workflows"), "/api/runs/"+r.ID)
	mustShowWorkflowDir(t, d, raw, "stub")
}

func TestTheReplayAtTheStartEntryGivesTheInputsAndTheWorkflowName(t *testing.T) {
	// Scenario: The run document gives the inputs
	// Fails when: GET /api/runs/{id}?at=<seq> at the run start entry leaves out the memory of the run or its workflow name stub, as when only the document of the whole journal gets them
	store, root, r := stubRun(t)
	entries, err := store.Journal(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Event != kernel.EventRunStart {
		t.Fatalf("the journal of the new run is not its start entry alone: %+v", entries)
	}
	d, raw := againDocOf(t, onRoot(store, root), fmt.Sprintf("/api/runs/%s?at=%d", r.ID, entries[0].Seq))
	mustShowInputs(t, d, raw)
	mustShowWorkflowDir(t, d, raw, "stub")
}

func TestARunOfAFolderOutsideTheListHasAnEmptyWorkflowName(t *testing.T) {
	// Scenario: A run of a folder outside the list has no workflow name
	// Fails when: GET /api/runs/{id} of a run of a folder stub that lies outside LOOM_WORKFLOWS, while LOOM_WORKFLOWS holds a workflow stub of its own, gives a run.workflow_dir other than "" or leaves it out, as when the name is the last part of the run's folder alone
	root := t.TempDir()
	workflowFolder(t, root, "stub", stubFlow, "write")
	elsewhere := workflowFolder(t, t.TempDir(), "stub", stubFlow, "write")
	store := emptyStore(t)
	r := startedFrom(t, store, elsewhere, againInput, notesAt2)
	d, raw := againDocOf(t, onRoot(store, root), "/api/runs/"+r.ID)
	mustShowWorkflowDir(t, d, raw, "")
}

func TestARunOfAFolderDeeperInTheListHasAnEmptyWorkflowName(t *testing.T) {
	// Scenario: A run of a folder outside the list has no workflow name
	// Fails when: GET /api/runs/{id} of a run of the folder group/stub, which lies under LOOM_WORKFLOWS but not right under it, gives a run.workflow_dir other than "" or leaves it out, as when any folder under LOOM_WORKFLOWS counts
	root := t.TempDir()
	dir := workflowFolder(t, filepath.Join(root, "group"), "stub", stubFlow, "write")
	store := emptyStore(t)
	r := startedFrom(t, store, dir, againInput, notesAt2)
	d, raw := againDocOf(t, onRoot(store, root), "/api/runs/"+r.ID)
	mustShowWorkflowDir(t, d, raw, "")
}

func TestARunWhoseFolderNoLongerHoldsAWorkflowJSONHasAnEmptyWorkflowName(t *testing.T) {
	// Scenario: A run of a folder outside the list has no workflow name
	// Fails when: GET /api/runs/{id} of a run of the folder stub right under LOOM_WORKFLOWS, whose workflow.json is gone since the run started, gives a run.workflow_dir other than "" or leaves it out, as when the folder alone counts and not its workflow.json
	store, root, r := stubRun(t)
	if err := os.Remove(filepath.Join(root, "stub", "workflow.json")); err != nil {
		t.Fatal(err)
	}
	d, raw := againDocOf(t, onRoot(store, root), "/api/runs/"+r.ID)
	mustShowWorkflowDir(t, d, raw, "")
}

// --- The Done when line of S4, and the stream ---

func TestARunAbandonedWithAReasonGivesEverythingStartAgainAndItsHeaderNeed(t *testing.T) {
	// Done when: GET /api/runs/{id} of a run abandoned with a reason gives its question, prompt, memory, workflow name, who asked and the reason
	// Scenario: The run document gives the inputs
	// Fails when: GET /api/runs/{id} of a run of stub abandoned with loom abandon --reason "no longer needed" leaves out any of its question, its prompt, its memory notes at revision 2 of team-notes, the workflow name stub, who asked cli or the reason
	store, root, r := stubRun(t)
	abandonedBy(t, store, r.ID, kernel.ByCLI, noLongerNeeded)
	d, raw := againDocOf(t, onRoot(store, root), "/api/runs/"+r.ID)
	mustShowInputs(t, d, raw)
	mustShowWorkflowDir(t, d, raw, "stub")
	mustShowEnd(t, d, raw, "cli", noLongerNeeded)
}

func TestTheStreamGivesTheInputsTheWorkflowNameAndWhoEndedTheRun(t *testing.T) {
	// Scenario: An abandoned run shows who ended it and why
	// Fails when: the last doc event of the stream of a run of stub abandoned with a reason, before its end event, leaves out its memory, the workflow name stub, or run.end with who asked cli and the reason, as when only GET /api/runs/{id} gets the new fields
	store, root, r := stubRun(t)
	abandonedBy(t, store, r.ID, kernel.ByCLI, noLongerNeeded)
	srv := httptest.NewUnstartedServer(nil)
	srv.Config.Handler = view.Server{Store: store, Workflows: root, Addr: srv.Listener.Addr().String()}.Handler()
	srv.Start()
	t.Cleanup(srv.Close)
	s := openStream(t, srv.URL, r.ID)
	deadline := time.Now().Add(within)
	var last string
	var seen []string
	for {
		ev, ok, closed := s.next(deadline)
		if !ok {
			s.missed(t, "end event for an abandoned run", closed, seen)
		}
		seen = append(seen, ev.name)
		if ev.name == "doc" {
			last = ev.data
		}
		if ev.name == "end" {
			break
		}
	}
	if last == "" {
		t.Fatalf("the stream sent no doc event before its end: %q", seen)
	}
	d := readAgain(t, []byte(last))
	mustShowInputs(t, d, []byte(last))
	mustShowWorkflowDir(t, d, []byte(last), "stub")
	mustShowEnd(t, d, []byte(last), "cli", noLongerNeeded)
}
