# Design

## Context

See `proposal.md` for the reason of the change. The rules of the test are the numbered points of `docs/milestones/2-feedback/policy-test.md`, and the specs of this change check the code against them.

The CVE test is the model for the parts. `modules/cve` is a workflow of one agent step with a slot for lessons, and `eval/cve.py` runs passes, writes feedback records and counts. The recall workflow `modules/recall` writes the lessons: its distiller reads a snapshot of one workflow in one store, and a person answers its gate `review` with `approve` or `revise`. A run of recall writes at most three drafts.

Three facts of the code shape the design:

- The model of an agent is a constant of its module (`modules/cve/src/cve/step.py:26`). So the test needs a module of its own.
- A project artifact, and so the lessons, lives in one store. A run binds it by name with `--slot`.
- The prompt of the distiller holds each new correction whole, with the input of its run (spec `lesson-distilling`). It does not hold the accepts or the runs of earlier rounds.

## Goals / Non-Goals

**Goals:**

- A look at one policy is a list of commands that each do one step and go on after a stop.
- Code computes every right bin, every text of a clause and every number of the report. No person judges a result.
- Neither the agent nor the distiller gets a policy file, the name of a policy or a right bin, except through the corrections.

**Non-Goals:**

- No command that runs all rounds in one call. Each model step waits for the owner's word.
- No figure and no written record. They belong to a look.
- No second kind of reason for a correction. The pass with one fact in place of the clause can come later.

## Decisions

### Decided by the owner

The ledger `questions.yaml` holds each answer.

- **q3:** the agent runs on `claude-haiku-5-5`.
- **q4:** the records are the calls for tenders in English that TED published from 2026-07-01 to 2026-11-30.
- **q7:** the reason of a correction states the clause that decided.
- **q2, q8, q10:** the lessons have a size limit as a rule. The script enforces it at the review gate. The limit is twice the word count of the large policy, rounded up to the next 50.
- **q9:** two policies on the same notices, of 4 and of 10 clauses.
- **q11:** 6 rounds of 150 new notices, and a final batch of 500.
- **q6:** no pass mark.
- **q1, c1:** the done-when of milestone 2 stays as it is.
- **q15:** the record of a look goes to `docs/milestones/2-feedback`.
- **q13, q16:** the tests of the script go at its commands. The owner answered q13 on a wrong statement of the agent, so q16 asks it again.
- **q14:** the tests of the module go at its step function, and one integration test starts a run through `loom`.

### Choices of the agent in explore

- **c2:** a new module in the form of the CVE module.
- **c3:** each clause has probes, pairs of notices that differ in one field.
- **c4:** the final batch with no lessons runs in a store of its own.
- **c5:** the rules of the test are one numbered document in the milestone folder. No ADR.
- **c6:** the owner decides on the free text of the notices before the frozen copy is committed.

### Assumptions from propose

Each is a choice of the agent that the plan gate shows.

