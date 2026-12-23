package main

import (
	"fmt"
	"io"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// innerLines prints where a run stands among the runs inside other runs: one
// line for the run that it is inside of, and one for each inner run of its
// own, with the gate that waits there.
func innerLines(store *kernel.SQLite, run string, out io.Writer) error {
	parents, err := store.Parents()
	if err != nil {
		return err
	}
	if p, ok := parents[run]; ok {
		fmt.Fprintf(out, "inside    %s, step %s\n", p.Run, p.Step)
	}
	runs, err := store.InnerRuns(run)
	if err != nil {
		return err
	}
	for _, r := range runs {
		if r.Run == "" {
			fmt.Fprintf(out, "inner     %s %d: not started yet\n", r.Step, r.Item)
			continue
		}
		fmt.Fprintf(out, "inner     %s %d: %s, %s at %s\n", r.Step, r.Item, r.Run, r.Status, r.State)
	}
	return nil
}
