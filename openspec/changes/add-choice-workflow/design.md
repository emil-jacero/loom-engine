# Design

## Context

See proposal.md for the reason. ADR 0014 holds the decision to test recall on a new workflow. These facts of the code on `main` shape the design:

- The kernel asks a module for one topology, through the module function `workflow` (`Dagger.Workflow` in `internal/kernel/dagger.go`). A module therefore holds one workflow.
- A topology needs a name and steps (`ParseTopology` in `internal/kernel/topology.go`, the errors `topology: no name` and `topology: no steps`). A run whose last step ends as `done` is delivered (`Delivered` in `internal/kernel/next.go`).
- A topology declares what a person corrects as `items` of an artifact: a `path` to a list, a `key` that names an item, and `fields` with their allowed values (the type `Items` in `internal/kernel/topology.go`, and the topology of `cmd/loom/feedback_test.go`).
- A step finds the question under `input.question` of its bundle, and a filled slot under `slots.<name>.content` (`cmd/loom/testdata/sample-bundle.json`).
- The research module tests its roles at their functions: `modules/research/tests/test_role.py` calls `role.checked` with a chat that returns canned replies, and `test_lessons.py` calls the prompt builders with the sample bundle.
- `eval/loom_arm.py` is the pattern for a script that runs one question after the other. It builds `loom` into a home of its own, runs `loom start` and `loom serve --drain`, and reads the store with a read-only connection and each artifact by its digest.
- A feedback record is a JSON object with `target`, `kind`, `value`, `reason` and `author` (`internal/kernel/feedback.go`). `loom feedback import <run> <file>` stores a list of them for one run, all or none (spec `feedback-records`).
- The eval scripts import only the standard library.

## Goals / Non-Goals

**Goals:**

- A workflow whose run costs one model call and whose result is one letter.
- A score that code computes, and a pass that one command runs.
- Feedback records for a pass with no typing.
- No change to the kernel.

**Non-Goals:**

- The rules of the experiment: the split of the set, the pass mark, and the order in which a run sees the options.
- The batch of new questions.
- A shared package for the code that talks to the model.
- A page or a command for a person who types a live question.

## Decisions

### Decided by the owner

