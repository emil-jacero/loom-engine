//go:build integration

package kernel

import (
	"encoding/json"
	"os"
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

// The boundary of the module program: its two steps run on the engine, each by
// the config of its step, and no model is asked.
func TestAdvisoriesProgramsAskNoModel(t *testing.T) {
	launch := func(step string, bundle map[string]any) (Envelope, map[string]json.RawMessage) {
		t.Helper()
		bundle["config"] = map[string]any{"do": step}
		raw, err := json.Marshal(bundle)
		if err != nil {
			t.Fatal(err)
		}
		env, model := launchWithOneReply(t, "advisories", step, raw, standInReply{Text: "nobody asks"})
		if model.count() != 0 {
			t.Errorf("%s made %d requests of a model, want none", step, model.count())
		}
		return env, members(env.Output)
	}
	inventory, err := os.ReadFile("../../workflows/advisories/example-inventory.json")
	if err != nil {
		t.Fatal(err)
	}
	question := map[string]any{"question": `{"ghsa_id": "GHSA-abcd-1234-wxyz", "summary": "S", "vulnerabilities": [
		{"package": {"ecosystem": "npm", "name": "axios"}, "vulnerable_version_range": "< 1.7.4", "first_patched_version": "1.7.4"}]}`}
	env, given := launch("match", map[string]any{"input": question, "memory": map[string]any{
		"inventory": map[string]any{"artifact": "what-we-run", "content": string(inventory)},
		"score":     map[string]any{"artifact": "score-ghsa-abcd-1234-wxyz"},
	}})
	if env.Outcome != Done || !strings.Contains(string(given["match"]), `"affects": "web-shop"`) {
		t.Fatalf("match ended as %s with %s: %s", env.Outcome, env.Output, env.Error)
	}
	env, given = launch("file", map[string]any{"input": question, "outputs": map[string]any{
		"match": map[string]any{"match": given["match"]},
		"score": map[string]any{"score": map[string]any{"severity": "critical", "why": "W", "doubt": ""}, "said": []any{}},
	}})
	if env.Outcome != Ask || !strings.Contains(string(given["asks"]), `axios: is \"critical\" right?`) {
		t.Errorf("file ended as %s with %s: %s", env.Outcome, env.Output, env.Error)
	}
}
