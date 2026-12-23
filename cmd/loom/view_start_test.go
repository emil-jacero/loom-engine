package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The tests of the Start that loom view gives the viewer (design.md,
// Interface sheet, Viewer server: POST /api/runs). Each runs loom view as the
// binary would, sends POST /api/runs as the page does, and holds the answer
// against loom start with the same arguments in the same LOOM_HOME. No test
// runs loom serve, and the stand-in for dagger answers any launch.

// viewOrigin is the Origin of the page of loom view on its default address.
const viewOrigin = "http://127.0.0.1:7420"

// postStart sends POST /api/runs with body to loom view on its default
// address, as its page does, and returns the status and the body of the
// answer.
func postStart(t *testing.T, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, viewDefaultURL+"api/runs", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", viewOrigin)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /api/runs: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

// queuedByView sends POST /api/runs with body and returns the id it answers,
// which must come with 201.
func queuedByView(t *testing.T, body string) string {
	t.Helper()
	status, raw := postStart(t, body)
	if status != http.StatusCreated {
		t.Fatalf("POST /api/runs %s: status %d, want 201: %s", body, status, raw)
	}
	var got struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil || got.ID == "" {
		t.Fatalf("the answer to POST /api/runs is %s, want a JSON object {id}", raw)
	}
	return got.ID
}

// recordedRun is what the store holds of a new run, without its id and the
// times of the store: its row, and each journal entry with its event, step,
// attrs and body.
type recordedRun struct {
	Workflow, Module, ModuleDigest, State, Status string
	Input                                         any
	Journal                                       []recordedEntry
}

type recordedEntry struct {
	Event, Step string
	Attrs, Body any
}

// decoded reads raw JSON as a value to compare, or nil for no JSON.
func decoded(t *testing.T, raw json.RawMessage) any {
	t.Helper()
	if len(raw) == 0 {
		return nil
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("the store holds %s, which is no JSON: %v", raw, err)
	}
	return v
}

// recorded reads the run id from the store of LOOM_HOME.
func recorded(t *testing.T, id string) recordedRun {
	t.Helper()
	store, err := kernel.OpenSQLite(filepath.Join(os.Getenv("LOOM_HOME"), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	r, ok, err := store.Get(id)
	if err != nil || !ok {
		t.Fatalf("the store holds no run %s: %v", id, err)
	}
	entries, err := store.Journal(id)
	if err != nil {
		t.Fatal(err)
	}
	got := recordedRun{
		Workflow: r.Workflow, Module: r.Module, ModuleDigest: r.ModuleDigest,
		State: r.State, Status: string(r.Status), Input: decoded(t, r.Input),
	}
	for _, e := range entries {
		got.Journal = append(got.Journal, recordedEntry{Event: e.Event, Step: e.Step, Attrs: decoded(t, e.Attrs), Body: decoded(t, e.Body)})
	}
	return got
}

// mustQueueAsLoomStart starts a run with loom start args, then queues one
// through loom view with body, which holds the same arguments, and checks
// that the store holds the same ready run for both.
func mustQueueAsLoomStart(t *testing.T, body string, args ...string) {
	t.Helper()
	byStart := startRun(t, args...)
	byView := queuedByView(t, body)
	want, got := recorded(t, byStart), recorded(t, byView)
	if want.Status != "ready" {
		t.Fatalf("loom start %s created a run that is %s, want ready", strings.Join(args, " "), want.Status)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("POST /api/runs %s created\n%+v\nwant the run of loom start %s\n%+v", body, got, strings.Join(args, " "), want)
	}
}

// mustRefuseAsLoomStart checks that loom start args fails, and that POST
// /api/runs with body, which holds the same arguments, answers 400 with the
// message of loom start.
func mustRefuseAsLoomStart(t *testing.T, body string, args ...string) {
	t.Helper()
	message := loomFails(t, append([]string{"start"}, args...)...)
	status, raw := postStart(t, body)
	var refused struct{ Error string }
	if err := json.Unmarshal([]byte(raw), &refused); err != nil || status != http.StatusBadRequest || refused.Error != message {
		t.Fatalf("POST /api/runs %s: status %d with\n%s\nwant 400 with the message of loom start\n%s", body, status, raw, message)
	}
}

// stubEnv writes the workflow folder stub under LOOM_WORKFLOWS, in a new
// LOOM_HOME, where each step module answers done, and returns its folder.
func stubEnv(t *testing.T) string {
	t.Helper()
	root := fakeWorkflowsEnv(t)
	dir := filepath.Join(root, "stub")
	writeFakeWorkflow(t, dir, topology, fakeModules{
		"scope":    {"run.json": `{"outcome": "done", "output": {"angles": [{"question": "what?", "why": "because"}]}}`},
		"research": {"run.json": `{"outcome": "done", "output": {"findings": []}}`},
		"write":    {"run.json": `{"outcome": "done", "output": {"title": "T"}}`},
	})
	return dir
}

func TestViewQueuesTheRunThatLoomStartCreates(t *testing.T) {
	// Scenario: A run is queued
	// Done when: POST /api/runs creates a ready run as loom start does, and a refused start creates none
	// Fails when: the Start that loom view gives the viewer creates the run another way than loom start with the same workflow, question and prompt: another input, topology, module, digest or start record, or a run that is not ready
	stubEnv(t)
	startView(t)
	mustQueueAsLoomStart(t,
		`{"workflow": "stub", "question": "why is the sky blue?", "prompt": "Keep it short."}`,
		"stub", "why is the sky blue?", "--prompt", "Keep it short.")
}

func TestViewBindsTheMemoryAsLoomStartDoes(t *testing.T) {
	// Scenario: A run is queued
	// Fails when: the Start that loom view gives the viewer drops a memory value of the request, or binds it to another revision than loom start --memory with the same value
	memoryEnv(t)
	teamLessons(t)
	startView(t)
	mustQueueAsLoomStart(t,
		`{"workflow": "stub", "question": "why is the sky blue?", "memory": ["recall=team-lessons@1"]}`,
		"stub", "why is the sky blue?", "--memory", "recall=team-lessons@1")
}

func TestViewRefusesASnapshotQuestionWithTheMessageOfLoomStart(t *testing.T) {
	// Scenario: A refused start creates no run
	// Done when: POST /api/runs creates a ready run as loom start does, and a refused start creates none
	// Fails when: a start of a workflow that reads a snapshot, whose question names no workflow with a run, is answered with another status than 400 or another message than the one loom start gives
	snapshotEnv(t)
	startRun(t, researchModule, skyQuestion)
	startView(t)
	mustRefuseAsLoomStart(t,
		`{"workflow": "learn", "question": "what did people say?"}`,
		learnModule, noWorkflowQuestion)
}

func TestViewCreatesNoRunForARefusedSnapshotQuestion(t *testing.T) {
	// Scenario: A refused start creates no run
	// Guard: with no route the start is refused too; it holds before the route exists.
	// Fails when: the Start that loom view gives the viewer creates the run before the snapshot check refuses its question, so the refused start leaves a run in the store
	snapshotEnv(t)
	startRun(t, researchModule, skyQuestion)
	startView(t)
	postStart(t, `{"workflow": "learn", "question": "what did people say?"}`)
	mustListNoMoreRuns(t, 1)
}

func TestViewRefusesAnUnknownWorkflowWithTheMessageOfLoomStart(t *testing.T) {
	// Scenario: A refused start creates no run
	// Fails when: a start of a workflow that LOOM_WORKFLOWS does not hold is answered with another status than 400 or another message than loom start's, as a 404 or a message of the viewer's own
	stubEnv(t)
	startView(t)
	mustRefuseAsLoomStart(t, `{"workflow": "no-such-flow", "question": "why is the sky blue?"}`,
		"no-such-flow", "why is the sky blue?")
	mustCreateNoRun(t)
}

func TestViewRefusesAPromptOfOnlySpacesAsLoomStartDoes(t *testing.T) {
	// Scenario: A refused start creates no run
	// Fails when: the viewer takes a prompt of only spaces as no prompt, or trims it, and queues a run that loom start --prompt with the same text refuses
	stubEnv(t)
	startView(t)
	mustRefuseAsLoomStart(t, `{"workflow": "stub", "question": "why is the sky blue?", "prompt": "   "}`,
		"stub", "why is the sky blue?", "--prompt", "   ")
	mustCreateNoRun(t)
}

func TestViewTakesARequestWithNoQuestionAsLoomStartWithAnEmptyQuestion(t *testing.T) {
	// Scenario: A run is queued
	// Fails when: a request with no question gets another outcome than loom start stub "" (a run, or the refusal and its message), as when the viewer leaves the question out of the arguments of start
	stubEnv(t)
	startView(t)
	var out bytes.Buffer
	if err := run(context.Background(), []string{"start", "stub", ""}, &out); err != nil {
		status, raw := postStart(t, `{"workflow": "stub"}`)
		if status != http.StatusBadRequest || strings.TrimSpace(raw) != err.Error() {
			t.Fatalf("POST /api/runs with no question: status %d with %s, want 400 with the message of loom start stub \"\": %v", status, raw, err)
		}
		return
	}
	byView := queuedByView(t, `{"workflow": "stub"}`)
	want, got := recorded(t, strings.TrimSpace(out.String())), recorded(t, byView)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("POST /api/runs with no question created\n%+v\nwant the run of loom start stub \"\"\n%+v", got, want)
	}
}

func TestViewQueuesARunThatStaysReadyWithNoServe(t *testing.T) {
	// Scenario: The viewer runs nothing
	// Fails when: the Start that loom view gives the viewer launches the queued run, or runs the kernel loop for it, so that its first step runs with no loom serve
	dir := stubEnv(t)
	startView(t)
	id := queuedByView(t, `{"workflow": "stub", "question": "why is the sky blue?"}`)
	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if got := statusOf(t, id); got != "ready" {
			t.Fatalf("the queued run %s is %s with no loom serve, want ready", id, got)
		}
		time.Sleep(100 * time.Millisecond)
	}
	if _, err := os.Stat(filepath.Join(dir, "modules", "scope", "calls.log")); err == nil {
		t.Fatalf("the stand-in for dagger was called for the step scope of the queued run %s, with no loom serve", id)
	}
	if got := recorded(t, id); len(got.Journal) != 1 || got.Journal[0].Event != "loom.run.start" {
		t.Fatalf("the journal of the queued run %s holds %+v, want only its run start record", id, got.Journal)
	}
}

// The workflow of a start is a name of the workflow list, never a path
// (fix round 1, F7; run-viewer, "The viewer queues a new run"). loom start
// takes a folder path before it looks under LOOM_WORKFLOWS, so these tests
// put real workflow folders outside LOOM_WORKFLOWS and run loom view in a
// working folder of their own.

// stubModules are the modules of a stand-in workflow whose steps each answer
// done.
var stubModules = fakeModules{
	"scope":    {"run.json": `{"outcome": "done", "output": {"angles": [{"question": "what?", "why": "because"}]}}`},
	"research": {"run.json": `{"outcome": "done", "output": {"findings": []}}`},
	"write":    {"run.json": `{"outcome": "done", "output": {"title": "T"}}`},
}

// outsidePaths writes stub under LOOM_WORKFLOWS, as stubEnv does, and two
// real workflow folders outside it: <base>/other and <base>/work/nested/flow.
// It makes <base>/work the working folder of the test, and returns each path
// to a folder outside LOOM_WORKFLOWS that holds a workflow.json, by name.
func outsidePaths(t *testing.T) map[string]string {
	t.Helper()
	stubEnv(t)
	base := t.TempDir()
	writeFakeWorkflow(t, filepath.Join(base, "other"), topology, stubModules)
	writeFakeWorkflow(t, filepath.Join(base, "work", "nested", "flow"), topology, stubModules)
	t.Chdir(filepath.Join(base, "work"))
	return map[string]string{
		"a relative path with ..":  "../other",
		"a relative path with a /": "nested/flow",
		"an absolute path":         filepath.Join(base, "other"),
	}
}

// startOf is the JSON object of a start of the workflow with skyQuestion.
func startOf(t *testing.T, workflow string) string {
	t.Helper()
	raw, err := json.Marshal(map[string]string{"workflow": workflow, "question": "why is the sky blue?"})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestViewRefusesAWorkflowGivenByAPath(t *testing.T) {
	// Scenario: A workflow path is refused
	// Fails when: POST /api/runs through loom view answers another status than 400 to a workflow given as a folder path that holds a workflow.json (relative with .., with a slash, or absolute), as when the viewer hands the path to loom start, which queues it
	paths := outsidePaths(t)
	startView(t)
	for name, path := range paths {
		t.Run(name, func(t *testing.T) {
			if status, raw := postStart(t, startOf(t, path)); status != http.StatusBadRequest {
				t.Fatalf("POST /api/runs with the workflow %q: status %d, want 400: %s", path, status, raw)
			}
		})
	}
}

func TestViewCreatesNoRunForAWorkflowGivenByAPath(t *testing.T) {
	// Scenario: A workflow path is refused
	// Fails when: a start through loom view of a workflow given as a folder path outside LOOM_WORKFLOWS leaves a new run in the store, whatever the viewer answers
	paths := outsidePaths(t)
	startView(t)
	for name, path := range paths {
		t.Run(name, func(t *testing.T) {
			before := runCount(t)
			postStart(t, startOf(t, path))
			if after := runCount(t); after != before {
				t.Fatalf("a start of the workflow %q left %d new runs in the store, want none", path, after-before)
			}
		})
	}
}

func TestViewTakesAWorkflowNameFromItsListAndNotFromTheWorkingFolder(t *testing.T) {
	// Scenario: A run is queued
	// Fails when: the viewer looks a name up as a path first, as loom start does, so a folder of that name in the working folder of loom view is queued in place of the workflow of that name under LOOM_WORKFLOWS
	listed := stubEnv(t)
	work := t.TempDir()
	writeFakeWorkflow(t, filepath.Join(work, "stub"), topology, stubModules)
	t.Chdir(work)
	startView(t)
	id := queuedByView(t, startOf(t, "stub"))
	want, err := filepath.Abs(listed)
	if err != nil {
		t.Fatal(err)
	}
	if got := recorded(t, id).Module; got != want {
		t.Fatalf("the viewer queued the workflow folder %s for the name stub, want %s of the workflow list", got, want)
	}
}
