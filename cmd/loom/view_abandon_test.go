package main

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// The tests of the Abandon that loom view gives the viewer (run-actions,
// slice S1; design.md, Interface sheet, Viewer server: the abandon function
// of cmd/loom/view.go on a real store). Each runs loom view as the binary
// would, sends POST /api/runs/{id}/abandon as the page does, and reads the
// run from the store of LOOM_HOME.

// postAbandon sends POST /api/runs/<id>/abandon with body to loom view on
// its default address, as its page does, and returns the status and the
// body of the answer.
func postAbandon(t *testing.T, id, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, viewDefaultURL+"api/runs/"+id+"/abandon", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", viewOrigin)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /api/runs/%s/abandon: %v", id, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

// mustAbandonByView sends the abandon and checks that it is answered with
// 200 and {"status": "abandoned"}.
func mustAbandonByView(t *testing.T, id, body string) {
	t.Helper()
	status, raw := postAbandon(t, id, body)
	if status != http.StatusOK {
		t.Fatalf("POST /api/runs/%s/abandon %s: status %d, want 200: %s", id, body, status, raw)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(raw), &got); err != nil || !reflect.DeepEqual(got, map[string]any{"status": "abandoned"}) {
		t.Fatalf("the answer to the abandon is %s, want {\"status\": \"abandoned\"}", raw)
	}
}

func TestViewAbandonsAWaitingRunWithTheViewerAndTheReason(t *testing.T) {
	// Scenario: A waiting run is abandoned from the viewer
	// Fails when: the Abandon that loom view gives the viewer does not end a waiting run as abandoned, or its loom.run.end entry names another who asked than viewer, or not the reason wrong memory
	id := waitingStubRun(t)
	startView(t)
	mustAbandonByView(t, id, `{"reason": "wrong memory"}`)
	if got := recorded(t, id).Status; got != "abandoned" {
		t.Errorf("the run is %s, want abandoned", got)
	}
	want := map[string]any{"status": "abandoned", "by": "viewer", "reason": "wrong memory"}
	if got := oneEndAttrs(t, id); !reflect.DeepEqual(got, want) {
		t.Errorf("the end entry has the attrs %v, want %v", got, want)
	}
}

func TestViewAbandonsAReadyRunWithOneEndThatNamesTheViewer(t *testing.T) {
	// Scenario: A waiting run is abandoned from the viewer
	// Done when: POST /api/runs/{id}/abandon on a ready run ends the run as abandoned with one loom.run.end entry that names who asked
	// Fails when: an abandon with the body {} of a ready run through loom view does not end it as abandoned, writes no loom.run.end or more than one, or one that holds a reason or another who asked than viewer
	stubEnv(t)
	id := startRun(t, "stub", "why is the sky blue?")
	startView(t)
	mustAbandonByView(t, id, `{}`)
	if got := recorded(t, id).Status; got != "abandoned" {
		t.Errorf("the run is %s, want abandoned", got)
	}
	want := map[string]any{"status": "abandoned", "by": "viewer"}
	if got := oneEndAttrs(t, id); !reflect.DeepEqual(got, want) {
		t.Errorf("the end entry has the attrs %v, want %v", got, want)
	}
}
