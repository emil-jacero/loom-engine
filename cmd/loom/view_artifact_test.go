package main

import (
	"io"
	"net/http"
	"testing"
)

// The test of the artifact route of loom view (gate-link, slice S3;
// design.md, Interface sheet, Viewer server): loom view runs as the binary
// would, on a temp LOOM_HOME where loom serve ran the step that delivered
// the artifact, so the viewer reads the artifact where loom serve stored it.

// getArtifact sends GET /api/runs/<id>/artifacts/<name> to loom view on its
// default address, and returns the status, the type and the body.
func getArtifact(t *testing.T, id, name string) (int, string, string) {
	t.Helper()
	resp, err := http.Get(viewDefaultURL + "api/runs/" + id + "/artifacts/" + name)
	if err != nil {
		t.Fatalf("GET the artifact %s of %s: %v", name, id, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), string(raw)
}

func TestViewServesTheArtifactThatLoomServeStoredForTheRun(t *testing.T) {
	// Scenario: The artifact of a gate is shown
	// Fails when: loom view, on the LOOM_HOME where loom serve ran the step write that delivered report.md and notes.md, does not answer GET report.md of the run that waits at the review gate review with 200, the type text/plain; charset=utf-8 and the content that write returned, as when the viewer reads the artifacts from another folder than loom serve stores them in
	w := newPageWorld(t, pageGate, posts())
	startView(t)
	status, typ, body := getArtifact(t, w.run, "report.md")
	if status != http.StatusOK {
		t.Fatalf("GET report.md: status %d, want 200: %s", status, body)
	}
	if typ != "text/plain; charset=utf-8" {
		t.Errorf("GET report.md: the type %q, want text/plain; charset=utf-8", typ)
	}
	if body != reportText {
		t.Errorf("GET report.md gives\n%q\nwant\n%q", body, reportText)
	}
}
