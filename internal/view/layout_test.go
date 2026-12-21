package view_test

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The tests of the drawing layout (design.md, Seam map): a loaded workflow
// in, shapes and lines out, with a golden file for each workflow folder under
// workflows/ and one for a workflow with a gate and a loop. They read the
// drawing as the page gets it, as JSON, under the names of the interface
// sheet: nodes (id, kind, and for an agent its memory, secrets and tools) and
// edges (from, to, label, back and max_visits). They read no position and no
// size: where a shape sits is how the drawing looks, which no test proves.

// repoWorkflows is the repo's workflows folder, seen from this package.
const repoWorkflows = "../../workflows"

// goldenDir holds the golden drawing of each workflow, as <folder>.json.
const goldenDir = "testdata/golden"

// drawing is the part of a drawing that the tests compare.
type drawing struct {
	Nodes []drawnNode `json:"nodes"`
	Edges []drawnEdge `json:"edges"`
}

type drawnNode struct {
	ID      string            `json:"id"`
	Kind    string            `json:"kind"`
	Memory  []drawnMemory     `json:"memory,omitempty"`
	Secrets map[string]string `json:"secrets,omitempty"`
	Tools   []string          `json:"tools,omitempty"`
}

type drawnMemory struct {
	Name  string `json:"name"`
	Write bool   `json:"write,omitempty"`
}

type drawnEdge struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Label     string `json:"label"`
	Back      bool   `json:"back,omitempty"`
	MaxVisits int    `json:"max_visits,omitempty"`
}

// readDrawing reads a drawing from its JSON and puts it in one order: the
// nodes by id, the edges by from and then label, a node's memory by name and
// its tools by name. The order of the JSON is how the drawing looks.
func readDrawing(t *testing.T, raw []byte) drawing {
	t.Helper()
	var d drawing
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatalf("the drawing %s: %v", raw, err)
	}
	slices.SortFunc(d.Nodes, func(a, b drawnNode) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(d.Edges, func(a, b drawnEdge) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.Label, b.Label))
	})
	for i := range d.Nodes {
		slices.SortFunc(d.Nodes[i].Memory, func(a, b drawnMemory) int { return cmp.Compare(a.Name, b.Name) })
		slices.Sort(d.Nodes[i].Tools)
	}
	return d
}

// text is the drawing as indented JSON, to compare and to print.
func (d drawing) text(t *testing.T) string {
	t.Helper()
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// layout loads the workflow folder as the kernel loads it, and lays it out.
func layout(t *testing.T, dir string) drawing {
	t.Helper()
	wf, err := kernel.LoadWorkflow(dir)
	if err != nil {
		t.Fatalf("load %s: %v", dir, err)
	}
	raw, err := json.Marshal(view.Layout(wf))
	if err != nil {
		t.Fatal(err)
	}
	return readDrawing(t, raw)
}

// golden reads the golden drawing of name, and reports whether it exists.
func golden(t *testing.T, name string) (drawing, bool) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(goldenDir, name+".json"))
	if os.IsNotExist(err) {
		return drawing{}, false
	}
	if err != nil {
		t.Fatal(err)
	}
	return readDrawing(t, raw), true
}

// sameAsGolden fails when got is not the golden drawing of name.
func sameAsGolden(t *testing.T, name string, got drawing) {
	t.Helper()
	want, ok := golden(t, name)
	if !ok {
		t.Fatalf("the workflow %s has no golden file %s", name, filepath.Join(goldenDir, name+".json"))
	}
	if g, w := got.text(t), want.text(t); g != w {
		t.Errorf("the drawing of %s differs from its golden file\ngot:\n%s\nwant:\n%s", name, g, w)
	}
}

// repoFolders lists the folders under workflows/ that hold a workflow.json.
func repoFolders(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(repoWorkflows)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(repoWorkflows, e.Name(), "workflow.json")); err == nil {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		t.Fatalf("no workflow folder under %s", repoWorkflows)
	}
	return names
}

