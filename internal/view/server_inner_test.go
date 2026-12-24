package view_test

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The viewer over a run with inner runs, from the workflow stub-list of the
// repo, whose store the kernel fills with a stand-in for its program.

type rater struct{ kernel.Runner }

func (rater) Launch(context.Context, string, kernel.Step, []byte, kernel.Folders) ([]byte, error) {
	return []byte(`{"outcome": "done", "output": {"score": 7}}`), nil
}

// listRun is a run of stub-list on three items, of which two wait at their
// gates and the third has no place yet, below a run that is older. off names
// the gates that are switched off.
func listRun(t *testing.T, off ...string) (*kernel.SQLite, kernel.Run) {
	t.Helper()
	store := emptyStore(t)
	created(t, store, oneStep)
	wf, err := kernel.LoadWorkflow(filepath.Join(repoWorkflows, "stub-list"))
	if err != nil {
		t.Fatal(err)
	}
	for _, gate := range off {
		if err := wf.Topology.SwitchOff(gate); err != nil {
			t.Fatal(err)
		}
	}
	r := kernel.NewRun(kernel.NewRunID(), wf.Dir, wf.Digest, wf.Topology, json.RawMessage(`{"question":"a\nb\nc"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	return store, r
}

func serveOnce(t *testing.T, store *kernel.SQLite) {
	t.Helper()
	k := kernel.Kernel{Store: store, Runner: rater{}, Artifacts: kernel.Artifacts{Dir: t.TempDir()}}
	if err := k.Serve(context.Background(), 0, true); err != nil {
		t.Fatal(err)
	}
}

func getDoc(t *testing.T, h http.Handler, path string) view.Doc {
	t.Helper()
	status, raw := fetch(t, h, path)
	if status != http.StatusOK {
		t.Fatalf("GET %s: status %d, %s", path, status, raw)
	}
	var d view.Doc
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func innerIDs(t *testing.T, store *kernel.SQLite, run string) []string {
	t.Helper()
	runs, err := store.InnerRuns(run)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, r := range runs {
		if r.Run != "" {
			ids = append(ids, r.Run)
		}
	}
	return ids
}

func TestTheRunListHasTheInnerRunsBelowTheirOuterRun(t *testing.T) {
	store, r := listRun(t)
	serveOnce(t, store)
	in := innerIDs(t, store, r.ID)
	_, raw := runList(t, viewer(t, store))
	var rows []view.RunRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 4 || rows[0].ID != r.ID || rows[0].Status != "inside" || rows[1].ID != in[0] || rows[2].ID != in[1] {
		t.Fatalf("the run list is %+v\nwant %s, then its inner runs %v, then the older run", rows, r.ID, in)
	}
	for i, depth := range []int{0, 1, 1, 0} {
		if rows[i].Depth != depth {
			t.Errorf("row %d has the depth %d, want %d", i, rows[i].Depth, depth)
		}
		if about := []string{"", "a", "b", ""}[i]; rows[i].About != about {
			t.Errorf("row %d is about %q, want %q", i, rows[i].About, about)
		}
	}
}

func TestTheRunDocumentShowsWhereEachInnerRunStands(t *testing.T) {
	store, r := listRun(t)
	serveOnce(t, store)
	in := innerIDs(t, store, r.ID)
	h := viewer(t, store)
	d := getDoc(t, h, "/api/runs/"+r.ID)
	want := []view.InnerRun{
		{Item: 1, About: "a", Run: in[0], Status: "waiting", State: "check"},
		{Item: 2, About: "b", Run: in[1], Status: "waiting", State: "check"},
		{Item: 3, About: "c"},
	}
	if len(d.Steps) != 1 || !d.Steps[0].Running || !reflect.DeepEqual(d.Steps[0].Inner, want) {
		t.Errorf("the steps are %+v\nwant score at work with the inner runs %+v", d.Steps, want)
	}
	if !d.Run.Abandonable || d.Run.Parent != nil {
		t.Errorf("the run is abandonable %v with the parent %v, want a run that can be abandoned and has no parent", d.Run.Abandonable, d.Run.Parent)
	}
	if p := getDoc(t, h, "/api/runs/"+in[1]).Run.Parent; p == nil || *p != (kernel.Parent{Run: r.ID, Step: "score", Visit: 1}) {
		t.Errorf("the inner run names the parent %v, want the step score of %s", p, r.ID)
	}

	// The replay after the first start shows that one alone, and not where it
	// stands now.
	entries, err := store.Journal(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	d = getDoc(t, h, "/api/runs/"+r.ID+"?at="+strconv.FormatInt(entries[2].Seq, 10))
	if d.Run.Status != "inside" || !reflect.DeepEqual(d.Steps[0].Inner, []view.InnerRun{{Item: 1, About: "a", Run: in[0]}}) {
		t.Errorf("the replay is %s with %+v, want inside with the first inner run alone", d.Run.Status, d.Steps[0].Inner)
	}
}

func TestAnItemOfAnAbandonedRunSaysThatItNeverStarted(t *testing.T) {
	store, r := listRun(t)
	serveOnce(t, store)
	if _, err := store.Abandon(r.ID, "cli", ""); err != nil {
		t.Fatal(err)
	}
	if got := getDoc(t, viewer(t, store), "/api/runs/"+r.ID).Steps[0].Inner[2]; got.Status != "never started" || got.Run != "" {
		t.Errorf("the third item is %+v, want one that never started", got)
	}
}

func TestTheStreamSendsADocWhenAnInnerRunMoves(t *testing.T) {
	store, r := listRun(t)
	serveOnce(t, store)
	s := openStream(t, liveViewer(t, store), r.ID)
	time.Sleep(settle)
	// The answer writes nothing into the journal or the row of the outer run.
	if _, err := store.AnswerGate(innerIDs(t, store, r.ID)[0], kernel.GateAnswer{Method: kernel.MethodCommand, Answer: "approve"}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(within)
	for {
		ev, ok, _ := s.next(deadline)
		if !ok {
			t.Fatal("no document with the answered inner run came within one second")
		}
		var d view.Doc
		if ev.name == "doc" && json.Unmarshal([]byte(ev.data), &d) == nil && d.Steps[0].Inner[0].Status == "delivered" {
			return
		}
	}
}

func TestTheRunDocumentShowsTheGatesThatAreOff(t *testing.T) {
	store, r := listRun(t, "score/check")
	serveOnce(t, store)
	h := viewer(t, store)
	if got := getDoc(t, h, "/api/runs/"+r.ID).Run.Input.GatesOff; !reflect.DeepEqual(got, []string{"score/check"}) {
		t.Errorf("gates off = %v, want score/check, so that Start again can switch it off again", got)
	}
	d := getDoc(t, h, "/api/runs/"+innerIDs(t, store, r.ID)[0])
	if gate := d.Steps[len(d.Steps)-1]; gate.ID != "check" || gate.Answer != "approve" || gate.Method != kernel.MethodOff {
		t.Errorf("the gate shows %+v, want approve by the method off", gate)
	}
}

func TestTheDrawingNamesTheInnerWorkflowAndTheOptionalGates(t *testing.T) {
	wf, err := kernel.LoadWorkflow(filepath.Join(repoWorkflows, "stub-list"))
	if err != nil {
		t.Fatal(err)
	}
	d := view.Layout(wf)
	if !reflect.DeepEqual(d.OptionalGates, []string{"score/check"}) {
		t.Errorf("optional gates = %v, want score/check", d.OptionalGates)
	}
	for _, n := range d.Nodes {
		if n.ID == "score" && (n.Workflow != "stub-item" || n.Limit != 2) {
			t.Errorf("score starts %q with the limit %d, want stub-item with 2", n.Workflow, n.Limit)
		}
	}
}
