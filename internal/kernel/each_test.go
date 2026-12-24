package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// eachWorkflow starts the workflow item for each line of its question, two at
// a time, and then sorts what they gave.
const eachWorkflow = `{
  "schema": "loom.workflow/v1",
  "name": "list",
  "entry": "score",
  "steps": {
    "score": {"kind": "workflow", "workflow": "item",
      "each": {"of": {"input": "question"}, "limit": 2},
      "inputs": {"question": {"item": true}},
      "gives": [{"name": "score", "media_type": "application/json"}, {"name": "note.md/*", "media_type": "text/markdown"}],
      "on": {"done": "sort"}},
    "sort": {"kind": "process", "module": "../modules/sort",
      "takes": [{"step": "score", "name": "score"}, {"step": "score", "name": "note.md/*"}],
      "gives": [{"name": "sorted", "media_type": "application/json"}],
      "on": {"done": "deliver"}}
  }
}`

// openItem is the workflow item without its gate.
var openItem = strings.NewReplacer(`"on": {"done": "check"}},`, `"on": {"done": "deliver"}}`,
	`"check": {"kind": "gate", "answers": ["approve", "reject"], "on": {"approve": "deliver", "reject": "abandon"}}`, ``).Replace(itemWorkflow)

// itemRunner rates each item by its text, and sorts. It counts the launches
// that are at work at the same time.
type itemRunner struct {
	Runner
	mu          sync.Mutex
	now, most   int
	bundles     map[string][]string // by module
	wait        time.Duration
	at          func(module, question string) // called in each launch
	withoutNote bool
}

func (r *itemRunner) Launch(ctx context.Context, _ string, s Step, raw []byte, _ Folders) ([]byte, error) {
	module := filepath.Base(s.Module)
	var b struct {
		Input struct{ Question string }
	}
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, err
	}
	r.mu.Lock()
	r.now++
	r.most = max(r.most, r.now)
	if r.bundles == nil {
		r.bundles = map[string][]string{}
	}
	r.bundles[module] = append(r.bundles[module], string(raw))
	r.mu.Unlock()
	defer func() { r.mu.Lock(); r.now--; r.mu.Unlock() }()
	if r.at != nil {
		r.at(module, b.Input.Question)
	}
	select {
	case <-time.After(r.wait):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	switch q := b.Input.Question; {
	case module == "sort":
		return []byte(`{"outcome": "done", "output": {"sorted": []}}`), nil
	case strings.HasPrefix(q, "fail"):
		return []byte(`{"outcome": "invalid", "error": "it asks to fail"}`), nil
	case strings.HasPrefix(q, "bare"):
		return []byte(`{"outcome": "done", "output": {}}`), nil
	default:
		return fmt.Appendf(nil, `{"outcome": "done", "output": {"score": %d}, "artifacts": [{"name": "note.md", "media_type": "text/markdown", "content": %q, "why": "a test"}]}`, len(q), "note of "+q), nil
	}
}

// eachHarness is a harness with a runner that rates items, and one run of the
// workflow list on the question.
func eachHarness(t *testing.T, list, item, question string) (*harness, *itemRunner, Run) {
	t.Helper()
	wf, err := loadList(t, list, item)
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, wf.Topology, nil)
	runner := &itemRunner{}
	h.kernel.Runner = runner
	input, err := json.Marshal(map[string]string{"question": question})
	if err != nil {
		t.Fatal(err)
	}
	r := NewRun(NewRunID(), "module", "digest", wf.Topology, input)
	if err := h.store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	return h, runner, r
}

func statuses(runs []InnerRun) (out []string) {
	for _, r := range runs {
		out = append(out, string(r.Status))
	}
	return out
}

