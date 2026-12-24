//go:build integration

package main

import (
	"testing"

	"github.com/emil-jacero/loom-engine/internal/enginetest"
)

// onTestEngine lets a test run real modules, on the engine of Loom that all
// integration tests share. When the test command was given LOOM_ENGINE=open,
// it stays on the engine that Dagger uses.
func onTestEngine(t *testing.T) {
	t.Helper()
	if engineOfTheTests == "open" {
		return
	}
	relayProgram = enginetest.Program(t)
	enginetest.Share(t)
	t.Setenv("LOOM_ENGINE", "closed")
	t.Setenv("LOOM_ENGINE_NAME", enginetest.Name())
}
