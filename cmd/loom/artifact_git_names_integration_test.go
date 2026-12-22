//go:build integration

package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The command tests of slice S3 of the change outside-kinds that need the
// real git program: the names of a git source, a branch that moves, an add
// that changes nothing, and the refusals that need a repository.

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

// mustAddTool adds the name at the place as the artifact tool, and checks
// that it prints the pointer with this address and number and this id.
func mustAddTool(t *testing.T, place, ref, address, id string, options ...string) {
	t.Helper()
	args := append([]string{"artifact", "add", "tool", "git+" + place + "@" + ref, "-m", "The tool."}, options...)
	if got, want := loom(t, args...), address+" git "+id+"\n"; got != want {
		t.Errorf("the add of %s printed %q, want %q", ref, got, want)
	}
}

// toolRevisions returns the lines of the revisions of the artifact tool.
func toolRevisions(t *testing.T) []string {
	t.Helper()
	return strings.Split(strings.TrimRight(loom(t, "artifact", "list", "tool"), "\n"), "\n")[1:]
}

func TestShowOfAPointerStaysWhenItsBranchMoves(t *testing.T) {
	// Scenario: A branch that moves changes no revision
	// Fails when: loom artifact show tool@1 prints another commit than the first one after main got another commit
	place, _ := addTool(t)
	moveMain(t, place)
	if got := loom(t, "artifact", "show", "tool@1"); got != toolCommit {
		t.Errorf("loom artifact show tool@1 printed %q, want %q", got, toolCommit)
	}
}

func TestASecondAddOfABranchThatMovedIsRevision2(t *testing.T) {
	// Scenario: A second add of a branch that moved is revision 2
	// Fails when: the second add of the same source says that nothing changed, or its revision is not number 2 or has not the id of the second commit
	place, _ := addTool(t)
	moved := moveMain(t, place)
	mustAddTool(t, place, "main", "loom:tool@2", moved)
	if got := factsOf(factsLines(t, "tool@2"))["loom.digest"]; got != moved {
		t.Errorf("the digest of revision 2 is %q, want %q", got, moved)
	}
	if got := factsOf(factsLines(t, "tool@1"))["loom.digest"]; got != toolCommitID {
		t.Errorf("the digest of revision 1 is %q, want %q", got, toolCommitID)
	}
}

func TestASecondAddOfTheSameGitCommitChangesNothing(t *testing.T) {
	// Scenario: The same source with the same content changes nothing
	// Fails when: the second add of the same source, with the same facts and another why, fails, does not say that nothing changed, or adds a revision
	projectEnv(t)
	place := toolRepo(t)
	mustAddTool(t, place, "main", "loom:tool@1", toolCommitID, "--fact", "use=wood")
	got := loom(t, "artifact", "add", "tool", "git+"+place+"@main", "-m", "The tool, again.", "--fact", "use=wood")
	mustContain(t, "the output of the second add", got, "nothing changed")
	if lines := toolRevisions(t); len(lines) != 1 {
		t.Errorf("the artifact has %d revisions, want 1: %q", len(lines), lines)
	}
}

func TestAnAddOfTheSameGitCommitWithADifferenceIsANewRevision(t *testing.T) {
	// Scenario: The same source with the same content changes nothing
	// Fails when: an add of the same commit says that nothing changed although a fact or the place differs from that of the newest revision
	place, _ := addTool(t)
	mustAddTool(t, place, "main", "loom:tool@2", toolCommitID, "--fact", "use=wood")
	copied := "file://" + t.TempDir()
	inRepo(t, copied, "clone", "-q", "--bare", place, ".")
	mustAddTool(t, copied, "main", "loom:tool@3", toolCommitID, "--fact", "use=wood")
}

func TestTheSameGitCommitByATagIsANewRevision(t *testing.T) {
	// Scenario: The same commit by another name is a new revision
	// Fails when: the add of the same commit by the tag v1 fails, says that nothing changed or gets another digest, the source of revision 2 does not name v1, or a third add by main is compared with an older revision than the newest
	place, _ := addTool(t)
	inRepo(t, place, "tag", "-a", "v1", "-m", "The first tool.", "main")
	mustAddTool(t, place, "v1", "loom:tool@2", toolCommitID)
	for address, source := range map[string]string{"tool@1": "git+" + place + "@main", "tool@2": "git+" + place + "@v1"} {
		facts := factsOf(factsLines(t, address))
		if facts["loom.digest"] != toolCommitID || facts["loom.source"] != source {
			t.Errorf("%s has the digest %q and the source %q, want %q and %q", address, facts["loom.digest"], facts["loom.source"], toolCommitID, source)
		}
	}
	mustAddTool(t, place, "main", "loom:tool@3", toolCommitID)
}

func TestArtifactAddTakesAFullCommitID(t *testing.T) {
	// Scenario: A full commit id is taken
	// Fails when: the add of a commit by its full id fails or gets another id, after main moved so that the commit is no head of a branch
	projectEnv(t)
	place := toolRepo(t)
	moveMain(t, place)
	mustAddTool(t, place, toolCommitID, "loom:tool@1", toolCommitID)
}