// workflowFolder writes the workflow folder name under root, with its
// workflow.json and a Dagger module folder ./modules/<m> for each of modules,
// so that the kernel loads it.
func workflowFolder(t *testing.T, root, name, manifest string, modules ...string) string {
	t.Helper()
	dir := filepath.Join(root, name)
	for _, m := range modules {
		mod := filepath.Join(dir, "modules", m)
		if err := os.MkdirAll(mod, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(mod, "dagger-module.toml"), []byte("name = \""+m+"\"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "workflow.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// gateLoop is a workflow whose gate answer revise leads back to an earlier
// step with a limit of three visits. Its gate has an answer, drop, that its
// on block does not map. Its first step has a secret and two tools, and the
// workflow has a memory with write and one without.
const gateLoop = `{
  "schema": "loom.workflow/v1",
  "name": "gate-loop",
  "entry": "draft",
  "steps": {
    "draft": {
      "kind": "agent",
      "module": "./modules/draft",
      "max_visits": 3,
      "secrets": {"api_key": "DRAFT_KEY"},
      "builtin_tools": ["ReadTrace", "ListMethods"],
      "on": {"done": "review", "ask": "abandon"}
    },
    "review": {
      "kind": "gate",
      "answers": ["approve", "revise", "drop"],
      "on": {"approve": "publish", "revise": "draft"}
    },
    "publish": {
      "kind": "agent",
      "module": "./modules/publish",
      "builtin_tools": [],
      "on": {"done": "deliver"}
    }
  },
  "memory": {
    "lessons": {"description": "The lessons of earlier runs.", "write": true},
    "notes": {"description": "Notes that a person keeps."}
  }
}`

// gateLoopDrawing lays out gateLoop.
func gateLoopDrawing(t *testing.T) drawing {
	t.Helper()
	return layout(t, workflowFolder(t, t.TempDir(), "gate-loop", gateLoop, "draft", "publish"))
}

// edgesFrom gives the edges of d that leave from.
func edgesFrom(d drawing, from string) []drawnEdge {
	var out []drawnEdge
	for _, e := range d.Edges {
		if e.From == from {
			out = append(out, e)
		}
	}
	return out
}

// node gives the node id of d.
func node(t *testing.T, d drawing, id string) drawnNode {
	t.Helper()
	for _, n := range d.Nodes {
		if n.ID == id {
			return n
		}
	}
	t.Fatalf("the drawing has no node %s:\n%s", id, d.text(t))
	return drawnNode{}
}

func TestEachWorkflowOfTheRepoIsLaidOutAsItsGoldenFile(t *testing.T) {
	// Scenario: Every workflow of the repo is drawn
	// Fails when: a workflow folder under workflows/ has no golden file in testdata/golden, or its layout differs from that file in a node, the kind of a node, the memory, secrets or tools of a step, or an edge with its from, to, label, back mark or limit
	for _, name := range repoFolders(t) {
		t.Run(name, func(t *testing.T) {
			if _, ok := golden(t, name); !ok {
				t.Fatalf("the workflow folder %s has no golden file %s: a new workflow needs one", name, filepath.Join(goldenDir, name+".json"))
			}
			sameAsGolden(t, name, layout(t, filepath.Join(repoWorkflows, name)))
		})
	}
}

func TestAWorkflowWithAGateAndALoopIsLaidOutAsItsGoldenFile(t *testing.T) {
	// Scenario: A gate and a loop are drawn
	// Fails when: the layout of the gate-loop workflow differs from testdata/golden/gate-loop.json, as when an end, an outcome that the on block does not map, or the unmapped answer drop is left out
	sameAsGolden(t, "gate-loop", gateLoopDrawing(t))
}

func TestAGateHasOneExitForEachAnswer(t *testing.T) {
	// Scenario: A gate and a loop are drawn
	// Fails when: the gate review is not of the kind gate, has no exit or more than one for one of its answers approve, revise and drop, has an exit for something that is not one of its answers, or its answer drop, which its on block does not map, does not lead to abandon
	d := gateLoopDrawing(t)
	if k := node(t, d, "review").Kind; k != "gate" {
		t.Errorf("review is of the kind %q, want gate", k)
	}
	got := map[string][]string{}
	for _, e := range edgesFrom(d, "review") {
		got[e.Label] = append(got[e.Label], e.To)
	}
	want := map[string][]string{"approve": {"publish"}, "revise": {"draft"}, "drop": {"abandon"}}
	if !sameExits(got, want) {
		t.Errorf("the exits of review are %v, want %v", got, want)
	}
}

// sameExits reports whether two maps of a label to its targets are equal.
func sameExits(got, want map[string][]string) bool {
	if len(got) != len(want) {
		return false
	}
	for k, w := range want {
		if !slices.Equal(got[k], w) {
			return false
		}
	}
	return true
}

func TestALoopIsALineBackToItsTargetMarkedWithItsLimit(t *testing.T) {
	// Scenario: A gate and a loop are drawn
	// Fails when: the edge revise from review to draft is not marked back or does not carry the limit 3 of draft, or an edge that goes forward (draft done to review, review approve to publish, an edge to an end) is marked back or carries a limit
	d := gateLoopDrawing(t)
	var back []drawnEdge
	for _, e := range d.Edges {
		if e.Back || e.MaxVisits != 0 {
			back = append(back, e)
		}
	}
	want := []drawnEdge{{From: "review", To: "draft", Label: "revise", Back: true, MaxVisits: 3}}
	if !slices.Equal(back, want) {
		t.Errorf("the edges marked back or with a limit are %+v, want %+v", back, want)
	}
}

func TestAStepShowsItsMemoryItsSecretsAndItsTools(t *testing.T) {
	// Scenario: A gate and a loop are drawn
	// Fails when: an agent step leaves out a memory of the workflow, shows a memory without write as written or the memory lessons with write as only read, leaves out its secret api_key with DRAFT_KEY or one of its tools ReadTrace and ListMethods, shows a tool or secret on a step that has none, or shows memory, secrets or tools on the gate
	d := gateLoopDrawing(t)
	cases := []drawnNode{
		{
			ID: "draft", Kind: "agent",
			Memory:  []drawnMemory{{Name: "lessons", Write: true}, {Name: "notes"}},
			Secrets: map[string]string{"api_key": "DRAFT_KEY"},
			Tools:   []string{"ListMethods", "ReadTrace"},
		},
		{
			ID: "publish", Kind: "agent",
			Memory: []drawnMemory{{Name: "lessons", Write: true}, {Name: "notes"}},
		},
		{ID: "review", Kind: "gate"},
	}
	for _, want := range cases {
		t.Run(want.ID, func(t *testing.T) {
			got := drawing{Nodes: []drawnNode{node(t, d, want.ID)}}.text(t)
			if w := (drawing{Nodes: []drawnNode{want}}).text(t); got != w {
				t.Errorf("the step %s is shown as\n%s\nwant\n%s", want.ID, got, w)
			}
		})
	}
}
