# loom-engine

The Loom kernel, its workflow folders, and its Dagger modules. Start with `docs/README.md`.

## Build and run

```
go build -o loom ./cmd/loom
./loom check stub                           # validates workflows/stub/workflow.json
./loom start stub "Why is the sky blue?"    # prints the run's id
./loom serve --drain                        # runs until nothing is ready
./loom status <run>                         # shows the plan and the gate's answers
./loom answer <run> approve
./loom serve --drain
./loom status <run>                         # shows where the report is
```

The store and the artifacts are in `.loom/` (`LOOM_HOME`). `workflows/stub/` is the workflow manifest with canned steps split across three standalone Dagger modules (`scope`, `research`, `write`). It calls no model. The helper modules of the tests are in `test/modules/`: `stub-page`, `read-snapshot` and `probe`.

`workflows/deep-research` is the real workflow: its manifest `workflow.json` and three step modules `scope`, `research` and `write` under `modules/`. It is started with `./loom start workflows/deep-research "<question>"`. All three steps call a model, and `research` also needs the search key `BRAVE_API_KEY`.

## Workflow manifests

A workflow is a folder containing `workflow.json` and optional local step modules (ADR 0018, ADR 0019). `loom check <workflow>` and `loom start <workflow>` resolve `<workflow>` as a folder path or as a short name under `LOOM_WORKFLOWS` (default `workflows`).

- `workflow.json` declares `"schema": "loom.workflow/v1"`, `"name"`, `"entry"`, and a `"steps"` map. Each step maps outcomes or gate answers in `"on"` to another step id, `"deliver"`, or `"abandon"`.
- The kernel validates every manifest in-process against the embedded CUE schema (`internal/kernel/schema/workflow.cue`), then checks the graph (`entry` exists, all targets exist, all steps are reachable from `entry`, and every cycle has a step with `max_visits > 0`).
- Each `agent` step names `"module"` (a local path relative to the workflow folder containing `dagger-module.toml`, or a pinned remote Git reference with `@ref`) and runs the fixed entry function `run`. An optional `"config"` JSON object on a step passes unchanged into `bundle.config`.
- `loom check <workflow>` runs schema, graph, and module reference checks with no store write and no Dagger call. `sh scripts/check.sh` runs it over every folder under `workflows/`.
- `loom start` pins every referenced module upfront, stores the combined digest in `module_digest`, and records per-step resolved refs and digests in `loom.run.start`. `loom serve` passes `--allow-llm` only for remote Git `agent` modules, never for local modules or `annotate` pages.

## The shared package of the roles

`modules/role` holds the code that every role shares (ADR 0015). It is a plain Python package, `loom_role`, and no Dagger module, so `dagger.toml` does not list it. `chat.py` runs one conversation with a model on the Dagger engine. `role.py` checks a reply, sends a failed check back to the model once and builds the envelope of a step. `lessons.py` reads the lesson texts of the slot `recall` and builds the part of a prompt that holds them. `role.py` and `lessons.py` import nothing of the Dagger SDK, so their tests in `modules/role/tests` run with no engine. A module names the package in its own `pyproject.toml`: `loom-role` in its dependencies, and `loom-role = { path = "../../../../modules/role" }` under `[tool.uv.sources]`. No module holds a copy of this code.

## The choice workflow

`workflows/choice` holds the workflow `choice`: its manifest `workflow.json` and its step module `modules/decide`. It is no longer the test bed of recall: the recall test of milestone 2 runs on the CVE workflow (`docs/milestones/2-feedback/recall-test.md`), and no test uses the choice workflow or its script. A run gets one design question with two to four lettered options, as one JSON object: `{"question": "...", "options": {"a": "...", "b": "..."}}`. Its one step, `decide`, offers the model one tool, `answer(choice, reason)`, and the model answers with one call of it. So the answer has a JSON Schema, the schema of the tool. Code checks the answer, and a failed reply goes back to the model once. A first answer that passes costs one model call. The step returns `answer.json` with a letter and a reason. The workflow has no gate and no web search. The workflow declares the letter as the field `choice` that a person corrects, and it reads lessons through the slot `recall`. Its tests are in `workflows/choice/modules/decide/tests`.