func TestArtifactAddAndShowOfACommitWithASHA256ID(t *testing.T) {
	// Scenario: A commit of a repository with SHA-256 ids is read
	// Fails when: the add prints an id of another length than 64 or another commit, or the show prints anything other than the commit object
	projectEnv(t)
	toolRepo(t) // It keeps the settings of the person away from git.
	place := "file://" + t.TempDir()
	inRepo(t, place, "init", "-q", "--object-format=sha256", "-b", "main")
	inRepo(t, place, "commit", "-q", "--allow-empty", "-m", "Add the tool.")
	id := inRepo(t, place, "rev-parse", "main")
	if len(id) != 64 {
		t.Fatalf("the id in the test repository is %q, want 64 characters", id)
	}
	mustAddTool(t, place, "main", "loom:tool@1", id)
	// The tree is the empty tree of a repository with SHA-256 ids.
	const want = "tree 6ef19b41225c5369f1c104d45d8d85efa9b057b53b14b4b9b939dd74decc5321\n" +
		"author Ada Example <ada@example.invalid> 1766400000 +0000\n" +
		"committer Ada Example <ada@example.invalid> 1766400000 +0000\n" +
		"\n" +
		"Add the tool.\n"
	if got := loom(t, "artifact", "show", "tool"); got != want {
		t.Errorf("loom artifact show tool printed %q, want %q", got, want)
	}
}

func TestShowOfAPointerWhosePlaceIsGoneFailsAndKeepsTheRevision(t *testing.T) {
	// Scenario: A place that is gone fails and keeps the revision
	// Fails when: loom artifact show of a commit whose repository no longer exists prints something or does not name the place, or loom artifact facts no longer prints the revision
	place, _ := addTool(t)
	if err := os.RemoveAll(strings.TrimPrefix(place, "file://")); err != nil {
		t.Fatal(err)
	}
	printed, refusal := loomRefused(t, "artifact", "show", "tool")
	if printed != "" {
		t.Errorf("the refused show printed %q, want nothing", printed)
	}
	mustContain(t, "the message", refusal, place)
	lines := factsLines(t, "tool")
	if facts := factsOf(lines); lines[1] != (factLine{"revision", "1"}) || facts["loom.digest"] != toolCommitID || facts["loom.place"] != place {
		t.Errorf("loom artifact facts tool prints %v, want revision 1 with the digest %s and the place %s", lines, toolCommitID, place)
	}
}

func TestOnlyTheShowOfAPointerNeedsGit(t *testing.T) {
	// Scenario: A commit without git is refused
	// Fails when: loom artifact show of a git commit with no git program on the path does not say that git is missing, or loom artifact facts or list fails without git
	addTool(t)
	t.Setenv("PATH", t.TempDir())
	printed, refusal := loomRefused(t, "artifact", "show", "tool")
	if printed != "" {
		t.Errorf("the refused show printed %q, want nothing", printed)
	}
	mustContain(t, "the message", refusal, "git is missing")
	if got := factsOf(factsLines(t, "tool"))["loom.digest"]; got != toolCommitID {
		t.Errorf("without git the digest is %q, want %q", got, toolCommitID)
	}
	if lines := toolRevisions(t); len(lines) != 1 {
		t.Errorf("without git the list shows %d revisions, want 1: %q", len(lines), lines)
	}
}

func TestArtifactAddRefusesANameThatTheRepositoryDoesNotHold(t *testing.T) {
	// Scenario: A name that does not exist is refused
	// Fails when: an add by a branch that the repository does not have adds a revision, or its message does not name the branch and the place
	projectEnv(t)
	place := toolRepo(t)
	mustContain(t, "the message", sourceRefused(t, "git+"+place+"@nightly"), "nightly", place)
}

func TestArtifactAddRefusesAShortCommitID(t *testing.T) {
	// Scenario: A short commit id is refused
	// Fails when: an add by the first seven characters of a commit id adds a revision, or its message does not say that a commit id must be given in full
	projectEnv(t)
	place := toolRepo(t)
	mustContain(t, "the message", sourceRefused(t, "git+"+place+"@"+toolCommitID[:7]), "commit id", "full")
}

func TestArtifactAddRefusesAMediaTypeForAGitCommit(t *testing.T) {
	// Scenario: A media type for a pointer is refused
	// Fails when: an add of a git commit with --media-type adds a revision, also with the media type that the commit has, or its message does not say that a pointer has the media type of its record
	for _, mediaType := range []string{"text/plain", "text/x-git-commit"} {
		t.Run(mediaType, func(t *testing.T) {
			projectEnv(t)
			place := toolRepo(t)
			refusal := sourceRefused(t, "git+"+place+"@main", "--media-type", mediaType)
			mustContain(t, "the message", refusal, "pointer", "media type", "record")
		})
	}
}
