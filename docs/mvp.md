# Loom MVP: order of work

Status: proposed, 2026-11-17. Covers milestone 1 in `docs/roadmap.md` ("MVP: one workflow that survives a wait").

## What the MVP has to prove

The MVP is done when two things are true. They carry very different risk.

| Criterion | Risk | Why |
|---|---|---|
| A run waits overnight at the plan gate, survives a restart of the kernel and the Dagger engine, and finishes | Low | No Dagger session is open while a run waits at a gate, so a restart has nothing in flight to break. |
| On 5 to 10 real questions, its reports beat what one coding-agent prompt produces | High | This depends on prompts, tools and the shape of the workflow. Work on the kernel does not help with it. |

So the plan settles the shape early and cheaply, then spends most of its time on the high-risk criterion:

- A short design step fixes the architecture, the test strategy and the program design before any code exists.
- A thin scaffold wires every piece end to end with stubs.
- The workflow is made good before the kernel is finished. If the workflow cannot pass, the kernel work stops.

## How this plan uses Dex Horthy's layers

Dex Horthy's four planning layers (`ai-platform/research/software-factory-playbook/dex-horthy-four-layers.md`) are points where a person and the agent agree before and during a build. He scales them to the size of the task and does not gate every feature. The MVP is a medium task, so the layers become one design step with one review, about 4 pages in total.

| Dex's layer or discipline | Where it is in this plan | Scaled for the MVP |
|---|---|---|
| Product: what and why, one success metric | Step 1, and the MVP section of `docs/roadmap.md` | No separate document. The pass mark is the metric. |
| Research comes first | `ai-platform/research/` is already done. | Nothing new |
| System architecture | Step 2, architecture | One page |
| Program design | Step 2, program design | Two pages, "like a C header file" |
| Vertical slices (tracer bullets) | Step 3 is the first slice. Steps 4 and 5 replace one stub at a time. | Each slice is one diff of 100 to 200 lines |
| Read the code | The owner reads every slice's diff before the next one starts | Re-steering after a small diff is cheap |

## Order of work

About 8 days of focused work in total. These are estimates, not measurements.

**Decide:** 1. Set the bar · 2. Design
**Build:** 3. Scaffold · 4. Make the workflow good, then score it · 5. Finish the kernel
**Prove:** 6. Test the restart · 7. Run the set through the finished kernel

### 1. Set the bar (half a day)

1. Write down 5 to 10 real questions you want answered, in `docs/milestones/1-mvp/questions.md`.
2. Run each one through Claude Code with a single prompt: the question, then the report template in `docs/milestones/1-mvp/template.md`. The baseline script ran them and saved the outputs unread. They are the first baseline.
3. Fix the judging method before seeing any results. It is in `docs/milestones/1-mvp/judging.md`: a blind pairwise comparison. For each question, the reports are shown as A and B in random order, and the owner picks the better one or a tie, with one line saying why.
4. Fix the pass mark before seeing any results. A workflow no better than the baseline wins 7 of 10 by chance 17% of the time, so the mark is at least 9 of 10 (1%), on ten questions. A tie counts as no win. The workflow also loses none on wrong facts.
5. Run the second baseline: Claude Code's built-in `/deep-research` workflow, on new questions that have no reference report. The baseline script ran it and saved its reports unread. One prompt is a weak opponent, so Loom's reports are later judged against these, and the bar is parity, not a win. The rules are in `docs/milestones/1-mvp/questions.md`.

**Done when** the questions, the reports from both baselines, the judging method and the pass mark are written down.

### 2. Design (1 day)

Four short documents in the new repository, plus one ADR for each decision that had a real alternative. Each document has a length limit, so the design stays smaller than the code it describes.

#### Design principles (`docs/principles.md`, at most one page)

Rules that every later diff is checked against. Each principle says how a reviewer spots a violation. Proposed starting list, for the owner to trim:

1. **Code decides when, models decide what.** The kernel never asks a model which state comes next. A model only picks from closed outcomes.
2. **Every step ends in a closed outcome.** A crash, unreadable output or a timeout is recorded as `invalid` or `limit`. Nothing is silently dropped.
3. **Context is rebuilt from the record.** No step depends on a conversation from an earlier step.
4. **The kernel knows no workflow.** No kernel code mentions `scope`, `research` or `write`. The kernel reads only the topology JSON. This is milestone 3's "done when", and keeping it from day one costs less than adding it later.
5. **Record, then act.** The journal is written before the run's state changes. A step's outputs count only once they are in the journal.
6. **Artifacts never change.** Each one is stored under its SHA-256 digest.
7. **Boring tools.** The Go standard library, SQLite and subprocesses. A new dependency needs a written reason.