`eval/choice/questions.json` is the question set: the letters that the owner gave in the question ledgers of the changes, with the owner's words where a ledger has them. The script `eval/choice.py` has two commands:

- `python3 eval/choice.py run <label>` makes a pass: one run for each question, one after the other, in the store `.loom/choice`. `--slot recall=<name>` starts every run with that flag, so every run binds the slot `recall`. `--only <id> ...` runs only the named questions. It prints how many letters match the owner's. Each run calls a model, so a pass needs the owner's word.
- `python3 eval/choice.py records <label>` stores the feedback records of a pass, with one `loom feedback import` for each run. It stores the records of a run once, so a second call stores only the records that are new. A match gets an accept. A miss gets a correction with the owner's letter and words. It lists each miss on a question with no words of the owner.

## The CVE workflow

`workflows/cve` holds the workflow `cve-severity`: its manifest `workflow.json` and its step module `modules/rate` (`docs/milestones/2-feedback/recall-test.md`). A run gets one CVE as one JSON object: `{"id": "...", "title": "...", "text": "..."}`. The role reads no other field of the object. Its one step, `rate`, gives the CVE a severity on the four-point scale of Red Hat: `low`, `moderate`, `important` or `critical`. The step offers the model one tool, `answer(severity, reason)`, and the model answers with one call of it. Code checks the answer. It takes a severity in any letter case and stores it in lowercase. A failed reply goes back to the model once, and a second failure ends the step as `invalid`. A first answer that passes costs one model call. The model is `claude-sonnet-5-5` at the effort `high`. The step returns `rating.json` with one item, the severity and a reason. The workflow has no gate and no web search. The workflow declares the severity as the field `severity` that a person corrects, and it reads lessons through the slot `recall`. Its tests are in `workflows/cve/modules/rate/tests`.

The cases of the CVE recall test are in two frozen case files. `eval/cve/teach.json` holds 100 teaching cases of the first half of 2026. `eval/cve/test-1.json` holds 500 test cases of July to October 2026. They come from the Red Hat security data, under CC BY 4.0, and `eval/cve/README.md` gives the attribution. A case holds the id of the CVE, its title, its text, the severity of Red Hat, its public date and its component. A teaching case also holds the statement of Red Hat. A file holds at most two cases of one component, and the test file holds no component of a teaching case. The script `eval/cve.py` has five commands:

- `python3 eval/cve.py freeze` downloads the Red Hat security data and writes the two case files. It runs once: it stops before any download when one of the files exists. It calls no model.
- `python3 eval/cve.py run <label> --set teach` makes a pass over a set: one run for each case, one after the other, in the store `.loom/cve`. `--set test-1` takes the test file. `--slot recall=<name>` starts every run with that flag. `--only <id> ...` runs only the named cases. A call with the label of a pass that exists goes on with that pass. It runs only the cases with no run. It prints how many severities match Red Hat, how many runs gave no answer, and how many rated lower and higher. Each run calls a model, so a pass needs the owner's word.
- `python3 eval/cve.py records <label>` stores the feedback records of a pass over the set `teach`, with one `loom feedback import` for each run. A match gets an accept. A miss gets a correction with the severity of Red Hat and the statement of the case. A run with no answer gets no record. It refuses a pass over a test set. It stores the records of a run once, so a second call stores only the records that are new.
- `python3 eval/cve.py corrected <first> <without> <with>` counts the first half of the done-when of milestone 2. It takes three passes over the set `teach`: the first pass, a later pass with no recall and a later pass with recall. A corrected case is a case whose run in the first pass gave another severity than Red Hat. It prints the number of corrected cases and how many of them each later pass matches. The half holds when the pass with recall matches more of them. It calls no model.
- `python3 eval/cve.py verdict <without> <with>` counts the pass mark on two passes over one test set: the first with no slot, the second with the slot of recall. A case differs when exactly one pass gives the Red Hat severity. Recall wins a differing case when the pass with recall is the one that matches. It prints the matches of each pass, the wins, the losses, the wins that are needed and whether the mark is met. The mark is met when two equal passes would reach those wins at most 11 times in 1,024, the chance of 9 wins of 10. With fewer than 7 differing cases it is not met. It calls no model.

Both counts take a run with no answer as no match. Both refuse a pass over the wrong set, a pass with the wrong slot, and a pass with no result for a case of its set. `eval/cve/README.md` gives the steps of the experiment with their commands.

