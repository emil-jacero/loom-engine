package view

import (
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// Drawing is the workflow drawing of a loaded workflow, with every shape
// placed and every line routed (design.md, Interface sheet, Drawing
// layout). The page only draws it: it places no shape of its own.
type Drawing struct {
	// Entry is the step a run starts at. Start is the centre of the start
	// mark above it.
	Entry string `json:"entry"`
	Start Point  `json:"start"`
	// Memory holds a mark for each memory the workflow declares, beside
	// the start mark, by name.
	Memory []MemoryMark `json:"memory"`
	Nodes  []Node       `json:"nodes"`
	// OptionalGates are the gates that a person can switch off at the start of
	// a run, as values of --without.
	OptionalGates []string `json:"optional_gates,omitempty"`
	Edges         []Edge   `json:"edges"`
	// Width and Height are the size of the whole drawing: every shape and
	// line lies inside it.
	Width  int `json:"width"`
	Height int `json:"height"`
}

// MemoryMark is the mark of a memory beside the start mark: its name, and
// Write when the workflow declares it with write. X and Y are its top left
// corner. Points is the route of its line from the start mark to it.
type MemoryMark struct {
	Name   string  `json:"name"`
	Write  bool    `json:"write"`
	X      int     `json:"x"`
	Y      int     `json:"y"`
	W      int     `json:"w"`
	H      int     `json:"h"`
	Points []Point `json:"points"`
}

// Node is one shape of a drawing: a step of the workflow, or one of the two
// ends of a run. X and Y are its top left corner.
type Node struct {
	ID   string `json:"id"`
	Kind string `json:"kind"` // agent, process, workflow, gate, deliver or abandon
	X    int    `json:"x"`
	Y    int    `json:"y"`
	W    int    `json:"w"`
	H    int    `json:"h"`
	// Memory, Secrets and Tools are those of an agent step: each memory that
	// the step takes, the step's secrets by argument name, and the step's
	// builtin_tools.
	Memory  []MemoryUse       `json:"memory,omitempty"`
	Secrets map[string]string `json:"secrets,omitempty"`
	Tools   []string          `json:"tools,omitempty"`
	// Workflow is the workflow whose run a workflow step starts, and Limit how
	// many of its runs may be open at the same time when it starts one for
	// every item of a list, or 0 when it starts one.
	Workflow string `json:"workflow,omitempty"`
	Limit    int    `json:"limit,omitempty"`
	// WhenOff is the answer of an optional gate that is switched off, and
	// empty for any other gate.
	WhenOff string `json:"when_off,omitempty"`
}

// MemoryUse is a memory as a step sees it: Write when the workflow
// declares it with write.
type MemoryUse struct {
	Name  string `json:"name"`
	Write bool   `json:"write,omitempty"`
}

// Edge is one way out of a step: an outcome of an agent step, or an answer
// at a gate, as Label, to the step or end it leads to. Back marks a loop,
// a line back to a step earlier on the path from the entry; MaxVisits is
// then the limit of visits of that step. Points is the route of the line.
type Edge struct {
	From      string  `json:"from"`
	To        string  `json:"to"`
	Label     string  `json:"label"`
	Back      bool    `json:"back,omitempty"`
	MaxVisits int     `json:"max_visits,omitempty"`
	Points    []Point `json:"points"`
}

// Point is a place in a drawing.
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Kinds of the two ends of a run in a drawing.
const (
	kindDeliver = kernel.TerminalDeliver
	kindAbandon = kernel.TerminalAbandon
)

// outcomes are the outcomes of an agent step, the closed set of the kernel,
// in the order a drawing shows them.
var outcomes = []kernel.Outcome{kernel.Done, kernel.Ask, kernel.Escalate, kernel.Limit, kernel.Invalid}

// The sizes of the drawing, in pixels.
const (
	margin     = 24
	agentW     = 320
	agentH     = 104
	gateW      = 240
	gateH      = 124
	endW       = 140
	endH       = 36
	rowGap     = 64  // between two rows of shapes
	colGap     = 80  // between two shapes of one row
	startRoom  = 28  // the height of the start mark
	memoryRow  = 50  // the height of each memory beside the start mark
	memoryH    = 40  // the height of a memory mark: its icon and two lines
	memoryText = 50  // left of a memory mark: its icon, before its text
	startGap   = 46  // between the start row and the entry
	loopRoom   = 120 // left of the shapes: the first loop line with its label
	loopLane   = 44  // left of that: each further loop line
	exitGap    = 26  // between a step and its cluster of ways to abandon
	glyphW     = 22  // one outcome mark in a cluster
	railGap    = 40  // between the widest cluster and the line down to abandon
	chipPad    = 18  // the padding of a label chip
	labelRoom  = 66  // right of the start mark, past its name: the word start
	memoryGap  = 48  // between the label of the start mark and the memory marks
)

// exit is one way out of a step: its label and where it leads.
type exit struct{ label, to string }

// exits gives the ways out of a step, as the kernel's Next takes them: an
// agent step has one for each outcome, a gate one for each answer and one
// for limit when it has a limit of visits. An outcome or answer that the
// step's on block does not map leads to abandon.
func exits(t kernel.Topology, s kernel.Step) []exit {
	var results []string
	if s.Kind == kernel.KindGate {
		results = slices.Clone(s.Answers)
		if s.MaxVisits > 0 {
			results = append(results, string(kernel.Limit))
		}
	} else {
		for _, o := range outcomes {
			results = append(results, string(o))
		}
	}
	out := make([]exit, 0, len(results))
	for _, r := range results {
		// Next with no visits yet never passes a limit, so it gives where
		// the result itself leads.
		state, status, _ := kernel.Next(t, s.ID, nil, r)
		to := state
		switch status {
		case kernel.Delivered:
			to = kindDeliver
		case kernel.Abandoned:
			to = kindAbandon
		}
		out = append(out, exit{label: r, to: to})
	}
	return out
}

// Layout lays out a loaded workflow as its drawing. The steps stand in rows
// from the entry down, each row one step further from the entry than the
// row above; a loop goes back up on the left; the ways to abandon of each
// step go right, through a cluster beside it, to one line down to the
// abandon end.
func Layout(wf kernel.LoadedWorkflow) Drawing {
	t := wf.Topology
	steps := map[string]kernel.Step{}
	for _, s := range t.Steps {
		steps[s.ID] = s
	}
	outs := map[string][]exit{}
	for _, s := range t.Steps {
		outs[s.ID] = exits(t, s)
	}

	// Walk the steps from the entry, depth first, in the order of their
	// ways out. A way to a step that the walk is still inside goes back.
	var order []string
	seen := map[string]bool{}
	inside := map[string]bool{}
	back := map[[2]string]bool{}
	var walk func(id string)
	walk = func(id string) {
		seen[id], inside[id] = true, true
		order = append(order, id)
		for _, e := range outs[id] {
			if _, ok := steps[e.to]; !ok {
				continue
			}
			switch {
			case inside[e.to]:
				back[[2]string{id, e.to}] = true
			case !seen[e.to]:
				walk(e.to)
			}
		}
		inside[id] = false
	}
	if _, ok := steps[t.Entry]; ok {
		walk(t.Entry)
	}
	// A loaded workflow reaches every step from its entry; a step it does
	// not reach still gets a place.
	for _, s := range t.Steps {
		if !seen[s.ID] {
			walk(s.ID)
		}
	}

	// The row of a step is its longest way forward from the entry. The
	// forward ways hold no cycle, so len(order) rounds settle it.
	rank := map[string]int{}
	for range order {
		for _, id := range order {
			for _, e := range outs[id] {
				if _, ok := steps[e.to]; ok && !back[[2]string{id, e.to}] {
					rank[e.to] = max(rank[e.to], rank[id]+1)
				}
			}
		}
	}
	deliverRank := -1
	hasAbandon := false
	for _, id := range order {
		for _, e := range outs[id] {
			switch e.to {
			case kindDeliver:
				deliverRank = max(deliverRank, rank[id]+1)
			case kindAbandon:
				hasAbandon = true
			}
		}
	}

	// The shapes, row by row.
	var rows [][]string
	for _, id := range order {
		for len(rows) <= rank[id] {
			rows = append(rows, nil)
		}
		rows[rank[id]] = append(rows[rank[id]], id)
	}
	if deliverRank >= 0 {
		for len(rows) <= deliverRank {
			rows = append(rows, nil)
		}
		rows[deliverRank] = append(rows[deliverRank], kindDeliver)
	}
	memory := memoryUses(t.Memory)
	nodes := map[string]*Node{}
	for _, id := range order {
		nodes[id] = stepNode(steps[id], memory)
	}
	if deliverRank >= 0 {
		nodes[kindDeliver] = &Node{ID: kindDeliver, Kind: kindDeliver, W: endW, H: endH}
	}
	loops := len(back)
	left := margin
	if loops > 0 {
		left += loopRoom + (loops-1)*loopLane
	}
	widest := 0
	for _, row := range rows {
		w := -colGap
		for _, id := range row {
			w += nodes[id].W + colGap
		}
		widest = max(widest, w)
	}
	centre := left + widest/2
	startY := margin + startRoom/2
	y := margin + max(startRoom, memoryRow*len(t.Memory)) + startGap
	rowBottom := make([]int, len(rows))
	for r, row := range rows {
		w, h := -colGap, 0
		for _, id := range row {
			w += nodes[id].W + colGap
			h = max(h, nodes[id].H)
		}
		x := centre - w/2
		for _, id := range row {
			n := nodes[id]
			n.X, n.Y = x, y+(h-n.H)/2
			x += n.W + colGap
		}
		y += h
		rowBottom[r] = y
		y += rowGap
	}
	bottom := y - rowGap

	// The line down to abandon runs right of every step and its cluster.
	right := left + widest
	rail := right + railGap
	for _, id := range order {
		if w := clusterWidth(steps[id], outs[id]); w > 0 {
			n := nodes[id]
			rail = max(rail, n.X+n.W+exitGap+w+railGap)
		}
	}
	if hasAbandon {
		ab := &Node{ID: kindAbandon, Kind: kindAbandon, W: endW, H: endH, X: rail - endW/2}
		if d, ok := nodes[kindDeliver]; ok && d.X+d.W+colGap <= ab.X {
			ab.Y = d.Y
		} else {
			ab.Y = bottom + rowGap
			bottom = ab.Y + ab.H
		}
		nodes[kindAbandon] = ab
	}

	// The lines.
	loopLeft := right
	for _, n := range nodes {
		loopLeft = min(loopLeft, n.X)
	}
	var edges []Edge
	lanes := map[[2]string]int{}
	for _, id := range order {
		from := nodes[id]
		for _, e := range outs[id] {
			to := nodes[e.to]
			edge := Edge{From: id, To: e.to, Label: e.label}
			switch {
			case e.to == kindAbandon:
				edge.Points = []Point{{from.X + from.W, mid(from)}, {rail, mid(from)}, {rail, to.Y}}
			case back[[2]string{id, e.to}]:
				edge.Back = true
				edge.MaxVisits = steps[e.to].MaxVisits
				// Each loop has a lane of its own; the ways of one step back
				// to one step share it.
				pair := [2]string{id, e.to}
				if _, ok := lanes[pair]; !ok {
					lanes[pair] = len(lanes)
				}
				x := loopLeft - loopRoom/2 - lanes[pair]*loopLane
				edge.Points = []Point{{from.X, mid(from)}, {x, mid(from)}, {x, mid(to)}, {to.X, mid(to)}}
			default:
				edge.Points = forward(from, to, rowBottom, rank, id, e.to, right)
			}
			edges = append(edges, edge)
		}
	}

	out := Drawing{Entry: t.Entry, Edges: edges, OptionalGates: t.OptionalGates(), Height: bottom + margin}
	if n, ok := nodes[t.Entry]; ok {
		out.Start = Point{n.X + n.W/2, startY}
	} else {
		out.Start = Point{centre, startY}
	}
	// The memory marks stand right of the label of the start mark, one
	// under another, each with a line from the end of that label.
	label := out.Start.X + labelRoom + textWidth(filepath.Base(wf.Dir), 16)
	wide := max(rail+endW/2, label)
	out.Memory = []MemoryMark{}
	for i, m := range memory {
		mark := MemoryMark{Name: m.Name, Write: m.Write, X: label + memoryGap, Y: out.Start.Y - startRoom/2 - 4 + i*memoryRow, H: memoryH}
		mark.W = memoryText + max(textWidth("memory "+m.Name, 14), textWidth(memorySub(m.Write), 12)) + 10
		mark.Points = []Point{{label, out.Start.Y}, {mark.X, mark.Y + memoryH/2 - 2}}
		out.Memory = append(out.Memory, mark)
		wide = max(wide, mark.X+mark.W)
	}
	out.Width = wide + margin
	ids := append(slices.Clone(order), kindDeliver, kindAbandon)
	for _, id := range ids {
		if n, ok := nodes[id]; ok {
			out.Nodes = append(out.Nodes, *n)
		}
	}
	if out.Edges == nil {
		out.Edges = []Edge{}
	}
	return out
}

// mid gives the height of the middle of a node.
func mid(n *Node) int { return n.Y + n.H/2 }

// forward routes a line down from one shape to a shape in a lower row:
// straight down when one stands under the other, else down, across in the
// gap under the row of from, and down. A line that passes a row goes down
// right of every shape.
func forward(from, to *Node, rowBottom []int, rank map[string]int, fromID, toID string, right int) []Point {
	fx, tx := from.X+from.W/2, to.X+to.W/2
	fr := rank[fromID]
	tr := len(rowBottom) - 1
	if toID != kindDeliver {
		tr = rank[toID]
	} else {
		for r := range rowBottom {
			if to.Y < rowBottom[r] {
				tr = r
				break
			}
		}
	}
	gap := rowBottom[fr] + rowGap/2
	switch {
	case tr == fr+1 && fx == tx:
		return []Point{{fx, from.Y + from.H}, {tx, to.Y}}
	case tr == fr+1:
		return []Point{{fx, from.Y + from.H}, {fx, gap}, {tx, gap}, {tx, to.Y}}
	}
	x := right + colGap/2
	above := rowBottom[tr-1] + rowGap/2
	return []Point{{fx, from.Y + from.H}, {fx, gap}, {x, gap}, {x, above}, {tx, above}, {tx, to.Y}}
}

// memoryUses gives every declared memory of a workflow, by name.
func memoryUses(decl map[string]kernel.MemoryDecl) []MemoryUse {
	var out []MemoryUse
	for _, name := range slices.Sorted(maps.Keys(decl)) {
		out = append(out, MemoryUse{Name: name, Write: decl[name].Write})
	}
	return out
}

// memorySub is the line under the name of a memory mark. The page writes
// the same text.
func memorySub(write bool) string {
	if write {
		return "read and write"
	}
	return "read"
}

// stepNode makes the shape of a step, sized for what it shows. A gate
// shows no memory, secrets or tools.
func stepNode(s kernel.Step, memory []MemoryUse) *Node {
	if s.Kind == kernel.KindGate {
		return &Node{ID: s.ID, Kind: kernel.KindGate, W: max(gateW, textWidth(s.ID, 16)+120), H: gateH, WhenOff: s.WhenOff}
	}
	// The steps of a stored run from before the declarations take every memory.
	var taken []MemoryUse
	for _, m := range memory {
		takes := s.Takes == nil || slices.Contains(s.Takes, kernel.Take{Memory: m.Name})
		if s.Kind == kernel.KindWorkflow {
			takes = slices.Contains(slices.Collect(maps.Values(s.Memory)), m.Name)
		}
		if takes {
			taken = append(taken, m)
		}
	}
	n := &Node{ID: s.ID, Kind: s.Kind, H: agentH, Memory: taken, Tools: slices.Clone(s.BuiltinTools), Workflow: s.Workflow}
	if s.Each != nil {
		n.Limit = s.Each.Limit
	}
	if len(s.Secrets) > 0 {
		n.Secrets = maps.Clone(s.Secrets)
	}
	if len(n.Tools) == 0 {
		n.Tools = nil
	}
	// The width holds the name beside the memory marks, and the row of
	// chips: the tools, then a chip for each secret.
	chips := 36
	if len(n.Tools) > 0 {
		chips += chipWidth(toolsText(n.Tools)) + 16
	}
	for _, arg := range slices.Sorted(maps.Keys(n.Secrets)) {
		chips += chipWidth(arg) + 16
	}
	name := 36 + textWidth(s.ID, 16) + 34*len(memory) + 12
	if s.Kind == kernel.KindWorkflow {
		// Its second line names the workflow, and says how many run at once.
		name = max(name, 36+textWidth("workflow step, "+s.Workflow+" for each item, 00 at a time", 13))
	}
	n.W = max(agentW, chips, name)
	return n
}

// toolsText is how a step names its tools on its chip: each name for up to
// three, else their count. The page writes the same text.
func toolsText(tools []string) string {
	if len(tools) > 3 {
		return strconv.Itoa(len(tools)) + " tools"
	}
	return strings.Join(tools, ", ")
}

// clusterWidth gives the width of the cluster of ways to abandon of a
// step: an outcome mark each for an agent step, a chip with the answer each
// for a gate (the mark of limit for its limit). Zero for a step with none.
func clusterWidth(s kernel.Step, outs []exit) int {
	w := 0
	for _, e := range outs {
		if e.to != kindAbandon {
			continue
		}
		if s.Kind == kernel.KindGate && e.label != string(kernel.Limit) {
			w += chipWidth(e.label) + 4
		} else {
			w += glyphW
		}
	}
	if w == 0 {
		return 0
	}
	return w + 8
}

// chipWidth guesses the width of a label chip with text at 11.5 pixels.
func chipWidth(text string) int { return textWidth(text, 11.5) + chipPad }

// textWidth guesses the width of text at a font size, as the page draws it.
func textWidth(text string, size float64) int {
	return int(float64(len([]rune(text))) * size * 0.58)
}
