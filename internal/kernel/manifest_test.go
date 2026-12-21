package kernel

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func parseManifestOrFatal(t *testing.T, src string) Topology {
	t.Helper()
	top, err := ParseManifest([]byte(src))
	if err != nil {
		t.Fatalf("ParseManifest refused valid manifest: %v", err)
	}
	return top
}

func refusesManifest(t *testing.T, src string, wantParts ...string) {
	t.Helper()
	top, err := ParseManifest([]byte(src))
	if err == nil {
		t.Fatalf("ParseManifest accepted invalid manifest:\n%s", src)
	}
	msg := strings.ToLower(err.Error())
	matched := false
	for _, part := range wantParts {
		if strings.Contains(msg, strings.ToLower(part)) {
			matched = true
			break
		}
	}
	if !matched {
		t.Errorf("error %q does not name any of %q", err, wantParts)
	}
	if top.Name != "" || len(top.Steps) != 0 {
		t.Errorf("returned a non-zero topology with error: %+v", top)
	}
}

// Scenario: A valid manifest passes validation.
func TestParseManifestAcceptsValidManifest(t *testing.T) {
	src := `{
		"schema": "loom.workflow/v1",
		"name": "toy",
		"entry": "scope",
		"steps": {
			"scope": {
				"kind": "agent",
				"module": "./modules/scope",
				"max_visits": 3,
				"on": {"done": "plan"}
			},
			"plan": {
				"kind": "gate",
				"answers": ["approve", "revise"],
				"on": {"approve": "write", "revise": "scope"}
			},
			"write": {
				"kind": "agent",
				"module": "./modules/write",
				"on": {"done": "deliver"}
			}
		}
	}`

	top := parseManifestOrFatal(t, src)
	if top.Name != "toy" {
		t.Errorf("name is %q, want %q", top.Name, "toy")
	}
	if len(top.Steps) != 3 {
		t.Fatalf("read %d steps, want 3", len(top.Steps))
	}
	scope, ok := top.Step("scope")
	if !ok || scope.Kind != KindAgent || scope.MaxVisits != 3 {
		t.Errorf("scope step is %+v (found=%v), want agent with max_visits 3", scope, ok)
	}
	plan, ok := top.Step("plan")
	if !ok || plan.Kind != KindGate || !slices.Equal(plan.Answers, []string{"approve", "revise"}) {
		t.Errorf("plan step is %+v (found=%v), want gate with answers [approve revise]", plan, ok)
	}
	write, ok := top.Step("write")
	if !ok || write.Kind != KindAgent {
		t.Errorf("write step is %+v (found=%v), want agent", write, ok)
	}
}

// Requirement: A valid manifest accepts optional agent config, secrets,
// builtin_tools, snapshot, memory, feedback, and gate limit transitions.
func TestParseManifestAcceptsOptionalFields(t *testing.T) {
	// Scenario: A workflow with a declared memory starts
	// Fails when: a manifest with the optional block memory is refused, or
	// its memory recall is not read.
	src := `{
		"schema": "loom.workflow/v1",
		"name": "full",
		"entry": "scope",
		"memory": {
			"recall": {"description": "Lessons from earlier runs."}
		},
		"snapshot": {
			"description": "Frozen feedback and run records."
		},
		"feedback": {
			"scopes": {"sources": "Which sources the report uses."},
			"artifacts": {
				"report.md": {
					"ratings": {
						"overall": {"scale": [1, 5], "pass": 4},
						"useful": "thumbs"
					}
				}
			}
		},
		"steps": {
			"scope": {
				"kind": "agent",
				"module": "./modules/scope",
				"max_visits": 3,
				"config": {"model": "claude-sonnet-5-5", "max_steps": 4, "nested": {"flag": true}},
				"secrets": {"api_key": "ANTHROPIC_API_KEY"},
				"builtin_tools": [],
				"snapshot": "snap",
				"on": {"done": "plan", "escalate": "abandon"}
			},
			"plan": {
				"kind": "gate",
				"answers": ["approve", "revise"],
				"max_visits": 2,
				"on": {"approve": "deliver", "revise": "scope", "limit": "abandon"}
			}
		}
	}`

	top := parseManifestOrFatal(t, src)
	if top.Memory["recall"].Description != "Lessons from earlier runs." {
		t.Errorf("memory read as %+v", top.Memory)
	}
	if top.Snapshot == nil || top.Snapshot.Description != "Frozen feedback and run records." {
		t.Errorf("snapshot read as %+v", top.Snapshot)
	}
	if top.Feedback.Scopes["sources"] != "Which sources the report uses." {
		t.Errorf("feedback scopes read as %+v", top.Feedback.Scopes)
	}
}

