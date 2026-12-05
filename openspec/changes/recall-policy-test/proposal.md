# Proposal

## Why

Look 1 of the CVE recall test met its pass mark on 2026-12-04, and two questions stayed open. The test could not tell a learned rule from a shift to the most common answer, and its best possible score is unknown. The owner asked for a second test on 2026-12-04: a task with no right answer before the test starts, on public records that are large, structured and newer than what the model learned from. The rules of that test are `docs/milestones/2-feedback/policy-test.md`. This change builds the workflow, the notices, the policies and the script of that test.

In this test we write a policy and never show it to the agent. The policy sorts each public procurement notice into one of four bins. Code knows the right bin of every notice, so the best possible score is 100%, and every gain comes from the corrections and the lessons.

## What Changes

- **A new workflow module, `modules/tender`, with the workflow `tender-sort`.** A run gets one notice: its id, its title, its text and its fields. Its one step, `sort`, asks the model `claude-haiku-5-5` once and returns one of the bins `alder`, `birch`, `cedar` and `maple`, with a reason. It has no gate. A person corrects the bin, and the agent reads lessons through the slot `recall`.
- **Frozen notices.** `eval/policy/notices.json` holds 1,400 calls for tenders in English that TED, the public website of the European Union for government purchases, published from 2026-07-01 to 2026-11-30. Code picks them. The file holds no contact field and no winner field.
- **Two policies.** `eval/policy/small.json` has 4 clauses and `eval/policy/large.json` has 10. A policy is a list of clauses in a fixed order, and the first clause that fits a notice decides its bin.
- **A script, `eval/policy.py`.** `freeze` downloads and picks the notices once. `check` prints what a policy does with the notices and refuses a policy that the test cannot use. `round` sorts one teaching batch and prints its score. `correct` writes the feedback records of a round, with the clause that decided as the reason of a correction. `distill` starts the recall workflow and answers its review gate by the size limit of the lessons. `final` scores the final batch with no lessons and with the last lessons. `probes` runs pairs of made notices for each clause. `report` prints the numbers of a policy.
- **The docs name the new test:** `README.md`, `AGENTS.md`, `docs/commits.md` and the `README.md` of the milestone folder.

Out of scope:

- No change to the kernel, to the `loom` commands, to the topology format or to the store.
- No change to the recall workflow. The size limit of the lessons lives in the script, so the decision of 2026-11-28 against a limit in the code of Loom stands.
- No change to the CVE workflow, to its script or to the done-when of milestone 2 in `docs/roadmap.md`.
- No pass mark. The test reports numbers.
- A real model run. The build and its tests call no model. Every round, every distiller run and every pass of a look needs the owner's word.
- The look itself and its written record. They come after the build.
- The move of the record of CVE look 1 to the milestone folder. The owner asks for it on pull request 21.

## User stories

- As the owner, I want a workflow that sorts one notice into a bin, so that code compares the bin with the bin of a policy.
- As the owner, I want notices that code picked and froze, so that no person chose a notice that lessons fix.
- As the owner, I want a policy as a data file that code checks, so that the right bin of a notice is beyond doubt.
- As the owner, I want one command for each step of a round, so that each model step waits for my word and goes on after a stop.
- As the owner, I want the script to review the lessons against a size limit, so that the lessons hold a policy and not a list of corrections.
- As the owner, I want one command that prints the numbers of a policy, so that the record of a look holds numbers that code computed.
- As a reader of the record, I want probes for each clause, so that I see whether the agent applies a clause or moved to the most common bin.

## Capabilities

### New Capabilities

- `tender-workflow`: what the workflow `tender-sort` takes and returns, what it declares for feedback and for lessons, and how its agent builds its prompt and checks the answer.
- `policy-notices`: the frozen notices, the rule that picks them, the batches, and the check of the notices file.
- `policy-files`: the form of a policy, the bin of a notice, the text of a clause, the check of a policy and the size limit of the lessons.
- `policy-rounds`: a round over a teaching batch, its score, its feedback records, and the distiller run with the review by the size limit.
- `policy-results`: the two passes over the final batch, the probes of a clause, and the numbers of a policy.

### Modified Capabilities

None. No requirement of a main spec changes. The recall workflow, the CVE workflow and their scripts stay as they are.

## Impact

- New: `modules/tender/` (source, tests, generated Dagger code), one scope in `dagger.toml`, one line in `scripts/test.sh`, one scope in `docs/commits.md`. The module has a client for itself, because its own function `answer` is the tool of its agent. It imports the shared package `modules/role`.
- New: `eval/policy.py`, `eval/test_policy.py`, `eval/policy/notices.json`, `eval/policy/small.json`, `eval/policy/large.json` and `eval/policy/README.md`.
- New test file in `cmd/loom`: cases on a local Dagger engine that start the real module and never serve it.
- Docs: `README.md`, `AGENTS.md` (three lines), `docs/commits.md` and `docs/milestones/2-feedback/README.md`.
- No new dependency. The module has the dependencies of the CVE module, and the script imports only the standard library of Python.
- The stores of the script are under `.loom/policy/`, which is never committed.
- The command `freeze` downloads from the TED API. It calls no model, and it needs the owner's word, as the `freeze` of the CVE script does.
- The frozen notices are notices of TED, which "can be freely reused, for commercial or non-commercial purposes". `eval/policy/README.md` holds the source, that sentence and the link.
