package view

import (
	"encoding/json"
	"net/http"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// Feedback is one record of feedback on an artifact, as the API gives it.
type Feedback struct {
	ID     string `json:"id"`
	Target Target `json:"target"`
	Kind   string `json:"kind"`
	// Value is a text for a comment and a correction, and the rating with its
	// value for a rating.
	Value   json.RawMessage `json:"value,omitempty"`
	Reason  string          `json:"reason,omitempty"`
	Scope   string          `json:"scope,omitempty"`
	Repeats string          `json:"repeats,omitempty"`
	Author  kernel.Actor    `json:"author"`
	Created string          `json:"created"`
	// Failed says why the kernel did not find the quote of the record.
	Failed string `json:"failed,omitempty"`
}

// Target is the part of a revision that a record is about.
type Target struct {
	Artifact string           `json:"artifact"`
	Revision int              `json:"revision"`
	Selector *kernel.Selector `json:"selector,omitempty"`
}

// feedbackOf gives a record of the store, which FeedbackOn read, in the form
// of the API. A person has the name local, and a model is a launch.
func feedbackOf(row kernel.FeedbackRow) (Feedback, error) {
	f := Feedback{
		ID: row.ID, Kind: row.Kind, Reason: row.Reason, Scope: row.Scope, Repeats: row.Repeats, Created: row.Time, Failed: row.Failed,
		Target: Target{Artifact: kernel.Address(row.Artifact), Revision: row.Revision}, Author: kernel.LocalPerson,
	}
	if row.Author.Kind == kernel.AuthorModel {
		start := kernel.LocalPerson
		f.Author = kernel.Actor{Kind: kernel.ActorLaunch, Name: "run/" + row.Author.Run + "/role/" + row.Author.Role, For: &start}
	}
	if string(row.Value) != "null" {
		f.Value = row.Value
	}
	if len(row.Selector) > 0 && string(row.Selector) != "null" {
		if err := json.Unmarshal(row.Selector, &f.Target.Selector); err != nil {
			return Feedback{}, err
		}
	}
	return f, nil
}

// feedback answers the records on any revision of one artifact, the oldest
// first: GET /api/feedback?artifact=<address>.
func (s Server) feedback(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("artifact") == "" {
		refuse(w, "give the address of the artifact: /api/feedback?artifact=<address>", http.StatusBadRequest)
		return
	}
	name, _, _, ok := s.find(w, r.URL.Query().Get("artifact"))
	if !ok {
		return
	}
	rows, err := s.Store.FeedbackOn(name)
	if err != nil {
		refuse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := make([]Feedback, 0, len(rows))
	for _, row := range rows {
		f, err := feedbackOf(row)
		if err != nil {
			refuse(w, "feedback "+row.ID+": "+err.Error(), http.StatusInternalServerError)
			return
		}
		out = append(out, f)
	}
	writeJSON(w, map[string]any{"feedback": out})
}