// Scenario: An unknown schema version is refused.
func TestParseManifestRefusesUnknownSchema(t *testing.T) {
	src := `{
		"schema": "loom.workflow/v99",
		"name": "toy",
		"entry": "scope",
		"steps": {
			"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}}
		}
	}`
	refusesManifest(t, src, "schema", "loom.workflow/v99")
}

// Scenario: An agent step with a function field is refused.
func TestParseManifestRefusesAgentFunctionField(t *testing.T) {
	src := `{
		"schema": "loom.workflow/v1",
		"name": "toy",
		"entry": "scope",
		"steps": {
			"scope": {
				"kind": "agent",
				"module": "./modules/scope",
				"function": "scope",
				"on": {"done": "deliver"}
			}
		}
	}`
	refusesManifest(t, src, "function")
}

// Scenario: An unknown outcome key in agent transitions is refused.
func TestParseManifestRefusesUnknownAgentOutcomeKey(t *testing.T) {
	src := `{
		"schema": "loom.workflow/v1",
		"name": "toy",
		"entry": "scope",
		"steps": {
			"scope": {
				"kind": "agent",
				"module": "./modules/scope",
				"on": {"finished": "deliver"}
			}
		}
	}`
	refusesManifest(t, src, "finished")
}

// Scenario: An undeclared answer key in gate transitions is refused.
func TestParseManifestRefusesUndeclaredGateAnswerKey(t *testing.T) {
	src := `{
		"schema": "loom.workflow/v1",
		"name": "toy",
		"entry": "scope",
		"steps": {
			"scope": {
				"kind": "agent",
				"module": "./modules/scope",
				"on": {"done": "plan"}
			},
			"plan": {
				"kind": "gate",
				"answers": ["approve", "revise"],
				"on": {"approve": "deliver", "reject": "abandon"}
			}
		}
	}`
	refusesManifest(t, src, "reject")
}

// Scenario: A reserved terminal name used as a step id is refused.
func TestParseManifestRefusesReservedStepIDs(t *testing.T) {
	for _, reserved := range []string{"deliver", "abandon"} {
		t.Run(reserved, func(t *testing.T) {
			src := `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"steps": {
					"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}},
					"` + reserved + `": {"kind": "agent", "module": "./modules/other", "on": {"done": "deliver"}}
				}
			}`
			refusesManifest(t, src, reserved)
		})
	}
}

// Scenario: An unknown step kind is refused.
func TestParseManifestRefusesUnknownStepKind(t *testing.T) {
	src := `{
		"schema": "loom.workflow/v1",
		"name": "toy",
		"entry": "hook",
		"steps": {
			"hook": {
				"kind": "webhook",
				"module": "./modules/hook",
				"on": {"done": "deliver"}
			}
		}
	}`
	refusesManifest(t, src, "webhook")
}

// Requirement: The kernel refuses unknown fields, empty steps, agent methods,
// missing agent module, and config on gates.
func TestParseManifestRefusesSchemaViolations(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		wantParts []string
	}{
		{
			name: "unknown top-level field",
			src: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"extra_field": true,
				"steps": {
					"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}}
				}
			}`,
			wantParts: []string{"extra_field"},
		},
		{
			name: "unknown step field",
			src: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"steps": {
					"scope": {"kind": "agent", "module": "./modules/scope", "bogus": 1, "on": {"done": "deliver"}}
				}
			}`,
			wantParts: []string{"bogus"},
		},
		{
			name: "empty steps map",
			src: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"steps": {}
			}`,
			wantParts: []string{"step"},
		},
		{
			name: "agent step with methods",
			src: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"steps": {
					"scope": {
						"kind": "agent",
						"module": "./modules/scope",
						"methods": [{"kind": "command"}],
						"on": {"done": "deliver"}
					}
				}
			}`,
			wantParts: []string{"methods"},
		},
		{
			name: "agent step missing module",
			src: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"steps": {
					"scope": {"kind": "agent", "on": {"done": "deliver"}}
				}
			}`,
			wantParts: []string{"module"},
		},
		{
			name: "gate step with config",
			src: `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"steps": {
					"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "plan"}},
					"plan": {
						"kind": "gate",
						"answers": ["approve"],
						"config": {"k": "v"},
						"on": {"approve": "deliver"}
					}
				}
			}`,
			wantParts: []string{"config"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			refusesManifest(t, tc.src, tc.wantParts...)
		})
	}
}

// Scenario: A non-object config is refused.
func TestParseManifestRefusesNonObjectConfig(t *testing.T) {
	cases := []struct {
		name   string
		config string
	}{
		{"array", `["a", "b"]`},
		{"string", `"fast"`},
		{"number", `42`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"steps": {
					"scope": {
						"kind": "agent",
						"module": "./modules/scope",
						"config": ` + tc.config + `,
						"on": {"done": "deliver"}
					}
				}
			}`
			refusesManifest(t, src, "config")
		})
	}
}

