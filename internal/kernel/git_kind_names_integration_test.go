//go:build integration

package kernel

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The integration tests of the storage kind git, slice S3 of the change
// outside-kinds: the names that a git source can hold, and the names and the
// places that do not exist. The expected ids come from the git program.

// inRepo runs git in the repository at this address, as Ada Example at a
// fixed time, and returns what it printed with the space around it cut off.
func inRepo(t *testing.T, place string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = strings.TrimPrefix(place, "file://")
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Ada Example", "GIT_AUTHOR_EMAIL=ada@example.invalid", "GIT_AUTHOR_DATE=1766400000 +0000",
		"GIT_COMMITTER_NAME=Ada Example", "GIT_COMMITTER_EMAIL=ada@example.invalid", "GIT_COMMITTER_DATE=1766400000 +0000")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// moveMain adds a commit to the branch main of the repository and returns
// its id, so toolCommit is then the head of no branch.
func moveMain(t *testing.T, place string) string {
	t.Helper()
	inRepo(t, place, "checkout", "-q", "main")
	inRepo(t, place, "commit", "-q", "--allow-empty", "-m", "Sharpen the tool.")
	id := inRepo(t, place, "rev-parse", "main")
	if id == toolCommitID {
		t.Fatalf("the branch main of the test repository did not move from %s", id)
	}
	return id
}

// gitSource is the source of this name in the repository at this address.
func gitSource(place, ref string) Source {
	return Source{Type: SourceGit, Text: "git+" + place + "@" + ref, Place: place, Ref: ref}
}

// mustResolve checks that the name at the place is the commit with this id.
func mustResolve(t *testing.T, place, ref, id string) {
	t.Helper()
	got, err := GitKind{}.Resolve(t.Context(), gitSource(place, ref))
	if err != nil {
		t.Errorf("Resolve of the name %q: %v", ref, err)
		return
	}
	if want := (Pointer{Place: place, ContentID: id, MediaType: "text/x-git-commit"}); got != want {
		t.Errorf("Resolve of the name %q is %+v, want %+v", ref, got, want)
	}
}

// mustNotResolve checks that the name at the place is refused, and returns
// the error text.
func mustNotResolve(t *testing.T, place, ref string) string {
	t.Helper()
	got, err := GitKind{}.Resolve(t.Context(), gitSource(place, ref))
	if err == nil {
		t.Fatalf("Resolve of the name %q is %+v, want an error", ref, got)
	}
	return err.Error()
}

func TestGitKindResolvesATagToItsCommit(t *testing.T) {
	// Scenario: An annotated tag gives its commit
	// Fails when: a tag is not found, or an annotated tag gives the id of the tag, or a tag of a tag gives the id of the inner tag
	place := toolRepo(t)
	inRepo(t, place, "tag", "light", "main")
	inRepo(t, place, "tag", "-a", "v1", "-m", "The first tool.", "main")
	inRepo(t, place, "tag", "-a", "stable", "-m", "The stable tool.", "v1")
	for _, tag := range []string{"v1", "stable"} {
		if id := inRepo(t, place, "rev-parse", "refs/tags/"+tag); id == toolCommitID {
			t.Fatalf("the tag %s of the test repository is no annotated tag", tag)
		}
	}
	for _, tag := range []string{"light", "v1", "stable"} {
		t.Run(tag, func(t *testing.T) { mustResolve(t, place, tag, toolCommitID) })
	}
}

func TestGitKindTakesABranchBeforeATagOfTheSameName(t *testing.T) {
	// Scenario: An annotated tag gives its commit
	// Fails when: a name that is a branch and also a tag gives the commit of the tag
	place := toolRepo(t)
	inRepo(t, place, "tag", "-a", "next", "-m", "The first tool.", "main")
	mustResolve(t, place, "next", inRepo(t, place, "rev-parse", "refs/heads/next"))
}

func TestGitKindResolvesAFullCommitID(t *testing.T) {
	// Scenario: A full commit id is taken
	// Fails when: a full id is looked up as a branch or a tag only, or only the head of a branch is taken by its id
	place := toolRepo(t)
	moved := moveMain(t, place)
	if heads := inRepo(t, place, "for-each-ref", "--points-at", toolCommitID); heads != "" {
		t.Fatalf("the commit is still the head of %s", heads)
	}
	t.Run("no head", func(t *testing.T) { mustResolve(t, place, toolCommitID, toolCommitID) })
	t.Run("the head of main", func(t *testing.T) { mustResolve(t, place, moved, moved) })
}

