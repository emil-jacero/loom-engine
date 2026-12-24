package kernel

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

const repoStep = `{"id": "fetch", "kind": "process", "module": "./modules/fetch", "takes": [{"memory": "repo"}], "gives": [],
	"grants": [{"connection": "forge", "acts": ["push"], "on": ["{memory:repo/repo}#loom/{run}"]},
		{"hosts": ["pypi.org", "{memory:repo/hosts}"]}, {"hosts": ["{memory:repo/more}"]}]}`

const repoMemory = `"memory": {"repo": {"description": "What a person says about the repo."}}`

// grantsRunner keeps the grants with which each step was launched.
type grantsRunner struct {
	Runner
	got [][]Grant
}

func (r *grantsRunner) Launch(_ context.Context, _ string, s Step, _ []byte, _ Folders) ([]byte, error) {
	r.got = append(r.got, s.Grants)
	return []byte(`{"outcome": "done", "output": {}}`), nil
}

func TestAGrantReadsAValueOfAMemory(t *testing.T) {
	// Fails when: a step is launched with the place of a value in its grants, or with another value than the bound memory holds
	top, err := ParseManifest(manifestOf(repoStep, repoMemory))
	if err != nil {
		t.Fatal(err)
	}
	for content, want := range map[string][]Grant{
		`{"repo": "me/shop", "hosts": ["files.pythonhosted.org"]}`: {
			{Connection: "forge", Acts: []string{"push"}, On: []string{"me/shop#loom/{run}"}},
			{Hosts: []string{"pypi.org", "files.pythonhosted.org"}}}, // the last grant names no host and is gone
		`{"repo": "me/*", "hosts": []}`:               nil,
		`{"repo": "me/shop#main"}`:                    nil,
		`{"repo": ["me/shop"]}`:                       nil,
		`{"hosts": []}`:                               nil,
		`{"repo": "me/shop", "hosts": "pypi.org"}`:    nil,
		`{"repo": "me/shop", "hosts": ["https://a"]}`: nil,
		`no JSON`: nil,
	} {
		h := newHarness(t, top, nil)
		runner := &grantsRunner{}
		h.kernel.Runner = runner
		digest, err := h.kernel.Artifacts.Put([]byte(content))
		if err != nil {
			t.Fatal(err)
		}
		h.store.Artifacts = h.kernel.Artifacts
		r := NewRun(NewRunID(), "module", "digest", top, []byte(`{}`))
		r.Memory = map[string]BoundMemory{"repo": {Artifact: "shop", Revision: 1, Digest: digest}}
		if err := h.store.CreateRun(r); err != nil {
			t.Fatal(err)
		}
		h.drain()
		got, _, err := h.store.Get(r.ID)
		if err != nil {
			t.Fatal(err)
		}
		if want == nil {
			if len(runner.got) != 0 || got.Status != Abandoned {
				t.Errorf("%s: launched with %+v, and the run is %s", content, runner.got, got.Status)
			}
			continue
		}
		if len(runner.got) != 1 || !reflect.DeepEqual(runner.got[0], want) || got.Status != Delivered {
			t.Errorf("%s: launched with %+v, and the run is %s", content, runner.got, got.Status)
		}
	}
	if step, _ := top.Step("fetch"); step.Grants[0].On[0] != "{memory:repo/repo}#loom/{run}" {
		t.Errorf("the topology itself was changed: %+v", step.Grants)
	}
}

func TestAGrantThatReadsAMemoryIsChecked(t *testing.T) {
	// Fails when: a workflow is taken whose step could choose what it may reach, or whose grant reads what is not there
	step := func(takes, entry string) string {
		return `{"id": "fetch", "kind": "process", "module": "./modules/fetch", "takes": [` + takes + `], "gives": [],
			"grants": [{"connection": "forge", "acts": ["read"], "on": ["` + entry + `"]}]}`
	}
	taken := `{"memory": "repo"}`
	for _, c := range []struct{ takes, entry, memory, want string }{
		{taken, "{memory:repo/repo}", repoMemory, ""},
		{taken, "{memory:other/repo}", repoMemory, `the memory "other", which the workflow does not declare`},
		{``, "{memory:repo/repo}", repoMemory, "does not take it"},
		{taken, "{memory:repo}", repoMemory, "names no value of a memory"},
		{taken, "{memory.repo/repo}", repoMemory, "names no value of a memory"},
		{taken, "{memory:repo/repo}", `"memory": {"repo": {"description": "d", "write": true}}`, "a step would choose what it may reach"},
		{taken, "{memory:repo/repo}", `"memory": {"repo": {"description": "d", "media_type": "image/png"}}`, "is a file and no JSON"},
	} {
		_, err := ParseManifest(manifestOf(step(c.takes, c.entry), c.memory))
		if (c.want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s with %s: got %v, want %q", c.entry, c.memory, err, c.want)
		}
	}
	hosts := strings.Replace(repoStep, `"{memory:repo/hosts}"`, `"x{memory:repo/hosts}"`, 1)
	if _, err := ParseManifest(manifestOf(hosts, repoMemory)); err == nil {
		t.Error("an entry of hosts that is more than the value of a memory is taken")
	}
}

