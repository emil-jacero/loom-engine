package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
)

var errKilled = errors.New("the kernel was killed")

// killedStore ends the kernel at one of its writes, before or after the
// write itself. A write is one transaction, so nothing lies between the two.
type killedStore struct {
	*SQLite
	at     int // the number of the write, from 1
	after  bool
	writes int
	last   string // the name of the write at which it ended the kernel
}

func (s *killedStore) write(name string, do func() error) error {
	s.writes++
	if s.writes > s.at {
		return errKilled // it is dead, and writes nothing any more
	}
	if s.writes == s.at {
		s.last = name
		if s.after {
			if err := do(); err != nil {
				return err
			}
		}
		return errKilled
	}
	return do()
}

func (s *killedStore) Requeue() error {
	return s.write("Requeue", s.SQLite.Requeue)
}

func (s *killedStore) Begin(r Run, b []byte) error {
	return s.write("Begin", func() error { return s.SQLite.Begin(r, b) })
}

func (s *killedStore) OpenInner(r Run, b []byte, in []json.RawMessage) error {
	return s.write("OpenInner", func() error { return s.SQLite.OpenInner(r, b, in) })
}

func (s *killedStore) StartInner(r Run) (runs []InnerRun, err error) {
	err = s.write("StartInner", func() error { runs, err = s.SQLite.StartInner(r); return err })
	return runs, err
}

func (s *killedStore) Retry(r Run, why string) error {
	return s.write("Retry", func() error { return s.SQLite.Retry(r, why) })
}

func (s *killedStore) Finish(r Run, rec Record, state string, status Status, visits map[string]int) error {
	return s.write("Finish", func() error { return s.SQLite.Finish(r, rec, state, status, visits) })
}

// The kernel is killed at each of its writes while a list of three goes
// through its inner runs, two at a time, once before the write and once after
// it. The next kernel goes on, and every item has had exactly one run.
func TestNoInnerRunStartsTwiceWhereverTheKernelIsKilled(t *testing.T) {
	const most = 25 // more writes than a run of three items has
	for _, c := range []struct {
		name, item, question string
		end                  Status
	}{
		{"all delivered", itemWorkflow, "a\nbb\nccc", Delivered},
		{"one fails", openItem, "a\nfail\nccc", Abandoned},
	} {
		var mu sync.Mutex
		killed := map[string]int{} // how often it was killed at which write
		t.Run(c.name, func(t *testing.T) {
			for i := range 2 * most {
				at, after := i/2+1, i%2 == 1
				t.Run(fmt.Sprintf("write %d, after it %v", at, after), func(t *testing.T) {
					t.Parallel()
					h, runner, r := eachHarness(t, eachWorkflow, c.item, c.question)
					store := &killedStore{SQLite: h.store, at: at, after: after}
					h.kernel.Store = store
					err := h.goOn(r.ID)
					if err != nil && !errors.Is(err, errKilled) {
						t.Fatal(err)
					}
					mu.Lock()
					killed[store.last]++ // "" when the run ended before that write
					mu.Unlock()
					h.open()
					h.kernel.Runner = runner
					if err := h.goOn(r.ID); err != nil {
						t.Fatalf("the next kernel after a kill at %s: %v", store.last, err)
					}
					if got := h.get(r.ID).Status; got != c.end {
						t.Fatalf("killed at %s: the outer run is %s, want %s\n%v", store.last, got, c.end, h.events(r.ID))
					}
					all, err := h.store.List()
					if err != nil {
						t.Fatal(err)
					}
					if len(all) != 4 {
						t.Errorf("killed at %s: the store holds %d runs, want the outer one and three inside", store.last, len(all))
					}
					started := 0
					for _, e := range h.events(r.ID) {
						if strings.HasPrefix(e, EventInnerRunStart) {
							started++
						}
					}
					if started != 3 {
						t.Errorf("killed at %s: the journal names %d starts, want 3", store.last, started)
					}
				})
			}
		})
		for _, w := range []string{"Requeue", "Begin", "OpenInner", "StartInner", "Finish", ""} {
			if killed[w] == 0 {
				t.Errorf("%s: no kernel was killed at %q, so this test proves less than it says: %v", c.name, w, killed)
			}
		}
	}
}

