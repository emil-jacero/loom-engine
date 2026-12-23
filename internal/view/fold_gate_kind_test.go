package view_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The fold tests of the gate kind of a waiting gate (gate-link, slice S1;
// design.md, Interface sheet, Viewer server: the run document of a waiting
// gate gives its gate_kind). They read the view document as JSON, as the
// page gets it.

// kindStep is a step of the view document with the gate kind of a waiting
// gate.
type kindStep struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind"`
	Status   string   `json:"status"`
	Answers  []string `json:"answers"`
	GateKind string   `json:"gate_kind"`
}

// waitingStep folds a run that waits at its entry gate plan, and returns the
// last step of its document.
func waitingStep(t *testing.T, r kernel.Run) (kindStep, string) {
	t.Helper()
	j := &journal{}
	runStart(j, "plan")
	_, raw := foldWhole(t, r, j.entries)
	var got struct {
		Steps []kindStep `json:"steps"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("the view document %s: %v", raw, err)
	}
	if len(got.Steps) == 0 {
		t.Fatalf("the document shows no step: %s", raw)
	}
	return got.Steps[len(got.Steps)-1], raw
}

func TestAWaitingGateWithNoKindIsShownAsAChoice(t *testing.T) {
	// Scenario: A gate that waits is shown as waiting
	// Fails when: the run document of a run that waits at a gate with no gate_kind and no list of methods does not show the gate as waiting with the answers approve and revise, or gives it another gate_kind than choice, or none
	r := newRun(t, choicePlan, deliveredRun, "plan", kernel.Waiting)
	plan, raw := waitingStep(t, r)
	if plan.ID != "plan" || plan.Kind != "gate" || plan.Status != "waiting" || !slices.Equal(plan.Answers, []string{"approve", "revise"}) {
		t.Fatalf("the last step is %+v, want the gate plan waiting with the answers approve and revise: %s", plan, raw)
	}
	if plan.GateKind != "choice" {
		t.Errorf("the waiting gate plan has the gate_kind %q, want choice: %s", plan.GateKind, raw)
	}
}

func TestAWaitingOldGateThatListsOnlyTheCommandLineIsShownAsAChoice(t *testing.T) {
	// Scenario: An old gate with the command line only is a choice
	// Fails when: the run document of a run whose stored gate lists only the method command, and names no gate_kind, gives the waiting gate another gate_kind than choice, or none
	r := newRun(t, choicePlan, deliveredRun, "plan", kernel.Waiting)
	for i := range r.Topology.Steps {
		if r.Topology.Steps[i].ID == "plan" {
			r.Topology.Steps[i].Methods = []kernel.Method{{Kind: kernel.MethodCommand}}
		}
	}
	plan, raw := waitingStep(t, r)
	if plan.ID != "plan" || plan.Status != "waiting" || plan.GateKind != "choice" {
		t.Errorf("the last step is %+v, want the gate plan waiting with the gate_kind choice: %s", plan, raw)
	}
}

func TestADeliveredRunShowsTheAnswerOfItsGateWithTheMethodViewer(t *testing.T) {
	// Scenario: A delivered run is shown whole
	// Guard: the fold shows the method of every gate answer already; it holds for the method viewer before the change.
	// Fails when: the document of a delivered run whose gate plan was answered through the viewer leaves out the gate, shows it with another answer than approve or another method than viewer, leaves out the step write after it, or leaves out the end of the run
	r := newRun(t, choicePlan, deliveredRun, "write", kernel.Delivered)
	j := &journal{}
	runStart(j, "plan")
	j.add("loom.gate.answer", "plan", `{"answer":"approve","method":"viewer"}`, `{"comment":"looks right"}`)
	launchStart(j, "write", "1")
	done(j, "write")
	end := j.add("loom.run.end", "write", `{"status":"delivered"}`, `{}`)
	got, raw := foldWhole(t, r, j.entries)
	var ids []string
	for _, s := range got.Steps {
		ids = append(ids, s.ID)
	}
	if !slices.Equal(ids, []string{"plan", "write"}) {
		t.Fatalf("the document shows the steps %q, want [plan write]: %s", ids, raw)
	}
	if plan := got.Steps[0]; plan.Answer != "approve" || plan.Method != "viewer" {
		t.Errorf("the gate plan shows the answer %q by %q, want approve by viewer: %s", plan.Answer, plan.Method, raw)
	}
	if n := len(got.Events); got.Run.Status != "delivered" || n == 0 || got.Events[n-1].Seq != end || got.Events[n-1].Event != "loom.run.end" {
		t.Errorf("the document does not end with the run's end entry %d as delivered: %s", end, raw)
	}
}
