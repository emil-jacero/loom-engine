package view

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// GoesOnFrom is the visit of an earlier run from which a run goes on.
type GoesOnFrom struct {
	Run   string `json:"run"`
	Step  string `json:"step"`
	Visit int    `json:"visit"`
	// WithChanges says that the workflow had changed since the earlier run
	// started.
	WithChanges bool `json:"with_changes,omitempty"`
}

// Taken is a visit that a run took over: what came of it, and the run that
// did it, whose page shows the rest.
type Taken struct {
	Step   string `json:"step"`
	Kind   string `json:"kind"`
	Visit  int    `json:"visit"`
	Run    string `json:"run"`
	Result string `json:"result"` // the outcome of a step, or the answer at a gate
}

// GoOnRequest is the JSON object of POST /api/runs/{id}/go-on: the arguments
// of loom go-on. Only what changes stands in it.
type GoOnRequest struct {
	Step  string `json:"step"`
	Visit int    `json:"visit"` // 0 for the last one
	// Inputs changes inputs by name, Memory holds values of --memory, Things
	// what a step gave by <step>/<name>, and Comments and Fields what a person
	// said at a gate, by gate.
	Inputs   map[string]string                     `json:"inputs"`
	Memory   []string                              `json:"memory"`
	Things   map[string]string                     `json:"things"`
	Comments map[string]string                     `json:"comments"`
	Fields   map[string]map[string]json.RawMessage `json:"fields"`
	// WithChanges takes the workflow as it is now, also when it has changed
	// since the run started.
	WithChanges bool `json:"with_changes"`
	// StartedBy and Key are those of a start (StartRequest).
	StartedBy *kernel.Actor `json:"started_by"`
	Key       string        `json:"key"`
}

func goesOnFrom(entries []kernel.Entry) *GoesOnFrom {
	from := kernel.ReadFrom(entries)
	if from == nil {
		return nil
	}
	return &GoesOnFrom{Run: from.Run, Step: from.Step, Visit: from.Visit, WithChanges: from.WithChanges}
}

// enteredBefore returns how often each step had been entered before the first
// visit of the run itself.
func enteredBefore(entries []kernel.Entry) map[string]int {
	from := kernel.ReadFrom(entries)
	if from == nil {
		return map[string]int{}
	}
	from.Visits[from.Step]--
	return from.Visits
}

func changed(run string, entries []kernel.Entry) []string {
	changes, _ := kernel.ReadChanges(run, entries) // an entry that does not read shows no change
	var what []string
	for _, c := range changes {
		what = append(what, c.What)
	}
	return what
}

// changeOf returns what an entry says that a person changed.
func changeOf(e kernel.Entry) string {
	changes, err := kernel.ReadChanges(e.RunID, []kernel.Entry{e})
	if err != nil || len(changes) == 0 {
		return "something"
	}
	return changes[0].What
}

// withTaken puts the visits that the run took over into its document.
func (s Server) withTaken(d *Doc, run kernel.Run) {
	if d.Run.GoesOnFrom == nil {
		return
	}
	visits, err := s.Store.Visits(run.ID)
	if err != nil {
		return // the document still names the run from which this one goes on
	}
	for _, v := range visits {
		if v.Run == run.ID {
			continue
		}
		step, _ := run.Topology.Step(v.Step)
		d.Taken = append(d.Taken, Taken{Step: v.Step, Kind: step.Kind, Visit: v.Number, Run: v.Run, Result: v.Result})
	}
}

// refuseGoOn answers the error of a run that cannot go on: 404 for an unknown
// run, 409 for a workflow that has changed, so that the page can ask, and 400
// for any other refusal.
func refuseGoOn(w http.ResponseWriter, err error) {
	var changed *kernel.ChangedWorkflow
	switch {
	case errors.Is(err, kernel.ErrRunNotFound):
		refuse(w, err.Error(), http.StatusNotFound)
	case errors.As(err, &changed):
		refuse(w, err.Error(), http.StatusConflict)
	default:
		refuse(w, err.Error(), http.StatusBadRequest)
	}
}

// canGoOn answers what a person can change when the run goes on from a step:
// GET /api/runs/{id}/go-on?step=<step>&visit=<number>. With no visit it is the
// last one. It changes nothing.
func (s Server) canGoOn(w http.ResponseWriter, r *http.Request) {
	q, number := r.URL.Query(), 0
	if text := q.Get("visit"); text != "" {
		var err error
		if number, err = strconv.Atoi(text); err != nil {
			refuse(w, "visit is not a whole number: "+text, http.StatusBadRequest)
			return
		}
	}
	visit, takes, err := s.Store.CanChange(r.PathValue("id"), q.Get("step"), number)
	if err != nil {
		refuseGoOn(w, err)
		return
	}
	writeJSON(w, map[string]any{"step": visit.Step, "visit": visit.Number, "takes": takes})
}

// goOn queues a run that goes on from a step of the run: POST
// /api/runs/{id}/go-on. The body is one JSON object of a GoOnRequest. It
// answers as a start does: 201 with the new run, and 200 with the first one for
// a key that was used.
func (s Server) goOn(w http.ResponseWriter, r *http.Request) {
	if s.GoOn == nil {
		refuse(w, "this viewer queues no run", http.StatusNotImplemented)
		return
	}
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		refuse(w, "the body is a JSON object, sent as application/json", http.StatusBadRequest)
		return
	}
	var req *GoOnRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, goOnBodyLimit))
	dec.DisallowUnknownFields() // a misspelled change would change nothing without a word
	err := dec.Decode(&req)
	if err == nil && req == nil {
		err = errors.New("null")
	}
	if err != nil {
		refuse(w, "the body is not a JSON object with a step and what changes: "+err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := dec.Token(); err != io.EOF {
		refuse(w, "the body holds more than one JSON object", http.StatusBadRequest)
		return
	}
	if err := kernel.CheckStartKey(req.Key); err != nil {
		refuse(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.StartedBy != nil {
		if err := req.StartedBy.CheckOutside(); err != nil {
			refuse(w, "started_by: "+err.Error(), http.StatusBadRequest)
			return
		}
	}
	if req.Key != "" {
		first, ok, err := s.Store.RunOfKey(req.Key)
		if err != nil {
			refuse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if ok {
			s.started(w, http.StatusOK, first.ID)
			return
		}
	}
	id, err := s.GoOn(r.Context(), r.PathValue("id"), *req)
	var taken *kernel.KeyTakenError
	if errors.As(err, &taken) {
		s.started(w, http.StatusOK, taken.Run)
		return
	}
	if err != nil {
		refuseGoOn(w, err)
		return
	}
	s.started(w, http.StatusCreated, id)
}

// goOnBodyLimit is the largest body of a go-on. A changed report or data of a
// step can be much larger than a question.
const goOnBodyLimit = 32 << 20