#### Architecture (`docs/architecture.md`, at most one page)

How the pieces talk to each other.

- **Components:** the `loom` CLI, the kernel loop, the SQLite store, the artifact directory, `dagger api call`, the workflow module, the tools module, the model provider and the search API.
- **One run traced end to end**, from `loom start` to a delivered report, including the wait at the gate.
- **Where the keys live.** The model and search API keys reach the Dagger engine as secrets. They never appear in the journal or in a tool container.

Decisions to record as ADRs:

1. **How the kernel calls Dagger.** Recommended: `dagger api call` as a subprocess (v0's `dagger call`, which still works in v1). Each step gets its own session and no code is generated. The step function returns the envelope as a JSON string, because `--json` prints an object as a reference (`Type@xxh3:…`), not as JSON. The alternative is the Go SDK loading the Python module at runtime. It works, but it needs more setup and nothing in the MVP requires it. The subprocess adds a few seconds of startup per step, which does not matter for four steps. Review this at milestone 3's stepped-turn spike: a kernel-driven `llm.step()` loop makes many calls per turn, and then the Go SDK may be the better choice.
2. **Which web search API `research` uses.** It sits behind the `search` function in the tools module, so changing it later touches one function.
3. **What happens to a step that was running when the kernel died.**
   - **Context:** running an interrupted step again is hard to get right when the step leaves state behind, such as a worktree.
   - **Why the MVP can do it:** its steps have no worktree, and a step's output lands only after the step returns.
   - **Recommendation:** run the step again from its recorded inputs.
   - **Alternative:** end the run. That still meets the "done when", which only needs a restart during a wait.
4. **Where the code lives.** Decided: this repo (`loom-engine`), next to `ai-platform/loom-framework-v0/`, named after the component in `docs/design.md`.
5. **No workflow engine.** Recommended: hand-write the kernel as a persisted state machine. The workflow is data and `Next()` is pure, so Temporal, Restate, DBOS and the Go libraries solve no problem Loom has, and each adds a second journal next to Loom's own. Keep `Next()` free of I/O and every effect behind `Runner` and `Store`, so an engine can still host the same loop later. Evidence and the conditions that would change this: `ai-platform/research/durable-kernel-options/report.md` (the judge's verdict at the end).

#### Test strategy (`docs/test-strategy.md`, at most one page)

What is tested at which level, when it runs, and what the MVP leaves out.

| Level | What it covers in the MVP | When it runs | What it needs |
|---|---|---|---|
| Unit | Kernel logic that has no side effects: reading and checking the topology, the transition function (every edge, the revise loop, `max_visits` turning into `limit`), parsing a step's result, the digest store. In Python: turning model output into a plan, and returning `invalid` when that fails. | Every change, in seconds | Nothing outside the process. The kernel's step runner is an interface, and a fake runner returns canned results. |
| Integration | Each boundary once: the kernel calling a real `dagger api call` against a stub module (canned output, no model); the kernel with a real SQLite file; a non-zero exit or bad JSON from `dagger api call` becoming `invalid`. | Every commit, about a minute | A local Dagger engine |
| End to end | Only the restart criterion: start a run, wait at the gate, stop the kernel and the engine, start both again, answer, deliver. It runs against the stub module, so it is fast, free and repeatable. It also asserts that killing the kernel ends its `dagger api call` subprocess. | Before a step is called done, and at the end | A local Dagger engine and a script |
| Crash injection | Kill the kernel at each boundary inside a step: during the subprocess, after it returns, and before and after the journal commit. After a restart, each case ends with one unbroken journal and the step run at most once more. Uses the fake runner. | Every commit, in seconds | Nothing outside the process |
| Not a test | Report quality. Model output varies, so it is judged in the scored round (step 4), not asserted in tests. | Step 4 | The question set |

Three rules follow from the table:

- **Unit tests for decisions, integration tests for boundaries, end-to-end tests for the "done when" criteria.**
- **No canned model text in prompt tests.** A test that passes on a fake model answer says nothing about the prompt.
- **Left out of the MVP:**
  - prompt regression tests, which come with the Lab after v1
  - tests that call real models in CI, because of their cost and unstable results
  - load tests

