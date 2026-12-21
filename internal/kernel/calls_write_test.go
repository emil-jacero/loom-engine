package kernel

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// The tests of a call entry that cannot be written (design.md, Interface
// sheet, Call recorder, Errors). The proxy records into a journal that wraps
// a real SQLite store in a temp folder and refuses one of its two writes.

// errRefused is the error of a write that the store refuses.
var errRefused = errors.New("the store refused the write")

// refusingJournal is a store that refuses the start entries of model calls,
// or their end entries. endsToRefuse counts the end entries it refuses
// before it writes them again; a negative count refuses every one.
type refusingJournal struct {
	store        *SQLite
	refuseStart  bool
	mu           sync.Mutex
	endsToRefuse int
}

func (j *refusingJournal) CallStart(c ModelCallStart, request []byte) error {
	if j.refuseStart {
		return errRefused
	}
	return j.store.CallStart(c, request)
}

func (j *refusingJournal) CallEnd(c ModelCallEnd, reply []byte) error {
	j.mu.Lock()
	refuse := j.endsToRefuse != 0
	if j.endsToRefuse > 0 {
		j.endsToRefuse--
	}
	j.mu.Unlock()
	if refuse {
		return errRefused
	}
	return j.store.CallEnd(c, reply)
}

// launchThrough starts a proxy that records into calls and opens a launch of
// callRun at callStep that allows none of Dagger's tools.
func launchThrough(t *testing.T, upstream string, calls CallJournal) *ProxyLaunch {
	t.Helper()
	p, err := StartModelProxy("127.0.0.1:0", upstream, calls)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.Close() })
	l, err := p.Open(nil, callRun, callStep)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestACallWhoseStartEntryIsRefusedDoesNotReachTheModelAPI(t *testing.T) {
	// Scenario: A call whose start entry fails is not sent
	// Fails when: the proxy passes a call on to the model API although the store refused its start entry
	model := newRecordingModel(t, thinkingReply, nil)
	l := launchThrough(t, model.URL, &refusingJournal{store: callStore(t), refuseStart: true})

	send(t, l, plainRequest, nil)
	model.mu.Lock()
	got := len(model.bodies)
	model.mu.Unlock()
	if got != 0 {
		t.Fatalf("the model API got %d requests, want none", got)
	}
}

func TestACallWhoseStartEntryIsRefusedGetsAnAPIError(t *testing.T) {
	// Scenario: A call whose start entry fails is not sent
	// Fails when: the step's call gets another answer than HTTP 500 with an error of type api_error in the shape of the model API when the store refused its start entry
	model := newRecordingModel(t, thinkingReply, nil)
	l := launchThrough(t, model.URL, &refusingJournal{store: callStore(t), refuseStart: true})

	status, got := send(t, l, plainRequest, nil)
	if status != http.StatusInternalServerError {
		t.Errorf("the step got the status %d, want 500", status)
	}
	answer := decode[struct {
		Type  string `json:"type"`
		Error struct {
			Type string `json:"type"`
		} `json:"error"`
	}](t, got)
	if answer.Type != "error" || answer.Error.Type != "api_error" {
		t.Fatalf("the step got %s, want an error of type api_error", got)
	}
}

// launchWithACall writes a module folder in which the stand-in for dagger
// makes one model call through the proxy and then prints an envelope that
// ends as done. It returns a runner whose proxy records into calls.
func launchWithACall(t *testing.T, upstream string, calls CallJournal) (Dagger, Step) {
	t.Helper()
	runner, module := fakeModule(t, map[string]string{
		"run.json":       `{"outcome": "done", "output": {"answer": "Rayleigh scattering."}}`,
		"run.model.json": plainRequest,
	})
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	p, err := StartModelProxy("127.0.0.1:0", upstream, calls)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.Close() })
	runner.Proxy = p
	return runner, Step{ID: callStep, Kind: KindAgent, Module: module}
}

// callBundle is the bundle of a launch of callStep in callRun.
var callBundle = []byte(`{"run": "` + callRun + `", "step": "` + callStep + `"}`)

func TestALaunchWhoseEndEntryIsRefusedFails(t *testing.T) {
	// Scenario: A launch whose end entry fails is retried
	// Fails when: Dagger.Launch returns the step's output with no error although the store refused the end entry of a model call of the launch
	model := newRecordingModel(t, thinkingReply, nil)
	runner, step := launchWithACall(t, model.URL, &refusingJournal{store: callStore(t), endsToRefuse: -1})

	out, err := runner.Launch(context.Background(), step.Module, step, callBundle, "")
	model.received(t, 0)
	if err == nil {
		t.Fatalf("the launch returned no error and the output %s, want a failed launch", out)
	}
}

