package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The command tests of slice S6 of the change artifact-model: loom artifact
// list --run <run> prints a header line, then one line for each revision
// that the run took in at its start, then one line for each revision
// that a step of the run wrote, in the order of the writes. What the run
// took in is its question, its prompt, its snapshot and then its memories
// (slices S1 and S2 of the change run-inputs). Each line holds the address,
// the number, in or out, the step or a hyphen, and the media type. Each test
// runs the command entry with the stand-in for dagger, a real store and real
// files in a temporary LOOM_HOME. A command that run refuses exits 1 in main.

// runRow is one line of loom artifact list --run after its header.
type runRow struct {
	address, number, way, step, mediaType string
}

// editedMediaType is the media type of a revision that loom artifact edit
// adds, as byPerson adds the revisions of team-lessons.
const editedMediaType = "text/plain; charset=utf-8"

// runRows runs loom artifact list --run id and returns each line after the
// header line. The media type is the rest of the line, since it may hold a
// space.
func runRows(t *testing.T, id string) []runRow {
	t.Helper()
	list := loom(t, "artifact", "list", "--run", id)
	var lines []string
	for line := range strings.SplitSeq(list, "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		t.Fatalf("loom artifact list --run %s printed nothing", id)
	}
	var rows []runRow
	for _, line := range lines[1:] {
		f := strings.Fields(line)
		if len(f) < 5 {
			t.Fatalf("a line of loom artifact list --run %s has fewer than five columns: %q\n%s", id, line, list)
		}
		rows = append(rows, runRow{f[0], f[1], f[2], f[3], strings.Join(f[4:], " ")})
	}
	return rows
}

func mustListRows(t *testing.T, id string, want []runRow) {
	t.Helper()
	if got := runRows(t, id); !reflect.DeepEqual(got, want) {
		t.Errorf("loom artifact list --run %s gives the lines\n%+v\nwant\n%+v", id, got, want)
	}
}

// tookIn is the line of the question or the prompt of the run id, by name.
func tookIn(id, name string) runRow {
	return runRow{"loom:" + id + "/" + name, "1", "in", "-", "text/plain"}
}

// runBeforeItsQuestionWasAnArtifact makes a run of the workflow stub as a
// Loom made it before it kept the question as an artifact: through the store
// that loom uses, with the question in the input of the run and with no
// artifact that the run took in. It returns the id of the run.
func runBeforeItsQuestionWasAnArtifact(t *testing.T) string {
	t.Helper()
	wf, err := kernel.LoadWorkflow(filepath.Join(os.Getenv("LOOM_WORKFLOWS"), "stub"))
	if err != nil {
		t.Fatal(err)
	}
	store, err := kernel.OpenSQLite(filepath.Join(os.Getenv("LOOM_HOME"), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	r := kernel.NewRun(kernel.NewRunID(), wf.Dir, wf.Digest, wf.Topology, json.RawMessage(`{"question": "why is the sky blue?"}`))
	r.Modules = wf.Modules
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	return r.ID
}

// reportAndSource is an envelope of the step write with report.md and one
// source file, sources.json, each with its own media type.
const reportAndSource = `{"outcome": "done", "output": {"title": "sky"}, "artifacts": [` +
	`{"name": "report.md", "media_type": "text/markdown", "content": "# Report\n", "why": "The report of the run."}, ` +
	`{"name": "sources.json", "media_type": "application/json", "content": "[\"https://example.org/sky\"]", "why": "The sources of the report."}]}`

// dataOf is the line of a member of the output of a step, which is a data
// artifact of its run.
func dataOf(run, name, number, step string) runRow {
	return runRow{"loom:" + run + "/" + name, number, "out", step, "application/json"}
}

func TestArtifactListRunPrintsTheRevisionsThatTheRunWrote(t *testing.T) {
	// Scenario: The revisions that a run wrote
	// Fails when: loom artifact list --run <run> does not print the in line of the question and then exactly three out lines, title, which the step returned as data, report.md and sources.json, each with its address, the number 1, the step write and its media type.
	moduleEnv(t, writeTopology, map[string]string{"write.json": reportAndSource})
	id := startToGate(t)
	mustListRows(t, id, []runRow{
		tookIn(id, "question"),
		dataOf(id, "title", "1", "write"),
		{"loom:" + id + "/report.md", "1", "out", "write", "text/markdown"},
		{"loom:" + id + "/sources.json", "1", "out", "write", "application/json"},
	})
}

func TestArtifactListRunPrintsAPlanThatIsWrittenTwiceOnTwoLines(t *testing.T) {
	// Scenario: A plan that is written twice has two lines
	// Fails when: the list of a run whose step scope returned plan.md twice does not hold one out line for revision 1 and then one for revision 2 of loom:<run>/plan.md, each after the line of the data angles of the same launch.
	id := planTwice(t, firstPlan, firstWhy, secondPlan, secondWhy)
	mustListRows(t, id, []runRow{
		tookIn(id, "question"),
		dataOf(id, "angles", "1", "scope"),
		{"loom:" + id + "/plan.md", "1", "out", "scope", "text/markdown"},
		dataOf(id, "angles", "2", "scope"),
		{"loom:" + id + "/plan.md", "2", "out", "scope", "text/markdown"},
	})
}

func TestArtifactListRunPrintsWhatTheRunTookIn(t *testing.T) {
	// Scenario: What a run took in
	// Fails when: a run that started on revision 2 of team-lessons, and whose steps returned only the data angles, does not list the line of its question and then one line loom:team-lessons, 2, in, a hyphen for the step, and its media type, and then the data of its steps.
	memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustListRows(t, id, []runRow{
		tookIn(id, "question"),
		{"loom:team-lessons", "2", "in", "-", editedMediaType},
		dataOf(id, "angles", "1", "scope"),
		dataOf(id, "angles", "2", "research"),
	})
}

func TestArtifactListRunPrintsTheRevisionThatTheRunWasStartedOnAndNotTheNewest(t *testing.T) {
	// Scenario: What a run took in (a start on an earlier revision)
	// Fails when: a run that started on team-lessons@1 lists revision 2, the newest, as what it took in, in place of revision 1.
	memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons@1", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustListRows(t, id, []runRow{
		tookIn(id, "question"),
		{"loom:team-lessons", "1", "in", "-", editedMediaType},
		dataOf(id, "angles", "1", "scope"),
		dataOf(id, "angles", "2", "research"),
	})
}

