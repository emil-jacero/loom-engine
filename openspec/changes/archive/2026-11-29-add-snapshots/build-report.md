# Build report: add-snapshots

Base: main

The build ran in the git worktree `loom-engine-add-snapshots`, on the branch `add-snapshots`, cut from `main` at c89d2fb. All 17 tasks of the five slices are done. The plan gate had the outcome `reviewed` with the result `approve` before the first slice.

## Slices and commits

| Slice | Tests commits | Code commits |
| --- | --- | --- |
| S1: The topology takes a snapshot declaration | 3299479 test(kernel): cover the snapshot declaration of a topology | 4dddb9b feat(kernel): take a snapshot declaration in the topology |
| S2: loom start takes a prompt | 9ffa8f5 test(cli): cover the prompt flag of loom start | bdb1644 feat(cli): take a prompt at the start of a run |
| S3: A run with a snapshot names its workflow and freezes one file | bdad5ce test(cli): cover the frozen file of a run with a snapshot | 3361482 feat(kernel): freeze a snapshot when a run is created |
| S4: A step receives the snapshot as a folder | b461cd5 test(cli): cover the snapshot folder that a step receives | ea099e2 feat(kernel): hand the snapshot to a step as a folder |
| S5: A real Dagger call hands the folder to a module function | b437f58 test(cli): cover a real Dagger call with a snapshot folder | cf62042 feat(stub): read a snapshot folder on a real Dagger call |

No commit is breaking. The S4 tests commit also holds three wiring lines in production files (see Leads).

## Assumptions of the writers

S1
- Which Go shape holds the block? `Topology.Snapshot` is a pointer, and nil means no block. `Step.Snapshot` is a string, and the empty string means that the step names no argument.
- Is a description of only spaces empty? Yes, it is refused, as the slots block and the feedback scopes do. A block with no `description` field is refused too.
- What does "names the block" mean in an error? The error holds the word `snapshot`. "Names the step" and "names the gate" mean that the error holds the step id.
- Does the secrets rule look at other steps? No. Only a name in the `secrets` of the same step is refused, by an exact match of the key.
- Is `"snapshot": ""` on a step an error? No. It reads as no argument. A top-level `"snapshot": null` reads as no block.
- Which error comes first when a step breaks several rules? Kind, then block, then name rule, then `bundle`, then secrets. The spec fixes no order.
- What does a step of a kind other than `agent` get? It is refused when it names an argument.
- Does the argument length share the constant of slot names? No. It has its own constant, 64.

S2
- Which words does a refusal use? The error of an empty prompt holds `--prompt` and `empty` or `only spaces`. The error of a second prompt holds `--prompt` and `twice`. The spec says only that the error names the flag.
- What counts as only spaces? Any text that is all white space, so a text of only tabs or line breaks is refused too.
- What happens to a prompt that is not valid UTF-8? It is refused, with no run created. The input is JSON, and JSON would replace the bad bytes, which breaks "unchanged". No scenario names this refusal.
- In what order are the refusals checked? Flag parse, then the count of arguments, then the prompt, then the module and the slots.
- How far does "unchanged" go? The text keeps spaces at its ends and its line breaks. The stored JSON escapes `<`, `>` and `&`, and every JSON reader gives the same characters back.
- Where does "before the question" put the flag? Between the module and the question, as the `--slot` tests do.

