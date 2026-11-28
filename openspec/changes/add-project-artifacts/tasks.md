# Tasks

## 1. The topology takes a list of slots

- [x] 1.1 Add tests of `ParseTopology` for every scenario of "A workflow declares its slots". Verify: each test runs on its own with `go test ./internal/kernel -run <Name>`.
- [x] 1.2 Add the `slots` block to the topology, in the form of assumption A6 in `design.md`, and its check to `ParseTopology` by the name rule of assumption A5. Verify: the tests of 1.1 pass, and `go test ./internal/kernel` passes.

## 2. The deep-research workflow gives a why for each artifact

- [x] 2.1 Add tests to `modules/research/tests` for every scenario of "The deep-research workflow gives a why for each artifact that it returns". The tests call the code that builds the artifacts of a step as plain functions. Verify: each test runs on its own with `python3 -m unittest <module>.<Class>.<test>` from `modules/research/tests`.
- [x] 2.2 Move the code that builds the artifacts of the steps `scope`, `research` and `write` into plain functions that the tests can call, and give each artifact a why by assumption A19. No prompt changes. Verify: the tests of 2.1 pass, and `python3 -m unittest discover -s modules/research/tests` passes.
- [x] 2.3 Run `dagger generate -y`. Verify: `sh scripts/check.sh` passes, `sh scripts/test.sh` passes, and `git status --short` shows no generated file that is left out.

## 3. Every artifact that a step returns is a revision with a why

- [x] 3.1 Add tests through `run(ctx, args, out)` on a real SQLite file and a real artifact folder, with the stand-in for Dagger of the command tests, for every scenario of "An artifact has a name that is unique in the project and a list of revisions", of "A revision records its content, its maker and its why", of "Every artifact that a step returns is a revision", of "A step gives a why for each artifact that it returns", of "A person reads a revision" and of "A person lists the revisions of an artifact". Give each artifact of the stand-in's envelopes a why, and add a stand-in step that returns none. Verify: each test runs on its own with `go test ./cmd/loom -run <Name>`.
- [x] 3.2 Add the fields `why` and `slot` to an artifact of the envelope, and refuse an artifact with no why in `ParseEnvelope` (assumption A7). Give each artifact of the stub workflow a fixed why (assumption A19), and each envelope in the kernel's own tests a why. Verify: `go test ./internal/kernel` passes.
- [x] 3.3 Add the table of revisions to the store, created when the store is opened (assumption A10). Add one revision for each artifact of a step in the transaction that writes the step's end record, under the name `<run>/<name>`, and name the revision and the why in the end record (assumptions A5, A8 and A9). No statement updates or deletes a row. Verify: `go test ./internal/kernel` passes.
- [x] 3.4 Add the commands `loom artifact show` and `loom artifact list <name>` to `cmd/loom`, by assumption A11, and add them to the usage text. Verify: the tests of 3.1 pass.
- [x] 3.5 Run `dagger generate -y` for the stub module. Verify: `sh scripts/check.sh` passes, `sh scripts/test.sh` passes with the real stub workflow on the engine, and `git status --short` shows no generated file that is left out.

## 4. A person edits a project artifact in an editor

- [ ] 4.1 Add tests through `run(ctx, args, out)` on a real SQLite file and a real artifact folder, with `EDITOR` set to a script, for every scenario of "A person edits a project artifact in an editor" and of "A person lists the project artifacts". Verify: each test runs on its own with `go test ./cmd/loom -run <Name>`.
- [ ] 4.2 Add the command `loom artifact edit` to `cmd/loom`, by assumptions A5, A12 and A13, and add it to the usage text. It reads `EDITOR` and no other variable. Verify: `go test ./cmd/loom` passes.
- [ ] 4.3 Make `loom artifact list` with no name print the project artifacts (assumption A11). Verify: the tests of 4.1 pass, and `sh scripts/test.sh` passes.

## 5. A run binds a slot and every step receives its content