func TestArtifactListRunPrintsARevisionThatTheRunWroteToAProjectArtifact(t *testing.T) {
	// Scenario: A revision that a run wrote to a project artifact
	// Fails when: the list of a run whose step scope wrote revision 3 of team-lessons holds no line loom:team-lessons, 3, out, scope.
	id := writeThirdRevision(t)
	for _, row := range runRows(t, id) {
		if row.address == "loom:team-lessons" && row.number == "3" && row.way == "out" && row.step == "scope" {
			return
		}
	}
	t.Errorf("loom artifact list --run %s holds no line loom:team-lessons 3 out scope:\n%+v", id, runRows(t, id))
}

func TestArtifactListRunPrintsWhatTheRunStartedOnAndThenWhatItWrote(t *testing.T) {
	// Scenario: none, this test covers the Done when line of slice S6
	// Done when: `loom artifact list --run <run>` prints one `in` line for the question, one for the project artifact that the run started on and one `out` line for each revision that the run wrote.
	// Fails when: the list of a run that started on revision 2 of team-lessons and wrote revision 3 is not the in line of the question, the in line of revision 2 the out line of the data that the step returned and then the out line of revision 3, and nothing else.
	id := writeThirdRevision(t)
	mustListRows(t, id, []runRow{
		tookIn(id, "question"),
		{"loom:team-lessons", "2", "in", "-", editedMediaType},
		dataOf(id, "angles", "1", "scope"),
		{"loom:team-lessons", "3", "out", "scope", "text/markdown"},
	})
}

func TestArtifactListRunRefusesARunThatDoesNotExist(t *testing.T) {
	// Scenario: A run that does not exist is refused
	// Fails when: loom artifact list --run r-000000 succeeds when no run r-000000 exists, or its error does not name r-000000.
	memoryEnv(t)
	mustContain(t, "the error", loomFails(t, "artifact", "list", "--run", "r-000000"), "r-000000")
}

