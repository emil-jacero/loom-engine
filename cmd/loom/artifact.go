package main

import (
	"io"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// artifact runs the commands that read the revisions of an artifact.
func artifact(store *kernel.SQLite, artifacts kernel.Artifacts, args []string, out io.Writer) error {
	panic("not implemented")
}