- **A1, the names.** The module is `modules/tender`, the workflow `tender-sort`, its step `sort`, its artifact `bin.json` with one item `bin`, and the tool `answer(bin, reason)`. The bins are `alder`, `birch`, `cedar` and `maple`: names of trees, with no order and no meaning for a notice.
- **A2, the model call.** The step asks `claude-haiku-5-5` at the effort `high`, with one more call after a failed check, as the CVE step does. The model reference of the Claude API (read 2026-12-05) lists the effort levels low to max for this model, with `medium` as its default.
- **A3, the system prompt.** It says that the agent sorts one public procurement notice into one of four bins, that the names of the bins say nothing, that the lessons are all it knows of the rule, and that it answers with one call of the tool. The build fixes the wording. No test holds canned model text for the prompt (`docs/test-strategy.md`).
- **A4, the fields of a notice.** Ten fields, each from one field of TED: `country` (`buyer-country`), `contract` (`contract-nature-main-proc`), `procedure` (`procedure-type`), `category` (first two digits of `main-classification-proc`), `buyer` (`buyer-legal-type`), `activity` (`main-activity`), `framework` (`framework-agreement-lot`), `eu-funds` (`eu-fund-lot`), `value-eur` (`estimated-value-proc` with `estimated-value-cur-proc`) and `days-to-deadline` (`deadline-receipt-tender-date-lot` less `publication-date`). The title is `title-proc` and the text is `description-proc`. The script holds one fixed rate for each of EUR, NOK, SEK and DKK, which the research found in a sample.
- **A5, the text of a clause.** Code writes it from the conditions, so the text and the test of a clause cannot differ, and the size limit is a number that code computes. The reason of a correction is that text and nothing else: no number of the clause and no word on the order. The distiller has to work the order out from corrections of notices that fit two clauses.
- **A6, two stores for a policy.** `.loom/policy/<policy>/rounds` holds the rounds, the distiller runs, the final pass with lessons and its twins. `.loom/policy/<policy>/base` holds the final pass with no lessons and its twins. The choice c4 expected three stores. Two are enough, and the pass with lessons must run where the lessons are. It runs after the last distiller run, so no distiller reads it.
- **A7, the lessons.** The project artifact of a policy is `lessons`, in the store of that policy. Each policy has its own stores (A6), so one name serves both. The build first named it `lessons-<policy>`, and that name reached the distiller in its slot. The owner renamed it in verify, so that the distiller never gets the name of a policy. A round binds the name with no revision, which is the newest revision that counts (spec `workflow-slots`). Changed by the owner in verify: a round, `final recall` and `probes recall` bind the slot only when an earlier round closed as approved, and start with no slot otherwise. The kernel refuses a start whose name has no revision that counts, and a round closed with the earlier lessons or with no correction leaves none.
- **A8, the third draft.** A third answer `revise` moves the run past the three visits of `distill`, and the kernel ends it with no new revision. The script then closes the round with the earlier lessons. The corrections of that round stay new for the next distiller run.
- **A9, the probes.** Five for each condition, built from the final batch. The text of a twin can speak against the field that was changed, for example a text on building works with the contract `services`. The record of a look names this limit.
- **A10, the check of a policy.** A clause decides at least 4% of the notices, which is 6 notices of a round. A bin gets from 15% to 35%. In the large policy at least 4% of the notices fit two clauses with different bins.
- **A11, the words to the distiller.** The `--prompt` of a distiller run holds one sentence, the size limit. It holds no hint on the policy.
- **A12, one command for each step.** `round`, `correct` and `distill` are three commands, so a stop between them loses nothing.
- **A13, no test of the kernel's import.** The CVE change had a test in `cmd/loom` that imports a shared file of records. This change has none, because no agreed seam covers it. The records have the form of the CVE records, and the integration test of S1 shows that the kernel lists the field `bin`.
- **A14, the data of the build.** Task 5.2 downloads from TED and needs the owner's word. The two policies are written after it, by hand, until `check` passes.

### Decided by the owner in verify

- **The form of the module.** `modules/tender` keeps the form of `modules/cve`: a module whose `workflow()` function returns the topology. ADR 0019 and decision 6 of `docs/milestones/3-workflow-manifests/decisions.md` put a new domain workflow in `workflows/<name>/`, with a manifest and its step modules. Every other domain workflow still has the old form, and the change that moves them all to manifests moves this one too.
- **The slot of the lessons.** A7 changed, as it says.
- **The name of the lessons.** A7 changed, as it says: the artifact is `lessons`, with no name of a policy.
- **The behaviour that the specs did not ask for.** The owner kept each, and the specs now ask for it: the skip rule for a notice with no title or no text, the retries and the refusals of `freeze`, the added refusals of a policy file and of a notices file, the way `distill` goes on with its stored run, the refusal of a store with an unfinished run in `final`, `probes` and a new distiller run, the refusal of a stale probes file, the exit of `distill` on a draft that it cannot count, and the behaviour on a failed call of `loom` in `round`, `correct`, `distill`, `final` and `probes`.
- **Two guards against lost model runs.** A run that did not end after `loom serve --drain`, for example because the Dagger engine is down, stops a round or a pass, and the file keeps no result for it. A distiller run whose status cannot be read is kept, and `distill` starts no second run beside it.

### How a look goes

For one policy, in the order of `eval/policy/README.md`:

1. `check <policy>` shows the clauses, the bins and the size limit.
2. For n from 1 to 6: `round <policy> <n>`, `correct <policy> <n>`, `distill <policy> <n>`.
3. `final <policy> base` and `final <policy> recall`, then `probes <policy> base` and `probes <policy> recall`.
4. `report <policy> --json <file>` prints the numbers.

The first run of round 1 is the wiring try. Every step but 1 and 4 calls a model and needs the owner's word.

### Where the code lives

- `modules/tender/src/tender/`: `__init__.py` with the topology and the Dagger functions, `prompts.py`, `step.py`. Tests in `modules/tender/tests/`.
- `eval/policy.py`: one file, standard library only, with one function for the call of `loom` and one for the request to TED, as `eval/cve.py` has. Tests in `eval/test_policy.py`.
- `eval/policy/`: `notices.json`, `small.json`, `large.json`, `README.md`.
- The file of a round and of a pass is under the store folder of its policy, in `passes/`.

