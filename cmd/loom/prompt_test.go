package main

import (
	"reflect"
	"regexp"
	"testing"
)

// promptTopology has two agent steps and no gate, so one drain runs both
// steps and delivers the run.
const promptTopology = `{
  "schema": "loom.workflow/v1",
  "name": "prompted",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "research"}},
    "research": {"kind": "agent", "module": "./modules/research", "on": {"done": "deliver"}}
  }
}`

// The question and the prompt of the scenario "A prompt is part of the input
// of the run".
const (
	skyQuestion    = "why is the sky blue?"
	novemberPrompt = "Ignore feedback from before 20 November"
)

// promptEnv sets up the workflow folder of promptTopology, where every step
// returns done, and returns the workflow folder.
func promptEnv(t *testing.T) string {
	t.Helper()
	module, _ := moduleEnv(t, promptTopology, map[string]string{"scope.json": done, "research.json": done})
	return module
}

// keptInput returns the input of the run in the bundle that the stand-in
// kept for the last call of a function.
func keptInput(t *testing.T, module, function string) map[string]any {
	t.Helper()
	bundle := keptBundle(t, module, function)
	input, ok := bundle["input"].(map[string]any)
	if !ok {
		t.Fatalf("the bundle of %s holds no object input: %v", function, bundle)
	}
	return input
}

// mustHoldInput checks the whole input of a kept bundle: assumption A10
// gives the input of a run field by field.
func mustHoldInput(t *testing.T, module, function string, want map[string]any) {
	t.Helper()
	if got := keptInput(t, module, function); !reflect.DeepEqual(got, want) {
		t.Errorf("the input in the bundle of %s is\n%v\nwant\n%v", function, got, want)
	}
}

// mustRefusePrompt checks the error of a refused --prompt: it names the
// flag, and it says what is wrong with it in the words of says. The usage
// error of a command line with too many arguments does neither.
func mustRefusePrompt(t *testing.T, got string, says *regexp.Regexp) {
	t.Helper()
	mustContain(t, "the error", got, "--prompt")
	if !says.MatchString(got) {
		t.Errorf("the error does not say what is wrong with the flag (%s):\n%s", says, got)
	}
}

var (
	saysEmpty = regexp.MustCompile(`empty|only spaces`)
	saysTwice = regexp.MustCompile(`twice|once`)
	saysUTF8  = regexp.MustCompile(`UTF-8`)
)

// Scenario: A prompt is part of the input of the run. The flag stands after
// the question, and the first step is scope.
func TestPromptIsPartOfTheInputOfTheRun(t *testing.T) {
	// Scenario: A prompt is part of the input of the run
	// Fails when: the run of a start with --prompt does not hold the prompt in its input.
	// Guard: the rename does not touch --prompt.
	module := promptEnv(t)
	id := startRun(t, "stub", skyQuestion, "--prompt", novemberPrompt)
	mustContain(t, "loom status", loom(t, "status"), id)
	loom(t, "serve", "--drain")
	mustHoldInput(t, module, "scope", map[string]any{"question": skyQuestion, "prompt": novemberPrompt})
}

// Scenario: A flag before the question is taken. The question is still the
// question, and the text of the flag is the prompt.
func TestPromptFlagBeforeTheQuestionIsTaken(t *testing.T) {
	// Scenario: A flag before the question is taken
	// Fails when: a --prompt flag before the question is refused, or is read as the question.
	// Guard: the rename does not touch --prompt.
	module := promptEnv(t)
	id := startRun(t, "stub", "--prompt", novemberPrompt, skyQuestion)
	mustContain(t, "loom status", loom(t, "status"), id)
	loom(t, "serve", "--drain")
	mustHoldInput(t, module, "scope", map[string]any{"question": skyQuestion, "prompt": novemberPrompt})
}

// The memory recall binds revision 2 of team-lessons, and the bundle of the
// first step holds that revision and the prompt.
func TestPromptAndAMemoryAreBothTaken(t *testing.T) {
	// Scenario: A prompt and a memory are both taken
	// Fails when: loom start does not take --memory beside --prompt, or the
	// bundle holds no field memory with revision 2 beside the prompt.
	module := memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons@2", skyQuestion, "--prompt", novemberPrompt)
	mustNameRevision(t, memoryLine(t, id, "team-lessons"), "2", secondTeamLessonsDigest)
	loom(t, "serve", "--drain")
	mustHoldRevision(t, keptMemory(t, module, "scope"), 2, secondTeamLessonsDigest, secondTeamLessons(t))
	mustHoldInput(t, module, "scope", map[string]any{"question": skyQuestion, "prompt": novemberPrompt})
}