// Scenario: A missing entry step is refused.
func TestParseManifestRefusesMissingEntry(t *testing.T) {
	src := `{
		"schema": "loom.workflow/v1",
		"name": "toy",
		"entry": "missing",
		"steps": {
			"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}}
		}
	}`
	refusesManifest(t, src, "missing")
}

// Scenario: A dangling transition target is refused.
func TestParseManifestRefusesDanglingTarget(t *testing.T) {
	src := `{
		"schema": "loom.workflow/v1",
		"name": "toy",
		"entry": "scope",
		"steps": {
			"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "ghost"}}
		}
	}`
	refusesManifest(t, src, "ghost")
}

// Scenario: An unreachable step is refused.
func TestParseManifestRefusesUnreachableStep(t *testing.T) {
	src := `{
		"schema": "loom.workflow/v1",
		"name": "toy",
		"entry": "scope",
		"steps": {
			"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}},
			"orphan": {"kind": "agent", "module": "./modules/orphan", "on": {"done": "deliver"}}
		}
	}`
	refusesManifest(t, src, "orphan")
}

// Scenario: An uncapped cycle is refused.
func TestParseManifestRefusesUncappedCycle(t *testing.T) {
	t.Run("two-step cycle without max_visits", func(t *testing.T) {
		src := `{
			"schema": "loom.workflow/v1",
			"name": "toy",
			"entry": "scope",
			"steps": {
				"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "plan"}},
				"plan": {
					"kind": "gate",
					"answers": ["approve", "revise"],
					"on": {"approve": "deliver", "revise": "scope"}
				}
			}
		}`
		refusesManifest(t, src, "cycle")
	})

	t.Run("self-loop without max_visits", func(t *testing.T) {
		src := `{
			"schema": "loom.workflow/v1",
			"name": "toy",
			"entry": "retry",
			"steps": {
				"retry": {
					"kind": "agent",
					"module": "./modules/retry",
					"on": {"done": "deliver", "invalid": "retry"}
				}
			}
		}`
		refusesManifest(t, src, "cycle")
	})
}

// Scenario: A cycle with max_visits on one step passes.
func TestParseManifestAcceptsCycleWithMaxVisits(t *testing.T) {
	t.Run("max_visits on agent step", func(t *testing.T) {
		src := `{
			"schema": "loom.workflow/v1",
			"name": "toy",
			"entry": "scope",
			"steps": {
				"scope": {
					"kind": "agent",
					"module": "./modules/scope",
					"max_visits": 3,
					"on": {"done": "plan"}
				},
				"plan": {
					"kind": "gate",
					"answers": ["approve", "revise"],
					"on": {"approve": "deliver", "revise": "scope"}
				}
			}
		}`
		parseManifestOrFatal(t, src)
	})

	t.Run("max_visits on gate step", func(t *testing.T) {
		src := `{
			"schema": "loom.workflow/v1",
			"name": "toy",
			"entry": "scope",
			"steps": {
				"scope": {
					"kind": "agent",
					"module": "./modules/scope",
					"on": {"done": "plan"}
				},
				"plan": {
					"kind": "gate",
					"answers": ["approve", "revise"],
					"max_visits": 2,
					"on": {"approve": "deliver", "revise": "scope", "limit": "abandon"}
				}
			}
		}`
		parseManifestOrFatal(t, src)
	})
}

