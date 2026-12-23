package kernel

import (
	"testing"
	"time"
)

func TestABuildCountsForAShortWhile(t *testing.T) {
	c := &ClosedEngine{}
	if c.isBuilt("a") {
		t.Error("nothing was built yet")
	}
	c.nowBuilt("a")
	if !c.isBuilt("a") || c.isBuilt("b") {
		t.Error("only a was built")
	}
	c.built["a"] = time.Now().Add(-stillBuilt)
	if c.isBuilt("a") {
		t.Error("the engine may have dropped it by now")
	}
	c.nowBuilt("a")
	c.forgetBuilds()
	if c.isBuilt("a") {
		t.Error("a launch failed, so it is built again")
	}
}

// The engine does not say for whom it reads, so the read goes to the launch
// that waits for one.
func TestAReadOfTheEngineIsCountedToWhoWaitsForOne(t *testing.T) {
	builds, fetches, newest := &engineLeave{building: true}, &engineLeave{fetches: true}, &engineLeave{}
	for name, c := range map[string]struct {
		leaves []*engineLeave
		want   *engineLeave
	}{
		"one builds":      {[]*engineLeave{fetches, builds, newest}, builds},
		"a page fetches":  {[]*engineLeave{fetches, newest}, fetches},
		"only steps":      {[]*engineLeave{{}, newest}, newest},
		"nobody launches": {nil, nil},
	} {
		if got := (&ClosedEngine{leaves: c.leaves}).current(); got != c.want {
			t.Errorf("%s: the read went to another", name)
		}
	}
}