## The tender workflow

`workflows/tender` holds the workflow `tender-sort`: its manifest `workflow.json` and its step module `modules/sort` (`docs/milestones/2-feedback/policy-test.md`). A run gets one public procurement notice as one JSON object: `{"id": "...", "title": "...", "text": "...", "fields": {...}}`. Each value of `fields` is a text, a number or null. The role reads no other key of the object. Its prompt shows a field with no value as `none`. Its one step, `sort`, puts the notice into one of four bins: `alder`, `birch`, `cedar` or `maple`. The names of the bins say nothing about the notices. A fixed rule decides the bin, and the agent knows the rule only through its lessons. The step offers the model one tool, `answer(bin, reason)`, and the model answers with one call of it. Code checks the answer. It takes a bin in any letter case and stores it in lowercase. A failed reply goes back to the model once, with what is wrong and the names of the four bins. A second failure ends the step as `invalid`. A first answer that passes costs one model call. The model is `claude-haiku-5-5` at the effort `high`. The step returns `bin.json` with one item, the bin and a reason. The workflow has no gate and no web search. The workflow declares the bin as the field `bin` that a person corrects, and it reads lessons through the slot `recall`. Its tests are in `workflows/tender/modules/sort/tests`.

The notices of the policy test are in one frozen file, `eval/policy/notices.json`. It holds 1,400 calls for tenders in English that TED published from 2026-07-01 to 2026-11-30. A notice holds its id, the date of its publication, its title, its text and ten fields. `eval/policy/README.md` gives the source, the reuse notice and the fixed rates of the currencies. The notices 1 to 900 are six teaching batches of 150, and the notices 901 to 1,400 are the final batch. A policy file, `eval/policy/small.json` or `eval/policy/large.json`, holds a list of clauses in a fixed order. The first clause whose conditions all hold for a notice decides its right bin. The script `eval/policy.py` has eight commands:

- `python3 eval/policy.py freeze` downloads the notices from the search API of TED and writes the notices file. It runs once: it stops before any request when the file exists. It calls no model.
- `python3 eval/policy.py check <policy>` prints the notices that each clause decides, the notices that each bin gets and the size limit of the lessons. It refuses a policy or a notices file that it cannot use, a clause that decides fewer than 4% of the notices, and a bin with fewer than 15% or more than 35%. It calls no model.
- `python3 eval/policy.py round <policy> <n>` sorts teaching batch n: one run for each notice, one after the other, in the store `.loom/policy/<policy>/rounds`. Round 1 runs with no slot. A later round runs with `--slot recall=lessons` when an earlier round closed as approved, and with no slot when none did. It refuses a round whose earlier round is not closed. A second call runs only the notices with no run. It prints how many bins are right. Each run calls a model, so a round needs the owner's word.
- `python3 eval/policy.py correct <policy> <n>` stores the feedback records of a complete round, with one `loom feedback import` for each run. A right bin gets an accept. A wrong bin gets a correction with the right bin and the text of the clause that decides the notice. A run with no answer gets no record. It refuses the final batch. It calls no model.
- `python3 eval/policy.py distill <policy> <n>` starts the distiller run of a round and answers its gate by the size limit: `approve` at or under it, `revise` over it. An approve closes the round. A third draft over the limit closes it with the earlier lessons. A round with no correction is closed with no distiller run. The distiller run calls a model, so it needs the owner's word.
- `python3 eval/policy.py final <policy> base` sorts the final batch with no slot, in the store `.loom/policy/<policy>/base`. `final <policy> recall` sorts it with the last lessons, in the store of the rounds, once round 6 is closed. A second call runs only the notices with no run. Each run calls a model, so a pass needs the owner's word.
- `python3 eval/policy.py probes <policy> <kind>` builds up to five probes for each condition of each clause: a notice of the final batch and its twin, a copy in which only the field of the condition differs. It sorts the twins in the store and with the slot of the pass `final <policy> <kind>`, once that pass is complete. Each run calls a model, so it needs the owner's word.
- `python3 eval/policy.py report <policy> --json <file>` prints the curve of the right bins over the six rounds and the final pass with lessons, the right bins of both final passes, the wins and the losses, a line for each clause and a line for each round. `--json <file>` also writes the numbers to the file. It refuses a round that is not closed and a pass that is not complete. It calls no model.

