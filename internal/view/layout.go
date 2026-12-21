package view

import "github.com/emil-jacero/loom-engine/internal/kernel"

// Drawing is the layout of a workflow: its nodes and its edges (design.md,
// Interface sheet, Drawing layout).
type Drawing struct{}

// Layout lays out a loaded workflow.
func Layout(wf kernel.LoadedWorkflow) Drawing {
	panic("not implemented")
}
