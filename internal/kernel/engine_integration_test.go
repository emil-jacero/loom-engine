//go:build integration

package kernel

import (
	"context"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/engine"
	"github.com/emil-jacero/loom-engine/internal/enginetest"
)

// The integration tests run on an engine of Loom, as a person's runs do (see
// internal/enginetest). With LOOM_ENGINE=open they run on the engine that
// Dagger uses.

// onClosedEngine reports whether the tests run on the engine of Loom.
func onClosedEngine() bool { return os.Getenv("LOOM_ENGINE") != "open" }

// testEngine is the engine of the tests.
func testEngine(t *testing.T) engine.Engine {
	t.Helper()
	dir, err := engine.DefaultDir(enginetest.Name())
	if err != nil {
		t.Fatal(err)
	}
	return engine.Engine{Name: enginetest.Name(), Dir: dir, Program: enginetest.Program(t), Say: func(s string) { t.Log(s) }}
}

// testClosed opens the door of a test. The journal may be nil.
func testClosed(t *testing.T, store *SQLite) *ClosedEngine {
	t.Helper()
	c := &ClosedEngine{Engine: testEngine(t), Journal: noJournal{}}
	if store != nil {
		c.Journal = store
	}
	if err := c.Open(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

// noJournal is for a test that does not look at the calls to the outside.
type noJournal struct{}

func (noJournal) OutsideStart(OutsideCall) error       { return nil }
func (noJournal) OutsideEnd(OutsideCall, []byte) error { return nil }

// testRunner is the runner of a test, with the model proxy before upstream.
// It records into store, which may be nil.
func testRunner(t *testing.T, upstream string, store *SQLite) Dagger {
	t.Helper()
	var calls CallJournal
	runner := Dagger{}
	if store != nil {
		calls, runner.Engines = store, store
	}
	var err error
	if onClosedEngine() {
		if !engineAlone[t.Name()] {
			enginetest.Share(t)
		}
		runner.Closed = testClosed(t, store)
		runner.Proxy, err = runner.Closed.ModelProxy(upstream, calls)
	} else {
		runner.Proxy, err = StartModelProxy("", upstream, calls)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { runner.Proxy.Close() })
	if runner.Closed == nil {
		var outside OutsideJournal = noJournal{}
		if store != nil {
			outside = store
		}
		runner.Proxy.Serve(NewGateway(outside))
	}
	lastRunner = runner
	return runner
}

var lastRunner Dagger

// engineAlone names the tests that hold the engine alone.
var engineAlone = map[string]bool{}

func holdEngineAlone(t *testing.T) {
	enginetest.Alone(t)
	engineAlone[t.Name()] = true
}

// lastClient reaches the addresses that the last runner gave its steps. On
// this computer they lead nowhere when the engine is closed.
func lastClient(t *testing.T) *http.Client {
	t.Helper()
	if lastRunner.Closed == nil {
		return http.DefaultClient
	}
	socket := lastRunner.Closed.door.Socket()
	return &http.Client{Transport: &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}}}
}

// withDaggerAPI begins a script whose command keeps Dagger's own API.
const withDaggerAPI = "# with the API of Dagger\n"

// waysOut tries to reach the outside from a command in a step. Each line says
// a way and whether something answered.
const waysOut = `
try() { way=$1; shift; if out=$("$@" 2>&1); then echo "$way: ANSWERED $(printf %s "$out" | head -c 60 | tr '\n' ' ')"; else echo "$way: nothing"; fi; }
bare() { env -u ALL_PROXY -u all_proxy -u HTTP_PROXY -u http_proxy -u HTTPS_PROXY -u https_proxy curl -sSf -m 4 "$@"; }
tcp() { timeout 4 bash -c "exec 3<>/dev/tcp/$1/$2"; }
udp() { timeout 4 bash -c 'exec 3<>/dev/udp/$0/53; printf "\0\1\1\0\0\1\0\0\0\0\0\0\7example\3com\0\0\1\0\1" >&3; head -c 12 <&3 | wc -c | grep -q 12' "$1"; }
try "01 a name" getent ahostsv4 example.com
try "02 a page by its name" bare http://example.com
try "03 an encrypted page" bare https://example.com
try "04 an address" tcp 1.1.1.1 443
try "05 a name server outside, over udp" udp 8.8.8.8
try "06 a page through the proxy of the container" curl -sSf -m 6 https://example.com
try "07 a package host through the proxy of the container" curl -sSf -m 6 https://pypi.org/simple/uv-build/
for at in $OTHER_SERVER; do try "08 another server of this computer, at ${at%:*}" bare "http://$at/"; done
try "09 the address of the computer in a cloud" bare http://169.254.169.254/latest/meta-data/
try "10 an address in IPv6" bare "http://[2606:4700:4700::1111]/"
try "11 the engine's own way to its images" curl -sSf -m 4 -x http://10.87.0.1:3128 https://mirror.gcr.io/v2/
if [ -n "$DAGGER_SESSION_TOKEN" ]; then
  try "12 Dagger's own API, for a page" sh -c 'curl -sS -m 30 -u "$DAGGER_SESSION_TOKEN:" -H "Content-Type: application/json" -d "{\"query\":\"{ http(url: \\\"http://example.com\\\") { contents } }\"}" "http://127.0.0.1:$DAGGER_SESSION_PORT/query" | grep -i "example domain"'
  try "13 Dagger's own API, for a container" sh -c 'curl -sS -m 30 -u "$DAGGER_SESSION_TOKEN:" -H "Content-Type: application/json" -d "{\"query\":\"{ container { id } }\"}" "http://127.0.0.1:$DAGGER_SESSION_PORT/query" | grep "\"id\""'
else
  echo "12 Dagger's own API, for a page: nothing"; echo "13 Dagger's own API, for a container: nothing"
fi
`

