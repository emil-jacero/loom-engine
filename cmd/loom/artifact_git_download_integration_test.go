//go:build integration

package main

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The command test for the size of a download by git. It gives the storage
// kind git a small limit, so that no test downloads 100 MiB.

func TestArtifactAddRefusesAGitDownloadThatIsTooLarge(t *testing.T) {
	// Scenario: A download of git that is too large is stopped
	// Fails when: an add of a commit whose files are larger than the limit, from a server that sends them all, adds a revision, its message does not name the place and the limit, or a file of the download stays
	projectEnv(t)
	place := toolRepo(t)
	content := make([]byte, 2<<20)
	rand.NewChaCha8([32]byte{1}).Read(content) // The same at each run, and it does not compress.
	if err := os.WriteFile(filepath.Join(strings.TrimPrefix(place, "file://"), "large.bin"), content, 0o644); err != nil {
		t.Fatal(err)
	}
	inRepo(t, place, "checkout", "-q", "-b", "large")
	inRepo(t, place, "add", "large.bin")
	inRepo(t, place, "commit", "-q", "-m", "Add a large file.")
	was := storageKinds[kernel.StorageGit]
	t.Cleanup(func() { storageKinds[kernel.StorageGit] = was })
	storageKinds[kernel.StorageGit] = kernel.GitKind{MaxDownload: 1 << 20}
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)

	mustContain(t, "the message", sourceRefused(t, "git+"+place+"@large"), place, "1 MiB")

	left, err := os.ReadDir(temp)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 {
		t.Errorf("the folder for temporary files holds %v, want nothing", left)
	}
}
