package view

import (
	"net/http"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// Gate is a gate that waits, as GET /api/gates lists it.
type Gate struct {
	Run      string `json:"run"`
	Workflow string `json:"workflow"`
	Step     string `json:"step"`
	Kind     string `json:"kind"` // choice, review or form
	Title    string `json:"title"`
	Text     string `json:"text"`
	// Answers are the answers that the gate takes, and Fields the fields of
	// a form.
	Answers []string                `json:"answers"`
	Fields  map[string]kernel.Field `json:"fields,omitempty"`
	About   []About                 `json:"about"` // what a review shows
	Opened  string                  `json:"opened"`
}

// About names one revision by the address of its artifact.
type About struct {
	Address  string `json:"address"`
	Revision int    `json:"revision"`
}

// gates answers the gates that wait, over all runs, the one that has waited
// longest first: GET /api/gates.
func (s Server) gates(w http.ResponseWriter, r *http.Request) {
	waiting, err := s.Store.WaitingGates()
	if err != nil {
		refuse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	gates := make([]Gate, 0, len(waiting))
	for _, g := range waiting {
		about := make([]About, 0, len(g.About))
		for _, a := range g.About {
			about = append(about, About{kernel.Address(a.Artifact), a.Revision})
		}
		gates = append(gates, Gate{
			Run: g.Run, Workflow: g.Workflow, Step: g.Step.ID, Kind: g.Step.GateKindOf(), Title: g.Title, Text: g.Text,
			Answers: g.Step.Answers, Fields: g.Step.Fields, About: about, Opened: g.Opened,
		})
	}
	writeJSON(w, map[string]any{"gates": gates})
}
