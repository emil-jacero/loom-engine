//go:build integration

package main

import (
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel/testdata/ociregistry"
)

// The command test of slice S4 of the change outside-kinds that needs the
// real git program and a registry.

func TestAGitCommitAndAnOCIArtifactHaveTheMediaTypeOfTheirRecord(t *testing.T) {
	// Scenario: A pointer has the media type of its record
	// Fails when: the media type of a git commit is not text/x-git-commit, or that of an OCI artifact in the same store is not the one that the manifest has at the registry
	_, place := startApp(t, &ociregistry.Registry{})
	repo := toolRepo(t)
	loom(t, "artifact", "add", "tool", "git+"+repo+"@main", "-m", "The tool.")
	mustAddApp(t, "oci://"+place+":1.2")
	for name, want := range map[string]string{"tool": "text/x-git-commit", "app": "application/vnd.oci.image.manifest.v1+json"} {
		if got := factsOf(factsLines(t, name))["loom.media_type"]; got != want {
			t.Errorf("the media type of %s is %q, want %q", name, got, want)
		}
	}
}
