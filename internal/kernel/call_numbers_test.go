package kernel

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// numberAttrs are the three fields of an end entry that milestone 5 brings.
type numberAttrs struct {
	Call       string          `json:"call"`
	FirstWord  *int64          `json:"first_word_ms"`
	DurationMS int64           `json:"duration_ms"`
	GoesOnFrom *string         `json:"goes_on_from"`
	Changed    *string         `json:"changed"`
	Prices     json.RawMessage `json:"prices"`
}

// callNumbers gives the numbers of each call of callRun, in the order of
// their end entries.
func callNumbers(t *testing.T, store *SQLite) []numberAttrs {
	t.Helper()
	entries, err := store.Journal(callRun)
	if err != nil {
		t.Fatal(err)
	}
	var all []numberAttrs
	for _, e := range entries {
		if e.Event == EventModelCallEnd {
			all = append(all, decode[numberAttrs](t, e.Attrs))
		}
	}
	return all
}

// firstCall is a call as Dagger sends it, and secondCall one that goes on
// from it: the cache mark has moved to the last message.
const (
	mark       = `,"cache_control":{"type":"ephemeral"}`
	firstCall  = `{"model":"claude-opus-5-6","max_tokens":1024,"stream":true,"output_config":{"effort":"medium"},"tools":[{"name":"look","input_schema":{"type":"object"}},{"name":"save","input_schema":{"type":"object"}}],"system":[{"type":"text","text":"You sort."` + mark + `}],"messages":[{"role":"user","content":[{"type":"text","text":"Sort these."` + mark + `}]}]}`
	secondCall = `{"model":"claude-opus-5-6","max_tokens":1024,"stream":true,"output_config":{"effort":"medium"},"tools":[{"name":"look","input_schema":{"type":"object"}},{"name":"save","input_schema":{"type":"object"}}],"system":[{"type":"text","text":"You sort."` + mark + `}],"messages":[{"role":"user","content":[{"type":"text","text":"Sort these."}]},` +
		`{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"look","input":{"at":"a"}}]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":[{"type":"text","text":"three"` + mark + `}]}]}]}`
	thirdCall = `{"model":"claude-opus-5-6","max_tokens":1024,"stream":true,"output_config":{"effort":"medium"},"tools":[{"name":"look","input_schema":{"type":"object"}},{"name":"save","input_schema":{"type":"object"}}],"system":[{"type":"text","text":"You sort."` + mark + `}],"messages":[{"role":"user","content":[{"type":"text","text":"Sort these."}]},` +
		`{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"look","input":{"at":"a"}}]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":[{"type":"text","text":"three"}]}]},` +
		`{"role":"assistant","content":[{"type":"text","text":"Done."}]},{"role":"user","content":"And now?"}]}`
)