S3
- What form has `slots` of a listed run? An object by slot name, each value with `artifact`, `revision` and `digest`, as the run start record holds it.
- What form has `maker` of a revision? One string: `person`, or `<run>/<step>`, as `loom artifact list` prints it.
- What does `target.artifact` of a listed feedback record hold? `sha256:<digest>`. A record on a gate has a target with `run` and `step` and no `artifact`.
- What is `journal_end`? The journal number of the store (`seq`) of the last record of that run at the freeze, the number that `loom status` prints.
- Does the input of the new run hold the trimmed name? No. The input keeps the question as typed. The comparison, the run start record and the frozen file use the name with the spaces at its ends removed.
- What form has the frozen file on disk? JSON with a two-space indent, fields in a fixed order, sorted object keys and a final line break. The same content gives the same digest.
- What does the status line look like? `snapshot  <workflow>, digest <digest>: <artifact folder>/<digest>`.
- Do all three refusals name the question? Yes, by A2. Two of the scenarios say only that the command fails.
- Which is checked first, a bad `--slot` or an unknown workflow? The slot, because the freeze needs the bound slots.
- How is the read consistent? Runs, feedback and revisions are read in one transaction. The check for a known workflow is the same read as the selection.
- Is an empty list `[]` or `null`? `[]`. A run that bound no slot gets `{}` for `revisions`.
- Is the media type of a revision in the file? No. A5 names five fields.

S4
- What is the new parameter of `Runner.Launch`? `snapshotFolder string`, after the bundle. The empty string means no folder.
- How does the stand-in know a folder, and where does the copy go? Any flag whose value is a directory. The copy is `<module>/folder-<function>/<argument>/`, and each call removes the copy of the call before it.
- How do the tests get two launches of one step? A stand-in workflow whose gate answer `revise` jumps back to the step.
- What does "the body unchanged" mean? The JSON text of `body` in the journal file equals the text in the store, character for character. The kernel writes `attrs` and `body` as raw text.
- How strict is a journal line? Exactly the six fields of A7 and no other.
- May the folder hold links? No. Each artifact is copied as a new file. Folders have the mode `0700` and files `0600`.
- Where is the folder made and removed? `Kernel.Tick` makes a temporary folder for a step that names an argument, before the step start record, and removes it when the tick returns. The Dagger runner still makes its own temporary folder for the bundle.
- What does a launch do when the folder cannot be built? It is a kernel error that stops `loom serve`, as for a bundle that cannot be built. The run stays ready, and no launch is counted.
- What about a `target.artifact` with no `sha256:` prefix, or a bad name in the frozen file? Each is an error. No file is written outside the folder.
- Where does the flag go in the call? Right after `--bundle <file>`, before the secrets, with an absolute path.

S5
- Where is the output of the step read? From `loom status <run>`, which prints the output of the last step that ended.
- What form has the output of `read_snapshot`? Exactly `{"workflow": "<name>", "feedback": ["<id>", ...]}`, in the order of the frozen file. The spec gives no field names.
- How does the stand-in of the integration tests know which step goes to the real module? A file `<function>.module` in the folder of the toy workflow, which holds the folder of the real module.
- Does `read_snapshot` read the bundle? No. It takes the argument because the kernel hands every step the bundle.
- What does `read_snapshot` do with a frozen file that lacks a field? It raises, and the launch fails.
- Which lines of the research note fall under task 5.5 beyond the table? Two more: the line "What a step can read", which is marked as the owner's, gets one sentence on the snapshot folder, and "Noted for later" names `add-snapshots` and ADR 0013.
- Where do the README sections go? After "Slots", as "The prompt of a run" and "Snapshots".

## Bugs, fix slices and leads

