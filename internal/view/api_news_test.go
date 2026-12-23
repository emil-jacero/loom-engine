package view_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

type event struct{ ID, Name, Data string }

// listener is a program that listens to the news over a real connection.
type listener struct {
	t      *testing.T
	events chan event
	stop   func()
	began  string // the number at which the stream began
}

// online serves the API of the store on a real address of this computer.
func (a api) online() string {
	srv := httptest.NewUnstartedServer(nil)
	srv.Config.Handler = view.Server{Store: a.store, Workflows: a.t.TempDir(), Addr: srv.Listener.Addr().String()}.Handler()
	srv.Start()
	a.t.Cleanup(srv.Close)
	return srv.URL
}

func listen(t *testing.T, base, query string, header ...string) *listener {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	req, _ := http.NewRequestWithContext(ctx, "GET", base+"/api/news"+query, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("the news: %d %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	l := &listener{t: t, events: make(chan event, 1000), stop: cancel}
	began := make(chan string, 1)
	go func() {
		defer resp.Body.Close()
		defer close(l.events)
		var e event
		lines := bufio.NewScanner(resp.Body)
		for lines.Scan() {
			switch line := lines.Text(); {
			case line == "" && e.Name == "":
				select {
				case began <- e.ID:
				default:
				}
				e = event{}
			case line == "":
				l.events <- e
				e = event{}
			case strings.HasPrefix(line, "id: "):
				e.ID = line[4:]
			case strings.HasPrefix(line, "event: "):
				e.Name = line[7:]
			case strings.HasPrefix(line, "data: "):
				e.Data = line[6:]
			}
		}
	}()
	select {
	case l.began = <-began:
	case <-time.After(10 * time.Second):
		t.Fatal("the stream does not say where it begins")
	}
	return l
}

// next gives the next n events.
func (l *listener) next(n int) []event {
	l.t.Helper()
	var got []event
	for len(got) < n {
		select {
		case e, ok := <-l.events:
			if !ok {
				l.t.Fatalf("the news ended after %d events, want %d", len(got), n)
			}
			got = append(got, e)
		case <-time.After(10 * time.Second):
			l.t.Fatalf("%d events came, want %d: %v", len(got), n, got)
		}
	}
	return got
}

// quiet checks that nothing more comes.
func (l *listener) quiet() {
	l.t.Helper()
	select {
	case e, ok := <-l.events:
		if ok {
			l.t.Errorf("one event too many: %+v", e)
		}
	case <-time.After(3 * 250 * time.Millisecond):
	}
}

// delivered runs the workflow scoring to its end, with a correction by the
// way, and gives the run and how many pieces of news that makes.
func (a api) delivered() (kernel.Run, []string) {
	a.t.Helper()
	r := a.scored(`{"severity":"low"}`)
	revs, _ := a.store.Revisions(r.ID + "/score.json")
	if _, err := a.store.AddFeedback([]kernel.FeedbackRow{{Run: r.ID, Step: "score", Digest: revs[0].Digest, Kind: kernel.FeedbackComment,
		Value: []byte(`"yes"`), Author: kernel.Author{Kind: kernel.AuthorPerson}}}); err != nil {
		a.t.Fatal(err)
	}
	if _, err := a.store.AnswerGate(r.ID, kernel.GateAnswer{Method: kernel.MethodViewer, Answer: "approve"}); err != nil {
		a.t.Fatal(err)
	}
	return r, []string{"run ready", "run running", "revision", "run waiting", "gate open", "feedback", "gate closed", "run delivered"}
}

// told gives an event in the words of delivered.
func told(e event) string {
	var d struct{ Status, State string }
	json.Unmarshal([]byte(e.Data), &d) //nolint:errcheck // an event with no data is told by its name
	return strings.TrimSpace(e.Name + " " + d.Status + d.State)
}

func TestTheNewsTellsARunFromItsStartToItsEnd(t *testing.T) {
	a := newAPI(t)
	base := a.online()
	l := listen(t, base, "")
	r, want := a.delivered()
	got := l.next(len(want))
	l.quiet()
	for i, e := range got {
		if told(e) != want[i] {
			t.Errorf("event %d is %q, want %q", i, told(e), want[i])
		}
	}
	for i, want := range map[int]string{
		0: `{"run":"` + r.ID + `","workflow":"scoring","status":"ready","step":"score"}`,
		2: `{"address":"loom:` + r.ID + `/score.json","number":1,"kind":"advisory-score","media_type":"application/json"}`,
		4: `{"run":"` + r.ID + `","step":"look","kind":"review","state":"open"}`,
		5: `{"address":"loom:` + r.ID + `/score.json","number":1,"id":"f-1"}`,
	} {
		if got[i].Data != want {
			t.Errorf("event %d holds %s, want %s", i, got[i].Data, want)
		}
	}
	// The journal of the run holds what it held before there was news.
	entries, _ := a.store.Journal(r.ID)
	for _, e := range entries {
		if strings.HasPrefix(e.Event, "loom.news.") {
			t.Errorf("the journal of the run holds the news %s", e.Event)
		}
	}
}

// A listener is cut off after each number of events in turn, also between two
// events of one transaction, while the run goes on. It comes back with the
// last number that it saw.
func TestAListenerThatWasAwayGetsEveryEventOnceAndInOrder(t *testing.T) {
	a := newAPI(t)
	base := a.online()
	whole := listen(t, base, "")
	_, want := a.delivered()
	all := whole.next(len(want))
	for cut := 0; cut <= len(all); cut++ {
		t.Run(fmt.Sprintf("cut after %d", cut), func(t *testing.T) {
			l := listen(t, base, "?after="+whole.began)
			got := l.next(cut)
			l.stop()
			after := l.began // cut off before the first event
			if cut > 0 {
				after = got[cut-1].ID
			}
			back := listen(t, base, "?after="+after)
			got = append(got, back.next(len(all)-cut)...)
			back.stop()
			if !reflect.DeepEqual(got, all) {
				t.Errorf("the two halves give\n%v\nwant\n%v", got, all)
			}
		})
	}

	l := listen(t, base, "?after="+all[1].ID)
	l.next(6)
	l.stop()
	r, want := a.delivered() // it is away while a second run goes from start to end
	back := listen(t, base, "?after="+all[len(all)-1].ID)
	got := back.next(len(want))
	back.quiet()
	for i, e := range got {
		if told(e) != want[i] || !strings.Contains(e.Data, r.ID) {
			t.Errorf("event %d of the second run is %+v, want %q", i, e, want[i])
		}
	}
}

func TestAnAbandonedGateIsClosedInTheNews(t *testing.T) {
	a := newAPI(t)
	r := created(t, a.store, choicePlan)
	l := listen(t, a.online(), "")
	if _, err := a.store.Abandon(r.ID, kernel.ByCLI, ""); err != nil {
		t.Fatal(err)
	}
	if got := l.next(2); told(got[0]) != "gate closed" || told(got[1]) != "run abandoned" {
		t.Errorf("the news is %v", got)
	}
}

func TestWhereTheNewsBegins(t *testing.T) {
	a := newAPI(t)
	base := a.online()
	first := listen(t, base, "?after=0")
	_, want := a.delivered()
	all := first.next(len(want))
	last := all[len(all)-1].ID

	listen(t, base, "").quiet() // with no number it begins now
	// A number from another store is above the newest one.
	l := listen(t, base, "?after=999999")
	if l.began != last {
		t.Errorf("above the newest number the news begins at %s, want %s", l.began, last)
	}
	created(t, a.store, oneStep)
	if got := l.next(1); told(got[0]) != "run ready" {
		t.Errorf("then it goes on with %v", got)
	}
	// A browser that comes back by itself keeps its first address.
	b := listen(t, base, "?after="+all[0].ID, "Last-Event-ID", all[6].ID)
	if got := b.next(1); got[0] != all[7] {
		t.Errorf("a browser that comes back gets %+v, want %+v", got[0], all[7])
	}
	for _, after := range []string{"x", "-1", "1.5"} {
		a.refuses(a.do("GET", "/api/news?after="+after, ""), http.StatusBadRequest)
	}
}
