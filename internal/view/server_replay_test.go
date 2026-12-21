package view_test

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The viewer server tests of the replay (slice S7): GET /api/runs/{id} with
// ?at=<seq> gives the document after that entry (design.md, Interface
// sheet, Viewer server), and a replay writes nothing. The store is filled
// through the kernel's store, and the server listens on loopbackAddr, as
// the tests of the guard build it.

// twoRuns fills a new store through the kernel with two runs of oneStep
// whose entries interleave: the run start of a, the run start of b, then
// the launch of a, its end and the end of a. It returns the store, the id
// of a with the seqs of its entries, and the seq of the entry of b.
func twoRuns(t *testing.T) (*kernel.SQLite, string, []int64, int64) {
	t.Helper()
	store := emptyStore(t)
	a := created(t, store, oneStep)
	b := created(t, store, oneStep)
	begun(t, store, a)
	finished(t, store, a, kernel.Done)
	return store, a.ID, seqsOf(t, store, a.ID), seqsOf(t, store, b.ID)[0]
}

// seqsOf gives the seqs of the journal entries of a run, in order.
func seqsOf(t *testing.T, store *kernel.SQLite, id string) []int64 {
	t.Helper()
	entries, err := store.Journal(id)
	if err != nil {
		t.Fatal(err)
	}
	seqs := []int64{}
	for _, e := range entries {
		seqs = append(seqs, e.Seq)
	}
	return seqs
}

// eventSeqs gives the seqs of the events of a view document.
func eventSeqs(d wholeDoc) []int64 {
	seqs := []int64{}
	for _, e := range d.Events {
		seqs = append(seqs, e.Seq)
	}
	return seqs
}

func TestAtASeqGivesTheDocumentAfterEachEntryOfTheRun(t *testing.T) {
	// Scenario: Play steps through the run
	// Fails when: GET /api/runs/{id}?at=<seq>, for the seq of any entry of the run from the first to the last, does not answer 200 with the document whose events are the entries of the run up to that one, as when the server ignores at and answers the whole run
	store, id, seqs, _ := twoRuns(t)
	if len(seqs) != 4 {
		t.Fatalf("the run has the entries %v, want 4: its start, the start and the end of its step, its end", seqs)
	}
	h := viewer(t, store)
	for i, seq := range seqs {
		t.Run(fmt.Sprintf("after entry %d of %d", i+1, len(seqs)), func(t *testing.T) {
			path := "/api/runs/" + id + "?at=" + strconv.FormatInt(seq, 10)
			status, raw := fetch(t, h, path)
			if status != http.StatusOK {
				t.Fatalf("GET %s: status %d, %s; want 200", path, status, raw)
			}
			if got, want := eventSeqs(readWhole(t, raw)), seqs[:i+1]; !slices.Equal(got, want) {
				t.Errorf("GET %s shows the events %v, want %v: %s", path, got, want, raw)
			}
		})
	}
}

func TestAtANumberThatIsNoSeqOfTheRunIsNotFound(t *testing.T) {
	// Scenario: Play steps through the run
	// Fails when: GET /api/runs/{id}?at=<n>, for a whole number n that is the seq of no entry of the run (the seq of an entry of another run, a seq past the last entry, 0 or a negative number), answers anything but 404
	store, id, seqs, other := twoRuns(t)
	h := viewer(t, store)
	rows := []struct {
		name string
		at   string
	}{
		{"the seq of an entry of another run", strconv.FormatInt(other, 10)},
		{"a seq past the last entry", strconv.FormatInt(seqs[len(seqs)-1]+1, 10)},
		{"zero", "0"},
		{"a negative number", "-1"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			path := "/api/runs/" + id + "?at=" + row.at
			if status, raw := fetch(t, h, path); status != http.StatusNotFound {
				t.Errorf("GET %s: status %d, %s; want 404", path, status, raw)
			}
		})
	}
}

func TestAtThatIsNotAWholeNumberIsABadRequest(t *testing.T) {
	// Scenario: Play steps through the run
	// Fails when: GET /api/runs/{id}?at=<value>, for a value that is not a whole number (a word, a decimal, or empty), answers anything but 400, as when the server falls back to the whole run
	store, id, _, _ := twoRuns(t)
	h := viewer(t, store)
	for _, at := range []string{"abc", "1.5", ""} {
		t.Run(fmt.Sprintf("at=%q", at), func(t *testing.T) {
			path := "/api/runs/" + id + "?at=" + at
			if status, raw := fetch(t, h, path); status != http.StatusBadRequest {
				t.Errorf("GET %s: status %d, %s; want 400", path, status, raw)
			}
		})
	}
}

func TestAtOfAnUnknownRunIsNotFound(t *testing.T) {
	// Scenario: Play steps through the run
	// Guard: holds before S7, by design: S1 answers 404 for a run the store does not hold, whatever the query
	// Fails when: GET /api/runs/{id}?at=<seq> of a run the store does not hold, with the seq of an entry of another run, answers anything but 404
	store, _, seqs, _ := twoRuns(t)
	path := "/api/runs/r-000000?at=" + strconv.FormatInt(seqs[0], 10)
	if status, raw := fetch(t, viewer(t, store), path); status != http.StatusNotFound {
		t.Errorf("GET %s: status %d, %s; want 404", path, status, raw)
	}
}

func TestAReplayToItsEndWritesNothing(t *testing.T) {
	// Scenario: A replay writes nothing
	// Guard: holds before S7, by design: the server of S1 only reads the store
	// Fails when: a replay of a delivered run with a model call, which opens the run and then asks for the document after each of its entries in journal order up to the last, changes the run's row, its journal or the list of runs, or an answer of the replay is not 200
	store, id := deliveredWithACall(t)
	h := viewer(t, store)
	before := storedOf(t, store, id)
	d, _ := runDoc(t, h, id)
	seqs := eventSeqs(d)
	if len(seqs) == 0 {
		t.Fatal("the document of the run shows no events to replay")
	}
	for _, seq := range seqs {
		path := "/api/runs/" + id + "?at=" + strconv.FormatInt(seq, 10)
		if status, raw := fetch(t, h, path); status != http.StatusOK {
			t.Fatalf("GET %s: status %d, %s; want 200", path, status, raw)
		}
	}
	sameStore(t, before, storedOf(t, store, id))
}