// Scenario: A workflow manifest annotate method defaults function to annotate.
func TestParseManifestDefaultsGateAnnotateFunction(t *testing.T) {
	t.Run("omitted function defaults to annotate", func(t *testing.T) {
		src := `{
			"schema": "loom.workflow/v1",
			"name": "toy",
			"entry": "scope",
			"steps": {
				"scope": {
					"kind": "agent",
					"module": "./modules/scope",
					"max_visits": 3,
					"on": {"done": "plan"}
				},
				"plan": {
					"kind": "gate",
					"answers": ["approve", "revise"],
					"methods": [
						{"kind": "command"},
						{
							"kind": "annotate",
							"module": "../../modules/plannotator",
							"inputs": ["plan.md"],
							"results": {"approve": "approve", "feedback": "revise"}
						}
					],
					"on": {"approve": "deliver", "revise": "scope"}
				}
			}
		}`
		top := parseManifestOrFatal(t, src)
		plan, ok := top.Step("plan")
		if !ok {
			t.Fatal("plan step missing")
		}
		if len(plan.Methods) != 2 {
			t.Fatalf("plan has %d methods, want 2", len(plan.Methods))
		}
		ann := plan.Methods[1]
		if ann.Kind != MethodAnnotate {
			t.Fatalf("method kind is %q, want %q", ann.Kind, MethodAnnotate)
		}
		if ann.Function != "annotate" {
			t.Errorf("annotate method function is %q, want %q", ann.Function, "annotate")
		}
		if ann.Module != "../../modules/plannotator" {
			t.Errorf("annotate method module is %q, want %q", ann.Module, "../../modules/plannotator")
		}
		if !slices.Equal(ann.Inputs, []string{"plan.md"}) {
			t.Errorf("annotate method inputs are %v, want [plan.md]", ann.Inputs)
		}
	})

	t.Run("explicit function is preserved", func(t *testing.T) {
		src := `{
			"schema": "loom.workflow/v1",
			"name": "toy",
			"entry": "scope",
			"steps": {
				"scope": {
					"kind": "agent",
					"module": "./modules/scope",
					"max_visits": 3,
					"on": {"done": "plan"}
				},
				"plan": {
					"kind": "gate",
					"answers": ["approve", "revise"],
					"methods": [
						{
							"kind": "annotate",
							"module": "../../modules/plannotator",
							"function": "review_plan",
							"inputs": ["plan.md"],
							"results": {"approve": "approve", "feedback": "revise"}
						}
					],
					"on": {"approve": "deliver", "revise": "scope"}
				}
			}
		}`
		top := parseManifestOrFatal(t, src)
		plan, _ := top.Step("plan")
		if len(plan.Methods) != 1 || plan.Methods[0].Function != "review_plan" {
			t.Errorf("methods read as %+v, want explicit function review_plan", plan.Methods)
		}
	})
}

// Scenario: A workflow manifest artifact annotate method defaults function to annotate.
func TestParseManifestDefaultsArtifactAnnotateFunction(t *testing.T) {
	t.Run("omitted function defaults to annotate", func(t *testing.T) {
		src := `{
			"schema": "loom.workflow/v1",
			"name": "toy",
			"entry": "write",
			"feedback": {
				"artifacts": {
					"report.md": {
						"methods": [
							{"kind": "command"},
							{"kind": "annotate", "module": "../../modules/plannotator"}
						]
					}
				}
			},
			"steps": {
				"write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
			}
		}`
		top := parseManifestOrFatal(t, src)
		art, ok := top.Feedback.Artifacts["report.md"]
		if !ok {
			t.Fatal("report.md artifact missing from feedback")
		}
		if len(art.Methods) != 2 {
			t.Fatalf("report.md has %d methods, want 2", len(art.Methods))
		}
		ann := art.Methods[1]
		if ann.Kind != MethodAnnotate {
			t.Fatalf("method kind is %q, want %q", ann.Kind, MethodAnnotate)
		}
		if ann.Function != "annotate" {
			t.Errorf("artifact annotate method function is %q, want %q", ann.Function, "annotate")
		}
		if ann.Module != "../../modules/plannotator" {
			t.Errorf("artifact annotate method module is %q, want %q", ann.Module, "../../modules/plannotator")
		}
	})

	t.Run("explicit function is preserved", func(t *testing.T) {
		src := `{
			"schema": "loom.workflow/v1",
			"name": "toy",
			"entry": "write",
			"feedback": {
				"artifacts": {
					"report.md": {
						"methods": [
							{"kind": "annotate", "module": "../../modules/plannotator", "function": "review_report"}
						]
					}
				}
			},
			"steps": {
				"write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
			}
		}`
		top := parseManifestOrFatal(t, src)
		art := top.Feedback.Artifacts["report.md"]
		if len(art.Methods) != 1 || art.Methods[0].Function != "review_report" {
			t.Errorf("artifact methods read as %+v, want explicit function review_report", art.Methods)
		}
	})
}