func TestTheErrorOfALaunchWhoseEndEntryIsRefusedNamesTheCall(t *testing.T) {
	// Scenario: A launch whose end entry fails is retried
	// Fails when: the error of a launch whose end entry was refused does not name the id of the model call whose end entry could not be written
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	runner, step := launchWithACall(t, model.URL, &refusingJournal{store: store, endsToRefuse: -1})

	_, err := runner.Launch(context.Background(), step.Module, step, callBundle, "")
	call := decode[startAttrs](t, only(t, store, callRun, "loom.model_call.start").Attrs).Call
	if err == nil || !strings.Contains(err.Error(), call) {
		t.Fatalf("the launch returned the error %v, want one that names the call %s", err, call)
	}
}

func TestALaunchWhoseEndEntryIsWrittenDoesNotFail(t *testing.T) {
	// Scenario: A launch whose end entry fails is retried
	// Fails when: a launch fails although the store wrote the start and the end entry of each of its model calls
	model := newRecordingModel(t, thinkingReply, nil)
	runner, step := launchWithACall(t, model.URL, &refusingJournal{store: callStore(t)})

	out, err := runner.Launch(context.Background(), step.Module, step, callBundle, "")
	model.received(t, 0)
	if err != nil {
		t.Fatalf("the launch failed: %v", err)
	}
	if _, err := ParseEnvelope(out); err != nil {
		t.Fatalf("the output %s does not parse: %v", out, err)
	}
}

// stepEvents gives the event and the step of each entry of run, in order.
func stepEvents(t *testing.T, store *SQLite, run string) []string {
	t.Helper()
	entries, err := store.Journal(run)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Event+" "+e.Step)
	}
	return got
}

func TestAStepWhoseEndEntryIsRefusedIsRetried(t *testing.T) {
	// Scenario: A launch whose end entry fails is retried
	// Fails when: the kernel takes a launch whose end entry was refused as a success, so the journal holds no loom.retry entry for the step
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	k, r := stepWithACallThrough(t, store, &refusingJournal{store: store, endsToRefuse: 1}, model.URL)

	if err := k.Serve(context.Background(), 0, true); err != nil {
		t.Fatal(err)
	}
	retry := only(t, store, r.ID, EventRetry)
	if retry.Step != "scope" {
		t.Fatalf("the loom.retry entry names the step %q, want scope", retry.Step)
	}
}

func TestAStepIsDoneWhenItsRetryRecordsItsCall(t *testing.T) {
	// Scenario: A launch whose end entry fails is retried
	// Fails when: a launch after one whose end entry was refused cannot end the step as done, although the store writes each of its entries again
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	k, r := stepWithACallThrough(t, store, &refusingJournal{store: store, endsToRefuse: 1}, model.URL)

	if err := k.Serve(context.Background(), 0, true); err != nil {
		t.Fatal(err)
	}
	model.received(t, 1) // the call of the second launch
	end := decode[struct {
		Outcome Outcome `json:"outcome"`
	}](t, only(t, store, r.ID, EventStepEnd).Attrs)
	if end.Outcome != Done {
		t.Fatalf("the step ended as %q, want done", end.Outcome)
	}
}

func TestTwoLaunchesWhoseEndEntriesAreRefusedEndTheStepAsInvalid(t *testing.T) {
	// Scenario: A launch whose end entry fails is retried
	// Fails when: a second launch whose end entry was refused is launched again, or ends the step as anything but invalid
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	k, r := stepWithACallThrough(t, store, &refusingJournal{store: store, endsToRefuse: -1}, model.URL)

	if err := k.Serve(context.Background(), 0, true); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"loom.run.start scope",
		"loom.step.start scope", "loom.model_call.start scope", "loom.retry scope",
		"loom.step.start scope", "loom.model_call.start scope", "loom.retry scope",
		"loom.step.end scope", "loom.run.end scope",
	}
	if got := stepEvents(t, store, r.ID); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("journal:\n got %q\nwant %q", got, want)
	}
	end := decode[struct {
		Outcome Outcome `json:"outcome"`
	}](t, only(t, store, r.ID, EventStepEnd).Attrs)
	if end.Outcome != Invalid {
		t.Fatalf("the step ended as %q, want invalid", end.Outcome)
	}
}
