//go:build integration

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The command tests of slice S1 of the change outside-kinds for a git
// commit. Each test runs the command entry with a real store in a temporary
// LOOM_HOME, and the real git program on a repository in a temporary folder.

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

// addTool adds the commit of the branch main of a new test repository as the
// artifact tool. It returns the address of the repository and what the add
// printed.
func addTool(t *testing.T) (place, printed string) {
	t.Helper()
	projectEnv(t)
	place = toolRepo(t)
	return place, loom(t, "artifact", "add", "tool", "git+"+place+"@main", "-m", "The tool.")
}

// artifactFiles returns the names of the files in the folder of the
// artifacts. A folder that does not exist holds none.
func artifactFiles(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(os.Getenv("LOOM_HOME"), "artifacts"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestArtifactAddOfAGitCommitPrintsThePointer(t *testing.T) {
	// Scenario: A git commit becomes a pointer
	// Fails when: the add of a git source prints anything other than one line with the address and the number, the word git and the full id of the commit that main names
	_, printed := addTool(t)
	if want := "loom:tool@1 git " + toolCommitID + "\n"; printed != want {
		t.Errorf("loom artifact add printed %q, want %q", printed, want)
	}
}

func TestArtifactShowOfAGitCommitPrintsTheCommitObject(t *testing.T) {
	// Scenario: Show prints the commit
	// Fails when: loom artifact show, with or without the number, prints anything other than the commit object byte for byte
	addTool(t)
	for _, arg := range []string{"tool", "loom:tool@1"} {
		if got := loom(t, "artifact", "show", arg); got != toolCommit {
			t.Errorf("loom artifact show %s printed %q, want %q", arg, got, toolCommit)
		}
	}
}

func TestArtifactListOfAGitCommitShowsItsIDAsTheDigest(t *testing.T) {
	// Scenario: A pointer holds the content id as its digest
	// Fails when: loom artifact list shows another number than 1, another digest than the id of the commit, another maker than person or another why
	addTool(t)
	lines := strings.Split(strings.TrimRight(loom(t, "artifact", "list", "tool"), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("loom artifact list tool printed %d lines, want a header and 1 revision: %q", len(lines), lines)
	}
	fields := strings.Fields(lines[1])
	if len(fields) < 4 {
		t.Fatalf("the line of the revision is %q, want a number, a time, a maker, a digest and a why", lines[1])
	}
	// The time, the second field, is no part of the scenario.
	got := []string{fields[0], fields[2], fields[3], strings.Join(fields[4:], " ")}
	if want := []string{"1", "person", toolCommitID, "The tool."}; !slices.Equal(got, want) {
		t.Errorf("the revision has the number, the maker, the digest and the why %q, want %q", got, want)
	}
}

func TestArtifactFactsOfAGitCommitShowsItsPlaceAndItsSource(t *testing.T) {
	// Scenario: A pointer shows its place and its source
	// Fails when: loom artifact facts lacks loom.storage_kind, loom.digest, loom.place or loom.source, keeps git+ or the branch in the place, or leaves the branch out of the source
	place, _ := addTool(t)
	facts := factsOf(factsLines(t, "tool"))
	for name, want := range map[string]string{
		"loom.storage_kind": "git",
		"loom.digest":       toolCommitID,
		"loom.place":        place,
		"loom.source":       "git+" + place + "@main",
	} {
		if got := facts[name]; got != want {
			t.Errorf("the fact %s is %q, want %q", name, got, want)
		}
	}
}

func TestAGitCommitAddsNoFileToTheFolderOfTheArtifacts(t *testing.T) {
	// Scenario: The store holds no content of a pointer
	// Fails when: an add or a show of a git commit writes a file, such as the commit object, into the folder of the artifacts
	projectEnv(t)
	place := toolRepo(t)
	loom(t, "artifact", "add", "notes", notesFile(t), "-m", addedNotesWhy)
	before := artifactFiles(t)
	if len(before) != 1 {
		t.Fatalf("the folder of the artifacts holds %v, want the one local file", before)
	}
	loom(t, "artifact", "add", "tool", "git+"+place+"@main", "-m", "The tool.")
	if after := artifactFiles(t); !slices.Equal(after, before) {
		t.Errorf("after the add the folder of the artifacts holds %v, want %v", after, before)
	}
	loom(t, "artifact", "show", "tool")
	if after := artifactFiles(t); !slices.Equal(after, before) {
		t.Errorf("after the show the folder of the artifacts holds %v, want %v", after, before)
	}
}
