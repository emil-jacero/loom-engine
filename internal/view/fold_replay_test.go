package view_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The fold tests of the replay (slice S7): a prefix of the entries gives the
// document as it stood after the last of them (design.md, Interface sheet,
// Fold). The run's row is the row as it is now, after the whole journal; the
// document of a prefix shows the run as the kernel left it in the
// transaction that wrote the last entry of the prefix.

// replayDoc is the view document as JSON, with the keys that the replay
// tests read.
type replayDoc struct {
	Run struct {
		Status string `json:"status"`
		State  string `json:"state"`
	} `json:"run"`
	Steps  []wholeStep `json:"steps"`
	Events []struct {
		Seq int64 `json:"seq"`
	} `json:"events"`
}

// foldAfter folds the run with its first n entries, the document after
// entry n, and reads it as JSON.
func foldAfter(t *testing.T, r kernel.Run, entries []kernel.Entry, n int) (replayDoc, string) {
	t.Helper()
	if n < 1 || n > len(entries) {
		t.Fatalf("the journal has %d entries, no entry %d", len(entries), n)
	}
	raw, err := json.Marshal(view.Fold(r, entries[:n]))
	if err != nil {
		t.Fatal(err)
	}
	var got replayDoc
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("the view document %s: %v", raw, err)
	}
	return got, string(raw)
}

// stepIDs gives the ids of the steps of the document, in order.
func stepIDs(steps []wholeStep) []string {
	ids := []string{}
	for _, s := range steps {
		ids = append(ids, s.ID)
	}
	return ids
}

// gatedRevised is a run of gated whose gate plan was answered revise, so
// that scope ran again and the run now waits at plan a second time. Its
// entries: 1 loom.run.start, 2 loom.step.start scope, 3 loom.step.end
// scope, 4 loom.gate.answer plan revise, 5 loom.step.start scope, 6
// loom.step.end scope.
func gatedRevised(t *testing.T) (kernel.Run, []kernel.Entry) {
	t.Helper()
	r := newRun(t, gated, deliveredRun, "plan", kernel.Waiting)
	j := &journal{}
	runStart(j, "scope")
	launchStart(j, "scope", "1")
	done(j, "scope")
	j.add("loom.gate.answer", "plan", `{"answer":"revise","method":"command"}`, `{"comment":"Add sources."}`)
	launchStart(j, "scope", "1")
	done(j, "scope")
	return r, j.entries
}

// gatedApproved is a delivered run of gated whose gate plan was answered
// approve. Its entries: 1 loom.run.start, 2 loom.step.start scope, 3
// loom.step.end scope, 4 loom.gate.answer plan approve, 5 loom.step.start
// write, 6 loom.step.end write, 7 loom.run.end.
func gatedApproved(t *testing.T) (kernel.Run, []kernel.Entry) {
	t.Helper()
	r := newRun(t, gated, deliveredRun, "write", kernel.Delivered)
	j := &journal{}
	runStart(j, "scope")
	launchStart(j, "scope", "1")
	done(j, "scope")
	j.add("loom.gate.answer", "plan", `{"answer":"approve","method":"command"}`, `{"comment":"Looks right."}`)
	launchStart(j, "write", "1")
	done(j, "write")
	j.add("loom.run.end", "write", `{"status":"delivered"}`, `{}`)
	return r, j.entries
}

func TestTheDocumentAfterAnEntryHoldsTheEventsUpToThatEntry(t *testing.T) {
	// Scenario: Play steps through the run
	// Guard: holds before S7, by design: the fold of S1 makes one event of each entry it is given, in their order
	// Fails when: the document after an entry of a run, from the first entry to the last, holds an event of an entry after it, or leaves out an entry up to it
	r, entries, _ := delivered(t)
	for n := 1; n <= len(entries); n++ {
		t.Run(fmt.Sprintf("after entry %d", n), func(t *testing.T) {
			got, raw := foldAfter(t, r, entries, n)
			var seqs []int64
			for _, e := range got.Events {
				seqs = append(seqs, e.Seq)
			}
			want := make([]int64, 0, n)
			for s := int64(1); s <= int64(n); s++ {
				want = append(want, s)
			}
			if !slices.Equal(seqs, want) {
				t.Errorf("the document after entry %d shows the events %v, want %v: %s", n, seqs, want, raw)
			}
		})
	}
}