All counts take a run with no answer as no match. A run of `round`, `final` or `probes` that did not end after `loom serve --drain` stops the command with an error that names the run and its status. The report states no pass mark. `eval/policy/README.md` gives the steps of a look with their commands.

## Feedback

A person can leave feedback on a run. Loom stores each record with the run (ADR 0008).

- `loom feedback comment <run> <artifact> "<text>"` stores a comment.
- `loom feedback rate <run> <artifact> <rating> <value>` stores a rating.
- `loom feedback correct <run> <artifact> "<new value>"` stores a correction.
- `loom feedback accept <run> <artifact>` stores an accept.
- `loom feedback list <run>` lists the records of a run.
- `loom feedback import <run> <file>` stores a file of records. Loom stores all of them or none.
- `loom feedback fields <run>` lists the scopes, ratings and correctable fields that the workflow declares.
- `loom answer <run> <answer> --feedback <file>` saves a gate answer and the records of the file together.

## Artifacts and revisions

An artifact has a name that is unique in the project, and a list of revisions (ADR 0011). A revision never changes. It records its content, who made it, when, and why. The list only grows.

- A run's own artifact is named `<run>/<name>`, such as `<run>/plan.md`. Each artifact that a step returns adds the next revision of it, also when the content is the same. Inside its run, the short name still finds the newest delivery.
- A project artifact is shared across runs. Its name holds lowercase letters, digits and hyphens, starts with a letter or a digit, and has at most 64 characters.
- Each artifact in the envelope of a step has a field `why`, a text that says why this revision was written. An artifact with no `why`, or with an empty one, makes the envelope invalid, and the launch fails.

A person reads and edits revisions with `loom artifact`:

- `loom artifact show <name>[@<revision>]` prints the content of a revision, the newest by default. It takes a project artifact and a run's own artifact.
- `loom artifact list <name>` lists the revisions of an artifact, oldest first, each with its number, maker, time, why and digest.
- `loom artifact list` with no name lists the project artifacts, each with the number of its newest revision.
- `loom artifact edit <name> -m "<why>"` opens the newest revision that counts of a project artifact in `EDITOR`. A changed file that is not empty becomes the next revision, made by `person`, with the given why. A new name starts with an empty file. The command refuses a run's own artifact: a run writes its own artifacts.

## Slots

A workflow declares its slots in the `slots` block of its topology. Each slot has a description, and a slot that a step writes through is marked with `write`. A run binds a slot to a project artifact when it starts:

```
./loom artifact edit team-lessons -m "The first lessons."
./loom start workflows/deep-research "<question>" --slot recall=team-lessons
./loom status <run>                         # names the slot, the revision and its digest
```

- `--slot <slot>=<name>` binds the newest revision that counts. A revision counts when a person made it, or when the run that wrote it is delivered. `--slot <slot>=<name>@<revision>` binds that revision, whoever made it.
- The run keeps that revision to its end. Every step receives its content in the field `slots` of the bundle, also when a newer revision is added meanwhile.
- Loom refuses a slot that the workflow does not declare, a slot named twice, a run's own artifact, and a name or a revision that does not exist. A slot with `write` also takes a name with no revision yet.
- A step writes the next revision of the bound project artifact when an artifact in its envelope names the slot in its field `slot`.

The stub and the research workflow declare the slot `recall`, without `write`. Its content is a JSON object with a list `lessons`. Each role of the research workflow puts the `text` of each lesson into its prompt. The stub makes no use of the content.

## The prompt of a run

`loom start` takes the flag `--prompt "<text>"`, before or after the question. It adds a text of the person to the input of the run, beside the question:

```
./loom start workflows/deep-research "<question>" --prompt "Use primary sources where they exist."
```

- The input of the run is then `{"question": "<question>", "prompt": "<text>"}`. Every step receives the input in its bundle. With no flag, the input has no field `prompt`.
- Loom stores and passes the text unchanged. It does not read it.
- Loom refuses an empty text, a text that holds only spaces, a text that is not valid UTF-8, and a second `--prompt`. It then creates no run.
- The flag works for every workflow. The roles of the stub and of the research workflow do not read the text yet.

## Snapshots

