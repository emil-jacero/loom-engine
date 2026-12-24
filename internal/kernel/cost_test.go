package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

// The tests of what runs cost. Each expected sum was worked out by hand from
// the prices in its test, and never by the code.

// opus is what a call to claude-opus-5-6 says of its prices, in dollars for a
// million tokens.
const opus = `{"list":"2026-12-23","known":true,"model":"claude-opus-5-6","currency":"USD","per_tokens":1000000,
	"input":4,"cache_write_5m":5,"cache_write_1h":8,"cache_read":0.2,"output":20,
	"fast":{"input":8,"cache_write_5m":10,"cache_write_1h":16,"cache_read":0.4,"output":40},"us_multiplier":1.1}`

const haiku = `{"list":"2026-12-23","known":true,"model":"claude-haiku-5-5","currency":"USD","per_tokens":1000000,
	"input":0.1,"cache_write_5m":0.125,"cache_write_1h":0.2,"cache_read":0.01,"output":0.5,
	"long_prompt":{"over_tokens":100000,"input":0.5,"cache_write_5m":0.625,"cache_write_1h":1,"cache_read":0.05,"output":2.5}}`

func TestTheCostOfACallIsTheSumMadeByHand(t *testing.T) {
	// Fails when: a kind of token is left out or paid at the price of another, or the usage does not choose the prices that held
	for name, c := range map[string]struct {
		prices, usage string
		want          float64
	}{
		// 1000*4 + 2000*5 + 3000*8 + 40000*0.2 + 500*20 = 4000+10000+24000+8000+10000 = 56000
		"every kind of token": {opus, `{"input_tokens":1000,"cache_creation_input_tokens":5000,"cache_read_input_tokens":40000,"output_tokens":500,
			"cache_creation":{"ephemeral_5m_input_tokens":2000,"ephemeral_1h_input_tokens":3000},"service_tier":"standard","speed":"standard","inference_geo":"global"}`, 0.056},
		// 1000*4 + 5000*5 + 500*20 = 4000+25000+10000 = 39000
		"a write with no lifetime": {opus, `{"input_tokens":1000,"cache_creation_input_tokens":5000,"output_tokens":500}`, 0.039},
		// 1000*8 + 10000*0.4 + 500*40 = 8000+4000+20000 = 32000
		"fast mode": {opus, `{"input_tokens":1000,"cache_read_input_tokens":10000,"output_tokens":500,"speed":"fast"}`, 0.032},
		// (1000*4 + 500*20) * 1.1 = 14000*1.1 = 15400
		"in the US": {opus, `{"input_tokens":1000,"output_tokens":500,"inference_geo":"us"}`, 0.0154},
		// 20000+80000 is not over 100000: 20000*0.1 + 80000*0.01 + 1000*0.5 = 2000+800+500 = 3300
		"a prompt at the limit": {haiku, `{"input_tokens":20000,"cache_read_input_tokens":80000,"output_tokens":1000}`, 0.0033},
		// 20001+80000 is over it, by its cached part: 20001*0.5 + 80000*0.05 + 1000*2.5 = 10000.5+4000+2500 = 16500.5
		"a prompt over the limit": {haiku, `{"input_tokens":20001,"cache_read_input_tokens":80000,"output_tokens":1000}`, 0.0165005},
		// The tokens of iterations are the same ones once more: 1000*4 + 500*20 = 14000
		"iterations": {opus, `{"input_tokens":1000,"output_tokens":500,"iterations":[{"input_tokens":1000,"output_tokens":500}]}`, 0.014},
	} {
		got, why := readEndedCall(t, `{"http_status":200,"stop_reason":"end_turn","usage":`+c.usage+`,"prices":`+c.prices+`}`).cost()
		if why != "" || math.Abs(got-c.want) > 1e-12 {
			t.Errorf("%s: got %.9f (%s), want %.9f", name, got, why, c.want)
		}
	}
}

