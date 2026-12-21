package view

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"slices"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

//go:embed page
var pageFiles embed.FS

// Server serves the page and its HTTP API from the store and the workflow
// folders. It only reads the store.
type Server struct {
	Store     *kernel.SQLite
	Workflows string // the folder of LOOM_WORKFLOWS
	// Addr is the address the viewer listens on, as host:port. On a
	// loopback address the guard refuses a request whose Host is not Addr,
	// or whose Origin is not the page's own, with 403. Not implemented yet
	// (S2 stub).
	Addr string
	// Token, when it is not empty, is the token that every request carries
	// in ?token= or in the cookie loom_view; a request with neither gets
	// 401. Not implemented yet (S2 stub).
	Token string
}

// RunRow is one run of the run list.
type RunRow struct {
	ID       string `json:"id"`
	Workflow string `json:"workflow"`
	Status   string `json:"status"`
	State    string `json:"state"`
}

// Handler returns the handler of the page and its API.
func (s Server) Handler() http.Handler {
	page, err := fs.Sub(pageFiles, "page")
	if err != nil {
		panic(err) // the page folder is built into the binary
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(page))
	mux.HandleFunc("GET /api/runs", s.runs)
	mux.HandleFunc("GET /api/runs/{id}", s.runDoc)
	return mux
}

// runs answers the run list, the newest first.
func (s Server) runs(w http.ResponseWriter, r *http.Request) {
	runs, err := s.Store.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	rows := make([]RunRow, 0, len(runs))
	for _, run := range slices.Backward(runs) {
		rows = append(rows, RunRow{ID: run.ID, Workflow: run.Workflow, Status: string(run.Status), State: run.State})
	}
	writeJSON(w, rows)
}

// runDoc answers the view document of one run.
func (s Server) runDoc(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, Fold(run, entries))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v) //nolint:errcheck // the page has gone away
}
