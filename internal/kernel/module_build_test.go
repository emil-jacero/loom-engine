package kernel

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestTheModulesOfAStepAreFoundThroughItsClients(t *testing.T) {
	root := repoRootOfKernel(t)
	for step, want := range map[string][]string{
		"workflows/deep-research/modules/research": {"workflows/deep-research/modules/research", "modules/tools"},
		"workflows/recall/modules/distill":         {"workflows/recall/modules/distill", "modules/snapshot"},
		"workflows/stub/modules/scope":             {"workflows/stub/modules/scope"},
	} {
		got, err := modulesOf(filepath.Join(root, step))
		if err != nil {
			t.Fatal(err)
		}
		for i := range want {
			want[i] = filepath.Join(root, want[i])
		}
		if slices.Sort(got); !slices.Equal(got, slices.Sorted(slices.Values(want))) {
			t.Errorf("%s: got %q, want %q", step, got, want)
		}
	}
	if got, err := modulesOf("github.com/a/b/c@main"); err != nil || !slices.Equal(got, []string{"github.com/a/b/c@main"}) {
		t.Errorf("a remote module: got %q, %v", got, err)
	}
}

func TestAClientOfAModuleThatIsGoneIsNamed(t *testing.T) {
	dir := t.TempDir()
	client := filepath.Join(dir, "clients", "gone", "src", "dagger_clients", "gone")
	if err := os.MkdirAll(client, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(client, "_target.py"), []byte("REF = \"/modules/gone-for-good\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := modulesOf(dir); err == nil || !strings.Contains(err.Error(), "/modules/gone-for-good") {
		t.Errorf("got %v", err)
	}
}

// Dagger keeps what it built by the commit, and the launch takes the pinned one.
func TestAModuleFromElsewhereIsBuiltAtItsPin(t *testing.T) {
	for ref, want := range map[string]string{
		"github.com/a/b/c@main":   "github.com/a/b/c@c0ffee",
		"github.com/a/b/c":        "github.com/a/b/c@c0ffee",
		"git@github.com:a/b/c@v1": "git@github.com:a/b/c@c0ffee",
		"git@github.com:a/b/c":    "git@github.com:a/b/c@c0ffee",
	} {
		dir := t.TempDir()
		client := filepath.Join(dir, "clients", "far", "src", "dagger_clients", "far")
		if err := os.MkdirAll(client, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(client, "_target.py"), []byte("REF = \""+ref+"\"\nPIN = \"c0ffee\"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if got, err := modulesOf(dir); err != nil || !slices.Equal(got, []string{dir, want}) {
			t.Errorf("%s: got %q, %v, want %q", ref, got, err, want)
		}
	}
}

func repoRootOfKernel(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// The constructor is called with an empty value for what it needs, and
// nothing else of the module is called.
func TestABuildCallsOnlyTheConstructor(t *testing.T) {
	var asked []string
	arg := func(name, kind, object string) map[string]any {
		return map[string]any{"name": name, "defaultValue": nil, "typeDef": map[string]any{"kind": kind, "optional": false, "asObject": map[string]any{"name": object}}}
	}
	args := []any{arg("key", "OBJECT_KIND", "Secret"), arg("place", "STRING_KIND", "")}
	engine := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Query string }
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
			t.Error(err)
		}
		var data any
		switch {
		case strings.Contains(q.Query, "moduleSource"):
			data = map[string]any{"moduleSource": map[string]any{"asModule": map[string]any{"name": "my-tools", "objects": []any{
				map[string]any{"asObject": map[string]any{"name": "MyToolsNote"}},
				map[string]any{"asObject": map[string]any{"name": "MyTools", "constructor": map[string]any{"args": args}}}}}}}
		case strings.Contains(q.Query, "setSecret"):
			data = map[string]any{"empty": map[string]any{"id": "S1"}}
		case strings.Contains(q.Query, "__type"):
			data = map[string]any{"__type": map[string]any{"fields": []any{map[string]any{"name": "secret"}, map[string]any{"name": "myTools"}}}}
		default:
			asked = append(asked, q.Query)
			data = map[string]any{}
		}
		json.NewEncoder(w).Encode(map[string]any{"data": data}) //nolint:errcheck
	}))
	defer engine.Close()
	port, err := strconv.Atoi(engine.URL[strings.LastIndex(engine.URL, ":")+1:])
	if err != nil {
		t.Fatal(err)
	}
	session := daggerSession{Port: port, Token: "t"}
	if err := session.construct(context.Background(), "/a/module"); err != nil {
		t.Fatal(err)
	}
	if want := []string{`{ myTools(key: "S1", place: "") { id } }`}; !slices.Equal(asked, want) {
		t.Errorf("asked for %q, want %q", asked, want)
	}
	args = []any{arg("where", "OBJECT_KIND", "Service")}
	if err := session.construct(context.Background(), "/a/module"); err == nil || !strings.Contains(err.Error(), "the argument where") {
		t.Errorf("a constructor that needs a service: got %v", err)
	}
}
