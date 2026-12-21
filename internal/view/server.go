package view

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"slices"
	"strconv"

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
	// or whose Origin is not the page's own, http://<Addr>, with 403.
	Addr string
	// Token, when it is not empty, is the token that every request carries
	// in ?token= or in the cookie loom_view; a request with neither gets
	// 401. A request with the right ?token= gets the cookie, HttpOnly and
	// SameSite=Strict, so later requests need no token.
	Token string
}

// viewCookie is the name of the cookie that holds the token.
const viewCookie = "loom_view"

// RunRow is one run of the run list.
type RunRow struct {
	ID       string `json:"id"`
	Workflow string `json:"workflow"`
	Status   string `json:"status"`
	State    string `json:"state"`
	Started  string `json:"started"` // RFC 3339: when the run was created
	Updated  string `json:"updated"` // RFC 3339: when its runs row last changed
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
	mux.HandleFunc("GET /api/runs/{id}/stream", s.stream)
	mux.HandleFunc("GET /api/bodies/{digest}", s.body)
	return s.guard(mux)
}

// guard wraps next with the checks of every request, before any route: on
// a loopback Addr the Host and the Origin, and with a Token the token or
// its cookie.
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
		if s.Token != "" {
			switch {
			case s.isToken(r.URL.Query().Get("token")):
				http.SetCookie(w, &http.Cookie{
					Name:     viewCookie,
					Value:    s.Token,
					Path:     "/",
					HttpOnly: true,
					SameSite: http.SameSiteStrictMode,
				})
			case s.hasCookie(r):
			default:
				http.Error(w, "unauthorized: open the URL with the token that loom view printed", http.StatusUnauthorized)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// isToken reports whether v is the token, in constant time.
func (s Server) isToken(v string) bool {
	return v != "" && subtle.ConstantTimeCompare([]byte(v), []byte(s.Token)) == 1
}

// hasCookie reports whether r carries the cookie that the token set.
func (s Server) hasCookie(r *http.Request) bool {
	c, err := r.Cookie(viewCookie)
	return err == nil && s.isToken(c.Value)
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
// the store created the runs. It reads the store on each request, so a run
// started since the last read is in the next.
func (s Server) runs(w http.ResponseWriter, r *http.Request) {
	runs, err := s.Store.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	rows := make([]RunRow, 0, len(runs))
	for _, run := range slices.Backward(runs) {
		rows = append(rows, RunRow{
			ID: run.ID, Workflow: run.Workflow, Status: string(run.Status), State: run.State,
			Started: run.Created, Updated: run.Updated,
		})
	}
	writeJSON(w, rows)
}

// runDoc answers the view document of one run. With ?at=<seq> it answers
// the document as it stood after that entry of the run: 400 when the value
// is not a whole number, and 404 when no entry of the run has that seq.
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
		entries = entries[:n+1]
	}
	writeJSON(w, Fold(run, entries))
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

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v) //nolint:errcheck // the page has gone away
}