func TestArtifactListRunRefusesARunAndANameTogether(t *testing.T) {
	// Scenario: A run and a name together are refused
	// Fails when: loom artifact list with --run <run> and the name notes, in either order, succeeds, or its error does not say that --run takes no name.
	memoryEnv(t)
	id := startRun(t, "stub", "why is the sky blue?")
	for name, args := range map[string][]string{
		"the name after the run": {"artifact", "list", "--run", id, "notes"},
		"the name before --run":  {"artifact", "list", "notes", "--run", id},
	} {
		t.Run(name, func(t *testing.T) {
			mustContain(t, "the error", loomFails(t, args...), "--run", "takes no name")
		})
	}
}

func TestArtifactListRunPutsTheQuestionAndThePromptFirst(t *testing.T) {
	// Scenario: The question and the prompt stand first
	// Fails when: the list of a run with a question, a prompt and revision 2 of team-lessons is not the lines of the question, the prompt and team-lessons in this order, each with the word in and a hyphen for the step, before its steps have run, and after it with the data of its steps below them
	memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons", "--prompt", sourcesPrompt, blueQuestion)
	want := []runRow{
		tookIn(id, "question"),
		tookIn(id, "prompt"),
		{"loom:team-lessons", "2", "in", "-", editedMediaType},
	}
	mustListRows(t, id, want)
	loom(t, "serve", "--drain")
	mustListRows(t, id, append(want, dataOf(id, "angles", "1", "scope"), dataOf(id, "angles", "2", "research")))
}

func TestArtifactListRunPutsTheSnapshotBeforeTheMemory(t *testing.T) {
	// Scenario: The list of the run holds the snapshot
	// Fails when: the list of a run with a question, a snapshot and revision 2 of team-lessons, with or without a prompt, is not the lines of the question, the prompt when there is one, the snapshot and team-lessons in this order, each with the word in and a hyphen for the step, and after the step distill the out lines of what it wrote
	for name, c := range map[string]struct {
		args  []string
		texts []string // the names of the texts that the run took in
	}{
		"with no prompt": {nil, []string{"question"}},
		"with a prompt":  {[]string{"--prompt", sourcesPrompt}, []string{"question", "prompt"}},
	} {
		t.Run(name, func(t *testing.T) {
			snapshotEnv(t)
			teamLessons(t)
			startRun(t, researchModule, skyQuestion)
			id := startRun(t, append([]string{learnModule, "--memory", "lessons=team-lessons", "deep-research"}, c.args...)...)
			var want []runRow
			for _, text := range c.texts {
				want = append(want, tookIn(id, text))
			}
			want = append(want,
				runRow{"loom:" + id + "/snapshot", "1", "in", "-", "application/json"},
				runRow{"loom:team-lessons", "2", "in", "-", editedMediaType})
			mustListRows(t, id, want)
			loom(t, "serve", "--drain")
			mustListRows(t, id, append(want, dataOf(id, "angles", "1", "distill"), runRow{"loom:team-lessons", "3", "out", "distill", "text/markdown"}))
		})
	}
}

func TestArtifactListRunSaysThatARunWithNoArtifactHasNone(t *testing.T) {
	// Scenario: A run with no artifact
	// Guard: a run from before the change lists what it listed before.
	// Fails when: loom artifact list --run <run> fails, or does not print no artifact, for a run that was made before Loom kept the question as an artifact, that took in no memory and whose step returned neither data nor a file.
	moduleEnv(t, writeTopology, map[string]string{"write.json": `{"outcome": "done", "output": {}, "artifacts": []}`})
	id := runBeforeItsQuestionWasAnArtifact(t)
	loom(t, "serve", "--drain")
	if got := statusOf(t, id); got != "delivered" {
		t.Fatalf("the run %s is %s, want delivered", id, got)
	}
	if list := strings.TrimSpace(loom(t, "artifact", "list", "--run", id)); list != "no artifact" {
		t.Errorf("loom artifact list --run %s prints\n%s\nwant no artifact", id, list)
	}
}

func TestArtifactListRunHasNoLineForAMemoryWithNoRevision(t *testing.T) {
	// Scenario: What a run took in (the edge: a memory bound to a name with no revision takes in nothing)
	// Fails when: a run whose memory recall is bound to new-lessons, which has no revision, and whose steps returned nothing, gets a line for new-lessons, or any line but that of its question.
	writesEnv(t, `{"outcome": "done", "output": {}, "artifacts": []}`)
	id := startRun(t, "stub", "--memory", "recall=new-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustListRows(t, id, []runRow{tookIn(id, "question")})
}
