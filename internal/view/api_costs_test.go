package view_test

import (
	"encoding/json"
	"net/url"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// startedRun writes a run into the store, started by the actor, with one
// model call of 1000 tokens in and 500 out: 1000*4 + 500*20 = 14000 for a
// million, which is 0.014 dollars.
func (a api) startedRun(by kernel.Actor, known string) string {
	a.t.Helper()
	r := kernel.NewRun(kernel.NewRunID(), "module", "digest", kernel.Topology{Name: "toy", Entry: "a"}, []byte(`{"question": "why?"}`))
	r.StartedBy = by
	if err := a.store.CreateRun(r); err != nil {
		a.t.Fatal(err)
	}
	if err := a.store.CallStart(kernel.ModelCallStart{Run: r.ID, Step: "a", Call: "c-1", Model: "m"}, []byte("{}")); err != nil {
		a.t.Fatal(err)
	}
	end := kernel.ModelCallEnd{Run: r.ID, Step: "a", Call: "c-1", Model: "m", Status: kernel.CallOK, HTTPStatus: 200, StopReason: "end_turn",
		Usage: json.RawMessage(`{"input_tokens":1000,"output_tokens":500}`)}
	if err := json.Unmarshal([]byte(known), &end.Prices); err != nil {
		a.t.Fatal(err)
	}
	if err := a.store.CallEnd(end, nil); err != nil {
		a.t.Fatal(err)
	}
	return r.ID
}

const noPrice = `{"list":"2026-12-23","known":false,"model":"m"}`

func TestTheCostsAreAskedForByWhoStartedTheRuns(t *testing.T) {
	// Fails when: a program cannot ask for its own runs, or gets 0 for a cost that nobody knows
	a := newAPI(t)
	run := a.startedRun(kernel.Actor{Kind: kernel.ActorAutomation, Name: "new: advisories", For: &kernel.LocalPerson}, noPrice)
	a.startedRun(kernel.LocalPerson, noPrice)
	var got struct {
		Currency string
		Cost     *float64
		Known    *float64 `json:"known_cost"`
		Calls    int
		Unknown  []kernel.UnknownCost
		Runs     []struct {
			Run, Workflow, Status, Started string
			StartedBy                      kernel.Actor `json:"started_by"`
			Cost                           *float64
		}
	}
	a.get("/api/costs?started_by="+url.QueryEscape("automation:new: advisories"), &got)
	if got.Currency != "USD" || got.Cost != nil || got.Known == nil || got.Calls != 1 || len(got.Unknown) != 1 {
		t.Errorf("the sum is %+v", got)
	}
	if len(got.Runs) != 1 || got.Runs[0].Run != run || got.Runs[0].StartedBy.Name != "new: advisories" || got.Runs[0].Started == "" || got.Runs[0].Cost != nil {
		t.Errorf("the runs are %+v", got.Runs)
	}
	a.get("/api/costs?started_by=automation", &got)
	if len(got.Runs) != 1 {
		t.Errorf("every automation: %+v", got.Runs)
	}
	a.get("/api/costs?since=2100-01-01T00:00:00%2B01:00", &got)
	if got.Runs == nil || len(got.Runs) != 0 || got.Cost == nil || *got.Cost != 0 {
		t.Errorf("no run: %+v", got)
	}
}

func TestAQuestionForCostsThatIsNotClearIsRefused(t *testing.T) {
	// Fails when: a budget that misspells its question gets the cost of every run, or that of none
	a := newAPI(t)
	for target, status := range map[string]int{
		"/api/costs?run=r-none":                          404,
		"/api/costs?run=":                                400,
		"/api/costs?since=yesterday":                     400,
		"/api/costs?since=2026-12-24T00:00:00+01:00":     400, // the + is a space
		"/api/costs?started_by=robot:x":                  400,
		"/api/costs?started_by=automation:":              400,
		"/api/costs?started_by=launch:x":                 400,
		"/api/costs?started_by=automation:5%-check":      400, // Go would drop it, and give every run
		"/api/costs?started_by=automation:a;b":           400,
		"/api/costs?startedby=automation:x":              400,
		"/api/costs?started_by=person&started_by=person": 400,
	} {
		var got struct{ Error string }
		a.want(a.do("GET", target, ""), status, &got)
		if got.Error == "" {
			t.Errorf("%s: no sentence", target)
		}
	}
}
