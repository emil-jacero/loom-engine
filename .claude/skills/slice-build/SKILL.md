---
name: slice-build
description: Build an OpenSpec change slice by slice, tests first, each slice by fresh sub-agents, then run its one fix round after verify. Use when `/opsx:apply` builds a change, the user asks to build a change's slices, or verify reported findings on a change.
---

# Slice Build

## Who does what

You, the session, orchestrate. You write no test and no code: each writer is a **fresh** sub-agent (the Agent tool) with a clean context, a test writer and then a code writer per slice (only a code writer in a repo without specs, see The input). Slices run one at a time, in order (a fix slice added during the build runs next), never in parallel. The owner started the build, so you make all its commits; you push nothing and open no pull request. A slice closes with its code commit. Before it come its tests commits: one, and one more for each test correction (When a step fails). A repo without specs has none.

## The input

The change folder, `openspec/changes/<change>/`:

- `design.md` has a `## Slices` section with one block `### S<n>: <name>` per slice, each with the fields Delivers, Seam, Depends on and Done when.
- `tasks.md` has one `## <n>.` section per slice: S<n> is the section `## <n>.`.

A small change is exempt: with no `design.md`, or a `design.md` with no `## Slices` section, each `## <n>.` section of `tasks.md` is a slice, built in order, and each depends on the section before it. Its sections have no Seam and no Done when line, except a fix slice's section, which carries all four fields and depends only on the slice its Depends on line names (When a step fails).

A repo without specs builds without the test steps. When the schema named in `openspec/config.yaml` has no `specs` artifact, skip (b), (c), (d) and (f) for every slice. In (e), one fresh code writer builds the slice with the code-writer brief in its form for a repo without specs ([BRIEFS.md](BRIEFS.md)), which also says which bugs it fixes; (e) is done when its report also says how it showed each Done when line holds. The test command, in the code-writer brief, in (g) and in step 5 of After verify, is the repo's `task check`. The one commit of (g) closes the slice; it also carries what (d) would add to a tests commit.

## Before the first slice

1. First resolve the repo the work is about, and run every git and file command from its root. In a lone clone, that is the current repo.
2. Run `git status`. When the tree holds a change unrelated to this build, put it to the owner as one question in the form of the `grilling` skill. An uncommitted change folder, and an uncommitted glossary, ADR or decision-record file written for this change in explore, are part of this build: put them to the owner the same way, in one question, asking whether the build's first commit carries them.
3. Commit only on the working branch: the branch the run started on, never `main` or `master`. When the run started on one of them, create or switch to a branch named after the change before the first commit, unless the repo's apply guidance in `openspec/config.yaml` names another form.
4. Read that apply guidance. When it contradicts these steps (for example "Section 1 is a spike" or "one commit per section"), put the clash to the owner as one question in the form of the `grilling` skill, naming it, before the first slice.
5. Load the `owner-gate` skill and run its build check.

Done when you work from the repo root on the working branch, the tree holds no unrelated change, every question above has the owner's answer, and the plan gate has an outcome.

## Per slice

Run steps (a) to (g) for each slice, in order. A step starts only when the step before it is done.

Skip a slice whose `tasks.md` boxes are all ticked: it is built. When the working branch ends in one or more `test(...)` commits, the slice they belong to resumes at (e): the fix slice whose `tasks.md` section the first of them adds, else the first unbuilt slice. The newest of them is the slice's newest tests commit, and the files in them that match the repo's test-file patterns are the test paths (a stub is not a test file).

### (a) Gate

When the repo has `scripts/kit/check-slices.sh`, run it as its `--help` says; a non-zero exit stops the build. Otherwise check by hand ([CHECKS.md](CHECKS.md), Gate). While any task box in the `tasks.md` section of a slice it depends on (The input) is unticked, stop with a message in this form: "S2 is blocked by S1".

Done when every dependency's boxes are ticked.

### (b) Test writer

Start a fresh sub-agent with the test-writer brief in [BRIEFS.md](BRIEFS.md).

