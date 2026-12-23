package view

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

//go:embed page
var pageFiles embed.FS

// Server serves the page and its HTTP API from the store and the workflow
// folders. It only reads them, but for three writes, each through a
// function that cmd/loom gives, and it starts a page: POST /api/runs goes
// through Start, which queues a run as loom start does, POST /api/runs/{id}/abandon goes through
// Abandon, which ends a run as loom abandon does, and POST
// /api/runs/{id}/answer goes through Answer, which answers the gate at
// which a run waits, as loom answer does but with the method viewer. POST
// /api/runs/{id}/page goes through Page, which starts the review page of
// the gate at which a run waits, as loom open does; the page saves its own
// result, with the method annotate.
type Server struct {
	Store     *kernel.SQLite
	Workflows string // the folder of LOOM_WORKFLOWS
	// Addr is the address the viewer listens on, as host:port. On a
	// loopback address the guard refuses a request whose Host is not Addr,
	// or whose Origin is not the page's own, http://<Addr>, with 403.
	Addr string
	// Token, when it is not empty, is the token that every request under
	// /api/ carries in the header Authorization: Bearer <token> or in
	// ?token=; such a request with neither gets 401. The viewer sets no
	// cookie and reads none, and the page files need no token.
	Token string
	// Start checks and creates a run as loom start does, and only queues
	// it: loom serve runs it. cmd/loom gives it. It answers the id of the
	// new run, or the error of loom start when it refuses.
	Start func(ctx context.Context, req StartRequest) (runID string, err error)
	// Abandon ends a run at the request of the page, as loom abandon does
	// with who asked viewer. cmd/loom gives it. It answers the run's new
	// status, abandoned or stopping, or the error of the store when it
	// refuses: one that wraps kernel.ErrRunNotFound for an unknown run,
	// kernel.ErrRunEnded for a run that has ended, or kernel.ErrRunStopping
	// for a run that is already stopping.
	Abandon func(ctx context.Context, run, reason string) (status string, err error)
	// Answer answers the gate at which a run waits, with the method viewer.
	// cmd/loom gives it. It answers the run's new status and state, or the
	// error of the store when it refuses: one that wraps
	// kernel.ErrRunNotFound for an unknown run, kernel.ErrNotWaiting for a
	// run that does not wait at a gate, or kernel.ErrAnswerRefused for an
	// answer that the gate does not take.
	Answer func(ctx context.Context, run string, a kernel.GateAnswer) (status, state string, err error)
	// Page starts the page of the review gate at which a run waits, and
	// answers its address on host, the host of the request without its port.
	// A second call for the run whose page is open answers the same address.
	// cmd/loom gives it. The server calls it only for a run that waits at a
	// review gate with a page. It answers the error of the start when the
	// page does not start.
	Page func(ctx context.Context, run, host string) (address string, err error)
	// PageError answers the error of the last page that the viewer opened
	// for the run, when that page failed or its result could not be saved,
	// and "" otherwise, also when the run has left the gate whose page
	// failed. cmd/loom gives it. The run document gives it to the
	// waiting gate as page_error. Nil means no page error.
	PageError func(run string) string
}

// StartRequest is the JSON object of POST /api/runs: the arguments of loom
// start. Memory holds each value of --memory, <name>=<artifact>[@<revision>].
// A Prompt that is empty is no --prompt.
type StartRequest struct {
	Workflow string   `json:"workflow"`
	Question string   `json:"question"`
	Prompt   string   `json:"prompt"`
	Memory   []string `json:"memory"`
	Without  []string `json:"without"` // the values of --without: the optional gates that are off
}

// RunRow is one run of the run list. Depth is 0 for a run that is inside no
// other run, and one more than the depth of its outer run for an inner run.
type RunRow struct {
	ID       string `json:"id"`
	Workflow string `json:"workflow"`
	Status   string `json:"status"`
	State    string `json:"state"`
	Started  string `json:"started"` // RFC 3339: when the run was created
	Updated  string `json:"updated"` // RFC 3339: when its runs row last changed
	Depth    int    `json:"depth"`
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
	mux.HandleFunc("POST /api/runs", s.start)
	mux.HandleFunc("GET /api/runs/{id}", s.runDoc)
	mux.HandleFunc("GET /api/runs/{id}/stream", s.stream)
	mux.HandleFunc("POST /api/runs/{id}/abandon", s.abandon)
	mux.HandleFunc("POST /api/runs/{id}/answer", s.answer)
	mux.HandleFunc("POST /api/runs/{id}/page", s.page)
	mux.HandleFunc("GET /api/runs/{id}/artifacts/{name}", s.artifact)
	mux.HandleFunc("GET /api/bodies/{digest}", s.body)
	mux.HandleFunc("GET /api/workflows", s.workflows)
	mux.HandleFunc("GET /api/workflows/{name}/drawing", s.drawing)
	return s.guard(mux)
}

