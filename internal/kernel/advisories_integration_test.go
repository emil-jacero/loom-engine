//go:build integration

package kernel

import (
	"encoding/json"
	"strings"
	"testing"
)

// The boundary of the step module score of the workflow folder
// workflows/advisories with the engine. The model is a stand-in whose reply is
// canned, so the test says nothing about the prompt.
func TestAdvisoriesScoreAnswersThroughTheToolInOneModelCall(t *testing.T) {
	var bundle map[string]any
	if err := json.Unmarshal(bundleWithQuestion(t, `{"ghsa_id": "GHSA-abcd-1234-wxyz", "summary": "a package can be stopped"}`), &bundle); err != nil {
		t.Fatal(err)
	}
	delete(bundle, "memory")
	bundle["outputs"] = map[string]any{"match": map[string]any{"match": map[string]any{
		"advisory": "CVE-2026-12345", "package": "axios", "affects": "web-shop", "project": "Example", "about": "A shop.",
		"services": []any{map[string]any{"name": "web-shop", "about": "Open to the internet."}},
		"hits":     []any{map[string]any{"service": "web-shop", "package": "axios", "version": "1.6.8", "certain": true, "range": "< 1.7.4", "fixed": "1.7.4"}},
	}}}
	raw, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}
	env, model := launchWithOneReply(t, "advisories", "score", raw,
		standInReply{Tool: "answer", Input: `{"severity": "important", "why": "A stranger can stop the shop.", "doubt": ""}`})
	if model.count() != 1 || env.Outcome != Done {
		t.Fatalf("score ended as %s after %d requests, want done after 1: %s", env.Outcome, model.count(), env.Error)
	}
	mustOfferOnlyTheToolAnswer(t, env, model, "severity", "why", "doubt")
	if !strings.Contains(string(env.Output), `"severity": "important"`) {
		t.Errorf("the output holds no severity important: %s", env.Output)
	}
}
