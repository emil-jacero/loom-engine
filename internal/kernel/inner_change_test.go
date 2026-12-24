package kernel

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stoppedLaunch is a runner whose launch lasts until the kernel stops.
type stoppedLaunch struct{ begun chan struct{} }

func (r stoppedLaunch) Launch(ctx context.Context, _ string, _ Step, _ []byte, _ Folders) ([]byte, error) {
	r.begun <- struct{}{}
	<-ctx.Done()
	return nil, ctx.Err()
}

// A stop of the kernel is no failure of the step, however often it comes, and
// whether the kernel was killed or stopped in good order.
func TestAStopOfTheKernelIsNoFailedLaunch(t *testing.T) {
	for name, stop := range map[string]func(h *harness, r Run){
		"killed": func(h *harness, r Run) {
			if err := h.store.Begin(h.get(r.ID), []byte(`{}`)); err != nil {
				h.t.Fatal(err)
			}
			h.open()
			if err := h.store.Requeue(); err != nil {
				h.t.Fatal(err)
			}
		},
		"stopped": func(h *harness, r Run) {
			ctx, cancel := context.WithCancel(context.Background())
			runner := stoppedLaunch{make(chan struct{})}
			h.kernel.Runner = runner
			defer cancel()
			ended := make(chan error, 1)
			go func() { ended <- h.kernel.Serve(ctx, 0, true) }()
			select {
			case <-runner.begun:
			case err := <-ended:
				h.t.Fatalf("the kernel launched nothing more: %v, the run is %s", err, h.get(r.ID).Status)
			}
			cancel()
			if err := <-ended; err != nil {
				h.t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, topology(t, toy), map[string][]reply{
				"first": {{out: "no envelope"}, ok(`{"x": 1}`)},
			})
			r := h.start()
			for range 3 {
				stop(h, r)
			}
			// One failed launch still leaves room for a second.
			h.open()
			h.drain()
			h.expect(r.ID, Waiting, "check")
			if got := h.get(r.ID); got.Launches != 0 || got.Cut != 0 {
				t.Errorf("after the step the run has %d launches and %d cut, want none of the next step", got.Launches, got.Cut)
			}
		})
	}
}

func TestTwoFailedLaunchesEndAStepAlsoWithAStopBetweenThem(t *testing.T) {
	h := newHarness(t, topology(t, toy), map[string][]reply{"first": {{out: "no"}, {out: "no"}, ok(`{"x": 1}`)}})
	r := h.start()
	if err := h.store.Begin(h.get(r.ID), []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	h.open()
	h.drain()
	h.expect(r.ID, Abandoned, "alpha")
	if _, why := h.lastStep(r.ID); why != "2 launches returned no valid envelope" {
		t.Errorf("error = %q", why)
	}
}

// Two items of one list get the same program, or the second gets none.
func TestAnInnerRunIsNotStartedOnAModuleThatChanged(t *testing.T) {
	for name, c := range map[string]struct {
		change func(t *testing.T, module, dep string)
		want   string
	}{
		"edited": {func(t *testing.T, module, _ string) { writeFile(t, filepath.Join(module, "main.py"), "# new\n") }, "has changed since the outer run started"},
		"a package that it uses": {func(t *testing.T, _, dep string) { writeFile(t, filepath.Join(dep, "a.py"), "# new\n") },
			"has changed since the outer run started"},
		"removed": {func(t *testing.T, module, _ string) {
			if err := os.RemoveAll(module); err != nil {
				t.Fatal(err)
			}
		}, "cannot be read as it was when the outer run started"},
		"nothing": {func(*testing.T, string, string) {}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			root := writeWorkflows(t, map[string]string{"list": strings.Replace(eachWorkflow, `"limit": 2`, `"limit": 1`, 1), "item": itemWorkflow})
			module, dep := filepath.Join(root, "modules", "rate"), filepath.Join(root, "modules", "shared")
			writeFile(t, filepath.Join(dep, "a.py"), "# old\n")
			writeFile(t, filepath.Join(module, "pyproject.toml"), "[tool.uv.sources]\nshared = { path = \"../shared\" }\n")
			wf, err := LoadWorkflow(filepath.Join(root, "list"))
			if err != nil {
				t.Fatal(err)
			}
			h := newHarness(t, wf.Topology, map[string][]reply{"rate": {rated("1"), rated("2")}, "sort": {ok(`{"sorted": []}`)}})
			r := NewRun(NewRunID(), "module", "digest", wf.Topology, []byte(`{"question": "a\nbb"}`))
			if err := h.store.CreateRun(r); err != nil {
				t.Fatal(err)
			}
			h.drain()
			first := h.inner(r.ID)[0].Run
			h.expect(first, Waiting, "check")
			c.change(t, module, dep)
			h.answer(first, "approve", "")
			h.drain()
			second := h.inner(r.ID)[1].Run
			if c.want == "" {
				h.expect(second, Waiting, "check")
				return
			}
			h.expect(second, Abandoned, "rate")
			if n := len(h.runner.calls); n != 1 {
				t.Errorf("%d launches, want only that of the first item", n)
			}
			if _, why := h.lastStep(r.ID); !strings.Contains(why, "item 2 (bb)") || !strings.Contains(why, c.want) {
				t.Errorf("the outer step says %q, want the item and %q", why, c.want)
			}
		})
	}
}