// guard wraps next with the checks of every request, before any route: on
// a loopback Addr the Host and the Origin, and with a Token the token of
// each request under /api/, in the header Authorization: Bearer <token> or
// in ?token=. The page files need no token, and the guard sets no cookie
// and reads none: a cookie is not scoped by port, so the browser would
// send it to the page program of a module as well.
func (s Server) guard(next http.Handler) http.Handler {
	loopback := IsLoopback(s.Addr)
	origin := "http://" + s.Addr
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if loopback {
			if r.Host != s.Addr {
				http.Error(w, "forbidden: the Host is not "+s.Addr, http.StatusForbidden)
				return
			}
			if o := r.Header.Get("Origin"); o != "" && o != origin {
				http.Error(w, "forbidden: the Origin is not "+origin, http.StatusForbidden)
				return
			}
		}
		if s.Token != "" && strings.HasPrefix(r.URL.Path, "/api/") && !s.hasToken(r) {
			http.Error(w, "unauthorized: open the URL with the token that loom view printed", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// hasToken reports whether r carries the token, in the header
// Authorization: Bearer <token> or in ?token=.
func (s Server) hasToken(r *http.Request) bool {
	if v, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok && s.isToken(v) {
		return true
	}
	return s.isToken(r.URL.Query().Get("token"))
}

// isToken reports whether v is the token, in constant time.
func (s Server) isToken(v string) bool {
	return v != "" && subtle.ConstantTimeCompare([]byte(v), []byte(s.Token)) == 1
}

// IsLoopback reports whether addr, as host:port, names a loopback address:
// an IP address of the loopback range, or localhost.
func IsLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// runs answers the run list, the newest first: in the reverse of the order
// the store created the runs. The inner runs of a run come right below it, in
// the order in which they were started. It reads the store on each request, so a run
// started since the last read is in the next.
func (s Server) runs(w http.ResponseWriter, r *http.Request) {
	runs, err := s.Store.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	parents, err := s.Store.Parents()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	inside := map[string][]kernel.Run{}
	for _, run := range runs {
		if p, ok := parents[run.ID]; ok {
			inside[p.Run] = append(inside[p.Run], run)
		}
	}
	rows := make([]RunRow, 0, len(runs))
	var add func(run kernel.Run, depth int)
	add = func(run kernel.Run, depth int) {
		rows = append(rows, RunRow{
			ID: run.ID, Workflow: run.Workflow, Status: string(run.Status), State: run.State,
			Started: run.Created, Updated: run.Updated, Depth: depth,
		})
		for _, in := range inside[run.ID] {
			add(in, depth+1)
		}
	}
	for _, run := range slices.Backward(runs) {
		if _, ok := parents[run.ID]; !ok {
			add(run, 0)
		}
	}
	writeJSON(w, rows)
}

// startBodyLimit is the largest body of POST /api/runs that the viewer reads.
const startBodyLimit = 1 << 20

// start queues a run: POST /api/runs. The body is one JSON object of a
// StartRequest, sent as application/json; any other body is answered with
// 400 and reaches no Start. Start is called once, and its error is answered
// with 400 and its message alone. A queued run is answered with 201 and
// {id}. The route only queues: it never begins or launches the run.
func (s Server) start(w http.ResponseWriter, r *http.Request) {
	if s.Start == nil {
		http.Error(w, "this viewer queues no run", http.StatusNotImplemented)
		return
	}
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		http.Error(w, "the body of a start is a JSON object, sent as application/json", http.StatusBadRequest)
		return
	}
	var req StartRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, startBodyLimit))
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "the body of a start is not a JSON object of workflow, question, prompt and a list memory: "+err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := dec.Token(); err != io.EOF {
		http.Error(w, "the body of a start holds more than one JSON object", http.StatusBadRequest)
		return
	}
	if req.Workflow != "" && !IsWorkflowName(req.Workflow) {
		// Only a name of the workflow list, never a path to a folder
		// elsewhere. An unknown name goes on to Start, which refuses it
		// with the message of loom start.
		http.Error(w, fmt.Sprintf("the workflow %q is a path: give the name of a workflow of the list, a folder under %s", req.Workflow, s.Workflows), http.StatusBadRequest)
		return
	}
	id, err := s.Start(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": id}) //nolint:errcheck // the page has gone away
}

// abandonRequest is the JSON object of POST /api/runs/{id}/abandon: the
// reason of the person, which may be empty or left out.
type abandonRequest struct {
	Reason string `json:"reason"`
}

// abandon ends a run at the request of the page: POST
// /api/runs/{id}/abandon. The body is one JSON object of an abandonRequest,
// sent as application/json and at most startBodyLimit long, as the body of
// a start; any other body is answered with 400 and reaches no Abandon.
// Abandon is called once. The new status is answered with 200 and
// {status}. An error of Abandon is answered with its message alone: 404
// for an unknown run, 409 for a run that has ended or is already stopping,
// and 500 for any other.
func (s Server) abandon(w http.ResponseWriter, r *http.Request) {
	if s.Abandon == nil {
		http.Error(w, "this viewer abandons no run", http.StatusNotImplemented)
		return
	}
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		http.Error(w, "the body of an abandon is a JSON object, sent as application/json", http.StatusBadRequest)
		return
	}
	// req is a pointer so that the body null, which decodes into a struct
	// as an empty object, is seen and refused as no object.
	var req *abandonRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, startBodyLimit))
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "the body of an abandon is not a JSON object with an optional reason: "+err.Error(), http.StatusBadRequest)
		return
	}
	if req == nil {
		http.Error(w, "the body of an abandon is not a JSON object with an optional reason: null", http.StatusBadRequest)
		return
	}
	if _, err := dec.Token(); err != io.EOF {
		http.Error(w, "the body of an abandon holds more than one JSON object", http.StatusBadRequest)
		return
	}
	status, err := s.Abandon(r.Context(), r.PathValue("id"), req.Reason)
	switch {
	case errors.Is(err, kernel.ErrRunNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case errors.Is(err, kernel.ErrRunEnded), errors.Is(err, kernel.ErrRunStopping):
		http.Error(w, err.Error(), http.StatusConflict)
		return
	case err != nil:
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"status": status})
}

