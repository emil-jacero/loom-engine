//go:build integration

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Done when: POST /api/runs/{id}/page on a run that waits at a review gate
// with the stub page answers with an address on the request's host, the
// page's canned result moves the run on with the method annotate, and the
// page's address no longer answers.
//
// The workflow folder of the test answers its steps from files, through the
// stand-in for dagger, as in TestOpenAPageFunctionOfAModuleReturnsItsResult.
// Its gate is a review whose page names test/modules/stub-page, with no
// function, so the page is the function annotate of that module, which the
// stand-in hands to the real dagger on a local engine. loom view runs on
// localhost:7420, so that the host of the request is not the 127.0.0.1 of
// loom open. The test asks the stand-in page to send a canned result with
// POST /send. No step calls a model.
func TestViewOpensTheStubPageAndItsResultMovesTheRunOn(t *testing.T) {
	// Scenario: The page of a waiting review is opened from the viewer
	// Fails when: a page request through loom view to a run that waits at a review gate whose page is test/modules/stub-page is not answered with 200 and an address localhost:<port>, the canned result of the stand-in page does not move the run on, its loom.gate.answer entry does not name exactly the answer approve and the method annotate, or the page's address still answers after the result is saved
	root := pageWorkflowsEnv(t)
	onTestEngine(t)
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	stubPage, err := filepath.Abs("../../test/modules/stub-page")
	if err != nil {
		t.Fatal(err)
	}
	page := `"gate_kind": "review", "shows": ["report.md"],
		"page": {"module": "` + stubPage + `", "results": {"approve": "approve", "feedback": "revise"}}`
	toy := filepath.Join(root, "toy")
	write := `{"outcome": "done", "output": {"title": "T"}, "artifacts": [
		{"name": "report.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": ` + jsonString(reportText) + `}]}`
	writeFakeWorkflow(t, toy, pageTopology(page), fakeModules{
		"write":   {"run.json": write},
		"publish": {"run.json": `{"outcome": "done", "output": {"title": "T"}}`},
	})

	id := strings.TrimSpace(loom(t, "start", toy, "why is the sky blue?"))
	loom(t, "serve", "--drain")
	w := gateWorld{run: id}
	w.stillWaits(t)

	startView(t, "--addr", pageViewAddr)
	req, err := http.NewRequest(http.MethodPost, "http://"+pageViewAddr+"/api/runs/"+id+"/page", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", "http://"+pageViewAddr)
	// The first start of a page builds its module.
	client := http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("POST /api/runs/%s/page: %v", id, err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/runs/%s/page: status %d, want 200: %s", id, resp.StatusCode, raw)
	}
	var got struct {
		Address string `json:"address"`
	}
	if err := json.Unmarshal(raw, &got); err != nil || !strings.HasPrefix(got.Address, "localhost:") || len(got.Address) == len("localhost:") {
		t.Fatalf("the reply to the page request is %s, want {\"address\": \"localhost:<port>\"}", raw)
	}
	addr := got.Address

	canned := `{"result": "approve", "comment": "a canned remark", "records": []}`
	if resp, err := http.Post("http://"+addr+"/send", "application/json", strings.NewReader(canned)); err == nil {
		// The kernel may stop the page before it answers.
		resp.Body.Close()
	}

	eventually(t, time.Minute, "the run moves on after the stand-in page's result approve", func() bool {
		return recorded(t, id).Status != "waiting"
	})
	want := []any{map[string]any{"answer": "approve", "method": "annotate"}}
	if got := gateAnswerAttrs(t, id); !reflect.DeepEqual(got, want) {
		t.Errorf("the answer entries have the attrs %v, want %v", got, want)
	}
	eventually(t, 30*time.Second, "the page's address "+addr+" no longer answers after its result is saved", func() bool {
		return !answers(addr)
	})
}