func TestEachStartsOneRunForEveryItemWithinItsLimit(t *testing.T) {
	h, runner, r := eachHarness(t, eachWorkflow, itemWorkflow, "a\n\n bb \nccc")
	h.drain()
	runs := h.inner(r.ID)
	if got, want := statuses(runs), []string{"waiting", "waiting", ""}; !slices.Equal(got, want) {
		t.Fatalf("inner runs are %q, want %q: two are open, and the third waits for its start", got, want)
	}
	// A place is free once one of them has ended, however it is answered.
	h.answer(runs[1].Run, "approve", "")
	h.drain()
	runs = h.inner(r.ID)
	if got, want := statuses(runs), []string{"waiting", "delivered", "waiting"}; !slices.Equal(got, want) {
		t.Fatalf("inner runs are %q, want %q", got, want)
	}
	h.expect(r.ID, Inside, "score")
	h.answer(runs[2].Run, "approve", "")
	h.answer(runs[0].Run, "approve", "")
	h.drain()
	h.expect(r.ID, Delivered, "sort")
	// The list is in the order of the items, not in that of the answers.
	b := runner.bundles["sort"][0]
	for _, want := range []string{`"score":[1,2,3]`, `"note.md/1":{`, `"content":"note of bb"`, `"note.md/3":{`} {
		if !strings.Contains(b, want) {
			t.Errorf("the next step got %s\nwant it to hold %s", b, want)
		}
	}
}

func TestAnItemThatFailsDoesNotStopTheOthers(t *testing.T) {
	h, _, r := eachHarness(t, eachWorkflow, openItem, "a\nfail one\nccc\nfail two")
	h.drain()
	runs := h.inner(r.ID)
	if got, want := statuses(runs), []string{"delivered", "abandoned", "delivered", "abandoned"}; !slices.Equal(got, want) {
		t.Fatalf("inner runs are %q, want %q", got, want)
	}
	h.expect(r.ID, Abandoned, "score")
	outcome, reason := h.lastStep(r.ID)
	want := fmt.Sprintf("2 of 4 inner runs were not delivered:\n"+
		"item 2 (fail one): the run %s of the workflow item ended as abandoned at rate: rate ended as invalid: it asks to fail\n"+
		"item 4 (fail two): the run %s of the workflow item ended as abandoned at rate: rate ended as invalid: it asks to fail", runs[1].Run, runs[3].Run)
	if outcome != string(Invalid) || reason != want {
		t.Errorf("the step ended as %s: %s\nwant invalid: %s", outcome, reason, want)
	}
}

func TestAnItemWithoutAThingLeavesItsPlaceEmpty(t *testing.T) {
	h, runner, r := eachHarness(t, eachWorkflow, openItem, "a\nbare\nccc")
	h.drain()
	h.expect(r.ID, Delivered, "sort")
	if b := runner.bundles["sort"][0]; !strings.Contains(b, `"score":[1,null,3]`) || strings.Contains(b, "note.md/2") {
		t.Errorf("the next step got %s, want null in the second place and no second note", b)
	}
}

func TestEachOfNothingGivesEmptyLists(t *testing.T) {
	h, runner, r := eachHarness(t, eachWorkflow, openItem, "[]")
	h.drain()
	h.expect(r.ID, Delivered, "sort")
	if b := runner.bundles["sort"][0]; !strings.Contains(b, `"score":[]`) {
		t.Errorf("the next step got %s, want an empty list", b)
	}
}

func TestItemsOf(t *testing.T) {
	for name, c := range map[string]struct {
		value string
		want  []string
	}{
		"a list":                {`["a", {"id": 1}]`, []string{"a", `{"id":1}`}},
		"a text with a list":    {`"[\"a\", 2]"`, []string{"a", "2"}},
		"a text with lines":     {`"a\r\n\n b\n"`, []string{"a", "b"}},
		"a text that is a word": {`"null"`, []string{"null"}},
		"an empty text":         {`""`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			items, err := itemsOf(json.RawMessage(c.value))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, i := range items {
				got = append(got, textOf(i))
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("items = %q, want %q", got, c.want)
			}
		})
	}
	for _, bad := range []string{`{"a": 1}`, `7`, `null`} {
		if items, err := itemsOf(json.RawMessage(bad)); bad != "null" && err == nil {
			t.Errorf("%s gave the items %s, want an error", bad, items)
		}
	}
}