// answerRequest is the JSON object of POST /api/runs/{id}/answer: the
// answer of the gate, an optional comment, and the fields of the answer.
type answerRequest struct {
	Answer  string                     `json:"answer"`
	Comment string                     `json:"comment"`
	Fields  map[string]json.RawMessage `json:"fields"`
}

// answer answers the gate at which a run waits, at the request of the page:
// POST /api/runs/{id}/answer. The body is one JSON object of an
// answerRequest, sent as application/json and at most startBodyLimit long,
// as the body of an abandon; any other body is answered with 400 and
// reaches no Answer. Answer is called once, with the method viewer, never a
// method that the body names. The run's new status and state are answered
// with 200 and {status, state}. An error of Answer is answered with its
// message alone: 404 for an unknown run, 409 for a run that does not wait
// at a gate, 400 for an answer that the gate does not take, and 500 for any
// other.
func (s Server) answer(w http.ResponseWriter, r *http.Request) {
	if s.Answer == nil {
		http.Error(w, "this viewer answers no gate", http.StatusNotImplemented)
		return
	}
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		http.Error(w, "the body of an answer is a JSON object, sent as application/json", http.StatusBadRequest)
		return
	}
	// req is a pointer so that the body null is seen and refused as no
	// object, as in abandon.
	var req *answerRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, startBodyLimit))
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "the body of an answer is not a JSON object of an answer, an optional comment and fields: "+err.Error(), http.StatusBadRequest)
		return
	}
	if req == nil {
		http.Error(w, "the body of an answer is not a JSON object of an answer, an optional comment and fields: null", http.StatusBadRequest)
		return
	}
	if _, err := dec.Token(); err != io.EOF {
		http.Error(w, "the body of an answer holds more than one JSON object", http.StatusBadRequest)
		return
	}
	status, state, err := s.Answer(r.Context(), r.PathValue("id"), kernel.GateAnswer{
		Method: kernel.MethodViewer, Answer: req.Answer, Comment: req.Comment, Fields: req.Fields,
	})
	switch {
	case errors.Is(err, kernel.ErrRunNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case errors.Is(err, kernel.ErrNotWaiting):
		http.Error(w, err.Error(), http.StatusConflict)
		return
	case errors.Is(err, kernel.ErrAnswerRefused):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case err != nil:
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"status": status, "state": state})
}