// Scenario: A manifest run starts at entry and delivers on terminal deliver.
func TestNextManifestStartsAtEntryAndDelivers(t *testing.T) {
	t.Run("first to second to deliver", func(t *testing.T) {
		top := parseManifestOrFatal(t, `{
			"schema": "loom.workflow/v1",
			"name": "linear",
			"entry": "first",
			"steps": {
				"first": {"kind": "agent", "module": "./modules/first", "on": {"done": "second"}},
				"second": {"kind": "agent", "module": "./modules/second", "on": {"done": "deliver"}}
			}
		}`)

		state, status, visits := Next(top, "", nil, "")
		if state != "first" || status != Ready {
			t.Fatalf("start: got %s at %s, want ready at first", status, state)
		}
		if !maps.Equal(visits, map[string]int{"first": 1}) {
			t.Errorf("start visits: got %v, want map[first:1]", visits)
		}

		before := maps.Clone(visits)
		state, status, visits = Next(top, state, visits, "done")
		if state != "second" || status != Ready {
			t.Fatalf("after first: got %s at %s, want ready at second", status, state)
		}
		if !maps.Equal(visits, map[string]int{"first": 1, "second": 1}) {
			t.Errorf("second visits: got %v, want map[first:1 second:1]", visits)
		}
		if !maps.Equal(before, map[string]int{"first": 1}) {
			t.Errorf("Next mutated caller visits map")
		}

		state, status, _ = Next(top, state, visits, "done")
		if state != "second" || status != Delivered {
			t.Fatalf("after second: got %s at %s, want delivered at second", status, state)
		}
	})

	t.Run("entry step is not alphabetically first", func(t *testing.T) {
		top := parseManifestOrFatal(t, `{
			"schema": "loom.workflow/v1",
			"name": "ordered",
			"entry": "start",
			"steps": {
				"finish": {"kind": "agent", "module": "./modules/finish", "on": {"done": "deliver"}},
				"start": {"kind": "agent", "module": "./modules/start", "on": {"done": "finish"}}
			}
		}`)

		state, status, visits := Next(top, "", nil, "")
		if state != "start" || status != Ready {
			t.Fatalf("start: got %s at %s, want ready at start", status, state)
		}
		state, status, visits = Next(top, state, visits, "done")
		if state != "finish" || status != Ready {
			t.Fatalf("after start: got %s at %s, want ready at finish", status, state)
		}
		state, status, _ = Next(top, state, visits, "done")
		if state != "finish" || status != Delivered {
			t.Fatalf("after finish: got %s at %s, want delivered at finish", status, state)
		}
	})

	t.Run("gate waits and explicit abandon ends as abandoned", func(t *testing.T) {
		top := parseManifestOrFatal(t, `{
			"schema": "loom.workflow/v1",
			"name": "gated",
			"entry": "scope",
			"steps": {
				"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "plan"}},
				"plan": {
					"kind": "gate",
					"answers": ["approve", "reject"],
					"on": {"approve": "deliver", "reject": "abandon"}
				}
			}
		}`)

		state, status, visits := Next(top, "scope", map[string]int{"scope": 1}, "done")
		if state != "plan" || status != Waiting {
			t.Fatalf("entering gate: got %s at %s, want waiting at plan", status, state)
		}
		state, status, _ = Next(top, "plan", visits, "reject")
		if state != "plan" || status != Abandoned {
			t.Fatalf("abandon terminal: got %s at %s, want abandoned at plan", status, state)
		}
		state, status, _ = Next(top, "plan", visits, "approve")
		if state != "plan" || status != Delivered {
			t.Fatalf("deliver terminal: got %s at %s, want delivered at plan", status, state)
		}
	})
}

