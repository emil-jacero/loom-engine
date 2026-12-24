package kernel

import (
	"slices"
	"strings"
	"testing"
)

// granting is a workflow whose one step has the given keys.
func granting(step string) []byte {
	return []byte(`{"schema": "loom.workflow/v1", "name": "toy", "entry": "ship", "steps": {
		"ship": {"kind": "agent", "module": "./m", "takes": [], "gives": [], ` + step + `, "on": {"done": "deliver"}}}}`)
}

func TestTheGrantsOfAManifestAreChecked(t *testing.T) {
	top, err := ParseManifest(granting(`"grants": [
		{"connection": "forge", "acts": ["read", "push"], "on": ["me/shop#loom/{run}"]},
		{"hosts": ["pypi.org", "127.0.0.1:8080"]}]`))
	if err != nil {
		t.Fatal(err)
	}
	step, _ := top.Step("ship")
	if len(step.Grants) != 2 || step.Grants[0].Acts[1] != "push" || step.Grants[1].Hosts[0] != "pypi.org" {
		t.Fatalf("got the grants %+v", step.Grants)
	}
	if got := forRun(step.Grants, "r-1")[0].On[0]; got != "me/shop#loom/r-1" || step.Grants[0].On[0] != "me/shop#loom/{run}" {
		t.Fatalf("for the run: %q", got)
	}
	for step, want := range map[string]string{
		`"grants": [{}]`: "names neither a connection nor hosts",
		`"grants": [{"connection": "forge", "acts": ["read"], "on": ["*"], "hosts": ["a.b"]}]`:                     "is for one of the two",
		`"grants": [{"connection": "For_ge", "acts": ["read"], "on": ["*"]}]`:                                      `the connection "For_ge"`,
		`"grants": [{"connection": "forge", "on": ["*"]}]`:                                                         "lists no acts",
		`"grants": [{"connection": "forge", "acts": ["read"]}]`:                                                    "does not say in on",
		`"grants": [{"connection": "forge", "acts": ["read"], "on": ["*/shop"]}]`:                                  "before its end",
		`"grants": [{"hosts": ["https://pypi.org"]}]`:                                                              "no name of a host",
		`"grants": [{"hosts": ["pypi.*"]}]`:                                                                        "no name of a host",
		`"grants": [{"hosts": ["*.org"]}]`:                                                                         "no name with a dot",
		`"grants": [{"hosts": ["*.0.0.1"]}]`:                                                                       "no name with a dot",
		`"grants": [{"hosts": ["pypi.org:0"]}]`:                                                                    "no port",
		`"grants": [{"hosts": ["pypi.org"], "acts": ["GET"]}]`:                                                     "only reads from a host",
		`"grants": [{"connection": "forge", "acts": ["read"], "on": ["*"], "key": "x"}]`:                           "key",
		`"secrets": {"connection_forge": "K"}, "grants": [{"connection": "forge", "acts": ["read"], "on": ["*"]}]`: `"connection_forge"`,
	} {
		_, err := ParseManifest(granting(step))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", step, err, want)
		}
	}
	_, err = ParseManifest([]byte(`{"schema": "loom.workflow/v1", "name": "toy", "entry": "ask", "steps": {
		"ask": {"kind": "gate", "answers": ["yes"], "grants": [], "on": {"yes": "deliver"}}}}`))
	if err == nil {
		t.Error("a gate with grants is taken")
	}
}

func TestAPatternCoversAThingAndItsParts(t *testing.T) {
	for _, c := range []struct {
		pattern, on string
		want        bool
	}{
		{"me/shop", "me/shop", true},
		{"me/shop", "me/shop#main", true},
		{"me/shop", "me/shopping", false},
		{"me/shop#main", "me/shop", false},
		{"me/shop#main", "me/shop#main2", false},
		{"me/shop#loom/*", "me/shop#loom/r-1", true},
		{"me/shop#loom/*", "me/shop#main", false},
		{"me/*", "me/shop#main", true},
		{"me/*", "you/shop", false},
		{"*", "anything", true},
	} {
		if got := patternCovers(c.pattern, c.on); got != c.want {
			t.Errorf("%q covers %q: %v", c.pattern, c.on, got)
		}
	}
}

func TestAConnectionAllowsWhatAGrantActsOn(t *testing.T) {
	// Fails when: a run starts whose grant reaches past what the connection allows, or a grant inside it is refused
	for _, c := range []struct {
		allowed, asked string
		want           bool
	}{
		{"acme/shop", "acme/shop", true}, {"acme/shop", "acme/shop#main", true}, {"acme/shop", "acme/shop#loom/*", true},
		{"acme/shop", "acme/shop*", false}, {"acme/shop", "acme/shopping", false}, {"acme/shop", "acme/*", false},
		{"acme/*", "acme/shop#loom/{run}", true}, {"acme/*", "acme/s*", true}, {"acme/*", "ac*", false},
		{"acme/shop#loom/r-*", "acme/shop#loom/{run}", true}, {"acme/shop#loom/*", "acme/shop", false},
		{"/other", "/items", false}, {"/other", "*", true},
	} {
		if got := (Connection{On: []string{c.allowed}}).allowsOn(c.asked); got != c.want {
			t.Errorf("a connection for %s and a grant on %s: got %v", c.allowed, c.asked, got)
		}
	}
	if !(Connection{}).allowsOn("anything") {
		t.Error("a connection with no limit refuses")
	}
}

func TestACommandThatRunsNoStepGetsNoCredential(t *testing.T) {
	// Fails when: the dagger command of a review page keeps a variable that holds the credential of a connection
	t.Setenv("LOOM_CONNECTIONS", writeConnections(t, serviceConnection("http://127.0.0.1:1", "")))
	got := withoutCredentials([]string{"HOME=/home/x", "STANDIN_KEY=" + standInKey, "ANTHROPIC_API_KEY=k"})
	if want := []string{"HOME=/home/x", "ANTHROPIC_API_KEY=k"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
