package main

import (
	"fmt"
	"io"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// printQuestion prints the title and the text of the gate at which a run
// waits, when its workflow says what the gate asks.
func printQuestion(store *kernel.SQLite, run string, gate kernel.Step, out io.Writer) error {
	if gate.Title == "" && gate.Text == "" && gate.Asks == nil {
		return nil
	}
	waiting, err := store.WaitingGates()
	if err != nil {
		return err
	}
	for _, g := range waiting {
		if g.Run == run {
			fmt.Fprintf(out, "title     %s\ntext      %s\n", g.Title, g.Text)
		}
	}
	return nil
}