- The new workflow predicts the choice of the owner at a design question, and code compares the letters (the owner's yes to the agent's recommendation).
- Recall is developed and tested on this workflow, and deep research has no part in the test (q1, and the owner's words with q2).
- The question set grows to about 100 questions, with a batch of new questions that the owner answers (q2).
- This change holds the workflow, the question set and the score (q3).
- The script writes the feedback records from the answers of the owner, with the author kind `person` (q4).
- The role uses Sonnet 5.5 (q5).
- The three test seams of the Slices section (q6, q7, q8).
- ADR 0014 is written in explore, and this change edits the roadmap (q9).

### Decided by the owner at verify

The first verify of the change put three findings to the owner, on 2026-11-29.

- **V1. The answer of the model has a schema, through a tool.** Rule 8 of `docs/principles.md` asks for a JSON Schema on structured output. The role as built asked for a JSON object in the prompt and read it out of the reply text, as the research module does. The owner chose a schema in this change. Dagger's type `LLM` has no option for a reply schema, so the schema comes with a tool: the model answers with one call of `answer(choice, reason)`. A check on Dagger v1.0.0-beta.28 against a stand-in for the model settled what that needs. Its files are in `evidence/01-tool-schema/`. What it showed, and what the design takes from it:
  - Dagger sends the tool with an `input_schema` that names `choice` and `reason` as required texts. Both arguments are plain strings. A Dagger enum would show the letters in upper case, `A` to `D`, for every question, so it cannot name the letters that one question offers, and the schema would be stricter than the check. The check in code stays.
  - The tool is a function of the module's own object, `answer`. The role binds the module's client for itself, without `workflow` and `decide`. The scope of the module in `dagger.toml` names that client, and `dagger generate -y` writes `clients/choice/`. `answer` becomes a public function of the module.
  - One model call gives the answer. Dagger runs the tool itself, and the role reads the arguments from the tool call in the conversation. The role does not hand the tool result back to the model: that would be a second call for each run.
  - Nothing forces the model to call the tool. A reply with no call of `answer` fails the check, and goes back once.
  - A failed check that goes back costs one more model call. The tool result and the retry text go to the model together.
  - The chat of the module gets one more function for this, `call(prompt)`. It sends the prompt, makes one model call, and returns the tool calls of that reply as a list of pairs, the name and the arguments. An empty list is a reply with no tool call. `None` means that the budget ran out, and `stopped` says why, as for `send`. The copy of `chat.py` therefore differs from the research module's by this function. `role.py` stays a copy. This changes one sentence of E9.
  - Not proven: that the kernel's proxy keeps `answer` in the request (read from `isBuiltinTool` in `internal/kernel/proxy.go`, not run), and that Sonnet 5.5 calls the tool every time. The first real pass shows both.
- **V2. A second `records` call stores only the records that are new.** The builder added this past the task text: a run whose records are stored gets a file that marks it, and a later call skips it. The owner keeps it, with a requirement and a test. The function that picks the runs to store takes the results of the pass, the entries and the ids of the runs that are stored, so that a test reaches it with no `loom` binary.
- **V3. The flag of the script is `--slot recall=<name>`.** The spec says so, and the script as built took `--slot <name>`. This is a fix and no decision: the script passes the value of its flag to `loom start` as it is.

### Choices of the agent in explore

Each was told to the owner with a question, and the owner raised no objection. Only E1 is covered by words of the owner.

- **E1 (c1).** The workflow is a test bed, with no daily use. The owner's words with q2 confirm it: "The new workflow is a place to develop recall AND to test it out."
- **E2 (c2).** The workflow lives in a new module, because a module holds one workflow.
- **E3 (c3).** The batch of about 60 new questions is drafted after the first score, outside this change.
- **E4 (c4).** One agent step and no gate. A gate makes each run of a pass wait for a person.
- **E5 (c5).** The question of a run is one JSON object with the question text and the lettered options.
- **E6 (c6).** The workflow is named `choice`, and the module is `modules/choice`.
- **E7 (c7).** The question set is one JSON file under `eval/`. The build converts the ledger answers once, and the script reads only that file. The order of the options stays as the ledger has it.
- **E8 (c8).** The role reads the lesson texts through the slot `recall`. ADR 0012, points 4 and 5, settles the format.
- **E9 (c9).** The module holds its own copy of `chat.py`, `role.py` and the lesson reader of the research module. The explore of `add-recall` decides on a shared package. After V1, the copy of `chat.py` has one function more than its source.

### Assumptions from propose

No answer of the owner stated these. The owner approved them at the plan gate on 2026-11-29, with no comment.

- **A1. The answer.** `answer.json` is `{"answers": [{"id": "choice", "choice": "<letter>", "reason": "<text>"}]}`. The topology declares, for `answer.json`, the items at the path `answers` with the key `id`, and the field `choice` with the values `a`, `b`, `c` and `d`. The kernel takes a correction only on an item and a field (spec `feedback-records`, "A correction names what it corrects").
- **A2. The question.** The object holds `question` and `options`, with two to four options under the letters `a` to `d`. Every ledger question that the set takes has two to four options.
- **A3. The prompt of a run.** The role does not read `input.prompt`. The roles of deep research do not read it either, and the spec `start-prompt` asks only that the kernel passes it.
- **A4. The step.** Its id and its function are `decide`. The model is `claude-sonnet-5-5` in one constant, at the effort `high`, as the research module sets it.
- **A5. Which ledger entries the set takes.** An entry of kind question, answered by the owner with one of its own letters, with at least two options, and with the status settled. The set keeps the scope of each entry. Today that is 42 entries: 33 in the three archived ledgers and 9 in the ledger of this change. An answer of the owner that adds a question to this ledger before the build changes the count, and the spec is then updated.
- **A6. Names.** The script is `eval/choice.py`, its tests are `eval/test_choice.py`, the set is `eval/choice/questions.json`, the store of its runs is `.loom/choice`, and the shared file of records is `cmd/loom/testdata/choice-records.json`.
- **A7. The commands of the script.** `run` makes a pass and prints the score. `records` writes and imports the records of a pass. A pass has a label, and the script keeps the run and the letter of each question in a file of its home.
- **A8. The most common letter.** The score names the letter under which the runs of the pass most often saw the option of the owner, and its count. After the change of order (A13) this number shows what is left of the effect of the first place.
- **A9. One import for each run.** `loom feedback import` takes one run, so the script imports one file for each run.
- **A10. Two facts that only a real run shows.** Whether the owner's model endpoint serves `claude-sonnet-5-5` is not proven. How often the model gives the owner's letter with no recall is not known. No slice depends on either.
- **A11. The docs.** The change edits `docs/roadmap.md`, `docs/research/loom-v1/feedback-architecture.md`, `README.md`, `docs/commits.md` (the scope `choice`) and two lines of `AGENTS.md`: the list of eval scripts that need the owner's word, and the list of test folders.
- **A12. The conversion.** The builder converts the ledger entries with a YAML parser of its own machine, outside the code of the repo. The test of the set pins the count for each ledger and reads no ledger.
- **A13. The order of the options.** A run sees the options of a question in an order that only the id of the question fixes, and the script translates each letter back. The owner's letter is `a` in 32 of the 42 entries, because the agent lists its recommendation first, so a run that always answers `a` would match 32 of 42. The order is the same in every pass, so a pass with recall and a pass without it see the same question. A record holds the letter as its run saw it, so that it fits the answer and the journal of that run. This changes one sentence of E7, which left the order to `recall-experiment`: the score serves the development of recall (q3), and a score that the first place explains is no guide.

### A finding on the numbers of ADR 0014

ADR 0014 says that the ledgers hold 42 lettered answers and that the recommendation of the agent matched 26. That count took every answer of the owner with any choice. The count by the rule of A5 differs:

- The three archived ledgers hold 43 answers of the owner. 36 are a letter on a question with at least two options, and 33 of those are settled. The recommendation matched 23 of the 33. 18 hold words of the owner.
- With the ledger of this change, the set has 42 entries. The recommendation matched 31. 20 hold words of the owner.

The decision of the record does not rest on the exact number. A decision record is not edited in propose. The owner saw this finding at the plan gate on 2026-11-29 and asked for no correction, so ADR 0014 keeps its count, and this section holds the right one.

### How a pass runs

1. The script reads and checks the question set.
2. It builds `loom` into its home, `.loom/choice`, as `eval/loom_arm.py` does.
3. For each question it runs `loom start modules/choice '<object>'`, with `--slot recall=<name>` when the pass has one, then `loom serve --drain`.
4. It reads the status of the run from the store, and `answer.json` by its digest.
5. It prints the score.
6. On `records`, it builds one file for each run and stores it with `loom feedback import`.

The runs go one after the other, because the kernel serves one run at a time.

### Check against the ten principles

- **1, 3, 4, 7.** No kernel code changes, and no kernel code names the workflow.
- **2.** The step ends as `done` or as `invalid`.
- **5.** The envelope holds the conversation with the model.
- **6.** The role reads only its bundle.
- **8.** The answer of the model has a JSON Schema, the schema of the tool `answer` (V1). Code checks the answer after it, sends a failed reply back once, and ends the step as `invalid` after a second failure. The schema allows every text, so it is never stricter than the check.
- **9.** `answer.json` is stored once, under its digest.
- **10.** No new dependency. The module has the dependencies of the stub module, and the script imports only the standard library.

## Risks / Trade-offs

- **The first option wins most of the time.** The owner's letter is `a` in 32 of the 42 entries, because the recommended option is often the first. → A run sees the options in an order that the id of the question fixes (A13), and the score prints under which letter the owner's option stood most often (A8).
- **22 of the 42 entries hold no words of the owner.** A miss there gives no record. → The script lists them, and the owner adds words to the set.
- **No test runs the role end to end.** The owner agreed to this gap with q6 and q7. → The first real pass shows a fault in the wiring, and it needs the owner's word.
- **No test runs the script as a command.** The owner agreed to this gap with q8. → The shared file covers the one place where the script and the kernel have to agree.
- **The test of S7 declares the field in a topology of its own.** It can drift from the module. → The engine case of S1 lists the field of the real module.
- **The copied code can drift from the research module.** → `add-recall` adds the third user and decides on a shared package (E9).
- **No test sees the schema in a request to the model.** The tests of the role use a chat that returns canned tool calls. → The check in `evidence/01-tool-schema/` shows the request against a stand-in, and the first real pass shows it against the model.
- **A record that the script writes is an earlier answer, not a reaction to the run.** ADR 0014 names this limit.

## Slices

### S1: The module declares the choice workflow
Delivers: every scenario of "The choice workflow declares one step, its answer and its slot".
Seam: one case in `cmd/loom` on a local Dagger engine that starts the real module and never serves it, as `cmd/loom/feedback_fields_integration_test.go` does (decided by the owner in explore, q7).
Depends on: none
Done when: on a local engine, `loom start modules/choice` creates a run, `loom status` shows the workflow `choice`, `loom feedback fields` lists the field `choice` of `answer.json` with its four letters, and a run started with `--slot recall=<name>` names the slot.

### S2: The role builds its prompt
Delivers: every scenario of "A run takes one question with lettered options", of "The role refuses a question that it cannot read", of "The role reads the texts of the lessons" and of "The role refuses lessons that it cannot read".
Seam: the functions of the module, called from `modules/choice/tests` with a stand-in for the model (decided by the owner in explore, q6).
Depends on: S1
Done when: the prompt builder returns a prompt with the question, each option under its letter and each lesson text for a bundle, and it fails with a named error on each question and each slot content that it cannot read.

### S3: The reply is checked and the answer is stored
Delivers: every scenario of "The model answers through a tool with a schema", of "The answer is checked before it counts" and of "A run stores its answer as one item".
Seam: the functions of the module, called from `modules/choice/tests` with a chat that returns canned tool calls (decided by the owner in explore, q6).
Depends on: S2
Done when: with canned tool calls, the role offers the tool `answer`, ends as `done` after one model call with an offered letter, asks the model twice after a letter that was not offered and after a reply with no call of the tool, ends as `invalid` after two failed replies, and its envelope holds `answer.json` with one item, a why and the conversation.

### S4: The question set
Delivers: every scenario of "The question set holds the lettered answers of the owner", of "An entry holds the question and the answer of the owner, and nothing of the agent" and of "The script refuses a question set that it cannot use".
Seam: the functions of the script, called from `eval/test_choice.py` (decided by the owner in explore, q8).
Depends on: none
Done when: reading `eval/choice/questions.json` gives 42 entries with the count of each ledger and no field of the agent, and the reader refuses each faulty set with an error that names the entry.

### S5: A pass and its score
Delivers: every scenario of "A run of the pass gets only the question and its options", of "A run sees the options in an order that the id of the question fixes", of "A pass runs only the named questions on request" and of "A pass prints how many letters match".
Seam: the functions of the script, called from `eval/test_choice.py` (decided by the owner in explore, q8).
Depends on: S4
Done when: the script builds the arguments of `loom start` for an entry with a slot and with none, gives an entry the same order of options each time and translates a letter back, refuses an unknown id, and prints the matches, the runs with no answer and the most common letter for a list of results.

### S6: The feedback records of a pass
Delivers: every scenario of "The feedback records of a pass come from the answers of the owner", of "A run with no reason to give gets no record" and of "A second call stores only the records that are new".
Seam: the functions of the script, called from `eval/test_choice.py`, with the shared file `cmd/loom/testdata/choice-records.json` as the expected records of a miss (decided by the owner in explore, q8).
Depends on: S5
Done when: the script builds an accept for a match, the content of the shared file for a miss with words of the owner, and no record with a listed id for a miss with no words and for a run with no answer, and it picks no run whose records are stored.

### S7: The kernel stores the shared file of records
Delivers: Tests only: the scenario of "The kernel stores the records that the script writes".
Seam: the `loom` commands through `run(ctx, args, out)` in `cmd/loom`, with the stand-in script for Dagger of the command tests (decided by the owner in explore, q8).
Depends on: S6
Done when: `loom feedback import` of the shared file prints one id for a run whose topology declares the field as the module does, and `loom feedback list` shows the correction.