#### Program design (`docs/program-design.md`, at most two pages)

Written as code blocks or light pseudocode, so it reads quickly.

- **File tree** of the new repository: the kernel, the workflow module, the tools module, the stub module used by tests, and the docs.
- **Types and signatures, without bodies.**
  - Go: `Topology`, `Step`, `Run`, `Outcome`, `Envelope`, the `Store` and `Runner` interfaces, and `Next(topology, state, outcome)`.
  - Python: `scope`, `research`, `write`, `workflow`, `search` and `fetch`.
- **The envelope.** The JSON every step returns: outcome, output, artifacts, token usage and model history. It is the only contract between the kernel and a workflow module. Keep it free of Dagger-specific fields, so a second runner such as Pi can produce it later (`docs/loom-v1/runners.md`).
- **Call stack** of one loop tick, as a tree.
- **Test expectations.** One line per test, saying what it asserts, taken from the test strategy.

Start from "Starting material for the program design" at the end of this file.

**Done when** the four documents fit their length limits, the ADRs are written, and the owner has read everything in one sitting and approved it. A design change after that needs an ADR.

### 3. Scaffold: the first tracer bullet (1 day)

Wire every piece end to end with stubs before anything does real work. This is Dex's first vertical slice: a mocked endpoint and a stubbed front end, wired together so that something runs through the whole stack.

- The repository layout from the program design.
- **Workflow module:** `scope`, `research` and `write` return canned envelopes. `workflow()` returns the real topology.
- **Kernel skeleton:** both store tables, the loop, `start`, `status`, `answer` and `serve`, and a runner that calls `dagger api call`.
- **Tests:** the unit and integration runners are set up, and one test at each level passes, including a first version of the restart test.

**Done when** `loom start`, then `loom answer <run> approve`, delivers the canned report through a real `dagger api call`, and all tests pass. The owner has read the diff.

### 4. Make the workflow good, then score it (3 days)

Replace one stub at a time, in this order: `scope`, `research`, `write`. Each replacement is one slice. The owner reads its diff and re-steers before the next one starts.

| Function | Input | Output |
|---|---|---|
| `scope` | the question, plus the previous plan and the reviewer's comment on a revise | the plan: a list of angles, each with its own question and why it matters |
| `research` | the approved plan | findings per angle and the raw sources. The angles run in parallel inside this one call (`asyncio.gather` over one model call per angle). |
| `write` | the question, the plan and the findings | the report in Markdown |

- Copy the setup of `ai-platform/dagger-agent/py` into a new `research` module. That module, now called `spike`, runs on Dagger v1.0.0-beta.27 with the Python SDK pinned to v1.8.0, and stays the place for Dagger experiments and spikes. Its `fix()` still uses the removed `Env` type, so do not copy it.
- A separate tools module provides `search` and `fetch`.
- Every model call has a budget: `loop(max_steps=, max_tokens=)`. v1 removed `max_api_calls`.
- Iterate on the prompts with `dagger api call` by hand, where a change costs one command. Run a question through the kernel when the whole flow matters.
- **Tune on other questions.** Write two or three tuning questions at the start of this step, in `docs/milestones/1-mvp/tuning.md`, and read Loom's reports on those. The owner reads no report on the ten questions before the scored round, so that round stays blind.

**The scored round.** When the reports on the tuning questions are good, or after two days at the latest, freeze the prompts and run the one scored round described in `docs/milestones/1-mvp/judging.md`. All ten questions go through the scaffold kernel, and the reports are judged blind against both baselines. It takes about a day. It is blind only once, so it is not repeated to try again.

**Stop rule.** If the round misses the pass mark, stop. Rethink the workflow before finishing the kernel. If it misses only parity with the second baseline, follow "If Loom loses" in `docs/milestones/1-mvp/questions.md`.

**Done when** the scored round meets both marks in `docs/milestones/1-mvp/questions.md`.

**What happened.** The scored round of 2026-11-25 missed the pass mark by one question and met parity (`docs/milestones/1-mvp/round/result.md`). Loom lost q05 on a figure that its cited page does not hold. The owner then replaced the stop rule, on 2026-11-25, to reach the MVP sooner. The round stays on record as missed.

