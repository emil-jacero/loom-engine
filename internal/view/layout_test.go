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

	"github.com/emil-jacero/loom-engine/internal/manifesttest"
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
	if err := os.WriteFile(filepath.Join(dir, "workflow.json"), []byte(manifesttest.Declare(manifest, nil)), 0o644); err != nil {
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

func TestAStepShowsOnlyTheMemoryThatItTakes(t *testing.T) {
	const manifest = `{"schema": "loom.workflow/v1", "name": "two", "entry": "a",
		"memory": {"lessons": {"description": "The lessons."}},
		"steps": {
			"a": {"kind": "agent", "module": "./modules/a", "takes": [{"memory": "lessons"}], "gives": [], "on": {"done": "b"}},
			"b": {"kind": "agent", "module": "./modules/b", "takes": [], "gives": [], "on": {"done": "deliver"}}}}`
	d := layout(t, workflowFolder(t, t.TempDir(), "two", manifest, "a", "b"))
	if got := node(t, d, "a").Memory; !slices.Equal(got, []drawnMemory{{Name: "lessons"}}) {
		t.Errorf("the step a takes the memory lessons, and shows %v", got)
	}
	if got := node(t, d, "b").Memory; len(got) != 0 {
		t.Errorf("the step b takes no memory, and shows %v", got)
	}
}

// The memory marks beside the start mark (fix round 2, F30). Go places
// every shape and line of a drawing, the page places none: so the drawing
// gives a placed mark for each memory that the workflow declares, with the
// line from it to the start mark, and its width and height hold every mark
// and line. These tests read positions and sizes, but only to say where a
// shape must lie (inside the drawing, a line from a mark to the start), not
// how the drawing looks.

// placed is a drawing with the positions and sizes of its shapes and the
// routes of its lines: memory is the top-level list of memory marks, each
// with points, the route of its line to the start mark.
type placed struct {
	Start  point        `json:"start"`
	Memory []memoryMark `json:"memory"`
	Nodes  []placedNode `json:"nodes"`
	Edges  []placedEdge `json:"edges"`
	Width  int          `json:"width"`
	Height int          `json:"height"`
}

type point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// box is a placed shape: its top left corner and its size.
type box struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

type memoryMark struct {
	Name  string `json:"name"`
	Write bool   `json:"write"`
	box
	Points []point `json:"points"`
}

type placedNode struct {
	ID string `json:"id"`
	box
}

type placedEdge struct {
	From   string  `json:"from"`
	Label  string  `json:"label"`
	Points []point `json:"points"`
}

// startRow is half the height of the start mark: a line ends at the start
// mark when its end lies that close to the height of the start, and right
// of its left edge.
const startRow = 14

// placedLayout lays out a loaded workflow and reads it with its positions.
func placedLayout(t *testing.T, wf kernel.LoadedWorkflow) placed {
	t.Helper()
	raw, err := json.Marshal(view.Layout(wf))
	if err != nil {
		t.Fatal(err)
	}
	var p placed
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatalf("the drawing %s: %v", raw, err)
	}
	return p
}

// loadFolder loads a workflow folder as the kernel loads it.
func loadFolder(t *testing.T, dir string) kernel.LoadedWorkflow {
	t.Helper()
	wf, err := kernel.LoadWorkflow(dir)
	if err != nil {
		t.Fatalf("load %s: %v", dir, err)
	}
	return wf
}