// Scenario: An unmapped outcome abandons the run.
func TestNextManifestAbandonsOnUnmappedOutcome(t *testing.T) {
	t.Run("unmapped agent outcome", func(t *testing.T) {
		top := parseManifestOrFatal(t, `{
			"schema": "loom.workflow/v1",
			"name": "unmapped",
			"entry": "first",
			"steps": {
				"first": {"kind": "agent", "module": "./modules/first", "on": {"done": "deliver"}}
			}
		}`)

		state, status, _ := Next(top, "first", map[string]int{"first": 1}, "invalid")
		if state != "first" || status != Abandoned {
			t.Errorf("got %s at %s, want abandoned at first", status, state)
		}
	})

	t.Run("unmapped gate answer", func(t *testing.T) {
		top := parseManifestOrFatal(t, `{
			"schema": "loom.workflow/v1",
			"name": "unmapped-gate",
			"entry": "scope",
			"steps": {
				"scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "plan"}},
				"plan": {
					"kind": "gate",
					"answers": ["approve", "revise"],
					"on": {"approve": "deliver"}
				}
			}
		}`)

		state, status, _ := Next(top, "plan", map[string]int{"scope": 1, "plan": 1}, "revise")
		if state != "plan" || status != Abandoned {
			t.Errorf("got %s at %s, want abandoned at plan", status, state)
		}
	})
}

// Scenario: Exceeding max_visits routes through limit.
func TestNextManifestMaxVisitsRoutesThroughLimit(t *testing.T) {
	t.Run("follows limit edge when mapped", func(t *testing.T) {
		top := parseManifestOrFatal(t, `{
			"schema": "loom.workflow/v1",
			"name": "limited",
			"entry": "scope",
			"steps": {
				"scope": {
					"kind": "agent",
					"module": "./modules/scope",
					"max_visits": 2,
					"on": {"done": "plan", "limit": "fallback"}
				},
				"plan": {
					"kind": "gate",
					"answers": ["approve", "revise"],
					"on": {"approve": "deliver", "revise": "scope"}
				},
				"fallback": {
					"kind": "agent",
					"module": "./modules/fallback",
					"on": {"done": "deliver"}
				}
			}
		}`)

		// Second visit is still allowed.
		state, status, visits := Next(top, "plan", map[string]int{"scope": 1, "plan": 1}, "revise")
		if state != "scope" || status != Ready {
			t.Fatalf("second visit: got %s at %s, want ready at scope", status, state)
		}
		if visits["scope"] != 2 {
			t.Fatalf("second visit count is %d, want 2", visits["scope"])
		}

		// Third visit exceeds max_visits (2) and routes through scope.on["limit"].
		in := map[string]int{"scope": 2, "plan": 1}
		before := maps.Clone(in)
		state, status, visits = Next(top, "plan", in, "revise")
		if state != "fallback" || status != Ready {
			t.Fatalf("past max_visits: got %s at %s, want ready at fallback", status, state)
		}
		if visits["fallback"] != 1 {
			t.Errorf("fallback visits is %d, want 1", visits["fallback"])
		}
		if !maps.Equal(in, before) {
			t.Errorf("Next mutated caller visits map: %v, was %v", in, before)
		}
	})

	t.Run("abandons when limit is unmapped", func(t *testing.T) {
		top := parseManifestOrFatal(t, `{
			"schema": "loom.workflow/v1",
			"name": "limited-abandon",
			"entry": "scope",
			"steps": {
				"scope": {
					"kind": "agent",
					"module": "./modules/scope",
					"max_visits": 2,
					"on": {"done": "plan"}
				},
				"plan": {
					"kind": "gate",
					"answers": ["approve", "revise"],
					"on": {"approve": "deliver", "revise": "scope"}
				}
			}
		}`)

		state, status, _ := Next(top, "plan", map[string]int{"scope": 2, "plan": 1}, "revise")
		if state != "scope" || status != Abandoned {
			t.Errorf("past max_visits without limit edge: got %s at %s, want abandoned at scope", status, state)
		}
	})
}

// legacyTopology is the list form of the steps that a module's workflow()
// returned before workflow manifests: no schema, and steps as a list.
const legacyTopology = `{
  "name": "deep-research",
  "steps": [
    {"id": "scope", "kind": "agent", "function": "scope", "max_visits": 3},
    {"id": "plan", "kind": "gate", "answers": ["approve", "revise"], "continue_on": "approve",
     "jumps": [{"on": "revise", "to": "scope"}]},
    {"id": "research", "kind": "agent", "function": "research"},
    {"id": "write", "kind": "agent", "function": "write"}
  ]
}`