1. **Fix the cause.** `write` checks that each figure in a linked sentence appears in a finding from that page. A report that fails goes back to the writer once. If it fails again, the report is kept and the mismatches are recorded in the output.
2. **One new question.** The owner writes one hard question before any run: newer than the model's training cutoff or little known, needing at least 15 sources, with no single page that answers it. Loom and the first baseline answer it, the reports are blinded and fact-checked as in the round, and the owner judges. It passes when Loom wins and has no wrong fact that matters. One question is a smoke check, not a measurement.
3. **Then step 5,** whatever the result of the one question.

### 5. Finish the kernel (1.5 days)

Replace what the scaffold left as a skeleton, one slice at a time, each with the tests the strategy asks for.

1. **The journal records every model response and its token usage** (`messages`, `token_usage`). Its shape matters beyond the MVP: the feedback system traces feedback to its cause through it (milestone 2), and the Lab reads it after v1.
2. **Artifacts** (the report and the raw sources) are stored by digest in the local artifact directory.
3. **Budgets and `max_visits`.** `scope` runs at most 3 times, so revising cannot loop forever.
4. **Failure paths** end in closed outcomes: a non-zero exit, bad JSON and a timeout.
5. **The crash rule** decided in step 2.

**Done when** every unit and integration test in the strategy passes and a real question is delivered through the kernel.

**What happened.** On 2026-11-25 a check of the code and the tests found all five items built and tested during steps 3 and 4. The owner closed step 5 with no new code.

1. The journal holds each step's `conversations`. Each conversation holds its messages and their `usage`, and a total `usage` for the conversation. These are the names in the code, in place of `messages` and `token_usage` above.
2. Artifacts are stored by digest, written once and read-only.
3. `scope` has `max_visits: 3`, and every model call has `max_steps` and `max_tokens`.
4. A non-zero exit, bad JSON and a timeout each count as a failed launch, and a second failed launch ends the step as `invalid` (principle 2).
5. A kernel that finds a run `running` at startup counts the open launch as failed. One crash test checks this. It is the only state a crash leaves that needs recovery, so the crash injection has one test, not five (`docs/program-design.md`).

Every unit and integration test passes. The scored round and question 11 ran through this kernel, and no kernel code has changed since.

Two gaps stay open on purpose. Bad JSON is not tested through the real stub module, and no test sets a timeout on a whole step. A timeout takes the same path as a crash.

### 6. Test the restart criterion (half a day)

1. Run the end-to-end restart test against the stub module. It should already pass from step 3.
2. Do it once for real. Start a real question and let it stop at the plan gate. Stop both the kernel and the Dagger engine.
3. The next day, start both again and run `loom answer <run> approve`.
4. Check that the run finishes, and that the journal shows one unbroken history.

**Done when** both the scripted and the real restart pass.

**What happened.** Both passed.

- **Scripted:** `sh test/restart.sh` passed on 2026-11-25 against the stub module.
- **Real:** run `r-c77241` on tuning question T3, module digest `78c67de8f5a8`. It stopped at the plan gate on 2026-11-25 at 22:07 UTC, and the Dagger engine was stopped. On 2026-11-26 a new kernel process and a new engine took the run from the store. `loom answer r-c77241 approve` and `loom serve --drain` delivered it at 10:57 UTC: 2,633 words, 105 findings from 5 angles, no failed launch, $6.33 at list prices. The journal is one unbroken history, `seq` 1 to 9: run start, `scope`, the gate answer, `research`, `write`, run end.

With the scored round from step 4, the restart and the closed steps 5 and 7, the MVP is done (2026-11-26).

### 7. Run the set through the finished kernel (half a day)

Run the ten questions through the finished kernel. This checks that the kernel work in step 5 did not break the workflow. The reports are not judged again, because a second round on the same questions would not be blind (`docs/milestones/1-mvp/judging.md`).

**Done when** all ten questions are delivered, each with its journal and its artifacts. With the scored round from step 4 and the restart from step 6, the MVP is then done.

**What happened.** On 2026-11-25 the owner closed step 7 without a new run, to reach the MVP sooner.

- Step 5 changed no kernel code, so the kernel that would run the ten questions is the kernel of the scored round.
- The scored round ran all ten questions through that kernel, and each was delivered with its journal and its artifacts (`docs/milestones/1-mvp/round/result.md`).
- `write` gained the figure check after the round. Only question 11 ran on that workflow code, and it was delivered (`docs/milestones/1-mvp/q11/result.md`). The ten questions have not run on it.

