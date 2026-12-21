// Package view is the viewer of loom view: the fold of a run's journal into
// the view document, and the HTTP server of the page.
package view

import "github.com/emil-jacero/loom-engine/internal/kernel"

// Doc is the view document of one run.
type Doc struct{}

// Fold folds a run and its journal entries, in journal order, into the view
// document.
func Fold(run kernel.Run, entries []kernel.Entry) Doc { panic("not implemented") }
