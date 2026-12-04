package kernel

import (
	"encoding/json"
	"reflect"
	"testing"
)

// Scenario: Step config reaches the step bundle unchanged.
func TestBundleIncludesStepConfigUnchanged(t *testing.T) {
	top, err := ParseManifest([]byte(`{
		"schema": "loom.workflow/v1",
		"name": "cfg-toy",
		"entry": "scope",
		"steps": {
			"scope": {
				"kind": "agent",
				"module": "./modules/scope",
				"config": {"model": "claude-sonnet-5-5", "max_steps": 4},
				"on": {"done": "write"}
			},
			"write": {
				"kind": "agent",
				"module": "./modules/write",
				"config": {
					"nested": {"flag": true, "tags": ["a", "b"]},
					"empty_str": "",
					"zero": 0
				},
				"on": {"done": "deliver"}
			}
		}
	}`))
	if err != nil {
		t.Fatalf("ParseManifest failed: %v", err)
	}

	store := openTestSQLite(t)
	r := NewRun(NewRunID(), "/abs/workflows/cfg-toy", "digest", top, []byte(`{"question":"why?"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatalf("CreateRun failed: %v", err)
	}

	// Reload from SQLite to confirm config survives persistence in runs.topology.
	reloaded, ok, err := store.Get(r.ID)
	if err != nil || !ok {
		t.Fatalf("Get(%s): found=%v err=%v", r.ID, ok, err)
	}

	rawBundle, err := store.Bundle(reloaded)
	if err != nil {
		t.Fatalf("Bundle(scope) failed: %v", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(rawBundle, &fields); err != nil {
		t.Fatalf("unmarshal bundle: %v", err)
	}
	rawCfg, hasConfig := fields["config"]
	if !hasConfig {
		t.Fatalf("bundle for step scope has no \"config\" key: %s", rawBundle)
	}
	var gotCfg map[string]any
	if err := json.Unmarshal(rawCfg, &gotCfg); err != nil {
		t.Fatalf("unmarshal bundle.config: %v", err)
	}
	wantScopeCfg := map[string]any{
		"model":     "claude-sonnet-5-5",
		"max_steps": float64(4),
	}
	if !reflect.DeepEqual(gotCfg, wantScopeCfg) {
		t.Errorf("bundle.config for scope = %#v, want %#v", gotCfg, wantScopeCfg)
	}

	// Verify nested and falsy opaque values on another step also pass through unchanged.
	reloaded.State = "write"
	rawWriteBundle, err := store.Bundle(reloaded)
	if err != nil {
		t.Fatalf("Bundle(write) failed: %v", err)
	}
	var writeFields map[string]json.RawMessage
	if err := json.Unmarshal(rawWriteBundle, &writeFields); err != nil {
		t.Fatalf("unmarshal write bundle: %v", err)
	}
	rawWriteCfg, hasWriteConfig := writeFields["config"]
	if !hasWriteConfig {
		t.Fatalf("bundle for step write has no \"config\" key: %s", rawWriteBundle)
	}
	var gotWriteCfg map[string]any
	if err := json.Unmarshal(rawWriteCfg, &gotWriteCfg); err != nil {
		t.Fatalf("unmarshal write bundle.config: %v", err)
	}
	wantWriteCfg := map[string]any{
		"nested": map[string]any{
			"flag": true,
			"tags": []any{"a", "b"},
		},
		"empty_str": "",
		"zero":      float64(0),
	}
	if !reflect.DeepEqual(gotWriteCfg, wantWriteCfg) {
		t.Errorf("bundle.config for write = %#v, want %#v", gotWriteCfg, wantWriteCfg)
	}
}

// Scenario: An explicit empty object config still reaches bundle.config unchanged.
func TestBundleIncludesEmptyObjectConfig(t *testing.T) {
	top, err := ParseManifest([]byte(`{
		"schema": "loom.workflow/v1",
		"name": "empty-cfg-toy",
		"entry": "scope",
		"steps": {
			"scope": {
				"kind": "agent",
				"module": "./modules/scope",
				"config": {},
				"on": {"done": "deliver"}
			}
		}
	}`))
	if err != nil {
		t.Fatalf("ParseManifest failed: %v", err)
	}

	store := openTestSQLite(t)
	r := NewRun(NewRunID(), "/abs/workflows/empty-cfg-toy", "digest", top, []byte(`{"question":"why?"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatalf("CreateRun failed: %v", err)
	}
	reloaded, ok, err := store.Get(r.ID)
	if err != nil || !ok {
		t.Fatalf("Get(%s): found=%v err=%v", r.ID, ok, err)
	}

	rawBundle, err := store.Bundle(reloaded)
	if err != nil {
		t.Fatalf("Bundle failed: %v", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(rawBundle, &fields); err != nil {
		t.Fatalf("unmarshal bundle: %v", err)
	}
	rawCfg, hasConfig := fields["config"]
	if !hasConfig {
		t.Fatalf("bundle for step with config {} has no \"config\" key: %s", rawBundle)
	}
	var gotCfg map[string]any
	if err := json.Unmarshal(rawCfg, &gotCfg); err != nil {
		t.Fatalf("unmarshal bundle.config: %v", err)
	}
	if len(gotCfg) != 0 {
		t.Errorf("bundle.config = %#v, want empty object", gotCfg)
	}
}

// Guard — Scenario: A step with no config omits config from its bundle.
func TestBundleOmitsConfigWhenStepHasNone(t *testing.T) {
	top, err := ParseManifest([]byte(`{
		"schema": "loom.workflow/v1",
		"name": "mixed-cfg-toy",
		"entry": "scope",
		"steps": {
			"scope": {
				"kind": "agent",
				"module": "./modules/scope",
				"config": {"model": "claude-sonnet-5-5"},
				"on": {"done": "write"}
			},
			"write": {
				"kind": "agent",
				"module": "./modules/write",
				"on": {"done": "deliver"}
			}
		}
	}`))
	if err != nil {
		t.Fatalf("ParseManifest failed: %v", err)
	}

	store := openTestSQLite(t)
	r := NewRun(NewRunID(), "/abs/workflows/mixed-cfg-toy", "digest", top, []byte(`{"question":"why?"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatalf("CreateRun failed: %v", err)
	}
	reloaded, ok, err := store.Get(r.ID)
	if err != nil || !ok {
		t.Fatalf("Get(%s): found=%v err=%v", r.ID, ok, err)
	}

	reloaded.State = "write"
	rawBundle, err := store.Bundle(reloaded)
	if err != nil {
		t.Fatalf("Bundle(write) failed: %v", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(rawBundle, &fields); err != nil {
		t.Fatalf("unmarshal bundle: %v", err)
	}
	if rawCfg, hasConfig := fields["config"]; hasConfig {
		t.Errorf("bundle for step with no config unexpectedly has \"config\": %s", rawCfg)
	}

	// Legacy topology step also omits "config".
	legacyTop := topology(t, toy)
	legacyRun := NewRun(NewRunID(), "/abs/modules/toy", "digest", legacyTop, []byte(`{"question":"why?"}`))
	if err := store.CreateRun(legacyRun); err != nil {
		t.Fatalf("CreateRun(legacy) failed: %v", err)
	}
	legacyBundle, err := store.Bundle(legacyRun)
	if err != nil {
		t.Fatalf("Bundle(legacy) failed: %v", err)
	}
	var legacyFields map[string]json.RawMessage
	if err := json.Unmarshal(legacyBundle, &legacyFields); err != nil {
		t.Fatalf("unmarshal legacy bundle: %v", err)
	}
	if rawCfg, hasConfig := legacyFields["config"]; hasConfig {
		t.Errorf("bundle for legacy step unexpectedly has \"config\": %s", rawCfg)
	}
}
