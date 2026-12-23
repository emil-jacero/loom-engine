//go:build integration

package kernel

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The integration tests of the storage kind git, slice S1 of the change
// outside-kinds. They run the real git program on a repository in a
// temporary folder, which stands in for the host.

// toolCommitID and toolCommit are the commit of the branch main in the
// repository that toolRepo makes. Its author, its time and its content are
// fixed, so its id is too. The message ends with an empty line, which a read
// must keep. The id is the SHA-1 of "commit 196", a zero byte and toolCommit.
const (
	toolCommitID = "cccf648a9383a8891efd83dc2e51e6ab7415ee17"
	toolCommit   = "tree 89c965694b220b9217875c5d43f94329cfc1682c\n" +
		"author Ada Example <ada@example.invalid> 1766400000 +0000\n" +
		"committer Ada Example <ada@example.invalid> 1766400000 +0000\n" +
		"\n" +
		"Add the tool.\n\nIt cuts wood.\n\n"
)

// toolRepo makes a git repository in a temporary folder and returns its
// address. The branch main holds toolCommit. The branches fix/main and next
// hold a later commit, and next is checked out, so neither HEAD nor another
// branch that ends in main names toolCommit.
func toolRepo(t *testing.T) string {
	t.Helper()
	// No setting of the person or of a hook reaches git in these tests.
	for _, name := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE"} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := filepath.Join(t.TempDir(), "tool.git")
	git := func(stdin string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Stdin = strings.NewReader(stdin)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Ada Example", "GIT_AUTHOR_EMAIL=ada@example.invalid", "GIT_AUTHOR_DATE=1766400000 +0000",
			"GIT_COMMITTER_NAME=Ada Example", "GIT_COMMITTER_EMAIL=ada@example.invalid", "GIT_COMMITTER_DATE=1766400000 +0000")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "tool.txt"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	git("", "init", "-q", "--object-format=sha1", "-b", "main")
	write("The tool.\n")
	git("", "add", "tool.txt")
	git("Add the tool.\n\nIt cuts wood.\n\n", "commit", "-q", "--cleanup=verbatim", "-F", "-")
	git("", "checkout", "-q", "-b", "next")
	write("Another tool.\n")
	git("", "commit", "-q", "-a", "-m", "Change the tool.")
	git("", "branch", "fix/main")
	head := exec.Command("git", "rev-parse", "main")
	head.Dir = dir
	if out, err := head.Output(); err != nil || strings.TrimSpace(string(out)) != toolCommitID {
		t.Fatalf("the branch main of the test repository is %q (%v), want %s", out, err, toolCommitID)
	}
	return "file://" + dir
}

func TestGitKindResolvesABranchToItsCommit(t *testing.T) {
	// Scenario: A git commit becomes a pointer
	// Fails when: the branch main of a repository gives another commit, such as that of HEAD or of the branch fix/main, or the pointer has another place or media type
	place := toolRepo(t)
	src := Source{Type: SourceGit, Text: "git+" + place + "@main", Place: place, Ref: "main"}

	got, err := GitKind{}.Resolve(t.Context(), src)

	if err != nil {
		t.Fatalf("Resolve(%q): %v", src.Text, err)
	}
	want := Pointer{Place: place, ContentID: toolCommitID, MediaType: "text/x-git-commit"}
	if got != want {
		t.Errorf("Resolve(%q) is %+v, want %+v", src.Text, got, want)
	}
}

func TestGitKindReadsTheCommitObject(t *testing.T) {
	// Scenario: Show prints the commit
	// Fails when: the record of a commit is not the commit object byte for byte, such as one with no tree line or with the empty line at its end cut off
	place := toolRepo(t)

	got, err := GitKind{}.Read(t.Context(), place, toolCommitID)

	if err != nil {
		t.Fatalf("Read(%q, %s): %v", place, toolCommitID, err)
	}
	if string(got) != toolCommit {
		t.Errorf("the record is %q, want %q", got, toolCommit)
	}
}

func TestGitKindLeavesNoContentBehind(t *testing.T) {
	// Scenario: The store holds no content of a pointer
	// Fails when: Resolve or Read leaves a file of what it fetched in the folder for temporary files
	place := toolRepo(t)
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)

	if _, err := (GitKind{}).Resolve(t.Context(), Source{Type: SourceGit, Text: "git+" + place + "@main", Place: place, Ref: "main"}); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if _, err := (GitKind{}).Read(t.Context(), place, toolCommitID); err != nil {
		t.Fatalf("Read: %v", err)
	}

	left, err := os.ReadDir(temp)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 {
		t.Errorf("the folder for temporary files holds %v, want nothing", left)
	}
}