## Cut from the MVP

All of these belong to later milestones in `docs/roadmap.md`.

| Cut | Use instead | Comes back in |
|---|---|---|
| The `loom.workflow()` builder, the `Role` interface and the Loom core module | Hand-written topology JSON from `workflow()`. The builder is designed from two workflows, not one. | Milestone 3 |
| `spawn` and child runs | Parallel model calls inside `research` | Milestone 3 |
| The assess (critic) loop, seals, classifier deciders | The plan gate, answered by a person | Milestone 3 |
| The stepped turn and workspace playback | `messages` and `token_usage` journaled after each turn | Milestone 3 |
| The Go SDK as the kernel's way to call Dagger | One `dagger api call` subprocess per launch (ADR 0001) | Milestone 3 |
| Project slots, Hearsay, the Catalog, versioning | The digest of the modules directory is recorded with each run, nothing more | Milestones 2 to 5 |

## Known weak spots

- **`research` is one Dagger call.** If it crashes, all angles run again. That is acceptable at 5 to 10 questions, and it is the reason `spawn` exists in milestone 3.
- **The pass mark rests on one judge.** With 5 to 10 questions and one owner judging, the result is a signal, not a measurement. The Lab, after v1, is where scoring becomes repeatable.
- **The design can outgrow the code.** Four documents for an 8-day build is the upper limit. If a document runs past its length limit, cut it before writing more.
- **Dagger v1 is a beta.** The beta.27 engine image stopped starting on 2026-11-17, 7 days after it was built, because a cache entry it ships with expired (an upstream bug). Python SDK versions are not tied to engine versions. Pin both, and rerun the scaffold's smoke test after every beta upgrade. Step 6 restarts the engine, so it needs an engine version that starts.
- **A step can outlive the kernel.** If the kernel dies mid-step, its `dagger api call` subprocess may keep running and keep paying for model calls. Run it in its own process group and end the group on shutdown; the end-to-end test checks this. What the engine does with work in flight is still open.
- **Nothing checks the hand-written topology.** A typo in a jump target (`"to": "scop"`) only fails when that path runs, which for `revise` is after the overnight wait at the plan gate. Deferred by the owner, 2026-11-17. The fix, about an hour plus one unit test: when `loom start` loads a workflow and copies its topology onto the run, check that step ids are unique, every jump target exists, `continue_on` is one of the gate's answers, every answer continues or jumps, and every loop has `max_visits`. It is the MVP-sized part of the `loom check` that publishing runs later.

## Starting material for the program design

A first proposal, to be confirmed or changed in step 2.

**Store**

- `runs`: id, workflow, module digest, the topology JSON (copied at `loom start`, so editing the module never changes a waiting run), current state, status (`ready`, `running`, `waiting`, `delivered`, `abandoned`), inputs, timestamps.
- `journal`: append-only. Every transition, every model response (`messages`), token usage (`token_usage`), artifact digests and gate answers, each tied to the run, the state and the module digest.
- Artifacts go in a local directory, one file per artifact, named by its SHA-256 digest.

**Loop**

1. Pick a run with status `ready`.
2. Mark it `running` and run its step as a `dagger api call` subprocess, which returns the envelope as JSON on stdout.
3. Journal the result. The outcome picks the next state from the topology.
4. A gate state sets the status to `waiting` and runs nothing.

**Commands**

- `loom start deep-research "<question>"`
- `loom status [run]`
- `loom answer <run> approve|revise [--comment "..."]`
- `loom serve` runs the loop.

**Topology.** It is written by hand and returned by the module's `workflow()` function. It uses the same shape as the builder in `docs/loom-v1/report.html` (steps in written order plus jumps), so the milestone 3 builder can produce the same JSON later.

```json
{
  "name": "deep-research",
  "steps": [
    {"id": "scope", "kind": "agent", "function": "scope", "max_visits": 3},
    {"id": "plan", "kind": "gate", "answers": ["approve", "revise"], "continue_on": "approve",
     "jumps": [{"on": "revise", "to": "scope"}]},
    {"id": "research", "kind": "agent", "function": "research"},
    {"id": "write", "kind": "agent", "function": "write"}
  ]
}
```