- No writer fixed a bug. No fix slice was added.
- Bug left, lead (S1): a secret key and a snapshot argument can give the same flag. A step with `"secrets":{"search-key":"X"}` and `"snapshot":"search_key"` passes `ParseTopology`, and the runner writes both as `--search-key`. The spec asks for an exact match with a name in `secrets`, and the code does that. Secret keys have no name rule today, so two secrets `a-b` and `a_b` collide the same way before this change.
- Bug left, lead (S2): a question that is not valid UTF-8 is changed without notice. `loom start <module> "$(printf 'a\xffb')"` stores the question with a replacement character. The code is from before the change.
- Bug left, lead (S4): a relative `TMPDIR` breaks every launch. With `TMPDIR=reltmp`, the Dagger runner passes a relative bundle path to a subprocess that runs in another folder, and the run ends abandoned. The code is from before the change. The snapshot folder path is absolute.
- Lead: the S4 tests commit b461cd5 changes the signature of `Runner.Launch` in three production files (`internal/kernel/runner.go`, `dagger.go`, `loop.go`) as wiring with no behaviour. The fake runner and nine callers of `Launch` are test files, which the code writer cannot change, so the signature had to change in the tests commit.
- Lead: a broken snapshot folder stops `loom serve` for every ready run until the local state is repaired. A bundle whose slot file is missing does the same today.
- Lead: the frozen file holds the status only of the runs of the named workflow. A revision that a run of another workflow wrote names a maker whose status is not in the file. The design says that a reader tells a draft by the maker and the status of that run.
- Lead: the input of a run with a snapshot keeps the question as typed, with its spaces. A step that reads `input.question` as the workflow name has to trim it, or read `workflow` from the frozen file.
- Lead: A8 says that the folder is removed after the launch, and that an underscore of the argument is written as a hyphen. No scenario states either, so no committed test covers them. The S4 code writer checked both by hand.
- Lead: the scenario "That function SHALL call no model" has no test. It holds by reading `read_snapshot`.
- Lead: the spec leaves these cases open, and no test covers them: a `snapshot` of a wrong JSON type, two faults in one topology, the form `--prompt=<text>`, and a `--prompt` with no value.

## Disputed tests

- None.

## Guard tests

- S1 `TestParseTopologyAcceptsNoSnapshotBlock`: "A workflow with no snapshot block starts as before".
- S2 `TestPromptRunWithNoFlagHasNoPrompt`: "A run with no flag has no prompt".
- S3 `TestSnapshotWorkflowWithNoSnapshotTakesAnyQuestion`: "A workflow with no snapshot takes any question".
- S3 `TestSnapshotRunWithNoSnapshotPrintsNoSnapshotLine`: "A run with no snapshot prints no snapshot line".
- S4 `TestSnapshotFolderStepWithNoArgumentGetsTheBundleOnly`: "A step with no snapshot argument gets the bundle only".

Each guard test failed on its break check and passed again after the restore.

## Base failures, checkout failures and changed forms

- No base failure and no checkout failure. The test command and the check command passed on the branch before the first writer started.
- The new worktree had no `tools/openspec/node_modules`, and the session started at the workspace root, so the SessionStart hook did not put the pinned OpenSpec on the PATH. The session ran `npm ci --prefix tools/openspec` once, before any check, and ran each command with `tools/openspec/node_modules/.bin` first on the PATH. The commands themselves ran as written.

## Failed checks

- None. No red check, test-lock check, full test command or check command failed, in any slice.

## Stops

- None. The build ran from S1 to S5 in one run.

Project rules: `## Commit rules`, `## Release rules`, `## Text rules` of `AGENTS.md`, with the scopes of `docs/commits.md`.

Check command: `sh scripts/check.sh`, passed before every code commit, with the pinned OpenSpec first on the PATH.

### Answers

None.

## Fix round

The first verify run of the change gave two findings, on 2026-11-29. `Base: main`. This round answers them. A second verify pass follows it.

### Findings

- F1, unasked work: `loom start` refused a `--prompt` whose text is not valid UTF-8, and no requirement, scenario or task asked for it. It cited check 2 of `openspec/verify.md`, and OpenSpec's comparison gave it as a warning. Route: Owner, then Test first. The owner kept the refusal. The delta spec of `start-prompt` now asks for it, with the scenario "A prompt that is not valid UTF-8 is refused". Assumption A10 of the design gives the reason, and the ledger holds the answer as `q10`, which replaces `c13`. One guard test covers the scenario. The code of the refusal did not change. The README and the Done when line of S2 now name the refusal. Outcome: closed.
- F2, past commits: the bodies of three code commits restate the diff and give no reason. It cited the point Body of `## Commit rules` in `AGENTS.md`. Route: Past commit, one question for each commit. The owner kept each commit as it is. The flow never amends, and the squash merge drops these bodies. Outcome: closed, with one record line for each commit under Answers.

### Questions put to the owner

