package view

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// beat is how long the news is silent before a line of comment goes out, so
// that both sides notice when the other one is gone.
const beat = 15 * time.Second

// newsBatch is the most pieces of news that one read of the store takes.
const newsBatch = 500

// news streams the news over all runs as server-sent events: GET
// /api/news?after=N. The id of an event is the number of its journal entry,
// and its data is a JSON object. The stream sends every event whose number is
// greater than N, in order and once, and then goes on with what happens. With
// no after it begins now.
//
// A browser that opens the stream again by itself sends the last id in the
// header Last-Event-ID, beside the address with the old after, so the header
// wins. The first thing that goes out is the number at which the stream
// begins, as an id with no event: a program that is cut off before the first
// event then knows where to go on. A number above the newest one, as from
// another store, begins now.
func (s Server) news(w http.ResponseWriter, r *http.Request) {
	last, err := s.Store.LastEntry()
	if err != nil {
		refuse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	at := last
	from := r.Header.Get("Last-Event-ID")
	if from == "" {
		from = r.URL.Query().Get("after")
	}
	if from != "" {
		n, err := strconv.ParseInt(from, 10, 64)
		if err != nil || n < 0 {
			refuse(w, "after is the number of an event: "+from, http.StatusBadRequest)
			return
		}
		at = min(n, last)
	}

	rc := http.NewResponseController(w)
	rc.SetWriteDeadline(time.Time{}) //nolint:errcheck // not every writer has one
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "id: %d\n\n", at)

	ticker := time.NewTicker(tail)
	defer ticker.Stop()
	spoke := time.Now()
	for {
		news, err := s.Store.NewsAfter(at, newsBatch)
		if err != nil {
			return // the program opens the stream again, after the last number
		}
		for _, n := range news {
			if _, err := fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", n.Number, n.Name, n.Fields); err != nil {
				return
			}
			at, spoke = n.Number, time.Now()
		}
		if time.Since(spoke) >= beat {
			fmt.Fprint(w, ": still here\n\n") //nolint:errcheck // the flush sees it
			spoke = time.Now()
		}
		if rc.Flush() != nil {
			return
		}
		if len(news) == newsBatch {
			continue
		}
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
		}
	}
}
