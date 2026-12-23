package view

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// tail is how often the stream of a run reads the journal for new entries.
const tail = 250 * time.Millisecond

// stream follows one run as server-sent events. It sends the event doc,
// with the whole view document and the workflow name of the run, when it opens and each time the journal of
// the run grows or its runs row changes, and reads the store every tail.
// When the run is delivered or abandoned it sends the event end and
// closes. A run that waits at a gate has not ended, so the stream goes on.
// The stream stops when the client goes away or the request's context
// ends, as when the server shuts down; it starts no goroutine of its own.
func (s Server) stream(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	run, ok, err := s.Store.Get(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !ok {
		http.Error(w, "no run "+id, http.StatusNotFound)
		return
	}
	entries, err := s.Store.Journal(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rc := http.NewResponseController(w)
	// A stream lasts as long as the run; no write deadline of the server
	// cuts it.
	rc.SetWriteDeadline(time.Time{}) //nolint:errcheck // not every writer has one
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)

	send := func(event string, v any) bool {
		data, err := json.Marshal(v)
		if err != nil {
			return false
		}
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data); err != nil {
			return false
		}
		return rc.Flush() == nil
	}

	sentError := s.pageErrorOf(run)
	inner, open := s.innerState(run)
	if !send("doc", s.wholeDoc(run, entries)) {
		return
	}
	ticker := time.NewTicker(tail)
	defer ticker.Stop()
	for {
		// The inner run that a person abandoned with its outer run can still
		// be stopping.
		if run.Status.Final() && !open {
			send("end", struct{}{})
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
		}
		// The run is read before the journal: a status and its entry land
		// in one transaction, so the entries read are never older than the
		// status, and the doc before end holds the end of the run.
		next, ok, err := s.Store.Get(id)
		if err != nil || !ok {
			return // the page opens the stream again
		}
		var after int64
		if len(entries) > 0 {
			after = entries[len(entries)-1].Seq
		}
		more, err := s.Store.JournalAfter(id, after)
		if err != nil {
			return
		}
		was := inner
		inner, open = s.innerState(next)
		// The document is sent when the journal or the row changed, when an
		// inner run moved, and
		// when the page error that it gives changed, which is no entry.
		changed := len(more) > 0 || next.Updated != run.Updated || next.Status != run.Status || inner != was
		run, entries = next, append(entries, more...)
		if pe := s.pageErrorOf(run); !changed && pe == sentError {
			continue
		}
		sentError = s.pageErrorOf(run)
		if !send("doc", s.wholeDoc(run, entries)) {
			return
		}
	}
}
