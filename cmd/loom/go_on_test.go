package main

import (
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/view"
)

func goOnFails(t *testing.T, want string, args ...string) {
	t.Helper()
	var out strings.Builder
	err := run(t.Context(), args, &out)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("loom %s: %v, want an error that says %q\n%s", strings.Join(args, " "), err, want, out.String())
	}
}

func TestGoOnStartsARunAndStatusSaysWhereItsStepsComeFrom(t *testing.T) {
	old := finishedStubRun(t)
	better := filepath.Join(t.TempDir(), "angles.json")
	if err := os.WriteFile(better, []byte(`[{"question": "how?", "why": "better"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	id := strings.TrimSpace(loom(t, "go-on", old, "research", "--thing", "scope/angles="+better))
	if id == old {
		t.Fatal("the run is the old one")
	}
	loom(t, "serve", "--drain")
	got := loom(t, "status", id)
	mustContain(t, "the status", got,
		"goes on   from "+old+", step research, visit 1\n", "changed   step/scope/angles\n",
		"taken     scope, visit 1, from "+old+": done\n", "taken     plan, visit 1, from "+old+": approve\n", "status    delivered\n")
	if strings.Contains(got, "loom.step.start scope") {
		t.Errorf("the step scope was launched again:\n%s", got)
	}
	if strings.Contains(loom(t, "status", old), "goes on") {
		t.Error("the old run says that it goes on from another one")
	}
	mustContain(t, "the changed thing", loom(t, "artifact", "show", id+"/angles"), "better")
	mustContain(t, "the list of the new run", loom(t, "artifact", "list", "--run", id), "loom:"+id+"/angles", "loom:"+id+"/question")
	mustContain(t, "the old thing", loom(t, "artifact", "show", old+"/angles"), "because")
}

func TestGoOnRefusesAndSaysWhy(t *testing.T) {
	old := finishedStubRun(t)
	runs := runCount(t)
	goOnFails(t, "usage: loom go-on", "go-on", old)
	goOnFails(t, "never came to a step", "go-on", old, "nowhere")
	goOnFails(t, "give <name>=<value>", "go-on", old, "write", "--input", "question")
	goOnFails(t, "names question twice", "go-on", old, "write", "--input", "question=a", "--input", "question=b")
	goOnFails(t, "not found", "go-on", "r-none", "write")

	dir := filepath.Join(os.Getenv("LOOM_WORKFLOWS"), "stub")
	if err := os.WriteFile(filepath.Join(dir, "modules", "write", "more.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	goOnFails(t, "--with-changes", "go-on", old, "write")
	if got := runCount(t); got != runs {
		t.Errorf("the store holds %d runs, want %d as before", got, runs)
	}
	id := strings.TrimSpace(loom(t, "go-on", old, "write", "--with-changes"))
	mustContain(t, "the status", loom(t, "status", id), "with a workflow that had changed")

	if err := os.Rename(dir, dir+"-gone"); err != nil {
		t.Fatal(err)
	}
	goOnFails(t, "its workflow is no longer at "+dir, "go-on", old, "write")
}

// finishedStubRun is a delivered run of the stub. The stand-in for dagger
// keeps what it was handed in the folder of each module, which would count as
// a change of its code, so these files are taken away.
func finishedStubRun(t *testing.T) string {
	t.Helper()
	id := deliveredStubRun(t)
	kept, err := filepath.Glob(filepath.Join(os.Getenv("LOOM_WORKFLOWS"), "stub", "modules", "*", "*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range kept {
		if name := filepath.Base(file); name != "run.json" && name != "dagger-module.toml" {
			if err := os.RemoveAll(file); err != nil {
				t.Fatal(err)
			}
		}
	}
	return id
}

func postGoOn(t *testing.T, run, body string) (int, string) {
	t.Helper()
	resp, err := http.Post(viewDefaultURL+"api/runs/"+run+"/go-on", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

func TestViewGoesOnFromAStep(t *testing.T) {
	old := finishedStubRun(t)
	startView(t)

	resp, err := http.Get(viewDefaultURL + "api/runs/" + old + "/go-on?step=research")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var can struct {
		Step  string
		Visit int
		Takes []struct {
			What, Text string
			Data       bool
		}
	}
	if err := json.NewDecoder(resp.Body).Decode(&can); err != nil {
		t.Fatal(err)
	}
	angles := ""
	for _, take := range can.Takes {
		if take.What == "step/scope/angles" && take.Data {
			angles = take.Text
		}
	}
	if can.Step != "research" || can.Visit != 1 || !strings.Contains(angles, "because") {
		t.Fatalf("what can change is %+v", can)
	}

	body := `{"step": "research", "things": {"scope/angles": "[]"}, "key": "once", "started_by": {"kind": "program", "name": "demo"}}`
	var row view.RunRow
	status, raw := postGoOn(t, old, body)
	if err := json.Unmarshal([]byte(raw), &row); err != nil || status != http.StatusCreated || row.StartedBy.Name != "demo" || row.State != "research" {
		t.Fatalf("the go-on: %d %s", status, raw)
	}
	if status, again := postGoOn(t, old, body); status != http.StatusOK || !strings.Contains(again, row.ID) {
		t.Errorf("the same key again: %d %s, want 200 and the run %s", status, again, row.ID)
	}
	for body, want := range map[string]int{
		`{"step": "nowhere"}`:            http.StatusBadRequest,
		`{"step": "write", "thing": {}}`: http.StatusBadRequest, // a misspelled name
		`null`:                           http.StatusBadRequest,
	} {
		if status, raw := postGoOn(t, old, body); status != want {
			t.Errorf("%s: %d %s, want %d", body, status, raw, want)
		}
	}
	if status, _ := postGoOn(t, "r-none", `{"step": "write"}`); status != http.StatusNotFound {
		t.Errorf("an unknown run: %d, want 404", status)
	}
	if err := os.WriteFile(filepath.Join(os.Getenv("LOOM_WORKFLOWS"), "stub", "modules", "write", "more.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if status, raw := postGoOn(t, old, `{"step": "write"}`); status != http.StatusConflict {
		t.Errorf("a changed workflow: %d %s, want 409", status, raw)
	}
}

// A switch takes no value, so what stands after it is an argument of its own.
func TestASwitchLeavesTheNextArgumentAlone(t *testing.T) {
	// Fails when: --with-changes counts only as the last argument
	fs := flag.NewFlagSet("go-on", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	with := fs.Bool("with-changes", false, "")
	thing := fs.String("thing", "", "")
	pos, err := parseInterspersed(fs, []string{"r-1", "--with-changes", "write", "--with-changes", "--thing", "a=b"})
	if err != nil || !*with || *thing != "a=b" || !slices.Equal(pos, []string{"r-1", "write"}) {
		t.Errorf("read %q, with changes %v, thing %q, %v", pos, *with, *thing, err)
	}
}