func TestGitKindReadsARepositoryWithSHA256IDs(t *testing.T) {
	// Scenario: A commit of a repository with SHA-256 ids is read
	// Fails when: a branch, a tag or a full id of a repository with SHA-256 ids gives no commit or an id of another length than 64, or the record is not the commit object byte for byte
	gitSettings(t, "")
	place := "file://" + t.TempDir()
	inRepo(t, place, "init", "-q", "--object-format=sha256", "-b", "main")
	inRepo(t, place, "commit", "-q", "--allow-empty", "-m", "Add the tool.")
	inRepo(t, place, "tag", "-a", "v1", "-m", "The first tool.", "main")
	id := inRepo(t, place, "rev-parse", "main")
	if len(id) != 64 {
		t.Fatalf("the id in the test repository is %q, want 64 characters", id)
	}
	inRepo(t, place, "commit", "-q", "--allow-empty", "-m", "Sharpen the tool.")
	moved := inRepo(t, place, "rev-parse", "main")

	t.Run("a branch", func(t *testing.T) { mustResolve(t, place, "main", moved) })
	t.Run("a tag", func(t *testing.T) { mustResolve(t, place, "v1", id) })
	t.Run("a full id", func(t *testing.T) { mustResolve(t, place, id, id) })
	t.Run("the record", func(t *testing.T) {
		// The tree is the empty tree of a repository with SHA-256 ids.
		const want = "tree 6ef19b41225c5369f1c104d45d8d85efa9b057b53b14b4b9b939dd74decc5321\n" +
			"author Ada Example <ada@example.invalid> 1766400000 +0000\n" +
			"committer Ada Example <ada@example.invalid> 1766400000 +0000\n" +
			"\n" +
			"Add the tool.\n"
		got, err := GitKind{}.Read(t.Context(), place, id)
		if err != nil {
			t.Fatalf("Read(%q, %s): %v", place, id, err)
		}
		if string(got) != want {
			t.Errorf("the record is %q, want %q", got, want)
		}
	})
}

func TestGitKindAfterABranchMoved(t *testing.T) {
	// Scenario: A branch that moves changes no revision
	// Fails when: a read of the first commit fails or gives the second one after main moved, or the name main still gives the first commit
	place := toolRepo(t)
	moved := moveMain(t, place)
	mustResolve(t, place, "main", moved)
	got, err := GitKind{}.Read(t.Context(), place, toolCommitID)
	if err != nil {
		t.Fatalf("Read(%q, %s): %v", place, toolCommitID, err)
	}
	if string(got) != toolCommit {
		t.Errorf("the record is %q, want %q", got, toolCommit)
	}
}

func TestGitKindRefusesAShortCommitID(t *testing.T) {
	// Scenario: A short commit id is refused
	// Fails when: the start of a commit id is taken, or the message says only that no branch has that name and not that a commit id must be given in full
	place := toolRepo(t)
	for _, tc := range []struct{ name, ref string }{
		{"seven characters", toolCommitID[:7]},
		{"one character short of a full id", toolCommitID[:39]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mustSay(t, mustNotResolve(t, place, tc.ref), "commit id", "full")
		})
	}
}

func TestGitKindTakesATagThatLooksLikeAShortCommitID(t *testing.T) {
	// Scenario: A short commit id is refused
	// Fails when: a name of seven hex digits is refused as a short commit id although a branch or a tag has that name
	place := toolRepo(t)
	short, next := toolCommitID[:7], inRepo(t, place, "rev-parse", "next")
	inRepo(t, place, "branch", "beef123", "next")
	inRepo(t, place, "tag", short, "next")
	t.Run("a branch", func(t *testing.T) { mustResolve(t, place, "beef123", next) })
	t.Run("a tag", func(t *testing.T) { mustResolve(t, place, short, next) })
}