func TestLoadWorkflowRefusesAnEachThatCannotWork(t *testing.T) {
	for name, c := range map[string]struct{ from, to, want string }{
		"no limit":            {`, "limit": 2`, ``, "limit"},
		"a limit of zero":     {`"limit": 2`, `"limit": 0`, "limit"},
		"no input of an item": {`{"item": true}`, `{"input": "question"}`, "binds no item"},
		"an item and no each": {`"each": {"of": {"input": "question"}, "limit": 2},`, ``, "has no each"},
		"a list of a memory":  {`"of": {"input": "question"}`, `"of": {"memory": "notes"}`, "takes its list from a memory"},
		"a file as a list":    {`"note.md/*", "media_type"`, `"note.md", "media_type"`, `note.md/*`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := loadList(t, strings.Replace(eachWorkflow, c.from, c.to, 1), itemWorkflow)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v\nwant one with %q", err, c.want)
			}
		})
	}
}

func TestServeLaunchesDifferentRunsAtTheSameTime(t *testing.T) {
	question := "a\nbb\nccc\ndddd\neeeee"
	for _, c := range []struct{ limit, parallel, want int }{{3, 4, 3}, {5, 2, 2}, {5, 0, 1}} {
		t.Run(fmt.Sprintf("limit %d, parallel %d", c.limit, c.parallel), func(t *testing.T) {
			t.Parallel()
			h, runner, r := eachHarness(t, strings.Replace(eachWorkflow, `"limit": 2`, fmt.Sprintf(`"limit": %d`, c.limit), 1), openItem, question)
			h.kernel.Parallel, runner.wait = c.parallel, 50*time.Millisecond
			// A launch goes on once as many as are wanted were at work, and
			// the wait after that gives one too many the time to show up.
			runner.at = func(string, string) {
				for start := time.Now(); time.Since(start) < 20*time.Second; time.Sleep(time.Millisecond) {
					runner.mu.Lock()
					most := runner.most
					runner.mu.Unlock()
					if most >= c.want {
						return
					}
				}
			}
			h.drain()
			h.expect(r.ID, Delivered, "sort")
			if runner.most != c.want {
				t.Errorf("%d launches were at work at the same time, want %d", runner.most, c.want)
			}
			if n := len(runner.bundles["rate"]); n != 5 {
				t.Errorf("rate was launched %d times, want 5", n)
			}
		})
	}
}

// brokenStore fails the write of a step's end.
type brokenStore struct{ *SQLite }

var errBroken = errors.New("the disk is full")

func (brokenStore) Finish(Run, Record, string, Status, map[string]int) error { return errBroken }

func TestServeEndsItsOtherLaunchesWhenOneBreaksTheStore(t *testing.T) {
	h, runner, r := eachHarness(t, eachWorkflow, openItem, "quick\nslow")
	both := make(chan struct{}, 2)
	runner.wait = time.Minute
	runner.at = func(_, question string) {
		both <- struct{}{}
		for len(both) < 2 {
			time.Sleep(time.Millisecond)
		}
	}
	quick := runner
	h.kernel.Runner = runnerFunc(func(ctx context.Context, m string, s Step, b []byte, f Folders) ([]byte, error) {
		if strings.Contains(string(b), "quick") {
			both <- struct{}{}
			for len(both) < 2 {
				time.Sleep(time.Millisecond)
			}
			return []byte(`{"outcome": "done", "output": {}}`), nil
		}
		return quick.Launch(ctx, m, s, b, f)
	})
	h.kernel.Store, h.kernel.Parallel = brokenStore{h.store}, 2
	start := time.Now()
	err := h.kernel.Serve(context.Background(), 0, true)
	if !errors.Is(err, errBroken) || time.Since(start) > 30*time.Second {
		t.Errorf("serve ended after %s with %v, want at once with the error of the store", time.Since(start), err)
	}
	// The launch that was cut is on record, so the next kernel does it again.
	slow := h.inner(r.ID)[1]
	if got := h.events(slow.Run); slow.Status != Ready || got[len(got)-1] != "loom.retry rate" {
		t.Errorf("the other run is %s with the journal %v, want ready after a retry", slow.Status, got)
	}
}

type runnerFunc func(ctx context.Context, module string, s Step, bundle []byte, folder Folders) ([]byte, error)

func (f runnerFunc) Launch(ctx context.Context, module string, s Step, bundle []byte, folder Folders) ([]byte, error) {
	return f(ctx, module, s, bundle, folder)
}