func TestWhatChangedSinceTheCallBefore(t *testing.T) {
	// Fails when: a change that makes the cache miss is not named, is named as another one, or something that changes nothing, such as a moved cache mark, is named as a change
	change := func(from, to string) string {
		if !strings.Contains(thirdCall, from) {
			t.Fatalf("the third call does not hold %s", from)
		}
		return strings.Replace(thirdCall, from, to, 1)
	}
	for name, c := range map[string]struct{ body, want string }{
		"it only adds messages":         {thirdCall, ChangedNothing},
		"the same call again":           {secondCall, ChangedNothing},
		"another number of tokens":      {change(`"max_tokens":1024`, `"max_tokens":2048`), ChangedNothing},
		"a text as a plain string":      {change(`[{"type":"text","text":"Sort these."}]`, `"Sort these."`), ChangedNothing},
		"another model":                 {change("claude-opus-5-6", "claude-sonnet-5-6"), ChangedModel},
		"a tool less":                   {change(`,{"name":"save","input_schema":{"type":"object"}}`, ``), ChangedTools},
		"the tools in another order":    {change(`{"name":"look","input_schema":{"type":"object"}},{"name":"save","input_schema":{"type":"object"}}`, `{"name":"save","input_schema":{"type":"object"}},{"name":"look","input_schema":{"type":"object"}}`), ChangedTools},
		"another system prompt":         {change("You sort.", "You sort. It is noon."), ChangedSystem},
		"a word in an earlier message":  {change("Sort these.", "Sort those."), ChangedMessages},
		"a word in a result of a tool":  {change(`"three"`, `"four"`), ChangedMessages},
		"an earlier message left out":   {change(`,{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":[{"type":"text","text":"three"}]}]}`, ``), ChangedMessages},
		"another input of a tool":       {change(`{"at":"a"}`, `{"at":"b"}`), ChangedMessages},
		"another effort":                {change(`"medium"`, `"high"`), ChangedSettings},
		"a setting that Loom never saw": {change(`"stream":true`, `"stream":true,"depth":3`), ChangedSettings},
	} {
		t.Run(name, func(t *testing.T) {
			store := callStore(t)
			model := newRecordingModel(t, thinkingReply, nil)
			l := recordedLaunch(t, model.URL, store)
			for _, body := range []string{firstCall, secondCall, c.body} {
				send(t, l, body, nil)
			}
			got := callNumbers(t, store)
			if len(got) != 3 {
				t.Fatalf("%d calls are on record, want 3", len(got))
			}
			if *got[0].GoesOnFrom != "" || *got[0].Changed != "" {
				t.Errorf("the first call goes on from %q with the change %q, want neither", *got[0].GoesOnFrom, *got[0].Changed)
			}
			if *got[1].GoesOnFrom != got[0].Call || *got[1].Changed != ChangedNothing {
				t.Errorf("the second call goes on from %q with the change %q, want %q and nothing", *got[1].GoesOnFrom, *got[1].Changed, got[0].Call)
			}
			if *got[2].GoesOnFrom != got[1].Call || *got[2].Changed != c.want {
				t.Errorf("the third call goes on from %q with the change %q, want %q and %q", *got[2].GoesOnFrom, *got[2].Changed, got[1].Call, c.want)
			}
		})
	}
}

func TestABetaOfTheHeaderIsASetting(t *testing.T) {
	// Fails when: another anthropic-beta header between two calls is not named, though the cache depends on it, or the header itself is stored
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	l := recordedLaunch(t, model.URL, store)
	send(t, l, firstCall, nil)
	send(t, l, secondCall, map[string]string{"anthropic-beta": "a-beta-2026-01-01"})
	if got := callNumbers(t, store)[1]; *got.Changed != ChangedSettings {
		t.Errorf("the change is %q, want %q", *got.Changed, ChangedSettings)
	}
}

func TestTwoConversationsOfALaunchAreKeptApart(t *testing.T) {
	// Fails when: a call is tied to the call before it in time, and not to the one of its own conversation, or a launch sees the calls of another
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	l := recordedLaunch(t, model.URL, store)
	other := strings.NewReplacer("Sort these.", "Count them.", "three", "nine")
	for _, body := range []string{firstCall, other.Replace(firstCall), secondCall, other.Replace(secondCall)} {
		send(t, l, body, nil)
	}
	next, err := l.proxy.Open(nil, callRun, callStep)
	if err != nil {
		t.Fatal(err)
	}
	send(t, next, thirdCall, nil)
	got := callNumbers(t, store)
	for i, want := range []string{"", "", got[0].Call, got[1].Call, ""} {
		if *got[i].GoesOnFrom != want {
			t.Errorf("call %d goes on from %q, want %q", i+1, *got[i].GoesOnFrom, want)
		}
	}
}

