package view

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// costReport is the answer of GET /api/costs: the sum, and a row for each run.
type costReport struct {
	Currency string `json:"currency"`
	kernel.Cost
	Runs []kernel.RunCost `json:"runs"`
}

// costFields are what the costs can be asked for by. The token is that of the
// guard.
var costFields = []string{"run", "started_by", "since", "token"}

// costs answers what runs cost: GET /api/costs?run=&started_by=&since=. A
// field that it does not know is refused, because a budget that asks with a
// misspelled one would get the cost of every run. So is a query that cannot be
// read, because Go leaves the broken part out.
func (s Server) costs(w http.ResponseWriter, r *http.Request) {
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		refuse(w, "the query cannot be read, so escape each value in it: "+err.Error(), http.StatusBadRequest)
		return
	}
	for name, values := range q {
		if !slices.Contains(costFields, name) {
			refuse(w, "the costs can be asked for by run, started_by and since, and not by "+name, http.StatusBadRequest)
			return
		}
		if name != "token" && (len(values) != 1 || values[0] == "") {
			refuse(w, name+" is given once, with a value", http.StatusBadRequest)
			return
		}
	}
	ask := kernel.CostQuery{Run: q.Get("run")}
	if q.Has("started_by") {
		var named bool
		ask.Kind, ask.Name, named = strings.Cut(q.Get("started_by"), ":")
		if err := kernel.CheckStarterKind(ask.Kind); err != nil {
			refuse(w, "started_by: "+err.Error(), http.StatusBadRequest)
			return
		}
		if named && ask.Name == "" {
			refuse(w, "started_by has no name after the colon", http.StatusBadRequest)
			return
		}
	}
	if q.Has("since") {
		since, err := time.Parse(time.RFC3339, q.Get("since"))
		if err != nil {
			refuse(w, "since is no time such as 2026-12-24T00:00:00Z (a + in it is written %2B): "+q.Get("since"), http.StatusBadRequest)
			return
		}
		ask.Since = since
	}
	total, runs, err := s.Store.Costs(ask)
	switch {
	case errors.Is(err, kernel.ErrRunNotFound):
		refuse(w, err.Error(), http.StatusNotFound)
	case err != nil:
		refuse(w, err.Error(), http.StatusInternalServerError)
	default:
		writeJSON(w, costReport{Currency: "USD", Cost: total, Runs: runs})
	}
}