func TestACallWithNoKnownCostSaysWhy(t *testing.T) {
	// Fails when: a cost that nobody knows counts as nothing, or a call that is not paid for as unknown
	const usage = `"usage":{"input_tokens":1000,"output_tokens":500}`
	for name, c := range map[string]struct{ call, why string }{
		"a model that is not in the list":     {`{"http_status":200,"stop_reason":"end_turn",` + usage + `,"prices":{"known":false,"model":"x"}}`, whyNoPrice},
		"an entry from before the prices":     {`{"http_status":200,"stop_reason":"end_turn",` + usage + `}`, whyNoPrices},
		"a reply that broke off":              {`{"http_status":200,"status":"cut",` + usage + `,"prices":` + opus + `}`, whyBrokenOff},
		"a reply with no usage":               {`{"http_status":200,"stop_reason":"end_turn","prices":` + opus + `}`, whyNoUsage},
		"a call that was cut while it waited": {`{"http_status":0,"error":"the model API could not be reached: Post \"x\": context canceled","prices":` + opus + `}`, whyNoReply},
		"another tier":                        {`{"http_status":200,"stop_reason":"end_turn","usage":{"input_tokens":1,"service_tier":"priority"},"prices":` + opus + `}`, whyTier},
		"fast mode with no price":             {`{"http_status":200,"stop_reason":"end_turn","usage":{"input_tokens":1,"speed":"fast"},"prices":` + haiku + `}`, whyFast},
		"a search of the web":                 {`{"http_status":200,"stop_reason":"end_turn","usage":{"input_tokens":1,"server_tool_use":{"web_search_requests":2}},"prices":` + opus + `}`, whySearch},
		"an error reply":                      {`{"http_status":529,"error":"overloaded","prices":` + opus + `}`, ""},
		"a model API that is not there":       {`{"http_status":0,"error":"the model API could not be reached: Post \"x\": dial tcp 127.0.0.1:1: connect: connection refused","prices":` + opus + `}`, ""},
	} {
		if got, why := readEndedCall(t, c.call).cost(); got != 0 || why != c.why {
			t.Errorf("%s: got %f, %q, want %q", name, got, why, c.why)
		}
	}
}