// mustNameTheLegacyForm fails the test unless err is a refusal that names
// the legacy form of the topology.
func mustNameTheLegacyForm(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("the legacy list of steps was taken, want a refusal")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "legacy") {
		t.Errorf("the error %q does not name the legacy form", err)
	}
}

// Scenario: A legacy array topology is refused.
func TestParseManifestRefusesALegacyArrayTopology(t *testing.T) {
	top, err := ParseManifest([]byte(legacyTopology))
	mustNameTheLegacyForm(t, err)
	if top.Name != "" || len(top.Steps) != 0 {
		t.Errorf("returned a topology with the error: %+v", top)
	}
}

// Scenario: A legacy array topology is refused, when a folder holds it as
// its workflow.json.
func TestLoadWorkflowRefusesALegacyArrayTopology(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "workflow.json"), []byte(legacyTopology), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadWorkflow(dir)
	mustNameTheLegacyForm(t, err)
}

// ADR 0007 (Decided 4): Dagger's own tools start with an upper-case letter.
// ParseManifest distinguishes omitted builtin_tools (nil), explicit empty []
// (non-nil empty slice), and valid upper-case tool names, and refuses any
// entry that does not start with an upper-case letter.
func TestParseManifestValidatesBuiltinTools(t *testing.T) {
	validSrc := `{
		"schema": "loom.workflow/v1",
		"name": "tools",
		"entry": "omitted",
		"steps": {
			"omitted": {
				"kind": "agent",
				"module": "./modules/step",
				"on": {"done": "empty"}
			},
			"empty": {
				"kind": "agent",
				"module": "./modules/step",
				"builtin_tools": [],
				"on": {"done": "explicit"}
			},
			"explicit": {
				"kind": "agent",
				"module": "./modules/step",
				"builtin_tools": ["ReadLogs", "FindSpans"],
				"on": {"done": "deliver"}
			}
		}
	}`
	top := parseManifestOrFatal(t, validSrc)
	omitted, ok := top.Step("omitted")
	if !ok || omitted.BuiltinTools != nil {
		t.Errorf("omitted builtin_tools = %#v (found=%v), want nil", omitted.BuiltinTools, ok)
	}
	empty, ok := top.Step("empty")
	if !ok || empty.BuiltinTools == nil || len(empty.BuiltinTools) != 0 {
		t.Errorf("explicit empty builtin_tools = %#v (found=%v), want non-nil empty slice", empty.BuiltinTools, ok)
	}
	explicit, ok := top.Step("explicit")
	if !ok || !slices.Equal(explicit.BuiltinTools, []string{"ReadLogs", "FindSpans"}) {
		t.Errorf("explicit builtin_tools = %v (found=%v), want [ReadLogs FindSpans]", explicit.BuiltinTools, ok)
	}

	invalidCases := []struct {
		name    string
		tools   string
		wantBad string
	}{
		{name: "empty_string", tools: `[""]`, wantBad: ""},
		{name: "lowercase_camel", tools: `["readLogs"]`, wantBad: "readLogs"},
		{name: "lowercase_word", tools: `["search"]`, wantBad: "search"},
		{name: "mixed_valid_and_invalid", tools: `["ReadLogs", "readTrace"]`, wantBad: "readTrace"},
		{name: "digit_prefix", tools: `["1tool"]`, wantBad: "1tool"},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			src := `{
				"schema": "loom.workflow/v1",
				"name": "toy",
				"entry": "scope",
				"steps": {
					"scope": {
						"kind": "agent",
						"module": "./modules/scope",
						"builtin_tools": ` + tc.tools + `,
						"on": {"done": "deliver"}
					}
				}
			}`
			got, err := ParseManifest([]byte(src))
			if err == nil {
				t.Fatalf("ParseManifest accepted invalid builtin_tools %s, want error", tc.tools)
			}
			if !strings.Contains(strings.ToLower(err.Error()), "builtin_tools") {
				t.Errorf("error %q does not mention builtin_tools", err)
			}
			if tc.wantBad != "" && !strings.Contains(err.Error(), tc.wantBad) {
				t.Errorf("error %q does not name invalid tool %q", err, tc.wantBad)
			}
			if got.Name != "" || len(got.Steps) != 0 {
				t.Errorf("returned a non-zero topology with error: %+v", got)
			}
		})
	}
}
