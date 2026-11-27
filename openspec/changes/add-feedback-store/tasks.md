# Tasks

## 1. The sealed-folder rules go

- [x] 1.1 Confirm that the owner has removed the guard hook entry and the Read deny rules from `.claude/settings.json`. Verify: `grep -c sealed-diff-guard .claude/settings.json` prints 0. When it prints another number, stop and ask the owner, and do not go on to 1.2.
- [x] 1.2 Delete `scripts/kit/sealed-diff-guard.py`. Verify: `git grep -n sealed-diff-guard` prints nothing.
- [x] 1.3 Remove the sealed-folder text from `AGENTS.md`: the guard and the deny rules in the sentence about where a session starts, the bullet about the hook under "The blind evaluation", the sentence about patterns that reach the sealed folders under "Test files", and the pathspec rule under "Commit rules". Verify: `grep -n -i sealed AGENTS.md` prints nothing.
- [x] 1.4 Reword the comment at line 20 of `scripts/test.sh` and step 3 of `openspec/verify.md`, and remove rules 1 and 2 of `openspec/verify.md` (the blind evaluation rule and the exclude diff command), so that none of these names sealed folders. Verify: `grep -n -i sealed scripts/test.sh openspec/verify.md` prints nothing, and `sh scripts/check.sh` passes.

## 2. The topology takes a feedback block

- [x] 2.1 Add tests of `ParseTopology` for the scenarios "A well-formed block starts a run", "A scope with no description is refused", "A pass mark outside its scale is refused", "A rating that is neither a scale nor thumbs is refused", "A correctable field with no allowed value is refused" and "A topology with no block still starts". Verify: each test runs on its own with `go test ./internal/kernel -run <Name>`.
- [x] 2.2 Add the `feedback` block to the topology types, and its check to `ParseTopology`, in the form of assumption A2 in `design.md`. Verify: the tests of 2.1 pass, and `go test ./internal/kernel` passes.

## 3. The record check

- [x] 3.1 Add tests of the record check for every scenario of "A feedback record has one target", "A record states its kind, its author and an optional scope", "A rating follows its declaration", "Accepting an artifact needs no declaration", "Disagreeing takes a reason" and "A correction names what it corrects". One test uses a toy topology that declares `items`. Verify: each test runs on its own with `go test ./internal/kernel -run <Name>`.
- [x] 3.2 Add the record type in the format of assumption A1, and the check as a pure function that takes a topology, an artifact's bytes and one record. Verify: the tests of 3.1 pass, and `go test ./internal/kernel` passes.

## 4. The store and the feedback commands

- [x] 4.1 Add tests through `run(ctx, args, out)` on a real SQLite file for every scenario of "A person gives feedback on a run's artifact from the command line", "A record keeps where it came from", "Feedback on a delivered run leaves the run delivered", "A record names an earlier record that said the same thing", "A stored record never changes", "A person lists the records of a run", "A file of records is imported as a whole" and "A run is checked by the fields that it started with". Verify: each test runs on its own with `go test ./cmd/loom -run <Name>`.
- [x] 4.2 Add the `feedback` table of assumption A11 to the store, with a write that only appends and a read by run. Verify: `go test ./internal/kernel` passes.
- [x] 4.3 Add the commands `loom feedback comment`, `rate`, `correct`, `accept`, `list` and `import` to `cmd/loom`, with the author kind `person`, and add them to the usage text. Verify: the tests of 4.1 pass, and `sh scripts/test.sh` passes.

## 5. A gate answer with feedback

- [x] 5.1 Add tests through `run(ctx, args, out)` on a real SQLite file for every scenario of "A waiting gate takes one of its declared answers" and "A gate answer is a feedback record", and for the scenarios "An answer and its records are saved together" and "A refused record saves nothing". Verify: each test runs on its own with `go test ./cmd/loom -run <Name>`.
- [x] 5.2 Add a crash test through `SQLite.Answer` on a real SQLite file for the scenario "A stop halfway leaves both or neither". Verify: the test runs on its own with `go test ./internal/kernel -run <Name>`.
- [x] 5.3 Make `SQLite.Answer` write the answer's feedback record and the records of a file in its one transaction, with a failure point that only a test sets. Verify: the test of 5.2 passes.
- [x] 5.4 Add the `--feedback <file>` flag to `loom answer`, and add it to the usage text. Verify: the tests of 5.1 pass, and `sh scripts/test.sh` passes.

## 6. The workflows declare their fields

- [x] 6.1 Add integration tests through `run(ctx, args, out)` on a real SQLite file, with the real modules, for every scenario of "A person sees the feedback fields of a run" and "The deep-research workflow declares its feedback fields". A test only starts a run and never serves it, so it calls no model. Verify: each test runs on its own with `go test -tags integration ./cmd/loom -run <Name>`.
- [x] 6.2 Add the command `loom feedback fields <run>` and add it to the usage text. Verify: `go test ./cmd/loom` passes.
- [x] 6.3 Declare the `feedback` block of assumption A8 in the topology of `modules/stub` and of `modules/research`. Verify: the tests of 6.1 pass.
- [x] 6.4 Run `dagger generate -y`. Verify: `sh scripts/check.sh` passes and `git status --short` shows no generated file that is left out.
- [x] 6.5 Describe the `loom feedback` commands and the `--feedback` flag of `loom answer` in `README.md`. Verify: `grep -n "loom feedback" README.md` prints the new lines, and `sh scripts/test.sh` passes.
