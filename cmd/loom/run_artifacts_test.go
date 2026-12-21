package main

import (
	"reflect"
	"strings"
	"testing"
)

// The command tests of slice S6 of the change artifact-model: loom artifact
// list --run <run> prints a header line, then one line for each revision
// that the run took in when it started, then one line for each revision
// that a step of the run wrote, in the order of the writes. Each line holds
// the address, the number, in or out, the step or a hyphen, and the media
// type. Each test runs the command entry with the stand-in for dagger, a
// real store and real files in a temporary LOOM_HOME. A command that run
// refuses exits 1 in main.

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

// reportAndSource is an envelope of the step write with report.md and one
// source file, sources.json, each with its own media type.
const reportAndSource = `{"outcome": "done", "output": {"title": "sky"}, "artifacts": [` +
	`{"name": "report.md", "media_type": "text/markdown", "content": "# Report\n", "why": "The report of the run."}, ` +
	`{"name": "sources.json", "media_type": "application/json", "content": "[\"https://example.org/sky\"]", "why": "The sources of the report."}]}`

func TestArtifactListRunPrintsTheRevisionsThatTheRunWrote(t *testing.T) {
	// Scenario: The revisions that a run wrote
	// Fails when: loom artifact list --run <run> does not print exactly two out lines, report.md then sources.json, each with its address, the number 1, the step write and its media type.
	moduleEnv(t, writeTopology, map[string]string{"write.json": reportAndSource})
	id := startToGate(t)
	mustListRows(t, id, []runRow{
		{"loom:" + id + "/report.md", "1", "out", "write", "text/markdown"},
		{"loom:" + id + "/sources.json", "1", "out", "write", "application/json"},
	})
}

func TestArtifactListRunPrintsAPlanThatIsWrittenTwiceOnTwoLines(t *testing.T) {
	// Scenario: A plan that is written twice has two lines
	// Fails when: the list of a run whose step scope returned plan.md twice does not hold one out line for revision 1 and then one for revision 2 of loom:<run>/plan.md.
	id := planTwice(t, firstPlan, firstWhy, secondPlan, secondWhy)
	mustListRows(t, id, []runRow{
		{"loom:" + id + "/plan.md", "1", "out", "scope", "text/markdown"},
		{"loom:" + id + "/plan.md", "2", "out", "scope", "text/markdown"},
	})
}

func TestArtifactListRunPrintsWhatTheRunTookIn(t *testing.T) {
	// Scenario: What a run took in
	// Fails when: a run that started on revision 2 of team-lessons, and wrote nothing, does not list one line loom:team-lessons, 2, in, a hyphen for the step, and its media type.
	memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustListRows(t, id, []runRow{{"loom:team-lessons", "2", "in", "-", editedMediaType}})
}

func TestArtifactListRunPrintsTheRevisionThatTheRunWasStartedOnAndNotTheNewest(t *testing.T) {
	// Scenario: What a run took in (a start on an earlier revision)
	// Fails when: a run that started on team-lessons@1 lists revision 2, the newest, as what it took in, in place of revision 1.
	memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons@1", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustListRows(t, id, []runRow{{"loom:team-lessons", "1", "in", "-", editedMediaType}})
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
	// Done when: `loom artifact list --run <run>` prints one `in` line for the project artifact that the run started on and one `out` line for each revision that the run wrote.
	// Fails when: the list of a run that started on revision 2 of team-lessons and wrote revision 3 is not the in line of revision 2 and then the out line of revision 3, and nothing else.
	id := writeThirdRevision(t)
	mustListRows(t, id, []runRow{
		{"loom:team-lessons", "2", "in", "-", editedMediaType},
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

func TestArtifactListRunSaysThatARunWithNoArtifactHasNone(t *testing.T) {
	// Scenario: A run with no artifact
	// Fails when: loom artifact list --run <run> fails, or does not print no artifact, for a run that took in nothing and whose steps returned no artifact.
	moduleEnv(t, writeTopology, map[string]string{"write.json": done})
	id := startToGate(t)
	mustContain(t, "the list", loom(t, "artifact", "list", "--run", id), "no artifact")
}

func TestArtifactListRunSaysThatARunBoundToANameWithNoRevisionHasNone(t *testing.T) {
	// Scenario: A run with no artifact (a memory bound to a name with no revision takes in nothing)
	// Fails when: a run whose memory recall is bound to new-lessons, which has no revision, and whose steps returned no artifact, gets a line for new-lessons in place of no artifact.
	writesEnv(t, done)
	id := startRun(t, "stub", "--memory", "recall=new-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	list := loom(t, "artifact", "list", "--run", id)
	mustContain(t, "the list", list, "no artifact")
	if strings.Contains(list, "new-lessons") {
		t.Errorf("the list names new-lessons, which the run did not take in:\n%s", list)
	}
}