### Check against the ten principles

1 and 7: the kernel does not change. 2, 8: the step ends in a closed outcome, and its answer has a schema and a check, with one retry. 3, 4, 5, 6, 9: the script starts new runs and reads the store; it writes to the store only through `loom`. 10: no new dependency. No rule is broken.

## Risks / Trade-offs

- **The distiller prompt of round 1 is large.** It holds up to 150 corrections, each with a notice of at most 400 words. → The pick caps the words of a notice. The first distiller run of a look shows whether the budget of the distiller holds. Not run in this change.
- **A policy that passes the check is hard to write on skewed notices.** About two of three notices come from Norway and Ireland. → `check` prints the counts, and the policies are data, so the build can try clauses with no code change.
- **The score with stated clauses can reach the top in round 1.** → The large policy, the notices that fit two clauses and the probes show where the lessons fall short.
- **Haiku at the effort `high` was not run through `loom_role`.** → The wiring try of a look shows it. The fix is one constant.
- **The paging of the TED API was read for one page only.** → Task 5.2 runs the download, and the freeze writes no file when the pick is not full.
- **A description can name a person.** → The pick skips a text with an e-mail address or a phone number, `freeze` prints the counts, and the owner decides before the commit (c6).

## Slices

### S1: The module declares the tender workflow
Delivers: every scenario of "The tender workflow declares one step, its bin and its slot".
Seam: the `loom` commands in `cmd/loom`, in an integration test that starts the real module on a local Dagger engine and never serves it (decided by the owner in explore, q14).
Depends on: none
Done when: on a local engine, `loom start modules/tender` creates a run of the workflow `tender-sort`, `loom feedback fields` lists the field `bin` of `bin.json` with its four values, and a run started with `--slot recall=<name>` names the slot.

### S2: The agent builds its prompt
Delivers: every scenario of "A run takes one notice with its id, its title, its text and its fields" and of "The agent reads the texts of the lessons", and the first three scenarios of "The agent refuses a question that it cannot read".
Seam: the step function and the prompt builder in plain files of the module, called from `modules/tender/tests` with a stand-in for the chat (decided by the owner in explore, q14).
Depends on: S1
Done when: the prompt builder returns a prompt with the id, the title, the text, each field and each lesson text for a bundle, and fails with a named error on each question and each slot content that it cannot read.

### S3: The answer is checked and the bin is stored
Delivers: every scenario of "The model answers through a tool with a schema", of "The answer is checked before it counts" and of "A run stores its bin as one item", and the scenario "A question that the agent cannot read costs no model call".
Seam: the step function and the prompt builder in plain files of the module, called from `modules/tender/tests` with a stand-in for the chat (decided by the owner in explore, q14).
Depends on: S2
Done when: with canned tool calls, the step ends as `done` after one model call with one of the four bins, asks twice after a failed reply, ends as `invalid` after two failed replies, and its envelope holds `bin.json` with one item, a why and the conversation.

### S4: The pick of the notices and the check of the file
Delivers: every scenario of "A notice holds what a run and a policy need", of "The fields of a notice come from the fields of TED", of "Code picks the notices in an order that only the ids fix", of "The freeze writes the file once and only when the pick is full" and of "The script refuses a notices file that it cannot use".
Seam: the commands of `eval/policy.py`, called from `eval/test_policy.py` with files in a temp folder, canned notices, and a stand-in for the function that calls `loom` and for the function that reads the web (decided by the owner, q13 and q16).
Depends on: none
Done when: `freeze` with canned answers of TED writes the same file twice, prints the count of each skip rule, writes no file for a pick that is not full or a file that exists, and `check` refuses each faulty notices file with an error that names the notice.

### S5: The frozen notices
Delivers: every scenario of "The file holds 1,400 notices that the model has not seen" and of "The repo names the source and the reuse notice of the notices".
Seam: the commands of `eval/policy.py`, called from `eval/test_policy.py` with files in a temp folder, canned notices, and a stand-in for the function that calls `loom` and for the function that reads the web (decided by the owner, q13 and q16).
Depends on: S4
Done when: the committed `eval/policy/notices.json` holds 1,400 notices of the window with different ids, and `eval/policy/README.md` names TED, the reuse sentence and the rate of each currency.