A workflow that learns from feedback never reads the feedback table (ADR 0008). It reads a snapshot (`docs/snapshots.md`). A snapshot is a frozen copy of the feedback and the run records of one workflow. Loom makes it when the run starts, and the run records what was frozen.

`docs/snapshots.md` says why Loom has snapshots and how they work, stage by stage. This section holds the commands and the fields.

A workflow declares in its topology that it reads a snapshot:

```
{
  "schema": "loom.workflow/v1",
  "name": "read-records",
  "entry": "read",
  "snapshot": {"description": "The feedback on the runs of one workflow."},
  "steps": {
    "read": {
      "kind": "agent",
      "module": "./modules/read",
      "snapshot": "records",
      "on": {"done": "deliver"}
    }
  }
}
```

- The `snapshot` block has one field, `description`. It is a text that is not empty.
- A step that reads the snapshot names, in its field `snapshot`, the argument of its function that takes the snapshot folder. Only an agent step names one.
- The name of the argument holds lowercase letters, digits and underscores, starts with a letter, and has at most 64 characters. It is not `bundle`, and it is not a name in the `secrets` of the same step.
- Loom refuses a step that names an argument in a topology with no `snapshot` block. A block that no step reads is allowed.

The question of a run of such a workflow is the name of the workflow to learn from:

```
./loom start <workflow> "deep-research" --prompt "Look at the comments on sources first."
./loom status <run>                         # names the workflow, the digest and the frozen file
```

- The name is the `name` of a workflow manifest. `loom status` prints it in its WORKFLOW column.
- Loom removes the spaces at the ends of the question. At least one run in the store has to have that name. Loom refuses any other question, names it, and creates no run.
- The input of the run keeps the question as typed. The frozen file and the run start record hold the name with the spaces at its ends removed.
- A workflow can learn from its own runs. The run that is created is not in its own snapshot.
- Two workflow folders with the same `name` count as one workflow. `workflows/stub` and `workflows/deep-research` are both named `deep-research`.
- The text of `--prompt` is never read as a name.
- For a workflow with no `snapshot` block, the question stays free text.

When the run is created, Loom writes one file, the frozen file, and stores it under its digest in the artifact folder. The frozen file never changes. A feedback record that a person adds later is not in it. The run start record names the workflow and the digest, in the field `snapshot` of its attributes. `loom status <run>` prints one line for them:

```
snapshot  <workflow>, digest <digest>: <artifact folder>/<digest>
```

The frozen file is one JSON object with four fields:

- `workflow` is the name of the workflow to learn from.
- `runs` lists every run of that workflow, in any status, in the order of creation. Each entry holds `id`, `status`, `module_digest`, `input`, `created`, `slots` and `journal_end`. `slots` is an object by slot name. For each slot that the run bound, it holds the `artifact`, the `revision` and the `digest`. `journal_end` is the number of the last journal record of that run when the snapshot was frozen.
- `feedback` lists the feedback records of those runs, in the order of the store. Each entry is the record in the JSON format of a feedback record, with its `id`, its `time`, and the `run` and the `step` that it belongs to. A record on an artifact names it in `target.artifact` as `sha256:<digest>`. A record on a gate names the run and the gate in its target. A record that Loom marked as failed keeps its mark.
- `revisions` is an object by the name of each project artifact that the new run bound to a slot. Each value lists every revision of that project artifact, whoever made it. Each entry holds `revision`, `digest`, `maker`, `time` and `why`. `maker` is `person` or `<run>/<step>`. A slot with `write` that is bound to a new name gives that name with an empty list. A run that bound no slot gets an empty object.

The frozen file holds no time of its own. So two runs that freeze the same content name the same digest, and the artifact folder holds the frozen file once.

A step that names a snapshot argument receives the snapshot as a folder, beside the bundle:

```
snapshot.json             the frozen file
journals/<run id>.jsonl   the journal of one listed run
artifacts/<digest>        the content of one artifact
```