// page starts the review page of the gate at which a run waits, at the
// request of the page: POST /api/runs/{id}/page. No body is read. The
// store decides before Page is called: 404 for an unknown run, and 409 for a
// run that does not wait at a review gate with a page, with a message that
// says so. Page is called once, with the host of the request without its
// port. Its address is answered with 200 and {address}; its error is
// answered with 500 and its message alone.
func (s Server) page(w http.ResponseWriter, r *http.Request) {
	if s.Page == nil {
		http.Error(w, "this viewer opens no page", http.StatusNotImplemented)
		return
	}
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
	step, _ := run.Topology.Step(run.State)
	if run.Status != kernel.Waiting || step.Kind != kernel.KindGate {
		http.Error(w, fmt.Sprintf("run %s: not waiting for an answer (status %s at %s)", run.ID, run.Status, run.State), http.StatusConflict)
		return
	}
	if _, ok := step.GatePage(); !ok || len(step.GateShows()) == 0 {
		http.Error(w, fmt.Sprintf("run %s: gate %s has no page", run.ID, step.ID), http.StatusConflict)
		return
	}
	host := r.Host
	if h, _, err := net.SplitHostPort(r.Host); err == nil {
		host = h
	}
	address, err := s.Page(r.Context(), id, host)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"address": address})
}