### S6: The bin of a notice and the check of a policy
Delivers: every scenario of "A policy is a list of clauses in a fixed order", of "The first clause that fits decides the bin", of "Code writes the text of a clause", of "The script refuses a policy that it cannot use", of "The check shows what a policy does with the notices" and of "The size limit of the lessons comes from the large policy".
Seam: the commands of `eval/policy.py`, called from `eval/test_policy.py` with files in a temp folder, canned notices, and a stand-in for the function that calls `loom` and for the function that reads the web (decided by the owner, q13 and q16).
Depends on: S4
Done when: `check` on a canned policy and canned notices prints the text and the count of each clause, the count of each bin and the size limit, and exits with a named error for each faulty policy, each clause under 4% and each bin outside 15% to 35%.

### S7: The two policies
Delivers: every scenario of "The repo holds a small and a large policy".
Seam: the commands of `eval/policy.py`, called from `eval/test_policy.py` with files in a temp folder, canned notices, and a stand-in for the function that calls `loom` and for the function that reads the web (decided by the owner, q13 and q16).
Depends on: S5, S6
Done when: `check small` and `check large` pass on the committed files with 4 and 10 clauses, and at least 56 committed notices fit two clauses of the large policy with different bins.

### S8: A round and its score
Delivers: every scenario of "A batch is a fixed part of the file", of "A round sorts one teaching batch with the lessons so far", of "A run of a round gets only the notice", of "A round that stopped goes on" and of "A round prints how many bins are right".
Seam: the commands of `eval/policy.py`, called from `eval/test_policy.py` with files in a temp folder, canned notices, and a stand-in for the function that calls `loom` and for the function that reads the web (decided by the owner, q13 and q16).
Depends on: S6
Done when: `round` starts one run for each notice of its batch in the store of its policy, with the slot after an approved round and with no slot before one, goes on with the notices that have no result, refuses a round whose earlier round is not closed, and prints the right bins and the runs with no answer.

### S9: The feedback records of a round
Delivers: every scenario of "Code writes the feedback records of a round and states the clause", of "The records wait for a complete round" and of "No run outside a round gets a feedback record".
Seam: the commands of `eval/policy.py`, called from `eval/test_policy.py` with files in a temp folder, canned notices, and a stand-in for the function that calls `loom` and for the function that reads the web (decided by the owner, q13 and q16).
Depends on: S8
Done when: `correct` imports an accept for a right bin and a correction with the text of the deciding clause for a wrong bin, imports nothing for a run with no answer or for a run whose records are stored, and refuses a round that is not complete and the word `final`.

### S10: The distiller run and the review by the size limit
Delivers: every scenario of "The distiller run of a round states the size limit", of "The script answers the review gate by the size limit", of "A round keeps the earlier lessons when the third draft is over the limit" and of "A distiller run that gives no draft leaves the round open".
Seam: the commands of `eval/policy.py`, called from `eval/test_policy.py` with files in a temp folder, canned notices, and a stand-in for the function that calls `loom` and for the function that reads the web (decided by the owner, q13 and q16).
Depends on: S9
Done when: `distill` starts the recall workflow with the slot and the limit in its prompt, answers `approve` for a draft at or under the limit and `revise` with both numbers for a draft over it, closes the round after an approve, after three drafts over the limit and for a round with no correction, and leaves the round open when the run gives no draft.

### S11: The final passes and the probes
Delivers: every scenario of "The final batch runs once with no lessons and once with the last lessons", of "A probe is a pair of notices that differ in one field", of "The twin gets a value that breaks the condition" and of "The twins run with no lessons and with the last lessons".
Seam: the commands of `eval/policy.py`, called from `eval/test_policy.py` with files in a temp folder, canned notices, and a stand-in for the function that calls `loom` and for the function that reads the web (decided by the owner, q13 and q16).
Depends on: S10
Done when: `final` runs the 500 notices in the right store with and with no slot and waits for round 6, and `probes` builds the same pairs twice, leaves out a twin with the bin of its notice, runs each twin in the store of its kind and waits for the final pass of that kind.

### S12: The report
Delivers: every scenario of "The report prints the numbers of a policy", of "The report has a line for each clause and for each round" and of "The report refuses passes that are not complete".
Seam: the commands of `eval/policy.py`, called from `eval/test_policy.py` with files in a temp folder, canned notices, and a stand-in for the function that calls `loom` and for the function that reads the web (decided by the owner, q13 and q16).
Depends on: S11
Done when: `report` prints the seven points of the curve, the wins and the losses, one line for each clause with both final passes and both kinds of probes, and the drafts of each round, writes the same numbers with `--json`, and names what is missing for passes that are not complete.