Done when its report maps each scenario the slice delivers, and the Done when line where the slice has one, to at least one test, and lists the test files, any stubs and its assumptions.

### (c) Red check

When the repo has `scripts/kit/check-tests.sh`, run it as its `--help` says; otherwise check by hand ([CHECKS.md](CHECKS.md), Red check). Before any code for the slice exists, every new test must be **red** for the right reason: it fails on the behaviour its scenario names. A test that passes, or fails on a build error, a syntax error or a missing import, fails the check.

Done when every new test is red for the right reason.

### (d) Tests commit

Load the `commit` skill. Commit only the test files and the stubs, as `test(<scope>): <what the tests cover>`. The first tests commit also carries the change folder and any glossary, ADR or decision-record file when the owner chose that; a fix slice's tests commit also carries its new `design.md` block and `tasks.md` section. Keep the commit hash in your own notes, never in a file a sub-agent writes.

Done when the commit exists and no test file is left uncommitted.

### (e) Code writer

Start a fresh sub-agent with the code-writer brief in [BRIEFS.md](BRIEFS.md). It writes code until the slice's tests pass, and leaves every test file as committed.

Done when its report says the tests pass, says where each task of the slice's section is done, and lists what changed and its assumptions.

### (f) Test-lock check

When the repo has `scripts/kit/check-tests.sh`, run it as its `--help` says; otherwise check by hand ([CHECKS.md](CHECKS.md), Test lock). Compare every test file with the slice's newest tests commit: a test file changed, added, deleted or renamed since that commit, committed or not, fails the check.

Done when no test file differs.

### (g) Code commit

Run the repo's full test command; it passes. Tick every box of the slice's `tasks.md` section. Load the `commit` skill, which picks the type by release impact, and commit the code and `tasks.md`. This commit closes the slice.

Done when the commit exists and no file this slice changed is left uncommitted. Then go to the next slice.

## When a step fails

These defaults hold until the owner sets others. When a default below says stop, put it to the owner as one question in the form of the `grilling` skill, with the evidence.

- **Red check fails:** start a fresh test writer with the evidence (each failing test and its output), at most three fresh test writers after the first. When the third still fails the check, stop. A test-writer report that leaves a scenario or the Done when line without a test fails the check too, with each item left without a test as the evidence.
- **Test-lock check fails:** restore the test files from the newest tests commit (`git checkout <tests-commit> -- <paths>`, and remove each test file added after it). Then start one fresh code writer with the finding. A second failure stops the build.
- **The slice's tests fail after the code writer, or the full test command fails at the code commit:** start one fresh code writer with the output. A second failure stops the build.
- **A code writer lists a bug under Bugs fixed:** the slice goes on; carry it into the final report.
- **A code writer lists a bug under Bugs left:** when it is in code an earlier slice of this change committed, add a fix slice after this slice's code commit, at the next free number, with the fields Delivers: the corrected behaviour; Seam: the reported seam; Depends on: the slice with the bug; Done when: the minimised repro from the Bugs left line, written out in full, passes. Write them as a `design.md` block beside a new `tasks.md` section, or in a small change as the first lines of the new `tasks.md` section, and give that section one task box for the fix. Build it next with steps (a) to (g). In code from before the change, list it in the final report as a lead; put it to the owner as a scope question only when the slice cannot be done without the fix.
- **A code writer reports disputed tests** (committed tests it believes are wrong): in a repo without specs there is no spec to rule by, so put each to the owner as one question in the form of the `grilling` skill, with the evidence; the answers say how the slice goes on. Otherwise, set the code writer's unfinished work aside: restore the test files from the newest tests commit, as for a failed test-lock check, then stash every other file it changed or added (`git stash push --include-untracked -- <paths>`). Start a fresh test writer with the dispute-round inputs of its brief: it has never seen the code, and it rules on each disputed test from the spec. Then follow the ruling for each test:
  - **The spec backs the code writer:** the test writer corrects the test.
  - **The spec backs the test:** the test stays as committed.
  - **The spec is silent or unclear, or the test is disputed a second time:** put it to the owner as one question in the form of the `grilling` skill, with the test, the spec text and the evidence of both writers. The owner's answer takes the place of the ruling. When it asks for a correction, a fresh test writer makes it, with the hand-back inputs of its brief.

  When any test was corrected, run the red check (c) on the corrected tests while the set-aside work stays stashed, so no code for the slice exists. Load the `commit` skill and commit the corrections as one further `test(<scope>): ...` commit; keep its hash in your notes as the slice's newest tests commit. To go on, bring the set-aside work back (`git stash pop`) and run (e) again with a fresh code writer and the rulings.