func TestTheDocumentAfterAnEntryShowsTheRunAsItStoodThen(t *testing.T) {
	// Scenario: Play steps through the run
	// Fails when: the document after an entry shows the status or the current step of the run's row as it is now, and not the status and step the kernel gave the run in the transaction of that entry
	type row struct {
		after  int
		event  string
		status string
		state  string
	}
	threeRows := []row{
		{1, "loom.run.start", "ready", "scope"},
		{2, "loom.step.start of scope", "running", "scope"},
		{3, "loom.step.end of scope", "ready", "research"},
		{4, "loom.step.start of research, launch 1", "running", "research"},
		{5, "loom.model_call.start", "running", "research"},
		{6, "loom.model_call.end", "running", "research"},
		{7, "loom.retry of research", "ready", "research"},
		{8, "loom.step.start of research, launch 2", "running", "research"},
		{11, "loom.step.end of research", "ready", "write"},
		{12, "loom.step.start of write", "running", "write"},
		{16, "the last loom.model_call.end of write", "running", "write"},
		{17, "loom.step.end of write, which ends the run", "delivered", "write"},
		{18, "loom.run.end", "delivered", "write"},
	}
	gateRows := []row{
		{3, "loom.step.end of scope, before the gate", "waiting", "plan"},
		{4, "loom.gate.answer revise", "ready", "scope"},
		{5, "loom.step.start of scope, second visit", "running", "scope"},
	}
	cases := []struct {
		fixture string
		run     func(t *testing.T) (kernel.Run, []kernel.Entry)
		rows    []row
	}{
		{"a delivered run of three steps", func(t *testing.T) (kernel.Run, []kernel.Entry) {
			r, entries, _ := delivered(t)
			return r, entries
		}, threeRows},
		{"a run that waits at its gate a second time", gatedRevised, gateRows},
	}
	for _, c := range cases {
		for _, w := range c.rows {
			t.Run(fmt.Sprintf("%s, after entry %d, %s", c.fixture, w.after, w.event), func(t *testing.T) {
				r, entries := c.run(t)
				got, raw := foldAfter(t, r, entries, w.after)
				if got.Run.Status != w.status || got.Run.State != w.state {
					t.Errorf("the run shows the status %q at %q, want %q at %q: %s",
						got.Run.Status, got.Run.State, w.status, w.state, raw)
				}
			})
		}
	}
}

func TestACallWhoseEndEntryComesLaterIsOpenInTheDocumentAfterItsStart(t *testing.T) {
	// Scenario: Play steps through the run
	// Fails when: in the document after the start entry of a call of a run that has since been delivered, the call is shown as cut because the run no longer runs, or the call is not shown with the status of its end entry once the document holds that entry
	r, entries, _ := delivered(t)
	rows := []struct {
		name  string
		after int
		want  map[string]string
	}{
		{"after the start entry of c-000004", 13, map[string]string{
			"c-000002": "ok", "c-000003": "ok", "c-000004": "open",
		}},
		{"after the end entry of c-000004", 14, map[string]string{
			"c-000002": "ok", "c-000003": "ok", "c-000004": "ok",
		}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			got, raw := foldAfter(t, r, entries, row.after)
			s := callStatuses(wholeDoc{Steps: got.Steps})
			if len(s) != len(row.want) {
				t.Fatalf("the document shows the calls %v, want %v: %s", s, row.want, raw)
			}
			for id, status := range row.want {
				if s[id] != status {
					t.Errorf("call %s shows the status %q, want %q; all calls: %v", id, s[id], status, s)
				}
			}
		})
	}
}

