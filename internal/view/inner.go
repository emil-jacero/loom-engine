package view

import (
	"fmt"
	"slices"
	"strings"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// InnerRun is an inner run in the view document of its outer run, in the
// visit that started it. Run is empty while it waits for its start. Status and
// State are those that the run has now, so a replay leaves them out.
type InnerRun struct {
	Item   int    `json:"item"`
	About  string `json:"about,omitempty"` // the start of the text of its item
	Run    string `json:"run,omitempty"`
	Status string `json:"status,omitempty"`
	State  string `json:"state,omitempty"`
}

// neverStarted is the status of an item whose outer run ended before its
// start.
const neverStarted = "never started"

// withInner puts the inner runs of the store into the visits of the document
// of the whole run, also those that wait for their start.
func (s Server) withInner(d *Doc, run kernel.Run) {
	visits := map[string]int{}
	for i := range d.Steps {
		step := &d.Steps[i]
		visits[step.ID]++
		if step.Kind != kernel.KindWorkflow {
			continue
		}
		step.Inner = nil
		for _, r := range s.innerRuns(run) {
			if r.Step == step.ID && r.Visit == visits[step.ID] {
				of, _ := run.Topology.Step(r.Step)
				in := InnerRun{Item: r.Item, About: r.About(of), Run: r.Run, Status: string(r.Status), State: r.State}
				if r.Run == "" && run.Status.Final() {
					in.Status = neverStarted
				}
				step.Inner = append(step.Inner, in)
			}
		}
	}
}

// withInnerItems adds the text of its item to each inner run of a replay.
func (s Server) withInnerItems(d *Doc, run kernel.Run) {
	about := map[string]string{}
	for _, r := range s.innerRuns(run) {
		of, _ := run.Topology.Step(r.Step)
		about[r.Run] = r.About(of)
	}
	for i := range d.Steps {
		for j := range d.Steps[i].Inner {
			d.Steps[i].Inner[j].About = about[d.Steps[i].Inner[j].Run]
		}
	}
}

// innerRuns returns the inner runs of a run, and none without a read for a
// run whose workflow has no workflow step.
func (s Server) innerRuns(run kernel.Run) []kernel.InnerRun {
	if !slices.ContainsFunc(run.Topology.Steps, func(s kernel.Step) bool { return s.Kind == kernel.KindWorkflow }) {
		return nil
	}
	runs, err := s.Store.InnerRuns(run.ID)
	if err != nil {
		return nil // the document then shows those that its journal names
	}
	return runs
}

// innerState says where the inner runs of a run stand. The stream compares
// it, because an inner run moves without an entry in the outer journal. open
// is whether one of them has started and not ended.
func (s Server) innerState(run kernel.Run) (state string, open bool) {
	var b strings.Builder
	for _, r := range s.innerRuns(run) {
		fmt.Fprintf(&b, "%s %s %s\n", r.Run, r.Status, r.State)
		open = open || r.Run != "" && !r.Status.Final()
	}
	return b.String(), open
}