- `journals` holds one file for each listed run. Each line is one JSON object with `seq`, `time`, `event`, `step`, `attrs` and `body`. The lines are in the order of the journal, and they end at the record that `journal_end` names.
- `artifacts` holds one file for each artifact that a listed feedback record points at, and one for each listed revision. `<digest>` is the name of that file in the artifact folder, with no `sha256:` before it. An artifact that no listed record and no listed revision points at is not in the folder, also when a listed journal names it.
- Loom writes the folder again for each launch of such a step, and removes it after the launch. It builds the folder from the run start record, so every launch of a run gets the same content.
- Loom passes the folder as `--<argument> <absolute folder>`, with each underscore of the argument written as a hyphen. The function takes an argument of the Dagger type `Directory`.
- A step that names no snapshot argument gets the bundle only.
- Loom reads no journal body and no artifact content. It passes them unchanged.

The stub's own topology has no `snapshot` block. `test/modules/read-snapshot` has the function `run`, which takes the bundle and the folder as `records`. It reads `snapshot.json` and returns the name of the workflow and the ids of the feedback records. It calls no model. No step of the stub's own topology names it. An integration test calls it through a toy topology.

`modules/snapshot` holds the tools through which a model reads a snapshot folder (the spec `snapshot-tools`). Its object `Snapshot` holds one field, `folder`, of the type `Directory`. The tools know no workflow and no journal format, so they read any folder the same way. They have three functions:

- `files(start)` lists the files of the folder and of its sub-folders, sorted by path. Each line gives the size of one file in bytes and its path from the top of the folder. The result says how many files the folder holds.
- `read(path, start)` returns the text of one file from the character `start` on. The first lines name the path, which characters the result holds and how many characters the file has. A path that is no file of the folder, or that leaves the folder, gives a text that says that the folder holds no such file.
- `search(text, path, start)` finds a plain text, with no pattern language and no regard to case. Each line gives one place: the path, the position in characters and up to 80 characters on each side, on one line. `read` takes the position as its start. `path` names one file, or a folder whose files are searched. An empty text gives a text that says that a search needs a text.

The limits of one call: `files` lists at most 300 files, `read` returns at most 20,000 characters and 40,000 bytes, and `search` gives at most 50 places. A result that stops at a limit names the start of the next call. Each result stays under 48,000 bytes, because Dagger cuts a longer tool result. No function fails on a wrong path or an empty text. The functions are plain Python in `folder.py`, which imports nothing of Dagger, so their tests in `modules/snapshot/tests` run with no engine.

## The recall workflow

`workflows/recall` holds the workflow `recall` (ADR 0012): its manifest `workflow.json` and its step module `modules/distill`. A run distills the feedback on the runs of one workflow into lessons, which the roles of that workflow read through their slot `recall`. A person starts a run on command:

```
./loom start recall <workflow> --slot recall=<project artifact> --prompt "<text>"
```

- The question names the workflow to learn from, as for any workflow that reads a snapshot. The module names no workflow of its own choice.
- `--slot recall=<project artifact>` binds the earlier lessons. A name with no revision yet starts with no lesson. `--prompt` is optional: its words go into the prompt of the distiller.
- The step `distill` reads the snapshot folder and the earlier lessons. Its model, Opus 5.5 at the effort `high`, reads the folder with the three tools of `modules/snapshot`. It has at most 40 model calls.
- The model gives its reply with six reply tools, which are functions of the recall module: `keep`, `change`, `drop`, `newLesson`, `link` and `setAside`. One call gives one entry of the reply, so each entry has a JSON Schema. A call changes nothing. The step reads the calls from the conversation. The model gets these nine tools and no other.
- Code checks the reply whole. A failed reply goes back to the model once. Then only the calls after the second request count. A second failure ends the step as `invalid`.
- The step returns `lessons.json` through the slot `recall`, as the next revision of the project artifact, and `review.md`, the review text. Code writes the why of each.
- The run then waits at the gate `review`. A person answers `approve` or `revise`, on the command line or on the Plannotator page that shows `review.md`. `approve` delivers the run, and its revision counts for later runs. `revise` runs `distill` again with the comment, from the same earlier lessons. A run writes at most three drafts.

The recall artifact is one JSON object with three lists:

- `lessons`: each lesson has an `id` of the form `lesson-<n>`, `observed`, `why`, `scope`, `records`, `text` and `expects`. A role of the workflow reads only the `text`. Code gives each new lesson an id that no revision used.
- `links`: each entry links a `record` to a `lesson`.
- `set_aside`: each entry names a `record` and the `reason` why it fits no lesson.

