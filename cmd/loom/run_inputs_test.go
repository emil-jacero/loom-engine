package main

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The command tests of slice S1 of the change run-inputs: the question and
// the prompt of a start are the artifacts <run>/question and <run>/prompt of
// the new run. Each test runs the command entry with the stand-in for
// dagger, a real store and real files in a temporary LOOM_HOME. The tests of
// loom artifact list --run are in run_artifacts_test.go.

// The question and the prompt of the scenarios, each with its SHA-256,
// computed with sha256sum.
const (
	blueQuestion       = "Is the sky blue?"
	blueQuestionDigest = "d5a2b8c383145331ac5996a529314d185bc01e452222656683c13b99e9193aca"
	sourcesPrompt      = "Use primary sources."
	sourcesDigest      = "8fde194f240529bfae5e209853dde1ffa423692a0044cc0ad31383cf2cca52ef"
)

// jsonQuestion is the text of a JSON object. A program that reads it and
// writes it again changes its spaces, the order of its keys and its number.
const jsonQuestion = `{ "topic":  "sky",` + "\n" + `  "about": ["blue", "red"], "year": 2026.0 }`

// mustBeATextOfAPerson checks the facts of the question or the prompt of the
// run id: what mustBeTakenIn checks, with the media type text/plain and a why
// that says what the text is.
func mustBeATextOfAPerson(t *testing.T, id, name, digest string) {
	t.Helper()
	mustBeTakenIn(t, id, name, "text/plain", digest, name)
}

// mustBeTakenIn checks the facts of the run's own artifact name: it is at
// revision 1, a file of this media type, made by a person and by no step,
// with this digest and a why that holds these words.
func mustBeTakenIn(t *testing.T, id, name, mediaType, digest, words string) {
	t.Helper()
	lines := factsLines(t, id+"/"+name)
	if lines[0] != (factLine{"address", "loom:" + id + "/" + name}) || lines[1] != (factLine{"revision", "1"}) {
		t.Errorf("the first two lines are %v and %v, want the address loom:%s/%s and revision 1", lines[0], lines[1], id, name)
	}
	facts := factsOf(lines)
	for fact, want := range map[string]string{
		"loom.maker":        "person",
		"loom.media_type":   mediaType,
		"loom.digest":       digest,
		"loom.storage_kind": "file",
	} {
		if facts[fact] != want {
			t.Errorf("the fact %s is %q, want %q", fact, facts[fact], want)
		}
	}
	for _, fact := range []string{"loom.run", "loom.step"} {
		if value, ok := facts[fact]; ok {
			t.Errorf("the fact %s is %q, want no such fact: no step wrote the artifact", fact, value)
		}
	}
	if why := facts["loom.why"]; !strings.Contains(strings.ToLower(why), words) {
		t.Errorf("the why of %s is %q, want one that names %s", name, why, words)
	}
}

// storeCounts is what a refused start must leave as it was: the number of
// runs, of revisions and of journal entries in the store.
type storeCounts struct{ runs, revisions, entries int }