## Owner decisions in a build

Apart from a disputed test (When a step fails), a writer stops and hands back only for a decision of the five owner kinds ([BRIEFS.md](BRIEFS.md), Rules for both writers). You then put that one question to the owner in the form of the `grilling` skill, and a fresh sub-agent of the same role continues with the answer. A writer never asks the owner anything itself: it decides every other open choice and lists it as an assumption in its report. Collect all assumptions for the final report.

## After the last slice

Report to the owner:

- each slice with its commits (hash and title);
- every assumption the writers listed, with the question it answered;
- every bug fixed, every fix slice and every lead;
- every disputed test, with its ruling (by the spec or by the owner) and its correction commit, if any;
- every check that failed (red check, test lock, test command), with its slice, its round and what was restored or retried.

The next step is verify: `/opsx:verify` where that command exists, else the repo's `openspec-verify-change` skill. In a repo with no `openspec/verify.md`, verify also loads the `code-review` skill once, and checks by hand that each behaviour the diff adds is asked for by a requirement, a scenario, a task or a Done when line; each miss is a finding. After a passed verify, load the `owner-gate` skill and apply the result gate; nothing is pushed before it ends.

Done when the report is shown.

## After verify

When verify reports findings, the session that ran verify loads this skill for one fix round. You orchestrate it as you do a slice: fresh writers do the work, you make the commits, and When a step fails applies, except for Bugs left: in this round every bug on that line goes to the owner (below), never to a fix slice.

1. Sort every finding into one route:
   - **Fix:** it cites something written: an unticked task, a requirement or scenario not met, a behaviour nobody asked for, or a breach of a written repo standard.
   - **Test first:** a Fix finding that needs a test changed or added before the code.
   - **Owner:** it needs a spec change, or it is unasked behaviour you judge worth keeping. Put each to the owner as one question in the form of the `grilling` skill before the code writer starts; an answer that asks for a fix moves the finding to Fix. An answer that keeps unasked behaviour: write the behaviour into the change's delta spec (in a repo without specs, into `design.md`), so the second verify finds it asked for, and close the finding. An answer that changes the spec: write the change the same way, then route the finding to Test first (to Fix in a repo without specs). The round's first commit (step 2, else step 5) carries each spec edit.
   - **Lead:** a smell with no cited rule. It is a lead for the owner, not a fix: list it in the report.
2. For the Test first findings, start one fresh test writer with them ([BRIEFS.md](BRIEFS.md)). Run the red check (c) on its tests and commit them as in (d).
3. Start one fresh code writer with every Fix and Test first finding ([BRIEFS.md](BRIEFS.md)). The test files are locked at the commit it starts from.
4. Run the test-file check (f) against that commit.
5. Run the repo's full test command; it passes. Tick each task box the fix completes. Load the `commit` skill, which picks the type by release impact, and commit the fix.
6. Run verify once more.

In a repo without specs, skip steps 2 and 4, and put a finding that needs a test change to the owner.

One round only. A finding still open after it goes to the owner as one question in the form of the `grilling` skill, and so does a bug the code writer listed under Bugs left. A finding still open means verify has not passed.

Report to the owner: each finding with its route and outcome, the round's commits, every question put to the owner and every lead.

Done when the second verify passes, or every finding still open is with the owner.