// goOn serves until the run has ended, and approves every gate on the way.
func (h *harness) goOn(run string) error {
	for range 10 {
		if err := h.kernel.Serve(context.Background(), 0, true); err != nil {
			return err
		}
		if h.get(run).Status.Final() {
			return nil
		}
		open := 0
		for _, in := range h.inner(run) {
			if in.Status == Waiting {
				h.answer(in.Run, "approve", "")
				open++
			}
		}
		if open == 0 {
			return fmt.Errorf("the run is %s and nothing moves it: %v", h.get(run).Status, statuses(h.inner(run)))
		}
	}
	return fmt.Errorf("the run does not end: %v", h.events(run))
}

func TestAnAbandonedRunEndsItsInnerRuns(t *testing.T) {
	h, _, r := eachHarness(t, eachWorkflow, itemWorkflow, "a\nbb\nccc")
	h.drain()
	runs := h.inner(r.ID)
	// The second one is at work, and it is the turn of a kernel to stop it.
	if _, err := h.store.db.Exec(`UPDATE runs SET status = ? WHERE id = ?`, Running, runs[1].Run); err != nil {
		t.Fatal(err)
	}
	status, err := h.store.Abandon(r.ID, ByCLI, "a wrong list")
	if err != nil || status != Abandoned {
		t.Fatalf("abandon = %s, %v, want abandoned", status, err)
	}
	if got, want := statuses(h.inner(r.ID)), []string{"abandoned", "stopping", ""}; !slices.Equal(got, want) {
		t.Fatalf("inner runs are %q, want %q", got, want)
	}
	h.drain()
	if got, want := statuses(h.inner(r.ID)), []string{"abandoned", "abandoned", ""}; !slices.Equal(got, want) {
		t.Errorf("after the next kernel the inner runs are %q, want %q: the third never starts", got, want)
	}
	h.expect(r.ID, Abandoned, "score")
	for _, in := range runs[:2] {
		entries, err := h.store.Journal(in.Run)
		if err != nil {
			t.Fatal(err)
		}
		if why := whyEnded(entries); why != "a person ended it: the outer run "+r.ID+" was abandoned: a wrong list" {
			t.Errorf("the inner run %s says %q, want the outer run and the reason", in.Run, why)
		}
	}
}

func TestAnAbandonedRunEndsTheRunsInsideItsInnerRuns(t *testing.T) {
	top := strings.NewReplacer(`"name": "list"`, `"name": "top"`, `"workflow": "item"`, `"workflow": "list"`).Replace(eachWorkflow)
	wf, err := LoadWorkflow(writeWorkflows(t, map[string]string{"top": top, "list": listThatGivesOn, "item": itemWorkflow}) + "/top")
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, wf.Topology, nil)
	h.kernel.Runner = &itemRunner{}
	r := h.start()
	h.drain()
	middle := h.inner(r.ID)[0]
	deep := h.inner(middle.Run)[0]
	if middle.Status != Inside || deep.Status != Waiting {
		t.Fatalf("the runs are %s and %s, want inside and waiting", middle.Status, deep.Status)
	}
	if _, err := h.store.Abandon(r.ID, ByCLI, ""); err != nil {
		t.Fatal(err)
	}
	h.expect(middle.Run, Abandoned, "again")
	h.expect(deep.Run, Abandoned, "check")
}

// listThatGivesOn starts the workflow item once and hands on what it gave.
const listThatGivesOn = `{"schema": "loom.workflow/v1", "name": "list", "entry": "again", "steps": {
  "again": {"kind": "workflow", "workflow": "item", "inputs": {"question": {"input": "question"}},
    "gives": [{"name": "score", "media_type": "application/json"}, {"name": "note.md", "media_type": "text/markdown"}], "on": {"done": "deliver"}}}}`
