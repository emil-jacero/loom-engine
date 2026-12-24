package main

import (
	"fmt"
	"os"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// grantMemory returns what reads a memory for the grants of a workflow, from
// the revisions that a start bound. The revision has to be one that a person
// made: a grant says what a step may reach, and no step and no program
// chooses that.
func grantMemory(store *kernel.SQLite, artifacts kernel.Artifacts, bound map[string]kernel.BoundMemory) func(string) (string, error) {
	return func(memory string) (string, error) {
		m, ok := bound[memory]
		if !ok || m.Empty() {
			return "", fmt.Errorf("they read the memory %s, which is bound to nothing: give --memory %s=<name>", memory, memory)
		}
		revs, err := store.Revisions(m.Artifact)
		if err != nil {
			return "", err
		}
		if m.Revision < 1 || m.Revision > len(revs) || revs[m.Revision-1].Maker != kernel.MakerPerson {
			return "", fmt.Errorf("they read the memory %s, and no person made %s@%d: look at it and add it yourself with loom artifact add", memory, m.Artifact, m.Revision)
		}
		content, err := os.ReadFile(artifacts.Path(m.Digest))
		if err != nil {
			return "", fmt.Errorf("memory %s: the project artifact %s@%d: %w", memory, m.Artifact, m.Revision, err)
		}
		return string(content), nil
	}
}