// storeDB opens the SQLite file of LOOM_HOME. No command lists the revisions
// of a run whose id it never printed, so the tests of a refused start count
// the rows of the store.
func storeDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(os.Getenv("LOOM_HOME"), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func countStore(t *testing.T) storeCounts {
	t.Helper()
	db := storeDB(t)
	defer db.Close()
	var c storeCounts
	if err := db.QueryRow(`SELECT (SELECT COUNT(*) FROM runs), (SELECT COUNT(*) FROM revisions), (SELECT COUNT(*) FROM journal)`).
		Scan(&c.runs, &c.revisions, &c.entries); err != nil {
		t.Fatal(err)
	}
	return c
}

// mustAddNothing runs loom start with these arguments, which it must refuse,
// and checks that the store holds what it held before.
func mustAddNothing(t *testing.T, args ...string) {
	t.Helper()
	loom(t, "status") // makes the store when the test has none
	before := countStore(t)
	loomFails(t, append([]string{"start"}, args...)...)
	if after := countStore(t); after != before {
		t.Errorf("the refused start changed the store from %+v to %+v", before, after)
	}
}

// refuseInsert makes the store of LOOM_HOME refuse each new row of a table
// for which the condition holds, as a write that fails does.
func refuseInsert(t *testing.T, table, condition string) {
	t.Helper()
	loom(t, "status") // makes the store
	db := storeDB(t)
	defer db.Close()
	if _, err := db.Exec(`CREATE TRIGGER refused BEFORE INSERT ON ` + table + ` WHEN ` + condition +
		` BEGIN SELECT RAISE(ABORT, 'the test refuses this row'); END`); err != nil {
		t.Fatal(err)
	}
}

func TestTheQuestionOfARunIsShownByItsAddress(t *testing.T) {
	// Scenario: A question is shown by its address
	// Fails when: loom artifact show loom:<run>/question fails, or prints anything other than the question Is the sky blue?
	memoryEnv(t)
	id := startRun(t, "stub", blueQuestion)
	mustShow(t, "loom:"+id+"/question", blueQuestion)
}

func TestTheFactsOfTheQuestionOfARun(t *testing.T) {
	// Scenario: A question is shown by its address
	// Fails when: loom artifact facts <run>/question shows another maker than person, another media type than text/plain, another digest than that of the text, a run or a step, or a why that does not say that it is the question
	memoryEnv(t)
	id := startRun(t, "stub", blueQuestion)
	mustBeATextOfAPerson(t, id, "question", blueQuestionDigest)
}

func TestThePromptOfARunIsShownByItsAddress(t *testing.T) {
	// Scenario: A prompt is shown by its address
	// Fails when: loom artifact show <run>/prompt fails, or prints anything other than the prompt Use primary sources., such as the question
	memoryEnv(t)
	id := startRun(t, "stub", blueQuestion, "--prompt", sourcesPrompt)
	mustShow(t, id+"/prompt", sourcesPrompt)
}

func TestTheFactsOfThePromptOfARun(t *testing.T) {
	// Scenario: A prompt is shown by its address
	// Fails when: loom artifact facts <run>/prompt shows another maker than person, another media type than text/plain, another digest than that of the text, a run or a step, or a why that does not say that it is the prompt
	memoryEnv(t)
	id := startRun(t, "stub", blueQuestion, "--prompt", sourcesPrompt)
	mustBeATextOfAPerson(t, id, "prompt", sourcesDigest)
}

func TestARunWithNoPromptHasNoPromptArtifact(t *testing.T) {
	// Scenario: A run with no prompt has no such artifact
	// Guard: before the change no run has the artifact.
	// Fails when: a start with no --prompt adds the artifact <run>/prompt, such as one with an empty text, or the error of loom artifact show does not name the artifact
	memoryEnv(t)
	id := startRun(t, "stub", blueQuestion)
	mustContain(t, "the error", loomFails(t, "artifact", "show", id+"/prompt"), id+"/prompt")
}

func TestAQuestionThatIsJSONStaysText(t *testing.T) {
	// Scenario: A question that is JSON stays text
	// Fails when: a question that is the text of a JSON object is stored in another form than the person gave it, or gets a media type other than text/plain
	memoryEnv(t)
	id := startRun(t, "stub", jsonQuestion)
	mustShow(t, id+"/question", jsonQuestion)
	if got := mediaTypeOf(t, id+"/question"); got != "text/plain" {
		t.Errorf("the media type of a question that is JSON is %q, want text/plain", got)
	}
}

func TestAStartKeepsEachTextAsThePersonGaveIt(t *testing.T) {
	// Scenario: A question is shown by its address; A prompt is shown by its address (the rule: the content is the text as the person gave it)
	// Fails when: the question or the prompt loses the spaces at its ends or a newline, has a letter outside ASCII or a sign of HTML changed, or is read as JSON, before it is stored
	for name, text := range map[string]string{
		"spaces at both ends":    "  Is the sky blue?  ",
		"a newline inside":       "Is the sky blue?\nAnd at dusk?",
		"a newline at both ends": "\nIs the sky blue?\n",
		"letters outside ASCII":  "Är himlen blå? 空は青い 🌌",
		"signs of HTML":          "Is <b>blue</b> & \"red\" the same?",
		"a JSON object":          jsonQuestion,
	} {
		t.Run(name, func(t *testing.T) {
			memoryEnv(t)
			id := startRun(t, "stub", text, "--prompt", text)
			mustShow(t, id+"/question", text)
			mustShow(t, id+"/prompt", text)
		})
	}
}

func TestAnEmptyQuestionIsAnArtifactToo(t *testing.T) {
	// Scenario: A question is shown by its address (the edge of the rule: loom start takes a question with no text, and each start adds its question)
	// Fails when: a run that was started with an empty question has no artifact <run>/question, or one with a text
	memoryEnv(t)
	id := startRun(t, "stub", "")
	mustShow(t, id+"/question", "")
}

func TestARefusedStartAddsNoRevision(t *testing.T) {
	// Scenario: A refused start adds no artifact
	// Guard: a start that is refused adds nothing before the change either.
	// Fails when: a start that is refused for its memory or its prompt leaves a run, a journal entry or a revision of its question or its prompt in the store
	for name, args := range map[string][]string{
		"a memory that the workflow does not declare":  {"--memory", "notes=team-lessons", "--prompt", sourcesPrompt},
		"a memory with a revision that does not exist": {"--memory", "recall=team-lessons@7", "--prompt", sourcesPrompt},
		"a second memory, after one that can be bound": {"--memory", "recall=team-lessons", "--memory", "notes=team-lessons"},
		"a prompt of only spaces":                      {"--prompt", "   "},
	} {
		t.Run(name, func(t *testing.T) {
			memoryEnv(t)
			teamLessons(t)
			mustAddNothing(t, append([]string{"stub", blueQuestion}, args...)...)
		})
	}
}

func TestAStartThatIsRefusedForItsSnapshotAddsNoRevision(t *testing.T) {
	// Scenario: A refused start adds no artifact
	// Guard: a start that is refused adds nothing before the change either.
	// Fails when: a start whose question names no workflow to learn from, which is the last check of a start, leaves a run, a journal entry or a revision of its question or its prompt in the store
	snapshotEnv(t)
	mustAddNothing(t, learnModule, noWorkflowQuestion, "--prompt", sourcesPrompt)
}

func TestAStartThatCannotWriteARevisionAddsNoRun(t *testing.T) {
	// Scenario: A refused start adds no artifact (the rule: the revisions are added together with the run)
	// Fails when: a start whose revision of the question or of the prompt cannot be written succeeds, or leaves the run, its start record or the other revision in the store
	for _, name := range []string{"question", "prompt"} {
		t.Run(name, func(t *testing.T) {
			memoryEnv(t)
			refuseInsert(t, "revisions", `NEW.artifact LIKE '%/`+name+`'`)
			mustAddNothing(t, "stub", blueQuestion, "--prompt", sourcesPrompt)
		})
	}
}

func TestAStartThatCannotWriteTheRunAddsNoRevision(t *testing.T) {
	// Scenario: A refused start adds no artifact (the rule: the revisions are added together with the run)
	// Guard: a start that cannot write its run adds nothing before the change either.
	// Fails when: a start whose row or start record cannot be written leaves a revision of its question or its prompt in the store
	for name, table := range map[string]string{"the row of the run": "runs", "the start record": "journal"} {
		t.Run(name, func(t *testing.T) {
			memoryEnv(t)
			refuseInsert(t, table, "1")
			mustAddNothing(t, "stub", blueQuestion, "--prompt", sourcesPrompt)
		})
	}
}

func TestAStartFromTheViewerAddsTheQuestionAndThePrompt(t *testing.T) {
	// Scenario: A start from the viewer adds the same artifacts
	// Fails when: a run that the viewer started has no artifact <run>/question or <run>/prompt, or one with another text than the person gave the viewer
	stubEnv(t)
	startView(t)
	const question, prompt = " Is the sky blue?\n", "Use primary sources.\nNothing older than 2020. "
	body, err := json.Marshal(map[string]string{"workflow": "stub", "question": question, "prompt": prompt})
	if err != nil {
		t.Fatal(err)
	}
	id := queuedByView(t, string(body))
	mustShow(t, id+"/question", question)
	mustShow(t, id+"/prompt", prompt)
}

func TestTheStepsGetTheSameBundle(t *testing.T) {
	// Scenario: The steps get the same bundle
	// Guard: the bundle of before the change stays as it is.
	// Fails when: the bundle of the first or of a later step lacks the question or the prompt under input, or holds anything of the new artifacts, such as a field artifacts, an address or a digest
	workflow := promptEnv(t)
	id := startRun(t, "stub", blueQuestion, "--prompt", sourcesPrompt)
	loom(t, "serve", "--drain")
	input := map[string]any{"question": blueQuestion, "prompt": sourcesPrompt}
	for step, outputs := range map[string]map[string]any{
		"scope":    {},
		"research": {"scope": map[string]any{"angles": []any{}}},
	} {
		want := map[string]any{"run": id, "step": step, "input": input, "outputs": outputs}
		if got := keptBundle(t, workflow, step); !reflect.DeepEqual(got, want) {
			t.Errorf("the bundle of %s is\n%v\nwant\n%v", step, got, want)
		}
	}
}

func TestAStepCannotAddToWhatTheRunTookIn(t *testing.T) {
	// Scenario: A step that returns one of the names fails the launch (the rule: whether or not the run took in a prompt or a snapshot)
	// Fails when: a step that returns question, prompt or snapshot adds a revision to a run that loom start made, with or without a prompt, or its launch counts as one that worked
	for name, c := range map[string]struct {
		artifact string
		args     []string
		want     int // the revisions that the start added
	}{
		"question":                           {"question", nil, 1},
		"prompt of a run with a prompt":      {"prompt", []string{"--prompt", sourcesPrompt}, 1},
		"prompt of a run with no prompt":     {"prompt", nil, 0},
		"snapshot of a run with no snapshot": {"snapshot", nil, 0},
	} {
		t.Run(name, func(t *testing.T) {
			byStep := envelope(art{name: c.artifact, content: "By the step.", why: "The step returns it."})
			moduleEnv(t, writeTopology, map[string]string{"write.json": byStep})
			id := startRun(t, append([]string{"stub", blueQuestion}, c.args...)...)
			loom(t, "serve", "--drain")
			if got := len(retryReasons(t, id)); got != 2 {
				t.Errorf("the run has %d failed launches, want 2", got)
			}
			if got := revisionCount(t, id+"/"+c.artifact); got != c.want {
				t.Errorf("%s/%s has %d revisions, want %d", id, c.artifact, got, c.want)
			}
		})
	}
}

func TestFeedbackOnWhatTheRunTookInIsRefused(t *testing.T) {
	// Scenario: Feedback on what the run took in is refused
	// Guard: feedback finds only what a step returned, before the requirement and after it.
	// Fails when: a comment or an accept on the question, the prompt or the snapshot of a run succeeds or stores a record, or its error does not name the artifact and say that no step delivered it
	for _, name := range []string{"question", "prompt", "snapshot"} {
		for command, text := range map[string][]string{"comment": {"too broad"}, "accept": nil} {
			t.Run(command+" on "+name, func(t *testing.T) {
				snapshotEnv(t)
				startRun(t, researchModule, skyQuestion)
				// The run waits at its gate: a step has returned an artifact,
				// and nobody has answered, so the run holds no record.
				id := atGate(t, learnModule, "--memory", "lessons=team-lessons", "deep-research", "--prompt", sourcesPrompt)
				if got := revisionCount(t, id+"/"+name); got != 1 {
					t.Fatalf("%s/%s has %d revisions, want 1: the test needs the artifact", id, name, got)
				}
				got := loomFails(t, append([]string{"feedback", command, id, name}, text...)...)
				mustContain(t, "the error", got, "no step delivered", `"`+name+`"`)
				if lines := feedbackLines(t, id); len(lines) != 0 {
					t.Errorf("the refused %s left records on the run: %q", command, lines)
				}
			})
		}
	}
}
