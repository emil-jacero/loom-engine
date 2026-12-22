package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The command tests of slice S6 of the change outside-kinds for a snapshot:
// the frozen file lists a pointer with its storage kind, and the folder of a
// step holds no file for it. They use the environment of the snapshot tests.

// mustHaveStorageKind checks the field storage_kind of a revision in a
// frozen file. An empty kind means that the revision has no such field.
func mustHaveStorageKind(t *testing.T, entry map[string]any, kind string) {
	t.Helper()
	got, ok := entry["storage_kind"]
	switch {
	case kind == "" && ok:
		t.Errorf("revision %v holds the field storage_kind %#v, want no such field", entry["revision"], got)
	case kind != "" && got != kind:
		t.Errorf("revision %v holds the storage_kind %#v, want %q", entry["revision"], got, kind)
	}
}

func TestSnapshotListsAPointerWithItsStorageKind(t *testing.T) {
	// Scenario: A pointer is listed with its storage kind
	// Fails when: the frozen file of a run that bound revision 1 leaves out revision 2, a git commit, or lists it without the storage kind git, its content id, its maker or its why, or gives revision 1 a field storage_kind, also an empty one
	w := snapshotEnv(t)
	startRun(t, researchModule, skyQuestion)
	firstThenPointer(t, gitPointer())
	id := startRun(t, learnModule, "--memory", "lessons=team-lessons@1", "deep-research")
	revisions := w.frozen(t, id).revisionsOf(t, "team-lessons")
	if len(revisions) != 2 {
		t.Fatalf("the frozen file lists %d revisions of team-lessons, want 2", len(revisions))
	}
	mustBeRevision(t, revisions[0], 1, firstTeamLessonsDigest, "person", "The first lessons.")
	mustHaveStorageKind(t, revisions[0], "")
	mustBeRevision(t, revisions[1], 2, pointedCommit, "person", gitPointerWhy)
	mustHaveStorageKind(t, revisions[1], "git")
}

func TestSnapshotNamesTheStorageKindOfPointersOnly(t *testing.T) {
	// Scenario: A pointer is listed with its storage kind
	// Fails when: the frozen file lists an OCI artifact without the storage kind oci, or gives the field storage_kind to a capture or to a revision that a step of a run wrote
	s := startSite(t)
	s.put("/lessons.md", webPage{mediaType: "text/markdown", content: textInUTF8})
	w := snapshotEnv(t)
	atGate(t, researchModule, skyQuestion)
	loom(t, "artifact", "add", "team-lessons", s.URL+"/lessons.md", "-m", "The lessons of the site.")
	atGate(t, learnModule, "--memory", "lessons=team-lessons", "deep-research")
	point(t, ociPointer())
	id := startRun(t, learnModule, "--memory", "lessons=team-lessons@1", "deep-research")
	revisions := w.frozen(t, id).revisionsOf(t, "team-lessons")
	if len(revisions) != 3 {
		t.Fatalf("the frozen file lists %d revisions of team-lessons, want 3", len(revisions))
	}
	mustBeRevision(t, revisions[0], 1, digestOf(textInUTF8), "person", "The lessons of the site.")
	mustHaveStorageKind(t, revisions[0], "")
	mustHaveStorageKind(t, revisions[1], "")
	mustBeRevision(t, revisions[2], 3, pointedManifest, "person", ociPointerWhy)
	mustHaveStorageKind(t, revisions[2], "oci")
}

func TestSnapshotFolderHoldsNoFileForAPointer(t *testing.T) {
	// Scenario: A pointer has no file in the folder
	// Done when: a snapshot folder is written for an artifact with a pointer among its revisions
	// Fails when: the step is handed no folder because the content of a git commit or of an OCI artifact is missing, the folder holds a file for one of them or no file for the text or the capture beside them, or a call goes to the place of a pointer
	s := startSite(t)
	s.put("/lessons.md", webPage{mediaType: "text/markdown", content: textInUTF8})
	var calls atomic.Int32
	places := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		http.NotFound(w, r)
	}))
	t.Cleanup(places.Close)
	commit, manifest := gitPointer(), ociPointer()
	commit.Place = places.URL + "/tool.git"
	commit.Source = "git+" + places.URL + "/tool.git@main"
	manifest.Place = strings.TrimPrefix(places.URL, "http://") + "/charts/app"
	manifest.Source = "oci://" + manifest.Place + ":1.2"

	w := snapshotEnv(t)
	atGate(t, researchModule, skyQuestion)
	firstThenPointer(t, commit)
	point(t, manifest)
	loom(t, "artifact", "add", "team-lessons", s.URL+"/lessons.md", "-m", "The lessons of the site.")
	id := atGate(t, learnModule, "--memory", "lessons=team-lessons@1", "deep-research")

	folder := w.folderOf(t, learnModule, "distill", "records")
	folder.mustHoldOnly(t, "artifacts", firstTeamLessonsDigest, digestOf(textInUTF8))
	if got := folder.file(t, "artifacts/"+firstTeamLessonsDigest); got != firstTeamLessons {
		t.Errorf("the file of revision 1 holds %q, want %q", got, firstTeamLessons)
	}
	if got := folder.file(t, "artifacts/"+digestOf(textInUTF8)); got != textInUTF8 {
		t.Errorf("the file of the capture holds %q, want %q", got, textInUTF8)
	}
	if got, want := folder.file(t, "snapshot.json"), w.frozen(t, id).content; got != want {
		t.Errorf("snapshot.json of the folder is\n%s\nwant the frozen file\n%s", got, want)
	}
	var listed kernel.FrozenFile
	if err := json.Unmarshal([]byte(folder.file(t, "snapshot.json")), &listed); err != nil {
		t.Fatal(err)
	}
	if n := len(listed.Revisions["team-lessons"]); n != 4 {
		t.Errorf("snapshot.json lists %d revisions of team-lessons, want 4", n)
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("%d calls went to the places of the pointers, want none", n)
	}
}