func readEndedCall(t *testing.T, text string) endedCall {
	t.Helper()
	var c endedCall
	if err := json.Unmarshal([]byte(text), &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// costRun creates a run that by started at the time, in the status.
func costRun(t *testing.T, store *SQLite, by Actor, at time.Time, status Status) string {
	t.Helper()
	old := store.Now
	store.Now = func() time.Time { return at }
	defer func() { store.Now = old }()
	r := NewRun(NewRunID(), "module", "digest", topology(t, gatedManifest), []byte(`{"question": "why?"}`))
	r.StartedBy = by
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec(`UPDATE runs SET status = ? WHERE id = ?`, status, r.ID); err != nil {
		t.Fatal(err)
	}
	return r.ID
}

// costCall writes one model call. With 1000 tokens in and 500 out it costs
// 1000*4 + 500*20 = 14000 for a million: 0.014 dollars at the price of
// claude-opus-5-6. With no end it only starts.
func costCall(t *testing.T, store *SQLite, run, model string, ended bool) {
	t.Helper()
	id := newCallID()
	if err := store.CallStart(ModelCallStart{Run: run, Step: "scope", Call: id, Model: model}, []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if !ended {
		return
	}
	end := ModelCallEnd{Run: run, Step: "scope", Call: id, Model: model, Status: CallOK, HTTPStatus: 200, StopReason: "end_turn",
		Usage: json.RawMessage(`{"input_tokens":1000,"output_tokens":500}`), Prices: knownPrices.of(model)}
	if err := store.CallEnd(end, nil); err != nil {
		t.Fatal(err)
	}
}

func is(got *float64, want float64) bool { return got != nil && math.Abs(*got-want) < 1e-9 }

func TestTheCostOfARunGrowsWhileItWorks(t *testing.T) {
	// Fails when: a run at work gives no cost, counts a call before it has ended, or hides that the end of a call is missing
	store := callStore(t)
	run := costRun(t, store, LocalPerson, time.Now(), Running)
	ask := func() Cost {
		sum, rows, err := store.Costs(CostQuery{Run: run})
		if err != nil || len(rows) != 1 {
			t.Fatalf("got %+v, %v", rows, err)
		}
		return sum
	}
	if c := ask(); !is(c.Cost, 0) || c.Calls != 0 || c.Unknown == nil {
		t.Errorf("before the first call: %+v", c)
	}
	costCall(t, store, run, "claude-opus-5-6", true)
	costCall(t, store, run, "claude-opus-5-6", false)
	if c := ask(); !is(c.Cost, 0.014) || c.Calls != 1 || c.Open != 1 {
		t.Errorf("while it works: %+v", c)
	}
	costCall(t, store, run, "claude-opus-5-6", true)
	if c := ask(); !is(c.Cost, 0.028) || c.Calls != 2 || c.Open != 1 {
		t.Errorf("one call later: %+v", c)
	}
	if _, err := store.db.Exec(`UPDATE runs SET status = ? WHERE id = ?`, Abandoned, run); err != nil {
		t.Fatal(err)
	}
	if c := ask(); c.Cost != nil || !is(&c.Known, 0.028) || c.Open != 0 || c.Calls != 3 || c.Unknown[0].Why != whyNoEnd {
		t.Errorf("after it was abandoned: %+v", c)
	}
}

func TestACallWhoseLaunchEndedIsNoLongerAtWork(t *testing.T) {
	// Fails when: Loom stopped in the middle of a call, and the run that goes on hides that nobody knows what the call cost
	for _, event := range []string{EventRetry, EventStepEnd} {
		store := callStore(t)
		run := costRun(t, store, LocalPerson, time.Now(), Running)
		costCall(t, store, run, "claude-opus-5-6", true)
		costCall(t, store, run, "claude-opus-5-6", false)
		after := func(step string) Cost {
			t.Helper()
			if err := store.tx(func(tx *sql.Tx, now string) error {
				return record(tx, now, run, event, step, map[string]any{}, map[string]any{"conversations": nil})
			}); err != nil {
				t.Fatal(err)
			}
			c, _, err := store.Costs(CostQuery{Run: run})
			if err != nil {
				t.Fatal(err)
			}
			return c
		}
		if c := after("another"); !is(c.Cost, 0.014) || c.Open != 1 {
			t.Errorf("%s of another step: %+v", event, c)
		}
		if c := after("scope"); c.Cost != nil || !is(&c.Known, 0.014) || c.Open != 0 || c.Calls != 2 || c.Unknown[0].Why != whyNoEnd {
			t.Errorf("%s: %+v", event, c)
		}
	}
}

func TestARunFromBeforeModelCallsWereRecordedHasNoKnownCost(t *testing.T) {
	// Fails when: a run that called a model costs 0, because its store is older than the entries of model calls
	store := callStore(t)
	stepEnd := func(run string, conversations ...string) {
		t.Helper()
		if err := store.tx(func(tx *sql.Tx, now string) error {
			return record(tx, now, run, EventStepEnd, "scope", map[string]any{}, map[string]any{"conversations": conversations})
		}); err != nil {
			t.Fatal(err)
		}
	}
	cost := func(run string) Cost {
		t.Helper()
		c, _, err := store.Costs(CostQuery{Run: run})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	old, plain := costRun(t, store, LocalPerson, time.Now(), Delivered), costRun(t, store, LocalPerson, time.Now(), Delivered)
	stepEnd(old, "one", "two")
	stepEnd(plain)
	check := func(when string) {
		t.Helper()
		if c := cost(old); c.Cost != nil || c.Calls != 2 || len(c.Unknown) != 1 || c.Unknown[0] != (UnknownCost{"", 2, whyNoCalls}) {
			t.Errorf("%s, the old run: %+v", when, c)
		}
		if c := cost(plain); !is(c.Cost, 0) {
			t.Errorf("%s, a run with no model: %+v", when, c)
		}
	}
	check("in a store with no call")
	if got := cost(old).String(); !strings.Contains(got, "2 of 2 model calls with no known cost ("+whyNoCalls+")") {
		t.Errorf("a person reads %q", got)
	}
	// Since then each call has entries of its own, and a conversation says nothing more.
	later := costRun(t, store, LocalPerson, time.Now(), Delivered)
	costCall(t, store, later, "claude-opus-5-6", true)
	stepEnd(later, "one")
	check("after the first call")
	if c := cost(later); !is(c.Cost, 0.014) || c.Calls != 1 {
		t.Errorf("a run of today: %+v", c)
	}
}

func TestAModelWithNoPriceMakesTheCostUnknown(t *testing.T) {
	// Fails when: a budget reads a sum that leaves out a call, and takes it for the whole
	store := callStore(t)
	run := costRun(t, store, LocalPerson, time.Now(), Delivered)
	costCall(t, store, run, "claude-opus-5-6", true)
	costCall(t, store, run, "some-model", true)
	costCall(t, store, run, "some-model", true)
	sum, rows, err := store.Costs(CostQuery{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []Cost{sum, rows[0].Cost} {
		if c.Cost != nil || !is(&c.Known, 0.014) || c.Calls != 3 || len(c.Unknown) != 1 || c.Unknown[0] != (UnknownCost{"some-model", 2, whyNoPrice}) {
			t.Errorf("got %+v", c)
		}
	}
	if want := "not known: 2 of 3 model calls with no known cost (some-model: " + whyNoPrice + "), and $0.0140 for the rest"; sum.String() != want {
		t.Errorf("a person reads %q, want %q", sum, want)
	}
	if raw, _ := json.Marshal(sum); !strings.Contains(string(raw), `"cost":null`) {
		t.Errorf("as JSON it is %s", raw)
	}
}

func TestTheCostOfSeveralRunsIsAskedForAtOnce(t *testing.T) {
	// Fails when: a budget gets the runs of another automation, those of an earlier day, or loses the runs that a run started
	store := callStore(t)
	midnight := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	mine, other := Actor{Kind: ActorAutomation, Name: "mine", For: &LocalPerson}, Actor{Kind: ActorAutomation, Name: "other", For: &LocalPerson}
	// The last one begins with the second, which the store writes with no part after it.
	yesterday := costRun(t, store, mine, midnight.Add(-time.Nanosecond), Delivered)
	first := costRun(t, store, mine, midnight, Delivered)
	second := costRun(t, store, mine, midnight.Add(time.Hour), Inside)
	others := costRun(t, store, other, midnight.Add(2*time.Hour), Delivered)
	person := costRun(t, store, LocalPerson, midnight.Add(3*time.Hour), Delivered)
	for i, run := range []string{yesterday, first, second, others, person} {
		for range i + 1 { // 1, 2, 3, 4 and 5 calls
			costCall(t, store, run, "claude-opus-5-6", true)
		}
	}
	// An inner run of the second, and one inside of that: 6 and 7 calls.
	launch := Actor{Kind: ActorLaunch, Name: "run/" + second + "/step/x/visit/1/launch/1", For: &mine}
	inner := costRun(t, store, launch, midnight.Add(time.Hour), Delivered)
	deep := costRun(t, store, launch, midnight.Add(time.Hour), Delivered)
	for i, in := range [][2]string{{second, inner}, {inner, deep}} {
		if _, err := store.db.Exec(`INSERT INTO inner_runs (parent, step, visit, item, input, run) VALUES (?, 'x', 1, 1, '{}', ?)`, in[0], in[1]); err != nil {
			t.Fatal(err)
		}
		for range 6 + i {
			costCall(t, store, in[1], "claude-opus-5-6", true)
		}
	}
	for name, c := range map[string]struct {
		q     CostQuery
		runs  []string // the newest first
		calls int
	}{
		"all":                 {CostQuery{}, []string{person, others, second, first, yesterday}, 1 + 2 + 3 + 4 + 5 + 6 + 7},
		"by the automation":   {CostQuery{Kind: ActorAutomation, Name: "mine"}, []string{second, first, yesterday}, 1 + 2 + 3 + 6 + 7},
		"and since midnight":  {CostQuery{Kind: ActorAutomation, Name: "mine", Since: midnight}, []string{second, first}, 2 + 3 + 6 + 7},
		"by every automation": {CostQuery{Kind: ActorAutomation, Since: midnight}, []string{others, second, first}, 2 + 3 + 4 + 6 + 7},
		"one run":             {CostQuery{Run: second}, []string{second}, 3 + 6 + 7},
		"one inner run":       {CostQuery{Run: inner}, []string{inner}, 6 + 7},
		"nobody":              {CostQuery{Kind: ActorAutomation, Name: "nobody"}, nil, 0},
		"one run of another":  {CostQuery{Run: others, Kind: ActorAutomation, Name: "mine"}, nil, 0},
	} {
		sum, rows, err := store.Costs(c.q)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, r := range rows {
			got = append(got, r.Run)
		}
		if fmt.Sprint(got) != fmt.Sprint(c.runs) || sum.Calls != c.calls || !is(sum.Cost, float64(c.calls)*0.014) {
			t.Errorf("%s: the runs %v cost %v in %d calls, want %v in %d calls", name, got, sum, sum.Calls, c.runs, c.calls)
		}
	}
	if _, _, err := store.Costs(CostQuery{Run: "r-none"}); !errors.Is(err, ErrRunNotFound) {
		t.Errorf("an unknown run: %v", err)
	}
}
