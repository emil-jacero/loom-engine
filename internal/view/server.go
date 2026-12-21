package view

import (
	"net/http"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// Server serves the page and its HTTP API from the store and the workflow
// folders.
type Server struct {
	Store     *kernel.SQLite
	Workflows string // the folder of LOOM_WORKFLOWS
}

// Handler returns the handler of the page and its API.
func (s Server) Handler() http.Handler { panic("not implemented") }