A new record is a comment or a correction of the frozen file that no lesson, no link and no entry of `set_aside` names. The reply gives one of three decisions for each earlier lesson: `keep`, `change` with a reason, or `drop` with a reason. It puts each new record in one of three ways: in a new lesson, in a link to an earlier lesson, or in `set_aside` with a reason. The records of a dropped lesson are set aside with the reason of the drop.

The count of a lesson is two numbers: of the reviewed runs that had the lesson, in how many a linked record still came. Code computes it from the frozen file each time, and no file stores it. The prompt and the review text show it.

A run ends as `invalid` before any model call when it bound no slot, when the earlier lessons are not a recall artifact that the step can read, or when no comment and no correction is new. Such a run is abandoned. `loom status <run>` shows the error.

## Methods and pages

A workflow lists the methods through which a person answers a gate or gives feedback on an artifact (ADR 0009). The method `command` is the command line. A method of the kind `annotate` is a page in the browser, served by a module function. `loom status <run>` prints the methods of the gate at which the run waits. `loom feedback fields <run>` prints the methods of each artifact. A gate or an artifact with no list takes the command line only. Loom refuses a method that the list does not name.

The stub and the research workflow list both methods for the gate `plan` and for `report.md`. Their plan step delivers the plan as the artifact `plan.md`. The page is Plannotator, in `modules/plannotator` (ADR 0010).

- `loom open <run>` opens the page of the gate at which the run waits. It prints the page's address. It saves the answer and the comments that the page hands in.
- `loom review <run> <artifact>` opens the page of an artifact of a run. It stores the comments that the page hands in. An approve also stores an accept. It changes nothing in the run.
- Both commands run until the page hands in its result, and then they stop the page. Ctrl-C stops the page and saves nothing.
- A comment whose quote Loom does not find in the artifact is stored and marked as failed. The command prints it, with the `loom review` command that shows it again on the page.

The page listens on a random port on every network interface, not only on the loopback address. Dagger cannot limit a forwarded port. While a page is open, a person on the same network who finds the port can read the artifact and answer in your place. Open a page only on a trusted network.

## Model calls

`loom serve` runs a proxy between the Dagger engine and the Anthropic API (ADR 0007). It takes Dagger's own tools out of every model call, except the ones a step's topology names in `builtin_tools`.

- The model key is `ANTHROPIC_API_KEY` in the environment of `loom serve`. A `.env` file is not read.
- The proxy listens on the Docker bridge address. `LOOM_PROXY_ADDR` sets another address that the engine can reach.
- `ANTHROPIC_BASE_URL` in the environment of `loom serve` is where the proxy sends the calls. The default is the Anthropic API.
- The `research` step searches with Brave Search. Its key is `BRAVE_API_KEY` in the environment of `loom serve`.

## Tests

| Level | Command | Needs |
|---|---|---|
| Unit | `go test ./...` | Go |
| Unit, Python | `python3 -m unittest discover -s modules/tools/tests`, the same for `workflows/deep-research/modules/scope/tests`, `workflows/deep-research/modules/research/tests`, `workflows/deep-research/modules/write/tests`, `modules/plannotator/tests`, `workflows/choice/modules/decide/tests`, `workflows/cve/modules/rate/tests`, `workflows/tender/modules/sort/tests`, `modules/role/tests`, `modules/snapshot/tests` and `workflows/recall/modules/distill/tests`, and the `test_*.py` files of `eval`, from that folder, for the eval scripts | Python 3 |
| Integration | `go test -tags integration ./...` | A local Dagger engine |
| End to end | `sh test/restart.sh` and `sh test/stop.sh` | Dagger and Docker |

## Dagger

The CLI and the engine are v1.0.0-beta.28. `dagger.toml` pins the Python SDK to a commit, because the released v1.8.0 does not compile on beta.28. Both shared modules under `modules/` and workflow step modules under `workflows/<name>/modules/<step>/` are scopes in `dagger.toml`. After a change of a module's source, run `dagger generate -y`. Run it twice after a change of the function list in `modules/tools`, in `workflows/choice/modules/decide`, in `workflows/cve/modules/rate`, in `workflows/tender/modules/sort` or in `workflows/recall/modules/distill`. Each of the five binds its own functions as tools, and a module's client for itself is one generation behind.
