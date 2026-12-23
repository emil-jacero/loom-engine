package main

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// The tests of the Answer that loom view gives the viewer, viewAnswer of
// cmd/loom/view.go (gate-link, slice S1; design.md, Interface sheet, Viewer
// server: the functions of cmd/loom/view.go on a real store), and of the
// gate kind that loom status names for a waiting choice. Each runs loom as
// the binary would, sends POST /api/runs/{id}/answer as the page does, and
// reads the run from the store of LOOM_HOME. The gate plan of the stub
// workflow of stubEnv declares no gate_kind and no list of methods.

// postAnswer sends POST /api/runs/<id>/answer with body to loom view on its
// default address, as its page does, and returns the status and the body
// of the answer.
func postAnswer(t *testing.T, id, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, viewDefaultURL+"api/runs/"+id+"/answer", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", viewOrigin)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /api/runs/%s/answer: %v", id, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

// mustAnswerByView sends the answer and checks that it is answered with 200
// and {"status": "ready", "state": "research"}: the run of the stub
// workflow after approve at plan.
func mustAnswerByView(t *testing.T, id, body string) {
	t.Helper()
	status, raw := postAnswer(t, id, body)
	if status != http.StatusOK {
		t.Fatalf("POST /api/runs/%s/answer %s: status %d, want 200: %s", id, body, status, raw)
	}
	var got map[string]any
	want := map[string]any{"status": "ready", "state": "research"}
	if err := json.Unmarshal([]byte(raw), &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("the reply to the answer is %s, want %v", raw, want)
	}
}

// gateAnswerAttrs returns the attrs of each loom.gate.answer entry of the run.
func gateAnswerAttrs(t *testing.T, id string) []any {
	t.Helper()
	var out []any
	for _, e := range recorded(t, id).Journal {
		if e.Event == "loom.gate.answer" {
			out = append(out, e.Attrs)
		}
	}
	return out
}

// oldGateOnlyCommand rewrites the stored topology of the run as a kernel
// before gate kinds wrote it: its gate plan lists only the method command,
// and no step names a gate_kind.
func oldGateOnlyCommand(t *testing.T, id string) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(os.Getenv("LOOM_HOME"), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var text string
	if err := db.QueryRow(`SELECT topology FROM runs WHERE id = ?`, id).Scan(&text); err != nil {
		t.Fatal(err)
	}
	var top map[string]any
	if err := json.Unmarshal([]byte(text), &top); err != nil {
		t.Fatal(err)
	}
	steps, _ := top["steps"].([]any)
	found := false
	for _, s := range steps {
		step, _ := s.(map[string]any)
		delete(step, "gate_kind")
		if step["id"] == "plan" {
			step["methods"] = []any{map[string]any{"kind": "command"}}
			found = true
		}
	}
	if !found {
		t.Fatalf("the stored topology holds no step plan: %s", text)
	}
	raw, err := json.Marshal(top)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE runs SET topology = ? WHERE id = ?`, string(raw), id); err != nil {
		t.Fatal(err)
	}
}

// choiceWord is the gate kind choice as a word of its own.
var choiceWord = regexp.MustCompile(`\bchoice\b`)

func TestViewAnswersAGateWithNoKindAndItsEntryNamesTheViewer(t *testing.T) {
	// Done when: a run that waits at a gate with no gate_kind and no methods moves on after POST /api/runs/{id}/answer with a declared answer, and its loom.gate.answer entry names the method viewer
	// Scenario: The viewer answers a choice
	// Fails when: the Answer that loom view gives the viewer does not move a run that waits at plan on to research as ready, or writes no loom.gate.answer entry, more than one, or one with other attrs than exactly the answer approve and the method viewer
	id := waitingStubRun(t)
	startView(t)
	mustAnswerByView(t, id, `{"answer": "approve"}`)
	if got := recorded(t, id); got.Status != "ready" || got.State != "research" {
		t.Errorf("the run is %s at %s, want ready at research", got.Status, got.State)
	}
	want := []any{map[string]any{"answer": "approve", "method": "viewer"}}
	if got := gateAnswerAttrs(t, id); !reflect.DeepEqual(got, want) {
		t.Errorf("the answer entries have the attrs %v, want %v", got, want)
	}
}

func TestViewAnswerWithACommentShowsInTheFeedbackList(t *testing.T) {
	// Scenario: A waiting gate is answered from the viewer
	// Fails when: after the answer approve with the comment looks right through loom view, loom feedback list <run> shows no record of kind answer, more than one, or one that does not name the gate plan, the answer approve and the comment looks right
	id := waitingStubRun(t)
	startView(t)
	mustAnswerByView(t, id, `{"answer": "approve", "comment": "looks right"}`)
	lines := answerLines(loom(t, "feedback", "list", id))
	if len(lines) != 1 {
		t.Fatalf("the list has %d records of kind answer, want 1", len(lines))
	}
	mustContain(t, "the answer record", lines[0], "gate plan", "approve", "looks right")
}

func TestViewAnswerOfAnUnknownRunIsNotFound(t *testing.T) {
	// Scenario: An answer of an unknown run is not found
	// Fails when: the Answer that loom view gives the viewer turns the store's refusal of an unknown run into an error that wraps no kernel.ErrRunNotFound, so the viewer answers another status than 404, or the waiting run of the store changes
	id := waitingStubRun(t)
	startView(t)
	before := recorded(t, id)
	status, raw := postAnswer(t, "r-nope", `{"answer": "approve"}`)
	if status != http.StatusNotFound {
		t.Fatalf("an answer to r-nope: status %d, want 404: %s", status, raw)
	}
	if got := recorded(t, id); !reflect.DeepEqual(got, before) {
		t.Errorf("the waiting run changed:\nbefore %+v\nafter  %+v", before, got)
	}
}

func TestViewAnswerToADeliveredRunIsAConflictAndChangesNothing(t *testing.T) {
	// Scenario: An answer to a run that does not wait is refused
	// Fails when: an answer through loom view to a delivered run of the stub workflow is answered with another status than 409, with no message, or changes the run's row or journal
	id := waitingStubRun(t)
	loom(t, "answer", id, "approve")
	loom(t, "serve", "--drain")
	before := recorded(t, id)
	if before.Status != "delivered" {
		t.Fatalf("the run is %s, want delivered", before.Status)
	}
	startView(t)
	status, raw := postAnswer(t, id, `{"answer": "approve"}`)
	if status != http.StatusConflict || strings.TrimSpace(raw) == "" {
		t.Fatalf("an answer to a delivered run: status %d with %q, want 409 with a message", status, strings.TrimSpace(raw))
	}
	if got := recorded(t, id); !reflect.DeepEqual(got, before) {
		t.Errorf("the delivered run changed:\nbefore %+v\nafter  %+v", before, got)
	}
}

func TestViewAnswerThatThePlanDoesNotDeclareIsRefusedWithItsAnswers(t *testing.T) {
	// Scenario: An undeclared answer is refused
	// Fails when: the answer maybe through loom view to the gate plan, which declares approve and revise, is answered with another status than 400, with a message that does not name approve and revise, or changes the run's row or journal
	id := waitingStubRun(t)
	startView(t)
	before := recorded(t, id)
	status, raw := postAnswer(t, id, `{"answer": "maybe"}`)
	if status != http.StatusBadRequest || !strings.Contains(raw, "approve") || !strings.Contains(raw, "revise") {
		t.Fatalf("the answer maybe: status %d with %q, want 400 with a message that names approve and revise", status, strings.TrimSpace(raw))
	}
	if got := recorded(t, id); !reflect.DeepEqual(got, before) {
		t.Errorf("the waiting run changed:\nbefore %+v\nafter  %+v", before, got)
	}
}

func TestStatusOfAGateWithNoKindNamesTheKindChoice(t *testing.T) {
	// Scenario: A gate with no kind is a choice
	// Fails when: loom start refuses a workflow whose gate plan declares answers and on and no gate_kind, or loom status <run> of the run that waits at plan names the gate kind choice on no line
	id := waitingStubRun(t)
	got := loom(t, "status", id)
	if !choiceWord.MatchString(got) {
		t.Errorf("loom status names no gate kind choice:\n%s", got)
	}
}

func TestStatusOfAnOldGateThatListsOnlyTheCommandLineNamesTheKindChoice(t *testing.T) {
	// Scenario: An old gate with the command line only is a choice
	// Fails when: loom status <run> of a run whose stored gate plan lists only the method command, and names no gate_kind, names the gate kind choice on no line
	id := waitingStubRun(t)
	oldGateOnlyCommand(t, id)
	got := loom(t, "status", id)
	if !choiceWord.MatchString(got) {
		t.Errorf("loom status names no gate kind choice:\n%s", got)
	}
}

func TestViewAnswersAnOldGateThatListsOnlyTheCommandLine(t *testing.T) {
	// Scenario: An old gate with the command line only is a choice
	// Fails when: loom view refuses the answer approve to a run whose stored gate plan lists only the method command, because the list does not hold viewer, or the run does not move on to research, or its answer entry does not name the method viewer
	id := waitingStubRun(t)
	oldGateOnlyCommand(t, id)
	startView(t)
	mustAnswerByView(t, id, `{"answer": "approve"}`)
	want := []any{map[string]any{"answer": "approve", "method": "viewer"}}
	if got := gateAnswerAttrs(t, id); !reflect.DeepEqual(got, want) {
		t.Errorf("the answer entries have the attrs %v, want %v", got, want)
	}
}