- Does the refusal of a `--prompt` that is not valid UTF-8 stay? Answer: keep it, and write it into the spec (2026-11-29T09:14Z).
- Does the commit `bdb1644 feat(cli): take a prompt at the start of a run` stay as it is? Answer: keep it.
- Does the commit `3361482 feat(kernel): freeze a snapshot when a run is created` stay as it is? Answer: keep it.
- Does the commit `cf62042 feat(stub): read a snapshot folder on a real Dagger call` stay as it is? Answer: keep it.

### Commits of the round

- bac5d8b test(cli): cover the refusal of a prompt that is not valid UTF-8. A tests commit with the trailer `Tests-For: verify`. It also carries the edits of the delta spec, of the design and of the ledger.
- ea4ebf4 docs(cli): name the refusal of a prompt that is not valid UTF-8. It holds the README line and the Done when line of S2.

### Guard test

- `TestPromptThatIsNotValidUTF8IsRefused`: "A prompt that is not valid UTF-8 is refused". It has three cases: a byte that UTF-8 never holds, a first byte with no byte to follow it, and a following byte with no first byte. On its break check, with the UTF-8 case of `promptFlag.check()` switched off, each case failed because the command succeeded. It passed again after the restore.

### Assumptions of the writers

Test writer
- Which words does the refusal use? The error holds `--prompt` and `UTF-8`. The spec says only that the error names the flag.
- Does the place of the bad byte matter? No. The cases put it at the end and at the start of the text.
- How is "creates no run" checked? As in the other refusals of the flag: the store holds no run after the command.

Code writer
- Does the comment of `promptFlag.check()` need the words `UTF-8`? No. It already names the refusal as a text that the input of the run cannot hold unchanged.
- Does the README line give the reason for the refusal? No. The line lists the refusals, and A10 holds the reason.
- Is the README sentence "It does not read it" wrong now? No. It follows the words of the spec.

### Points that the spec leaves open

- The spec fixes no wording of the error beyond the name of the flag.
- No scenario covers a valid prompt with characters outside ASCII.
- The spec fixes no order of the errors when a flag breaks two rules.

### Stale text that stays

- The S2 line of "Assumptions of the writers" above ends with "No scenario names this refusal." That was true at the build. A scenario names it since this round.

### Leads

The ten leads of the build stand. The first verify run added these:

- Several refusal branches of the snapshot folder have no test: `internal/kernel/snapshot.go`, lines 341 to 375 and line 291.
- `GLOSSARY.md` does not hold "frozen file" or "snapshot folder", which the README and the spec use.
- The name `Snapshot` stands for three things in `internal/kernel`: `Step.Snapshot`, the type `Snapshot` and `Run.Snapshot`.
- Possible duplicated code: `checkArgumentName` and `checkName` in `internal/kernel/topology.go`, and `FrozenSnapshot` and `FilledSlots`.
- A `--prompt` of only tabs or line breaks is refused, and the spec says "only spaces".
- The parameter `snapshotFolder` travels with the bundle through `Runner.Launch` and its callers. That is a possible data clump.
- `frozenFeedback` reads more of the feedback store's data than of its own. That is possible feature envy.
- `cmd/loom/feedback.go` writes the literal `"sha256:"` in two places, and the kernel has the constant `digestPrefix`.
- The tests of the snapshot folder repeat the setup of the module folder.

Project rules: `## Commit rules`, `## Release rules`, `## Text rules` of `AGENTS.md`, with the scopes of `docs/commits.md`.

Check command: `sh scripts/check.sh`, passed before the commit ea4ebf4, with the pinned OpenSpec first on the PATH. It did not run before bac5d8b, which is a tests commit.

### Answers

- Answer: past | bdb1644f58c46149cc6f528898fc72bd3fd0c791 | keep | the body restates the diff and gives no reason | 2026-11-29T09:27Z
- Answer: past | 3361482522056b8e8f4c5fe612962d69864aa684 | keep | the body restates the diff and gives no reason | 2026-11-29T09:31Z
- Answer: past | cf62042262db98368420109b5c10d55f3d04e693 | keep | the body restates the diff and gives no reason | 2026-11-29T12:52Z
