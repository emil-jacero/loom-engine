package view

import (
	"encoding/json"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// A call to the outside shows in the list of events with its act, what it
// acted on and what became of it.
func TestAnOutsideCallShowsAsAnEvent(t *testing.T) {
	attrs, err := json.Marshal(kernel.OutsideCall{Connection: "forge", Acts: []kernel.Act{{Name: "merge", On: "me/shop"}},
		Outcome: kernel.OutsideRefused, Reason: "there is no grant"})
	if err != nil {
		t.Fatal(err)
	}
	f := folder{}
	f.add(kernel.Entry{Seq: 7, Event: kernel.EventOutsideCall, Step: "ship", Attrs: attrs, Body: json.RawMessage(`{}`)})
	want := "call to the outside refused: merge on me/shop at forge: there is no grant"
	if got := f.doc.Events[0]; got.Label != want || got.Step != "ship" {
		t.Fatalf("got %+v", got)
	}
}