func TestAnInnerWorkflowReadsTheMemoryThatItsStepBinds(t *testing.T) {
	// Fails when: an inner step gets a grant from another memory than the one that the outer grants were given for
	inner := strings.Replace(itemWorkflow, `"takes": [{"input": "question"}, {"input": "prompt"}],`,
		`"takes": [{"memory": "repo"}], "grants": [{"hosts": ["{memory:repo/hosts}"]}],`, 1)
	inner = strings.Replace(inner, `"entry": "rate",`, `"entry": "rate", "memory": {"repo": {"description": "d"}},`, 1)
	outer := func(step string) string {
		out := strings.Replace(listWorkflow, `"workflow": "item",`, `"workflow": "item", `+step, 1)
		return strings.Replace(out, `"entry": "score",`, `"entry": "score", "memory": {"shop": {"description": "d"}, "other": {"description": "d"}},`, 1)
	}
	for step, want := range map[string]string{
		`"memory": {"repo": "shop"}, "grants": [{"hosts": ["{memory:shop/hosts}"]}],`:  "",
		`"memory": {"repo": "other"}, "grants": [{"hosts": ["{memory:shop/hosts}"]}],`: `may read from the host "{memory:other/hosts}"`,
		`"grants": [{"hosts": ["{memory:shop/hosts}"]}],`:                              "which this step does not bind",
	} {
		wf, err := loadList(t, outer(step), inner)
		if (want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", step, err, want)
		}
		if err != nil {
			continue
		}
		read := func(memory string) (string, error) {
			if memory != "shop" {
				return "", errors.New("asked for " + memory)
			}
			return `{"hosts": ["pypi.org"]}`, nil
		}
		got, err := wf.Topology.GrantsWithMemory(read)
		if err != nil {
			t.Fatal(err)
		}
		if score, _ := got.Step("score"); score.Inner.Topology.Steps[1].Grants[0].Hosts[0] != "pypi.org" || score.Grants[0].Hosts[0] != "pypi.org" {
			t.Errorf("got %+v", score)
		}
		if score, _ := wf.Topology.Step("score"); score.Inner.Topology.Steps[1].Grants[0].Hosts[0] == "pypi.org" {
			t.Error("the topology of the run was changed, and not a copy")
		}
	}
}

// The digest of a visit counts a grant with the value that was put in: another
// repo is another step, and a revision that says the same about the repo is not.
func TestTheDigestOfAVisitHoldsTheValueOfAGrant(t *testing.T) {
	top, err := ParseManifest(manifestOf(repoStep, repoMemory))
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, withCodeIn(top, codeFolder(t)), nil)
	h.kernel.Runner = &grantsRunner{}
	h.store.Artifacts = h.kernel.Artifacts
	made := func(content string) MadeFrom {
		t.Helper()
		digest, err := h.kernel.Artifacts.Put([]byte(content))
		if err != nil {
			t.Fatal(err)
		}
		r := NewRun(NewRunID(), "module", "digest", top, []byte(`{}`))
		r.Memory = map[string]BoundMemory{"repo": {Artifact: "shop", Revision: 1, Digest: digest}}
		if err := h.store.CreateRun(r); err != nil {
			t.Fatal(err)
		}
		h.drain()
		return h.visits(r.ID)[0].Made
	}
	first := made(`{"repo": "me/shop"}`)
	other, same := made(`{"repo": "me/other"}`), made(`{"repo": "me/shop", "test": "make test"}`)
	if other.Step == first.Step {
		t.Error("a grant on another repo gives the same digest of the step")
	}
	if same.Step != first.Step || same.Took["memory/repo"] == first.Took["memory/repo"] {
		t.Errorf("another text about the same repo: got %+v, first %+v", same, first)
	}
}
