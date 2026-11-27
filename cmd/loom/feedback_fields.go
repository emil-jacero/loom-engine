package main

import (
	"errors"
	"io"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// feedbackFields is a compile-only stub of `loom feedback fields <run>`.
func feedbackFields(store *kernel.SQLite, args []string, out io.Writer) error {
	return errors.New("not implemented")
}