func TestAnEmptyItemStartsNoRun(t *testing.T) {
	for _, list := range []string{`["a", null]`, `["a", " "]`} {
		h, _, r := eachHarness(t, eachWorkflow, itemWorkflow, list)
		h.drain()
		h.expect(r.ID, Abandoned, "score")
		if _, why := h.lastStep(r.ID); !strings.Contains(why, "the item 2 of") || len(h.inner(r.ID)) != 0 {
			t.Errorf("%s: error = %q with %d inner runs, want the item 2 and no run", list, why, len(h.inner(r.ID)))
		}
	}
}

func TestAListRefusesWhatWouldBeLost(t *testing.T) {
	memory := strings.Replace(itemWorkflow, `"entry": "rate"`, `"entry": "rate", "memory": {"notes": {"description": "n", "write": true}}`, 1)
	bound := strings.Replace(strings.Replace(eachWorkflow, `"entry":`, `"memory": {"notes": {"description": "n", "write": true}}, "entry":`, 1),
		`"workflow": "item",`, `"workflow": "item", "memory": {"notes": "notes"},`, 1)
	if _, err := loadList(t, bound, memory); err == nil || !strings.Contains(err.Error(), `writes to its memory "notes", for every item of a list`) {
		t.Errorf("a memory that every item writes: error = %v", err)
	}
	wf, err := loadList(t, eachWorkflow, memory)
	if err != nil {
		t.Fatal(err)
	}
	if got := wf.Topology.UnboundMemory(); len(got) != 1 || !strings.Contains(got[0], `does not bind the memory "notes"`) {
		t.Errorf("unbound memory = %q, want notes", got)
	}
	kind := strings.Replace(strings.Replace(eachWorkflow, `"entry":`, `"kinds": {"rating": {"fields": {"n": {"at": "/n", "type": "number"}}}}, "entry":`, 1),
		`{"name": "score", "media_type"`, `{"name": "score", "kind": "rating", "media_type"`, 1)
	if _, err := loadList(t, kind, itemWorkflow); err == nil || !strings.Contains(err.Error(), "a list has no fields") {
		t.Errorf("a list with a kind that has fields: error = %v", err)
	}
}

func TestAnOptionalGateWithASlashInItsIdIsSwitchedOff(t *testing.T) {
	top := Topology{Name: "slash", Steps: []Step{{ID: "a/b", Kind: KindGate, Optional: true, Answers: []string{"yes"}, WhenOff: "yes"}}}
	if err := top.SwitchOff("a/b"); err != nil || !top.Steps[0].Off {
		t.Errorf("off = %v, %v, want the gate a/b off", top.Steps[0].Off, err)
	}
}

// A program that reads only the news knows where every run stands, also those
// inside another one and those whose gate is off.
func TestTheNewsKnowsWhereEachInnerRunStands(t *testing.T) {
	for name, off := range map[string]bool{"abandoned at the gates": false, "with the gate off": true} {
		t.Run(name, func(t *testing.T) {
			wf, err := loadList(t, eachWorkflow, optionalItem)
			if err != nil {
				t.Fatal(err)
			}
			if off {
				if err := wf.Topology.SwitchOff("score/check"); err != nil {
					t.Fatal(err)
				}
			}
			h := newHarness(t, wf.Topology, map[string][]reply{"rate": {rated("1")}, "sort": {ok(`{"sorted": []}`)}})
			r := NewRun(NewRunID(), "module", "digest", wf.Topology, []byte(`{"question": "a\nbb\nccc"}`))
			if err := h.store.CreateRun(r); err != nil {
				t.Fatal(err)
			}
			check := func(when string, runs int) {
				t.Helper()
				news, err := h.store.NewsAfter(0, 1000)
				if err != nil {
					t.Fatal(err)
				}
				said, gates := map[string]RunNews{}, map[string]string{}
				for _, n := range news {
					var run RunNews
					var gate GateNews
					switch n.Name {
					case NewsRun:
						err = json.Unmarshal(n.Fields, &run)
						said[run.Run] = run
					case NewsGate:
						err = json.Unmarshal(n.Fields, &gate)
						gates[gate.Run] = gate.State
					}
					if err != nil {
						t.Fatal(err)
					}
				}
				all, err := h.store.List()
				if err != nil {
					t.Fatal(err)
				}
				if len(all) != runs || len(said) != runs {
					t.Errorf("%s: %d runs, and the news knows %d, want %d", when, len(all), len(said), runs)
				}
				for _, run := range all {
					if got := said[run.ID]; got.Status != run.Status || got.Step != run.State {
						t.Errorf("%s: the news says %s at %s of %s, which is %s at %s", when, got.Status, got.Step, run.ID, run.Status, run.State)
					}
					if (gates[run.ID] == GateOpen) != (run.Status == Waiting) {
						t.Errorf("%s: the news says the gate of %s is %q, and the run is %s", when, run.ID, gates[run.ID], run.Status)
					}
				}
			}
			h.drain()
			if off {
				check("at the end", 4)
				return
			}
			check("two wait", 3)
			if _, err := h.store.Abandon(r.ID, "cli", ""); err != nil {
				t.Fatal(err)
			}
			check("abandoned", 3)
		})
	}
}