- [ ] 5.1 Add the sample bundle file of assumption A25 to `cmd/loom/testdata/`, and add tests through `run(ctx, args, out)` on a real SQLite file and a real artifact folder, with the stand-in for Dagger that keeps the bundle, for every scenario of "A run binds a slot when it starts", of "A run records what each slot held", of "A run keeps the revision of its start" and of "Every step receives the content of a filled slot". One test compares the `slots` field of the kept bundle with the sample bundle file. Verify: each test runs on its own with `go test ./cmd/loom -run <Name>`.
- [ ] 5.2 Add the flag `--slot` to `loom start`, by assumptions A3 and A14, and add it to the usage text. The command resolves each project artifact to one revision before it creates the run (assumptions A2 and A15). Verify: `go test ./cmd/loom` passes.
- [ ] 5.3 Write the slots of a run into the run start record, in the transaction that creates the run, and print one line for each filled slot in `loom status <run>` (assumption A18). Verify: `go test ./internal/kernel` passes.
- [ ] 5.4 Add the `slots` field to the bundle, by assumption A18. A run with no filled slot gets no such field. Verify: the tests of 5.1 pass, and `sh scripts/test.sh` passes.

## 6. A step writes the next revision through a bound slot

- [ ] 6.1 Add tests through `run(ctx, args, out)` on a real SQLite file and a real artifact folder, with the stand-in for Dagger of the command tests, for every scenario of "A step writes the next revision of a project artifact through a bound slot" and of "A name with no revision means the newest revision that counts". Add a stand-in workflow with a slot that has `write`, a gate, and a step that returns an artifact for the slot. Verify: each test runs on its own with `go test ./cmd/loom -run <Name>`.
- [ ] 6.2 Add the revision of the bound project artifact for an artifact that names a slot, in the transaction of the step's end record, and refuse an envelope that names a slot without `write` or a slot that the run did not bind (assumption A16). Verify: `go test ./internal/kernel` passes.
- [ ] 6.3 Let `loom start` bind a slot with `write` to a name with no revision, and pass that slot to the bundle with its project artifact only (assumption A17). Verify: `go test ./cmd/loom` passes.
- [ ] 6.4 Resolve a name with no revision to the newest revision that counts, in `loom start` and in `loom artifact edit` (assumption A15). Verify: the tests of 6.1 pass, and `sh scripts/test.sh` passes.

## 7. The roles of the deep-research workflow read the lesson texts

- [ ] 7.1 Add tests to `modules/research/tests` for every scenario of "A role of the deep-research workflow reads the texts of the lessons" and of "A role refuses content that it cannot read". The tests call the prompt code as plain functions and read the sample bundle file of `cmd/loom/testdata/`. Verify: each test runs on its own with `python3 -m unittest <module>.<Class>.<test>` from `modules/research/tests`.
- [ ] 7.2 Add the code that reads the lessons of the slot `recall` from a bundle, by assumptions A21 and A23, and the lessons section to the prompts of the roles `scope`, `research` and `write`, by assumption A22. Verify: the tests of 7.1 pass, and `python3 -m unittest discover -s modules/research/tests` passes.
- [ ] 7.3 Run `dagger generate -y`. Verify: `sh scripts/check.sh` passes and `git status --short` shows no generated file that is left out.

## 8. The workflows declare the slot recall

- [ ] 8.1 Add one case for each scenario of "The deep-research workflow and the stub workflow declare the slot recall" to the integration tests of `cmd/loom` that load the real modules on a local Dagger engine. Verify: each test runs on its own with `go test -tags integration ./cmd/loom -run <Name>`.
- [ ] 8.2 Add the `slots` block with the slot `recall` and its description to the topology of `modules/research` and of `modules/stub` (assumption A24). Verify: the tests of 8.1 pass.
- [ ] 8.3 Run `dagger generate -y`. Verify: `sh scripts/check.sh` passes and `git status --short` shows no generated file that is left out.
- [ ] 8.4 Describe revisions, the `why` of the envelope, the `loom artifact` commands and the flag `--slot` in `README.md`, with the words of `GLOSSARY.md`. Verify: `grep -n "loom artifact" README.md` prints the new lines.
- [ ] 8.5 Replace the sentence on recall in `docs/roadmap.md` (section 2, Feedback) by what ADR 0011 and ADR 0012 decide: a distillation workflow that runs on a person's command, lessons as a project artifact with revisions, and a run that reads one revision through a slot. Verify: `grep -n "at most daily" docs/roadmap.md` prints nothing.
- [ ] 8.6 Correct `docs/research/loom-v1/feedback-architecture.md`: milestone 2 has five changes, with `add-project-artifacts` before `add-recall`, and the fast loop binds a slot with a flag at the start of a run. Verify: `grep -n "add-project-artifacts" docs/research/loom-v1/feedback-architecture.md` prints the new lines, and `sh scripts/test.sh` passes.