// marks gives the name and write of each memory mark, by name.
func marks(p placed) []drawnMemory {
	var out []drawnMemory
	for _, m := range p.Memory {
		out = append(out, drawnMemory{Name: m.Name, Write: m.Write})
	}
	slices.SortFunc(out, func(a, b drawnMemory) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

func (b box) holds(q point) bool {
	return q.X >= b.X && q.X <= b.X+b.W && q.Y >= b.Y && q.Y <= b.Y+b.H
}

// inside reports whether a point lies in a drawing of the size w by h.
func inside(q point, w, h int) bool { return q.X >= 0 && q.Y >= 0 && q.X <= w && q.Y <= h }

// boxInside reports whether a shape lies whole in a drawing of the size w by h.
func boxInside(b box, w, h int) bool {
	return inside(point{b.X, b.Y}, w, h) && inside(point{b.X + b.W, b.Y + b.H}, w, h)
}

func TestTheDrawingPlacesAMarkForEachMemoryOfTheWorkflow(t *testing.T) {
	// Scenario: A gate and a loop are drawn
	// Fails when: the drawing of gate-loop gives no placed memory mark for its memory lessons or notes, a mark of a memory it does not declare, a mark with no size, or shows lessons as only read or notes as written, so the page must place the memory marks itself
	p := placedLayout(t, loadFolder(t, workflowFolder(t, t.TempDir(), "gate-loop", gateLoop, "draft", "publish")))
	want := []drawnMemory{{Name: "lessons", Write: true}, {Name: "notes"}}
	if got := marks(p); !slices.Equal(got, want) {
		t.Fatalf("the memory marks are %+v, want %+v", got, want)
	}
	for _, m := range p.Memory {
		if m.W <= 0 || m.H <= 0 {
			t.Errorf("the memory mark %s has the size %d by %d, want a size", m.Name, m.W, m.H)
		}
	}
}

func TestTheDrawingOfRecallPlacesAMarkForItsWrittenMemory(t *testing.T) {
	// Scenario: Every workflow of the repo is drawn
	// Fails when: the drawing of the repo workflow recall gives no placed mark of its memory recall, more than that one, a mark with no size, or shows recall, which recall declares with write, as only read
	p := placedLayout(t, loadFolder(t, filepath.Join(repoWorkflows, "recall")))
	if got, want := marks(p), []drawnMemory{{Name: "recall", Write: true}}; !slices.Equal(got, want) {
		t.Fatalf("the memory marks are %+v, want %+v", got, want)
	}
	if m := p.Memory[0]; m.W <= 0 || m.H <= 0 {
		t.Fatalf("the memory mark recall has the size %d by %d, want a size", m.W, m.H)
	}
}

func TestEachMemoryMarkHasALineToTheStartMark(t *testing.T) {
	// Scenario: A gate and a loop are drawn
	// Fails when: a memory mark of gate-loop has no line of its own, or its line does not run from the mark (one end on or in its box) to the start mark (the other end at the height of the start and right of its left edge)
	p := placedLayout(t, loadFolder(t, workflowFolder(t, t.TempDir(), "gate-loop", gateLoop, "draft", "publish")))
	if len(p.Memory) != 2 {
		t.Fatalf("the drawing gives %d memory marks, want 2, for lessons and notes", len(p.Memory))
	}
	atStart := func(q point) bool {
		return q.Y >= p.Start.Y-startRow && q.Y <= p.Start.Y+startRow && q.X >= p.Start.X-startRow
	}
	for _, m := range p.Memory {
		n := len(m.Points)
		if n < 2 {
			t.Errorf("the memory mark %s has the line %v, want a line of at least two points", m.Name, m.Points)
			continue
		}
		first, last := m.Points[0], m.Points[n-1]
		if !(m.holds(first) && atStart(last)) && !(m.holds(last) && atStart(first)) {
			t.Errorf("the line of the memory mark %s at %+v runs %v, want it from the mark to the start mark at %+v", m.Name, m.box, m.Points, p.Start)
		}
	}
}

func TestEveryMarkAndLineOfADrawingLiesInsideItsSize(t *testing.T) {
	// Scenario: Every workflow of the repo is drawn
	// Fails when: a workflow that declares memory gets fewer memory marks than it declares, or a memory mark, the line of one, a shape or a line of an edge lies past the width or height that Layout gives, so the page must widen the drawing to fit it
	dirs := map[string]string{"gate-loop": workflowFolder(t, t.TempDir(), "gate-loop", gateLoop, "draft", "publish")}
	for _, name := range repoFolders(t) {
		dirs[name] = filepath.Join(repoWorkflows, name)
	}
	for name, dir := range dirs {
		t.Run(name, func(t *testing.T) {
			wf := loadFolder(t, dir)
			p := placedLayout(t, wf)
			if len(p.Memory) != len(wf.Topology.Memory) {
				t.Fatalf("the drawing gives %d memory marks, want one for each of the %d memories the workflow declares", len(p.Memory), len(wf.Topology.Memory))
			}
			w, h := p.Width, p.Height
			for _, m := range p.Memory {
				if !boxInside(m.box, w, h) {
					t.Errorf("the memory mark %s at %+v lies past the drawing of %d by %d", m.Name, m.box, w, h)
				}
				for _, q := range m.Points {
					if !inside(q, w, h) {
						t.Errorf("the line of the memory mark %s runs to %+v, past the drawing of %d by %d", m.Name, q, w, h)
					}
				}
			}
			if !inside(p.Start, w, h) {
				t.Errorf("the start mark at %+v lies past the drawing of %d by %d", p.Start, w, h)
			}
			for _, n := range p.Nodes {
				if !boxInside(n.box, w, h) {
					t.Errorf("the shape %s at %+v lies past the drawing of %d by %d", n.ID, n.box, w, h)
				}
			}
			for _, e := range p.Edges {
				for _, q := range e.Points {
					if !inside(q, w, h) {
						t.Errorf("the line %s %s runs to %+v, past the drawing of %d by %d", e.From, e.Label, q, w, h)
					}
				}
			}
		})
	}
}
