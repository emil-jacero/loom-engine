package kernel

import (
	"maps"
	"testing"
)

func TestNext(t *testing.T) {
	top := topology(t, research)
	tests := []struct {
		name       string
		state      string
		visits     map[string]int
		result     string
		wantState  string
		wantStatus Status
	}{
		{"a run starts at the first step", "", nil, "", "scope", Ready},
		{"done goes to the next step", "research", nil, "done", "write", Ready},
		{"done before a gate waits", "scope", nil, "done", "plan", Waiting},
		{"done at the last step delivers", "write", nil, "done", "write", Delivered},
		{"the continue answer goes on", "plan", nil, "approve", "research", Ready},
		{"another answer follows its jump", "plan", map[string]int{"scope": 1}, "revise", "scope", Ready},
		{"the third visit is still allowed", "plan", map[string]int{"scope": 2}, "revise", "scope", Ready},
		{"a visit past max_visits gives limit, which abandons", "plan", map[string]int{"scope": 3}, "revise", "scope", Abandoned},
		{"limit with no jump abandons", "research", nil, "limit", "research", Abandoned},
		{"invalid with no jump abandons", "scope", nil, "invalid", "scope", Abandoned},
		{"an answer the gate does not have abandons", "plan", nil, "maybe", "plan", Abandoned},
		{"an unknown state abandons", "nowhere", nil, "done", "nowhere", Abandoned},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := maps.Clone(tc.visits)
			state, status, _ := Next(top, tc.state, tc.visits, tc.result)
			if state != tc.wantState || status != tc.wantStatus {
				t.Errorf("got %s at %s, want %s at %s", status, state, tc.wantStatus, tc.wantState)
			}
			if !maps.Equal(before, tc.visits) {
				t.Errorf("Next changed its visits argument: %v, was %v", tc.visits, before)
			}
		})
	}
}

func TestNextCountsVisits(t *testing.T) {
	top := topology(t, research)
	_, _, visits := Next(top, "", nil, "")
	_, _, visits = Next(top, "scope", visits, "done")
	_, _, visits = Next(top, "plan", visits, "revise")
	want := map[string]int{"scope": 2, "plan": 1}
	if !maps.Equal(visits, want) {
		t.Errorf("visits are %v, want %v", visits, want)
	}
}

func TestNextFollowsAJumpOutOfALimit(t *testing.T) {
	top := topology(t, `{"name": "loop", "steps": [
		{"id": "try", "kind": "agent", "function": "try", "max_visits": 1,
		 "jumps": [{"on": "invalid", "to": "try"}, {"on": "limit", "to": "give-up"}]},
		{"id": "give-up", "kind": "agent", "function": "report"}
	]}`)
	state, status, _ := Next(top, "try", map[string]int{"try": 1}, "invalid")
	if state != "give-up" || status != Ready {
		t.Errorf("got %s at %s, want ready at give-up", status, state)
	}
}
