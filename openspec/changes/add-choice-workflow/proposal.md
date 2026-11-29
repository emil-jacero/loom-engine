# Proposal

## Why

Milestone 2 has to show that what people say about a result makes the next run better. The owner moved the test of recall off the deep-research workflow, which is too expensive for it and not useful enough yet (ADR 0014). Recall needs a workflow that is cheap to run, easy to give feedback on and scored by code. The change `add-recall` is built next, and it needs runs and feedback records to learn from.

## What Changes

- A new workflow module, `modules/choice`, with the workflow `choice`. A run gets one design question with its lettered options, and it returns a letter and a reason. It has one step, no gate and no web search. Its one tool, `answer`, carries the answer of the model, so that the answer has a schema (decided by the owner at verify).
- The workflow declares the letter as a field that a person corrects, and the slot `recall` for the lessons, in the format that the deep-research roles read (ADR 0012).
- A question set, as one JSON file under `eval/`. It holds the lettered answers that the owner gave in the question ledgers of the changes, with the owner's words where a ledger has them. It holds no recommendation and no prediction of the agent.
- A script, `eval/choice.py`. It starts a run for each question, with or without a bound slot, and prints how many letters match the owner's. It also writes the feedback records of a pass from the owner's answers: an accept on a match, a correction with the owner's letter and words on a miss. A second call on the same pass stores only the records that are new (decided by the owner at verify).
- The roadmap gets the new finish line of milestone 2, and the feedback architecture note names seven changes.

Out of scope:

- No change to the kernel, to the `loom` commands, to the topology format or to the store.
- No change to the deep-research workflow.
- The batch of about 60 new questions that the owner answers. It is drafted after the first score.
- The rules of the experiment: which questions teach, which test, the pass mark, and whether a run sees the options in another order. They belong to `recall-experiment`.
- The recall workflow itself (`add-recall`).
- A real model run. The build and its tests call no model. The first pass over the question set needs the owner's word.

## User stories

- As the owner, I want a workflow that answers a design question with one letter, so that code can compare it with my answer.
- As the owner, I want one command that runs the whole question set and prints the score, so that I see whether recall helps.
- As the owner, I want my earlier answers written as feedback records, so that I type no command for each run.
- As the builder of recall, I want runs and feedback records of a cheap workflow, so that I develop the distiller against a number.

## Capabilities

### New Capabilities

- `choice-workflow`: what the workflow `choice` takes, what it returns, what it declares for feedback and lessons, and how its role builds its prompt and checks the reply.
- `choice-scoring`: the question set, the pass that runs it and prints the score, and the feedback records that are written from the owner's answers.

### Modified Capabilities

None. No requirement of a main spec changes.

## Impact

- New: `modules/choice/` (source, tests, generated Dagger code), one scope in `dagger.toml`, one line in `scripts/test.sh`. The module has a client for itself, because its own function `answer` is the tool of its role.
- New: `eval/choice.py`, `eval/test_choice.py`, `eval/choice/questions.json`, and one shared file of records under `cmd/loom/testdata/`.
- New tests in `cmd/loom`: one case on a local Dagger engine, and one case of the `loom` commands that imports the shared file.
- Docs: `docs/roadmap.md`, `docs/research/loom-v1/feedback-architecture.md`, `README.md`, and the list of eval scripts in `AGENTS.md`.
- No new dependency. The module has the dependencies of the stub module, and the script imports only the standard library.
- The store of the script's runs is `.loom/choice`, which is never committed.
