package main

import (
	"context"
	"io"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// serveView serves the viewer until ctx ends: loom view [--addr <host:port>].
func serveView(ctx context.Context, store *kernel.SQLite, args []string, out io.Writer) error {
	panic("not implemented")
}