func TestTheTimeToTheFirstWord(t *testing.T) {
	// Fails when: the time is that of the headers, of the first event or of the whole reply, and not of the first word
	const pause = 150 * time.Millisecond
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body) //nolint:errcheck
		w.Header().Set("Content-Type", "text/event-stream")
		for _, event := range []string{
			`{"type":"message_start","message":{"model":"claude-opus-5-6","usage":{"input_tokens":3}}}`,
			`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
			"pause",
			`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Blue"}}`,
			"pause",
			`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":1}}`,
			`{"type":"message_stop"}`,
		} {
			if event == "pause" {
				w.(http.Flusher).Flush()
				time.Sleep(pause)
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", event)
		}
	}))
	defer model.Close()
	store := callStore(t)
	send(t, recordedLaunch(t, model.URL, store), firstCall, nil)
	got := callNumbers(t, store)[0]
	if got.FirstWord == nil {
		t.Fatal("the entry holds no time to the first word")
	}
	if ms := pause.Milliseconds(); *got.FirstWord < ms || got.DurationMS-*got.FirstWord < ms {
		t.Errorf("the first word came after %d ms of %d ms, want a pause of %d ms before it and one after it", *got.FirstWord, got.DurationMS, ms)
	}
}

func TestACallWithNoWordHasNoTimeToIt(t *testing.T) {
	// Fails when: a failed call holds a time to a first word that never came, or lacks the other two fields
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiError(w, 529, "overloaded_error", "busy")
	}))
	defer model.Close()
	store := callStore(t)
	send(t, recordedLaunch(t, model.URL, store), firstCall, nil)
	got := callNumbers(t, store)[0]
	if got.FirstWord != nil {
		t.Errorf("the entry holds a first word after %d ms, want none", *got.FirstWord)
	}
	if got.Changed == nil || got.Prices == nil {
		t.Errorf("the entry holds the change %v and the prices %s, want both", got.Changed, got.Prices)
	}
}

func TestThePricesOfTheDay(t *testing.T) {
	// Fails when: an entry holds the prices of another model than the one that answered, an unknown model has a price or a price of 0, or the date of the list is missing
	for name, c := range map[string]struct{ answers, want string }{
		"a model of the list": {"claude-sonnet-5-6", `{"list":"` + knownPrices.Date + `","known":true,"model":"claude-sonnet-5-6","currency":"USD","per_tokens":1000000,` +
			`"input":2,"cache_write_5m":2.5,"cache_write_1h":4,"cache_read":0.1,"output":10,"us_multiplier":1.1}`},
		"a model with its date": {"claude-haiku-4-5-20251001", `{"list":"` + knownPrices.Date + `","known":true,"model":"claude-haiku-4-5-20251001","currency":"USD","per_tokens":1000000,` +
			`"input":1,"cache_write_5m":1.25,"cache_write_1h":2,"cache_read":0.1,"output":5}`},
		"a model that is not in the list": {"claude-opus-9", `{"list":"` + knownPrices.Date + `","known":false,"model":"claude-opus-9"}`},
	} {
		t.Run(name, func(t *testing.T) {
			store := callStore(t)
			model := newRecordingModel(t, strings.Replace(thinkingReply, "claude-opus-5-5", c.answers, 1), nil)
			send(t, recordedLaunch(t, model.URL, store), firstCall, nil)
			if got := callNumbers(t, store)[0].Prices; !jsonEqual(t, got, c.want) {
				t.Errorf("the prices are %s, want %s", got, c.want)
			}
		})
	}
}

func TestTheListOfPricesIsWhole(t *testing.T) {
	// Fails when: an entry of the list lacks a price, so that a sum over it takes a kind of token for free
	if _, err := time.Parse(time.DateOnly, knownPrices.Date); err != nil {
		t.Errorf("the date of the list: %v", err)
	}
	whole := func(name string, p tokenPrices) {
		if !(p.CacheRead > 0 && p.CacheRead < p.Input && p.Input < p.CacheWrite5m && p.CacheWrite5m < p.CacheWrite1h && p.CacheWrite1h < p.Output) {
			t.Errorf("%s: the prices %+v are not in their order", name, p)
		}
	}
	for name, p := range knownPrices.Models {
		whole(name, p.tokenPrices)
		if p.Fast != nil {
			whole(name+" fast", *p.Fast)
		}
		if p.LongPrompt != nil {
			whole(name+" long", p.LongPrompt.tokenPrices)
		}
	}
	if len(knownPrices.Models) == 0 {
		t.Error("the list is empty")
	}
}