func TestGitKindRefusesANameThatDoesNotExist(t *testing.T) {
	// Scenario: A name that does not exist is refused
	// Fails when: a name that the repository does not hold gives a commit, such as that of a branch or a tag that ends in the name or that the name matches as a pattern, or the message does not name the name and the place
	place := toolRepo(t)
	inRepo(t, place, "tag", "-a", "v1", "-m", "The first tool.", "main")
	inRepo(t, place, "tag", "old/v0", "main")
	for _, tc := range []struct{ name, ref string }{
		{"a branch", "nightly"},
		{"the end of a tag", "v0"},
		{"a pattern", "mai*"},
		{"the commit of a tag in the words of git", "v1^{}"},
		{"a full id", strings.Repeat("1", 40)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mustSay(t, mustNotResolve(t, place, tc.ref), tc.ref, place)
		})
	}
}

func TestGitKindNamesAPlaceThatIsGone(t *testing.T) {
	// Scenario: A place that is gone fails and keeps the revision
	// Fails when: a read or an add of a repository that no longer exists, or that no longer holds the commit, gives a commit, or the message does not name the place
	place := toolRepo(t)
	dir := strings.TrimPrefix(place, "file://")
	mustNameThePlace := func(t *testing.T) {
		t.Helper()
		if got, err := (GitKind{}).Read(t.Context(), place, toolCommitID); err == nil {
			t.Errorf("Read of a commit that is gone gives %q, want an error", got)
		} else {
			mustSay(t, err.Error(), place)
		}
		mustSay(t, mustNotResolve(t, place, "main"), place)
	}
	if err := os.Rename(dir, filepath.Join(t.TempDir(), "moved.git")); err != nil {
		t.Fatal(err)
	}
	t.Run("no repository", mustNameThePlace)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	inRepo(t, place, "init", "-q", "--object-format=sha1", "-b", "trunk")
	inRepo(t, place, "commit", "-q", "--allow-empty", "-m", "Start again.")
	t.Run("another repository", mustNameThePlace)
}

func TestGitKindFindsABranchInAListOfNamesOverTheLimitOfARecord(t *testing.T) {
	// Scenario: A git commit becomes a pointer
	// Fails when: the list of names has a limit of size of its own, such as the 4 MiB of a record, so that the branch main is refused or not found at a place where the names that end in refs/heads/main are more than that
	place := toolRepo(t)
	// git lists each ref whose name ends in the name that Loom asks for. A
	// file of packed refs makes them all at once. The three branches of the
	// repository stay in files of their own.
	const names = 62_000
	next := inRepo(t, place, "rev-parse", "next")
	var packed strings.Builder
	packed.WriteString("# pack-refs with: peeled fully-peeled sorted \n")
	for i := range names {
		fmt.Fprintf(&packed, "%s refs/x/%05d/refs/heads/main\n", next, i)
	}
	path := filepath.Join(strings.TrimPrefix(place, "file://"), ".git", "packed-refs")
	if err := os.WriteFile(path, []byte(packed.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if list := inRepo(t, place, "ls-remote", place, "refs/heads/main"); len(list) < 4<<20+100_000 {
		t.Fatalf("the list of names has %d bytes, want clearly more than 4 MiB", len(list))
	}
	mustResolve(t, place, "main", toolCommitID)
}

func TestGitKindLimitsTheRecordOfACommit(t *testing.T) {
	// Scenario: A manifest that is too large is refused
	// Fails when: the record of a commit has no limit, or another one than the 4 MiB that the requirement sets for the record of each pointer: a commit of 4 MiB and one byte is taken, one of exactly 4 MiB is refused or cut, or the message does not name the limit
	head, _, _ := strings.Cut(toolCommit, "\n\n")
	message := 4<<20 - len(head) - len("\n\n")
	t.Run("4 MiB", func(t *testing.T) {
		place, id := largeCommit(t, message)
		mustResolve(t, place, "main", id)
		if got, err := (GitKind{}).Read(t.Context(), place, id); err != nil || len(got) != 4<<20 {
			t.Errorf("Read gives %d bytes (%v), want %d", len(got), err, 4<<20)
		}
	})
	t.Run("one byte more", func(t *testing.T) {
		place, id := largeCommit(t, message+1)
		mustSay(t, mustNotResolve(t, place, "main"), place, "4 MiB")
		if got, err := (GitKind{}).Read(t.Context(), place, id); err == nil {
			t.Errorf("Read gives %d bytes, want an error", len(got))
		} else {
			mustSay(t, err.Error(), place, "4 MiB")
		}
	})
}
