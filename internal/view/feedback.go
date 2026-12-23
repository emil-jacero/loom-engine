package view

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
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
// of the API. A person has the name local, and a model is a launch, for who
// started its run.
func (s Server) feedbackOf(row kernel.FeedbackRow) (Feedback, error) {
	f := Feedback{
		ID: row.ID, Kind: row.Kind, Reason: row.Reason, Scope: row.Scope, Repeats: row.Repeats, Created: row.Time, Failed: row.Failed,
		Target: Target{Artifact: kernel.Address(row.Artifact), Revision: row.Revision}, Author: kernel.LocalPerson,
	}
	if row.Author.Kind == kernel.AuthorModel {
		entries, err := s.Store.Journal(row.Author.Run)
		if err != nil {
			return Feedback{}, err
		}
		start := kernel.StarterOf(entries)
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
		f, err := s.feedbackOf(row)
		if err != nil {
			refuse(w, "feedback "+row.ID+": "+err.Error(), http.StatusInternalServerError)
			return
		}
		out = append(out, f)
	}
	writeJSON(w, map[string]any{"feedback": out})
}

// giveRequest is the JSON object of POST /api/feedback.
type giveRequest struct {
	Target Target          `json:"target"`
	Kind   string          `json:"kind"`
	Value  json.RawMessage `json:"value"`
	Reason string          `json:"reason"`
}

// give stores a comment or a correction on one revision: POST /api/feedback.
// The author is the person of this computer, whatever the body says. The
// answer is 201 with the record: 404 for an artifact or a revision that the
// store does not hold, and 400 for a record that is not well formed.
func (s Server) give(w http.ResponseWriter, r *http.Request) {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		refuse(w, "the body of a record is a JSON object, sent as application/json", http.StatusBadRequest)
		return
	}
	var req *giveRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, startBodyLimit))
	if err := dec.Decode(&req); err != nil || req == nil {
		refuse(w, "the body of a record is not a JSON object of a target, a kind, a value and a reason", http.StatusBadRequest)
		return
	}
	if _, err := dec.Token(); err != io.EOF {
		refuse(w, "the body of a record holds more than one JSON object", http.StatusBadRequest)
		return
	}
	name, number, err := kernel.ParseArtifactRef(req.Target.Artifact)
	if err != nil {
		refuse(w, err.Error(), http.StatusBadRequest)
		return
	}
	if number == 0 || req.Target.Revision != 0 {
		number = req.Target.Revision
	}
	row, err := s.Store.GiveFeedback(kernel.ArtifactAt{Artifact: name, Revision: number}, kernel.FeedbackRecord{
		Target: kernel.Target{Selector: req.Target.Selector}, Kind: req.Kind, Value: req.Value, Reason: req.Reason,
	})
	switch {
	case errors.Is(err, kernel.ErrNoRevision):
		refuse(w, err.Error(), http.StatusNotFound)
		return
	case errors.Is(err, kernel.ErrFeedbackRefused):
		refuse(w, err.Error(), http.StatusBadRequest)
		return
	case err != nil:
		refuse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	f, err := s.feedbackOf(row)
	if err != nil {
		refuse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeStatus(w, http.StatusCreated, f)
}