func TestACallThatNeverEndedIsOpenInTheReplayUntilItsLaunchEnds(t *testing.T) {
	// Scenario: Play steps through the run
	// Fails when: in the replay of a delivered run, a call that never got its end entry is shown as cut in the document after its start entry, while its launch was still at work, or is not shown as cut in the document after the loom.retry that ended its launch
	// Entries: 1 loom.run.start, 2 loom.step.start scope, 3 and 4 the call
	// c-0000c1, 5 the start entry of c-0000c2, 6 loom.retry of scope, and
	// then the rest of the run to its end.
	r, entries := unended(t, "write", kernel.Delivered, func(j *journal) {
		retried(j, "scope", "1", "the end entry of model call c-0000c2 could not be written")
		launchStart(j, "scope", "2")
		done(j, "scope")
		launchStart(j, "research", "1")
		done(j, "research")
		launchStart(j, "write", "1")
		done(j, "write")
		j.add("loom.run.end", "write", `{"status":"delivered"}`, `{}`)
	})
	rows := []struct {
		name  string
		after int
		want  string
	}{
		{"after its start entry, its launch at work", 5, "open"},
		{"after the loom.retry that ended its launch", 6, "cut"},
		{"after the end of the run", len(entries), "cut"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			got, raw := foldAfter(t, r, entries, row.after)
			s := callStatuses(wholeDoc{Steps: got.Steps})
			if s["c-0000c1"] != "ok" || s["c-0000c2"] != row.want {
				t.Errorf("the calls show the statuses %v, want c-0000c1 ok and c-0000c2 %s: %s", s, row.want, raw)
			}
		})
	}
}

func TestTheGateIsShownWaitingInTheDocumentAfterTheStepBeforeIt(t *testing.T) {
	// Scenario: Play steps through the run
	// Fails when: in the replay of a delivered run, the document after the end entry of the step before a gate does not show that gate as the last step, waiting, with its answers, or the document after the answer of the gate still shows it waiting
	r, entries := gatedApproved(t)
	t.Run("after the end entry of scope", func(t *testing.T) {
		got, raw := foldAfter(t, r, entries, 3)
		if ids := stepIDs(got.Steps); !slices.Equal(ids, []string{"scope", "plan"}) {
			t.Fatalf("the document shows the steps %q, want scope, plan: %s", ids, raw)
		}
		plan := got.Steps[1]
		if plan.Kind != "gate" || plan.Status != "waiting" || !slices.Equal(plan.Answers, []string{"approve", "revise"}) || plan.Answer != "" {
			t.Errorf("plan shows the kind %q, the status %q, the answers %q and the answer %q, want gate, waiting, [approve revise] and none: %s",
				plan.Kind, plan.Status, plan.Answers, plan.Answer, raw)
		}
	})
	t.Run("after the answer of plan", func(t *testing.T) {
		got, raw := foldAfter(t, r, entries, 4)
		if ids := stepIDs(got.Steps); !slices.Equal(ids, []string{"scope", "plan"}) {
			t.Fatalf("the document shows the steps %q, want scope, plan: %s", ids, raw)
		}
		if plan := got.Steps[1]; plan.Status == "waiting" || plan.Answer != "approve" {
			t.Errorf("plan shows the status %q and the answer %q, want not waiting and approve: %s", plan.Status, plan.Answer, raw)
		}
	})
}

func TestTheGateTheRunWaitsAtNowIsNotInTheDocumentBeforeTheRunReachedIt(t *testing.T) {
	// Scenario: Play steps through the run
	// Fails when: the document after an entry from before the run last reached its gate shows the visit of the gate that the run waits at now
	r, entries := gatedRevised(t)
	rows := []struct {
		name  string
		after int
		steps []string
	}{
		{"after loom.run.start", 1, []string{}},
		{"after the answer revise", 4, []string{"scope", "plan"}},
		{"after the second loom.step.start of scope", 5, []string{"scope", "plan", "scope"}},
		{"after the second loom.step.end of scope", 6, []string{"scope", "plan", "scope", "plan"}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			got, raw := foldAfter(t, r, entries, row.after)
			if ids := stepIDs(got.Steps); !slices.Equal(ids, row.steps) {
				t.Errorf("the document shows the steps %q, want %q: %s", ids, row.steps, raw)
			}
		})
	}
}
