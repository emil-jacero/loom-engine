package main

import (
	"fmt"
	"io"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// gateLines prints the gates that the start of the run switched off.
func gateLines(t kernel.Topology, out io.Writer) {
	for _, name := range t.GatesOff() {
		fmt.Fprintf(out, "gate off  %s\n", name)
	}
}

// innerLines prints where a run stands among the runs inside other runs: one
// line for the run that it is inside of, and one for each inner run of its
// own, with the gate that waits there.
func innerLines(store *kernel.SQLite, run kernel.Run, entries []kernel.Entry, out io.Writer) error {
	if p := kernel.ReadParent(entries); p != nil {
		fmt.Fprintf(out, "inside    %s, step %s\n", p.Run, p.Step)
	}
	runs, err := store.InnerRuns(run.ID)
	if err != nil {
		return err
	}
	for _, r := range runs {
		step, _ := run.Topology.Step(r.Step)
		which := fmt.Sprintf("%s %d", r.Step, r.Item)
		if about := r.About(step); about != "" {
			which += " (" + about + ")"
		}
		if r.Visit > 1 {
			which += fmt.Sprintf(", visit %d", r.Visit)
		}
		if r.Run == "" {
			when := "not started yet"
			if run.Status.Final() {
				when = "never started"
			}
			fmt.Fprintf(out, "inner     %s: %s\n", which, when)
			continue
		}
		fmt.Fprintf(out, "inner     %s: %s, %s at %s\n", which, r.Run, r.Status, r.State)
	}
	return nil
}