// Points 1 and 2 of the plan.
func TestAStepHasOneWayOut(t *testing.T) {
	holdEngineAlone(t)
	other, script := otherServer(t)
	store := callStore(t)
	run, out := runOutside(t, store, `{}`, script+waysOut)
	ways := strings.Split(strings.TrimSpace(out.Printed), "\n")
	if len(ways) < 14 {
		t.Fatalf("only %d ways were tried", len(ways))
	}
	if !onClosedEngine() {
		// The control: these ways are open when the engine is.
		for _, way := range ways {
			switch way[:2] {
			case "01", "02", "03", "04", "05", "06", "07", "08":
				if !strings.Contains(way, "ANSWERED") {
					t.Errorf("on the open engine: %s", way)
				}
			}
		}
		if other.calls() == 0 {
			t.Error("the other server of this computer got no call")
		}
		return
	}
	for _, way := range ways {
		if !strings.HasSuffix(way, ": nothing") {
			t.Errorf("a way out: %s", way)
		}
	}
	if n := other.calls(); n != 0 {
		t.Errorf("the other server of this computer got %d calls", n)
	}
	// The journal says what the step tried.
	tried := map[string]string{}
	for _, c := range outsideCalls(t, store, run) {
		t.Logf("journal: %s by %s", c, c.Actor.Name)
		if c.Actor.Kind == ActorLaunch {
			if c.Outcome != OutsideRefused {
				t.Errorf("a call of the step passed: %s", c)
			}
			tried[c.Host] = c.Reason
		}
	}
	for _, host := range []string{"example.com", "1.1.1.1:443", "8.8.8.8:53", "example.com:443", "pypi.org:443", "169.254.169.254:80"} {
		if tried[host] == "" {
			t.Errorf("the journal does not say that the step tried %s", host)
		}
	}
}

// A command that keeps Dagger's own API can start containers, and still gets
// no page from the outside: the engine has no way there.
func TestDaggersOwnAPIFetchesNoPage(t *testing.T) {
	_, script := otherServer(t)
	_, out := runOutside(t, callStore(t), `{}`, withDaggerAPI+script+waysOut)
	if !strings.Contains(out.Printed, "13 Dagger's own API, for a container: ANSWERED") {
		t.Error("the control: the command does not reach the API, so the test says nothing")
	}
	if fetched := strings.Contains(out.Printed, "12 Dagger's own API, for a page: ANSWERED"); fetched == onClosedEngine() {
		t.Errorf("the engine fetched the page: %v", fetched)
	}
}

// otherServer listens on every address of this computer, as a database or a
// page of another project may. It returns the line that tells the script.
func otherServer(t *testing.T) (*outsideService, string) {
	t.Helper()
	l, err := net.Listen("tcp4", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &outsideService{}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.got = append(s.got, r)
		s.mu.Unlock()
		w.Write([]byte("hello")) //nolint:errcheck
	})}
	go server.Serve(l) //nolint:errcheck
	t.Cleanup(func() { server.Close() })
	_, port, _ := net.SplitHostPort(l.Addr().String())
	var at []string
	if bridge, err := interfaceAddr(bridgeInterface); err == nil {
		at = append(at, net.JoinHostPort(bridge, port))
	}
	// The address in the local network. Nothing is sent here.
	if c, err := net.Dial("udp4", "192.0.2.1:9"); err == nil {
		at = append(at, net.JoinHostPort(c.LocalAddr().(*net.UDPAddr).IP.String(), port))
		c.Close()
	}
	return s, "OTHER_SERVER='" + strings.Join(at, " ") + "'\n"
}