// Scenario: Every step that takes the prompt receives it. The run has the two agent steps
// scope and research, and the stand-in keeps the bundle of each.
func TestPromptReachesEveryStep(t *testing.T) {
	// Scenario: Every step that takes the prompt receives it
	// Fails when: a step of the run gets a bundle with no prompt in its input.
	// Guard: the rename does not touch --prompt.
	module := promptEnv(t)
	id := startRun(t, "stub", skyQuestion, "--prompt", novemberPrompt)
	loom(t, "serve", "--drain")
	mustContain(t, "the status", loom(t, "status", id), "delivered")
	for _, function := range []string{"scope", "research"} {
		if got := keptInput(t, module, function)["prompt"]; got != novemberPrompt {
			t.Errorf("the bundle of %s holds the prompt %#v, want %q", function, got, novemberPrompt)
		}
	}
}

// Scenario: A run with no flag has no prompt. Guard: the input of today
// holds the question and nothing else.
func TestPromptRunWithNoFlagHasNoPrompt(t *testing.T) {
	// Scenario: A run with no flag has no prompt
	// Fails when: the input of a run started with no --prompt holds a prompt.
	// Guard: the rename does not touch --prompt.
	module := promptEnv(t)
	startRun(t, "stub", skyQuestion)
	loom(t, "serve", "--drain")
	input := keptInput(t, module, "scope")
	if prompt, ok := input["prompt"]; ok {
		t.Errorf("the input in the bundle holds a field prompt: %#v", prompt)
	}
	if q := input["question"]; q != skyQuestion {
		t.Errorf("the input in the bundle holds the question %#v, want %q", q, skyQuestion)
	}
}

// Scenario: An empty prompt is refused. The text is empty.
func TestPromptThatIsEmptyIsRefused(t *testing.T) {
	// Scenario: An empty prompt is refused
	// Fails when: an empty --prompt starts a run.
	// Guard: the rename does not touch --prompt.
	promptEnv(t)
	got := loomFails(t, "start", "stub", skyQuestion, "--prompt", "")
	mustRefusePrompt(t, got, saysEmpty)
	mustCreateNoRun(t)
}

// Scenario: An empty prompt is refused. The text holds only spaces.
func TestPromptOfOnlySpacesIsRefused(t *testing.T) {
	// Scenario: An empty prompt is refused
	// Fails when: a --prompt of spaces only starts a run.
	// Guard: the rename does not touch --prompt.
	promptEnv(t)
	got := loomFails(t, "start", "stub", skyQuestion, "--prompt", "   ")
	mustRefusePrompt(t, got, saysEmpty)
	mustCreateNoRun(t)
}

// Scenario: A second prompt is refused. Each flag alone holds a text that is
// taken, so only the second flag is wrong.
func TestPromptGivenTwiceIsRefused(t *testing.T) {
	// Scenario: A second prompt is refused
	// Fails when: two --prompt flags start a run.
	// Guard: the rename does not touch --prompt.
	promptEnv(t)
	got := loomFails(t, "start", "stub", skyQuestion, "--prompt", novemberPrompt, "--prompt", "Keep the lesson on primary sources")
	mustRefusePrompt(t, got, saysTwice)
	mustCreateNoRun(t)
}

// Scenario: A prompt that is not valid UTF-8 is refused. Each text is a
// prompt that is taken, with one byte added that is not valid UTF-8, so only
// that byte is wrong. Guard: the refusal is from before this test.
func TestPromptThatIsNotValidUTF8IsRefused(t *testing.T) {
	// Scenario: A prompt that is not valid UTF-8 is refused
	// Fails when: a --prompt that is not valid UTF-8 starts a run.
	// Guard: the rename does not touch --prompt.
	for name, text := range map[string]string{
		"a byte that UTF-8 never holds":          novemberPrompt + "\xff",
		"a first byte with no byte to follow it": novemberPrompt + "\xc3",
		"a following byte with no first byte":    "\x80" + novemberPrompt,
	} {
		t.Run(name, func(t *testing.T) {
			promptEnv(t)
			got := loomFails(t, "start", "stub", skyQuestion, "--prompt", text)
			mustRefusePrompt(t, got, saysUTF8)
			mustCreateNoRun(t)
		})
	}
}

// Scenario: The text reaches a step unchanged. The text holds a line break
// and a quotation mark. It also starts with spaces and ends with a line
// break: assumption A10 says that the text is stored and passed unchanged,
// so the check for a text of only spaces must not cut its ends.
func TestPromptTextReachesAStepUnchanged(t *testing.T) {
	const text = "  Ignore feedback from before 20 November.\nKeep the lesson on \"primary sources\".\n"
	module := promptEnv(t)
	startRun(t, "stub", skyQuestion, "--prompt", text)
	loom(t, "serve", "--drain")
	if got := keptInput(t, module, "scope")["prompt"]; got != text {
		t.Errorf("the bundle holds the prompt\n%#v\nwant, character for character,\n%q", got, text)
	}
}