// artifact answers the newest artifact of the given name that a step of the
// run delivered: GET /api/runs/{id}/artifacts/{name}. The name is looked up
// in the loom.step.end entries of the run alone, never in the store's
// artifacts, and the content is answered as it was stored, byte for byte,
// as text/plain; charset=utf-8, so the page shows it as text. It answers
// 404 for an unknown run and for a name that no step of the run delivered.
// It reads the store and changes nothing.
func (s Server) artifact(w http.ResponseWriter, r *http.Request) {
	id, name := r.PathValue("id"), r.PathValue("name")
	_, ok, err := s.Store.Get(id)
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
	digest := ""
	for _, e := range entries {
		if e.Event != kernel.EventStepEnd {
			continue
		}
		var body struct {
			Artifacts []kernel.ArtifactRef `json:"artifacts"`
		}
		if err := json.Unmarshal(e.Body, &body); err != nil {
			http.Error(w, fmt.Sprintf("run %s: entry %d, a step end, cannot be read: %v", id, e.Seq, err), http.StatusInternalServerError)
			return
		}
		for _, a := range body.Artifacts {
			if a.Name == name {
				digest = a.Digest // the later delivery wins
			}
		}
	}
	if digest == "" || digest != filepath.Base(digest) {
		http.Error(w, fmt.Sprintf("run %s delivered no artifact %q", id, name), http.StatusNotFound)
		return
	}
	content, err := os.ReadFile(s.Store.Artifacts.Path(digest))
	if errors.Is(err, fs.ErrNotExist) {
		http.Error(w, fmt.Sprintf("the content of artifact %q of run %s is not in the store", name, id), http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(content) //nolint:errcheck // the page has gone away
}

// runDoc answers the view document of one run, with the status and the
// current step of its row (FoldWhole), and the workflow name of the run
// (workflowDir). With ?at=<seq> it answers the
// document as it stood after that entry of the run, from a replay of the
// entries up to it (Fold): 400 when the value is not a whole number, and
// 404 when no entry of the run has that seq.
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
	if q := r.URL.Query(); q.Has("at") {
		at, err := strconv.ParseInt(q.Get("at"), 10, 64)
		if err != nil {
			http.Error(w, "at is not a whole number: "+q.Get("at"), http.StatusBadRequest)
			return
		}
		n := slices.IndexFunc(entries, func(e kernel.Entry) bool { return e.Seq == at })
		if n < 0 {
			http.Error(w, fmt.Sprintf("run %s has no entry %d", id, at), http.StatusNotFound)
			return
		}
		d := s.withWorkflowDir(Fold(run, entries[:n+1]), run)
		s.withInnerItems(&d, run)
		writeJSON(w, d)
		return
	}
	writeJSON(w, s.wholeDoc(run, entries))
}

// wholeDoc is the view document of the run as it stands: FoldWhole, the
// workflow name of the run, and the page error of the run.
func (s Server) wholeDoc(run kernel.Run, entries []kernel.Entry) Doc {
	d := s.withWorkflowDir(FoldWhole(run, entries), run)
	s.withInner(&d, run)
	if text := s.pageErrorOf(run); text != "" {
		for i := range d.Steps {
			if d.Steps[i].Status == "waiting" {
				d.Steps[i].PageError = text
			}
		}
	}
	return d
}

// pageErrorOf is the page error that the document of run gives its waiting
// gate: PageError's answer while the run waits, and "" otherwise.
func (s Server) pageErrorOf(run kernel.Run) string {
	if s.PageError == nil || run.Status != kernel.Waiting {
		return ""
	}
	return s.PageError(run.ID)
}

// withWorkflowDir sets the workflow name of the run in its view document.
func (s Server) withWorkflowDir(d Doc, run kernel.Run) Doc {
	d.Run.WorkflowDir = s.workflowDir(run)
	return d
}

// workflowDir gives the name of the run's workflow folder when that folder
// lies right under Workflows and holds a workflow.json, as a name of the
// workflow list, and "" otherwise: for a folder elsewhere or deeper under
// Workflows, or one that no longer holds a workflow.json. The run's folder
// is absolute, and Workflows may be relative to the working folder, so
// both are compared as absolute paths.
func (s Server) workflowDir(run kernel.Run) string {
	root, err := filepath.Abs(s.Workflows)
	if err != nil || run.Module == "" {
		return ""
	}
	dir, err := filepath.Abs(run.Module)
	if err != nil || filepath.Dir(dir) != root {
		return ""
	}
	name := filepath.Base(dir)
	if _, ok := s.workflowFolder(name); !ok {
		return ""
	}
	return name
}

// body answers the raw body of a model call by its digest, byte for byte.
// It goes out as plain text, so that a browser that opens the address never
// reads a body that holds markup as a page.
func (s Server) body(w http.ResponseWriter, r *http.Request) {
	digest := r.PathValue("digest")
	raw, ok, err := s.Store.Body(digest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !ok {
		http.Error(w, "no body "+digest, http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(raw) //nolint:errcheck // the page has gone away
}

// WorkflowRow is one workflow folder of the workflow list: its name, and
// its error when it does not load.
type WorkflowRow struct {
	Name  string `json:"name"`
	Error string `json:"error,omitempty"`
}

// workflows answers the workflow list: each folder under Workflows that
// holds a workflow.json, by its folder name, as loom start names a
// workflow. A folder that does not load is listed with the error of
// kernel.LoadWorkflow.
func (s Server) workflows(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(s.Workflows)
	if err != nil {
		http.Error(w, "the workflows folder (LOOM_WORKFLOWS): "+err.Error(), http.StatusInternalServerError)
		return
	}
	rows := []WorkflowRow{}
	for _, e := range entries {
		dir, ok := s.workflowFolder(e.Name())
		if !ok {
			continue
		}
		row := WorkflowRow{Name: e.Name()}
		if _, err := kernel.LoadWorkflow(dir); err != nil {
			row.Error = err.Error()
		}
		rows = append(rows, row)
	}
	writeJSON(w, rows)
}

// drawing answers the workflow drawing of the workflow folder name: 404
// when Workflows holds no such folder with a workflow.json, 422 with the
// error when it does not load.
func (s Server) drawing(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	dir, ok := s.workflowFolder(name)
	if !ok {
		http.Error(w, "no workflow "+name, http.StatusNotFound)
		return
	}
	wf, err := kernel.LoadWorkflow(dir)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, Layout(wf))
}

// IsWorkflowName says whether name can be the name of a workflow of the
// list: one folder name, and no path. "", ".", "..", a name with a slash or
// a backslash, and an absolute path or a volume name are none.
func IsWorkflowName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, `/\`) &&
		!filepath.IsAbs(name) && filepath.VolumeName(name) == ""
}

// workflowFolder gives the folder of the workflow name: a folder right
// under Workflows that holds a workflow.json. A name that is not one folder
// name, such as .. or a name with a slash, names none.
func (s Server) workflowFolder(name string) (string, bool) {
	if !IsWorkflowName(name) {
		return "", false
	}
	dir := filepath.Join(s.Workflows, name)
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return "", false
	}
	if info, err := os.Stat(filepath.Join(dir, "workflow.json")); err != nil || info.IsDir() {
		return "", false
	}
	return dir, true
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v) //nolint:errcheck // the page has gone away
}
