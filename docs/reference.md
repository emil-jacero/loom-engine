# Reference

Status: reference, 2026-12-22. This page holds the detail that the repo `README.md` leaves out: the commands, the files and the fields of what is built today. Its sections were in `README.md` until 2026-12-21.

The exact behaviour of each feature, with its scenarios, is in `openspec/specs/`. Where this page and a spec differ, the spec holds.

## Runs and gates

- `loom start <workflow> "<question>"` creates a run and prints its id. `<workflow>` names a workflow folder, as "Workflow manifests" says. `--without <gate>` switches an optional gate off for this run ("Optional gates"), and can repeat.
- `loom serve` runs the kernel loop. It launches the step of each run that is ready, records the result and picks the next step. It launches up to `--parallel` steps at the same time (default 4), each of another run. `--parallel 1` does one after the other. `--drain` stops it when no run is ready. `--poll` sets how often it looks for a ready run (default `1s`). `--timeout` sets the time limit of one launch (default `30m`). During a launch it reads the status of the run every `--poll`. So it cuts the launch of a stopping run within about one poll interval. It then ends the run as `abandoned` at its step, with no retry and no result of the step. The end entry `loom.run.end` holds who asked and the reason of the stop request. A step that ends, or a launch that fails, after the stop request ends the run the same way. At its start it ends each stopping run the same way, with no launch. When a read of the status fails during a launch, `loom serve` reads no more for that launch. After that it sees a stop request only when it writes the result of the launch, which can be up to `--timeout` later. It writes that result, and then stops with the error of the read. When that write fails too, it stops with both errors.
- `loom status` lists the runs. `loom status <run>` shows one run: its status, the step it is at, the answers, the gate kind and the methods of the gate at which it waits, the file of each artifact that a step returned, the journal, and the output of the last step. When the last step ended because no launch returned a valid envelope, it also shows the reason of the last launch, in one short line. For a run with runs inside it, it shows each of them with its status, and for an inner run the outer run that it belongs to.
- `loom answer <run> <answer>` answers the gate at which a run waits, at a gate of every kind. `--comment "<text>"` adds a comment to the answer. `--field <name>=<value>` gives one field of a form gate, and can repeat. A step that takes the answer of the gate receives the comment and the fields with it. When no step takes it, they stay in the journal and reach no step (see "Gates, methods and pages").
- `loom abandon <run> [--reason "<text>"]` ends a ready, waiting or inside run for good as `abandoned`, at the step it is at. The inner runs of an inside run end with it. It prints `<run>: abandoned at <state>`. The flag may come before or after the run, and `--reason=<text>` works too. The end entry `loom.run.end` of the run holds the status, who asked (`cli`) and the reason. It holds no reason when none is given. A running run gets a stop request instead. Its status becomes `stopping`, and the entry `loom.stop_request.start` holds who asked and the reason. The command then prints `<run>: stopping, loom serve ends it`. The command exits with 0. It refuses an unknown run with `run <run>: not found`. It refuses a run that has ended with `run <run>: has ended as <status>`, and a stopping run with `run <run>: is already stopping`. It refuses no run, more than one run and an unknown flag with its usage line. `-reason` with one dash is an unknown flag. A refusal exits with 1, writes its one line on standard error and changes nothing. A run that is abandoned is never launched, and takes no answer. `loom serve` leaves a run that was abandoned under it alone, and goes on with the next run.
- `loom go-on <run> <step>` starts a run that goes on from a step of a run that has ended, with something changed ("Going on from a step").
- `loom engine` shows the engine that Loom runs the steps on, `loom engine start` starts it, and `loom engine remove` takes it away with its volume. "The engine" says more.
- `loom view` serves the viewer of the runs in the store, until it is stopped. "The viewer" says more.
- `loom up` is `loom serve` and `loom view` in one process, with the flags `--addr`, `--poll`, `--timeout` and `--parallel`. It prints the URL of the viewer once both are ready. When one of the two fails, the other stops too.
- A store has one loop. A second `loom serve` or `loom up` on the same `LOOM_HOME` is refused, because it would launch the running steps of the first again. The file `serve.lock` in `LOOM_HOME` holds the process id. It may stay there: the lock ends with the process.
- `loom help` prints every command and every environment variable.

A run has one of seven statuses:

- `ready`: a step waits for the kernel.
- `running`: a launch is open.
- `waiting`: a gate waits for an answer. A waiting run holds no process, so `loom serve` and the Dagger engine can stop and start again.
- `inside`: a `workflow` step waits for the runs that it started inside this one. `loom status <run>` lists them.
- `delivered`: the run reached its end.
- `abandoned`: a step ended with no way on, or a person abandoned the run with `loom abandon` or in the viewer.
- `stopping`: a person asked to stop a running run, and `loom serve` has not ended it yet. A stopping run is open: it has not ended. A running `loom serve` cuts its launch within about one poll interval and ends it as `abandoned`, unless a read of its status failed during the launch, as `loom serve` above says. With no `loom serve` running, it stays stopping until the next `loom serve` ends it at its start.

The store (`loom.db`) and the artifacts (`artifacts/`) are in `.loom/`. `LOOM_HOME` names another folder.

## Going on from a step

A run that has ended can go on from one of its steps. That makes a new run, which does not run the steps before it again. So a better plan costs the research and the report, and not the plan:

```
loom go-on r-1a2b3c research --thing scope/angles=angles.json
```

It prints the id of the new run, and `loom serve` runs it. The old run stays as it is.

- `<step>` is a step or a gate that the run came to. At a gate, the new run waits again, so a person can give another answer, also when the gate was off before. A step that ran more than once goes on from its last visit, and `--visit 1` names the first.
- `--input <name>=<text>` changes the `question`, the `prompt` or the day, `today`. An empty prompt takes the prompt away.
- `--memory <memory>=<name>[@<revision>]` binds a memory anew.
- `--thing <step>/<name>=<file>` puts a file in place of what an earlier step gave. Data is JSON. When the step wrote the file through a memory, the artifact of that memory stays as it is, and the changed file belongs to the new run.
- A thing that only a gate shows, such as `plan.md` in `deep-research`, can be changed too, but no later step works with it. Loom says so, and names what the later step takes in its place.
- A draft that a gate asks about, such as the lessons at `review` of `recall`, cannot be changed on the way to that gate. Nor can anything else that its step gave or that the gate shows. Say at the gate what has to be different, or go on from the step itself.
- `--comment <gate>=<text>` and `--field <gate>/<name>=<value>` change what a person said at an earlier gate. For another answer, go on from the gate itself.

A change counts for each later step that takes the thing, also when `<step>` itself does not. The Start screen of the viewer offers only what `<step>` takes in.

Everything that is not changed stays as it was, the day too. `loom status` names the run from which this one goes on, what was changed, and the run that did each step before. `loom artifact list --run <run>` lists what those steps gave with the address in the run that made it. A changed thing is an artifact of the new run.

Loom refuses, and says why:

- a run that has not ended, and a step that the run never came to;
- a change that no step from there on takes;
- a run from before steps had `takes`, because Loom cannot tell what its steps need;
- a gate that asks about a draft for a project artifact, when a newer revision of that artifact counts already: a yes would change nothing. When a newer one begins to count while the run waits at the gate, Loom cannot refuse any more, and the newer one stays the one that later runs get, as for every run that waits;
- a step that would write a project artifact anew from an older revision than the newest that counts, such as `distill` of `recall`, because a yes could take away lessons that you approved in between. `--memory recall=<name>` binds the newest one, and the draft then starts from it. For the same reason Loom refuses to go on to a gate with a draft that was made before another one began to count. A step that only reads the memory goes on as before;
- a run whose workflow folder is gone;
- another question for a workflow that reads a snapshot, because the question names what was frozen;
- a workflow that has changed since the run started. Loom keeps no copy of a module. `--with-changes` takes the workflow as it is now, and the new run records that. Of a step that the old run never came to, Loom compares only its own module, and not the modules which that one calls.

**Nothing goes out twice without a yes.** The new run waits before each step whose grants let it change something outside, such as a push, and before each step that holds a key itself (`secrets`), because Loom cannot see what it does with that. `loom status` names the acts, the keys, and the hosts that a step with a key may reach by its grants, and the list of waiting gates shows the question. `loom answer <run> allow` lets the step start, and `loom answer <run> abandon` ends the run. The yes counts for that step in that run. When a launch broke off after such a call had begun, the run asks again, because that call may have done its work. `GET` of the connector `http` and `read` of `github` change nothing, so a step that only reads is not held. A grant for `hosts` counts as a read too, because the gateway sees only the name of the host. With `LOOM_ENGINE=open` a step without a key can reach everything without a grant, and nothing holds it (ADR 0044).

Before you go back to a Loom from before this one, end the open runs that go on, with `loom abandon <run>`. The older Loom would launch their next step without what was taken over, and would ask nothing (ADR 0043).

The journal of the new run holds only what it did itself. So its cost is what it cost beyond the earlier run. Its start record names the old run under `goes_on_from`, and each change is an entry `loom.change` (ADR 0043).

## Workflow manifests

A workflow is a folder containing `workflow.json` and optional local step modules (ADR 0018, ADR 0019). `loom check <workflow>` and `loom start <workflow>` resolve `<workflow>` as a folder path or as a short name under `LOOM_WORKFLOWS` (default `workflows`).

- `workflow.json` declares `"schema": "loom.workflow/v1"`, `"name"`, `"entry"`, and a `"steps"` map. Each step maps outcomes or gate answers in `"on"` to another step id, `"deliver"`, or `"abandon"`.
- The kernel validates every manifest in-process against the embedded CUE schema (`internal/kernel/schema/workflow.cue`), then checks the graph (`entry` exists, all targets exist, all steps are reachable from `entry`, and every cycle has a step with `max_visits > 0`).
- Each `agent` and `process` step names `"module"` (a local path relative to the workflow folder containing `dagger-module.toml`, or a pinned remote Git reference with `@ref`) and runs the fixed entry function `run`. An optional `"config"` JSON object on a step passes unchanged into `bundle.config`.
- Each `agent` and `process` step declares `"takes"` and `"gives"` ("What a step takes in and gives out"). A manifest with such a step that lacks one of them is refused.
- `loom check <workflow>` runs schema, graph, declaration, and module reference checks with no store write and no Dagger call. `sh scripts/check.sh` runs it over every folder under `workflows/`.
- `loom start` pins every referenced module upfront, stores the combined digest in `module_digest`, and records per-step resolved refs and digests in `loom.run.start`. The digest leaves out a module that a step reaches through a Dagger client, such as `modules/tools` (`docs/program-design.md`). `loom serve` passes `--allow-llm` only for remote Git `agent` modules, never for local modules or the modules of pages.

## The kinds of a step

| Kind | What it does |
|---|---|
| `agent` | Runs a module that can ask a model. |
| `process` | Runs a module with no model: its launch has no key, no login and no address of a model (ADR 0038). It is declared as an `agent` step is, but takes no `builtin_tools`. |
| `workflow` | Starts a run of another workflow inside this run, or one run for every item of a list (ADR 0037). |
| `gate` | Waits for the answer of a person ("Gates, methods and pages"). |

A `workflow` step, as in `workflows/stub-list`:

```json
"score": {
  "kind": "workflow",
  "workflow": "stub-item",
  "each": {"of": {"input": "question"}, "limit": 2},
  "inputs": {"question": {"item": true}},
  "gives": [
    {"name": "score", "media_type": "application/json"},
    {"name": "note.md/*", "kind": "note", "media_type": "text/markdown"}
  ],
  "on": {"done": "sort"}
}
```

- `workflow` names a workflow folder beside the folder of this workflow. `loom check` checks that workflow too, and refuses a workflow that contains itself. A run keeps the inner `workflow.json` as it was when the run started. It keeps no copy of a local module. When a module, or a local package that it uses, has changed since then, the step of the inner run ends as `invalid` before its launch and says so. So all items of a list get the same program.
- `inputs` says what the `question` and the `prompt` of the inner run are: an entry as in `takes`, or `{"item": true}`. The question is required. A value that is no text goes in as JSON. The inner run gets the input `today` of this run by itself.
- `memory` binds a memory of the inner workflow to one of this workflow, such as `{"recall": "recall"}`. `loom check` prints a note for one that is not bound: the inner runs start without it. With `each`, a memory that the inner workflow writes is refused, because only what the last run writes would count.
- `each` is optional. `of` is a JSON list, or a text with one item in each line. An empty line is left out. An empty member of a JSON list ends the step as `invalid`, and no run is started. `limit` is how many of the inner runs may be open at the same time. A run that waits at a gate is open.
- `gives` names things that steps of the inner workflow give. With `each`, a plain name is a JSON list with one member for each item, in the order of the items, and `null` where a run did not give it. It cannot have a kind with fields. A name with `/*` is one file for each item, `note.md/1`, `note.md/2` and so on. Such a file can have a kind with fields.
- `grants` is the most that a step of the inner workflow may have. A step inside with more is refused.
- When an inner run is not delivered, the others go on. Then the step ends as `invalid`, with a list of the items, their runs and the reasons.
- An inner workflow with a `snapshot` block is refused.

An inner run is a run like any other: `loom status`, `loom answer`, `loom abandon` and the viewer take its id. After a stop of `loom serve`, the next one carries on, and starts no inner run a second time.

A launch that a stop of `loom serve` cut is done again by the next one. It does not count as one of the two launches after which a step ends as `invalid` (ADR 0039).

## What a step takes in and gives out

An agent or process step says in `workflow.json` what it gets and what it hands over. Both lists are required, and an empty list means nothing. `write` of a research workflow, for example:

```json
"write": {
  "kind": "agent",
  "module": "./modules/write",
  "takes": [
    {"input": "question"},
    {"answer": "plan"},
    {"step": "research", "name": "findings"}
  ],
  "gives": [
    {"name": "report.md", "kind": "report", "media_type": "text/markdown"}
  ],
  "on": {"done": "deliver"}
}
```

Each entry of `takes` names one source:

| Entry | What the step gets |
|---|---|
| `{"input": "question"}`, `{"input": "prompt"}` | An input of the run |
| `{"input": "today"}` | The day on which the run started, such as `2027-01-31` |
| `{"memory": "<name>"}` | The bound revision of a declared memory |
| `{"answer": "<gate>"}` | The last answer of that gate |
| `{"step": "<step>", "name": "<name>"}` | A thing that the step gave, from its last visit that ended as `done` |

Each entry of `gives` has a `name` and a `media_type`, and may have a `kind`. A thing is either data, a member of the `output` of the envelope with the media type `application/json`, or a file, an entry of its `artifacts`. A name may end in `/*`, such as `sources/*`, and then stands for every name below that folder. A media type may be `text/*` or `*/*`. A thing that is no text, such as a picture, travels as a file ("Files that are no text").

`loom check` refuses a name in `takes` that nothing gives, and a step or a gate that never runs before the step that takes from it. The error names the step and the name. It also refuses a step that gives `question`, `prompt` or `snapshot`, which belong to Loom, unless the workflow has a memory with `write`. To take files of a folder, take the entry as it is declared, such as `sources/*`. A gate has no `takes` and no `gives`: it says what it shows, and which answers and fields it gives. The secrets, the config and the snapshot argument of a step have their own keys.

The bundle of the step holds what `takes` names, and nothing else:

```json
{"run": "r-01", "step": "write",
 "input":   {"question": "…"},
 "outputs": {"research": {"findings": []}},
 "answer":  {"step": "plan", "answer": "approve", "comment": "…"},
 "answers": {"plan": {"step": "plan", "answer": "approve", "comment": "…"}}}
```

- `outputs` holds data by step and name. A file that is taken stands under `files`, by step and name, as `{"media_type": "…", "content": "…"}`.
- `answers` holds the last answer of each gate that the step takes, and `answer` the newest of them.
- A thing that is not there yet is left out. `scope` can take its own earlier plan and the answer of the gate after it: at its first visit it gets neither.

A step that hands over a thing that its `gives` do not declare, or with another media type, has failed its launch. The record `loom.retry` in the store says why and names the thing. No command prints it yet. An `output` that is no JSON object fails the launch too. Leaving out a thing that is declared is no failure. Each thing that a step gives is an artifact of the run, its data too: `loom artifact show <run>/findings` prints the findings.

### What a visit was made from

The record `loom.step.start` of each launch says what the visit was made from, so two visits can be compared, also of two runs:

```json
{"launch": 1,
 "digest": "5f0c…",
 "made_from": {"form": "loom.visit/v1", "step": "a1…", "module": "b2…", "visit": 1,
               "took": {"input/question": "c3…", "step/scope/angles": "d4…", "answer/plan": "e5…"}}}
```

- `step` is the digest of what `workflow.json` says about the step, without `on` and `max_visits`. `module` is that of its code, with each local package and each module that it calls. `visit` is the number of the visit in its run.
- `took` holds a digest for each thing that the step got: `input/<name>`, `memory/<name>`, `answer/<gate>`, `step/<step>/<name>` and `snapshot`. The answer of a person counts with its time. `answer` is there when the step takes an answer, and stands for which gate was answered last.
- `digest` is the SHA-256 of `made_from` as JSON, with no spaces and with the members of `took` in the order of their names. It is left out when the code of the step cannot be read, and so is `module`.
- `step` counts a grant that reads a memory with the value that was put in. So a visit for another repo has another `step`.

Two visits with one digest had the same start. They need not give the same result: the model, what an outside service answers and the version of Dagger are not part of it (ADR 0041).

### Files that are no text

A picture, a video, a sound or a PDF travels as a file, and never inside the JSON (ADR 0040). The media type in `gives` says it: `text/*`, `*/*`, JSON, YAML, XML and their like, SVG too, are text, and everything else is a file. `workflows/stub-files` is a small example of all of this.

**A step that gives a file** returns a folder and not a text. The folder holds the envelope as `envelope.json`, and each file under its name. The artifact in the envelope has a `why` as always, and no `content`:

```python
OUT = Path("/scratch/out")  # Dagger hands over what a module wrote below /scratch

async def run(self, bundle: File) -> Directory:
    OUT.mkdir(parents=True)
    (OUT / "chart.png").write_bytes(png)
    (OUT / "envelope.json").write_text(json.dumps({"outcome": "done", "output": {}, "artifacts": [
        {"name": "chart.png", "media_type": "image/png", "why": "The chart of the results."}]}))
    return core().current_module().workdir("out")
```

A step that ends in another way, such as `limit`, returns the folder with its envelope too. A link in the folder is refused.

**A step that takes a file** gets a second argument, `files`, a folder. The bundle names the place of each file in it, and its digest:

```python
async def run(self, bundle: File, files: Directory) -> str:
```

```json
"files":  {"draw": {"chart.png": {"media_type": "image/png", "path": "steps/draw/chart.png", "digest": "…"}}},
"memory": {"paper": {"artifact": "my-paper", "revision": 1, "digest": "…", "media_type": "application/pdf", "path": "memory/paper"}}
```

**A run starts on a file** when a memory of the workflow says what it takes. The `media_type` may be a pattern such as `image/*`, and `*/*` takes a file of any kind. A memory with none takes text only.

```json
"memory": {"paper": {"description": "The paper to read.", "media_type": "application/pdf"}}
```

```
./loom artifact add my-paper paper.pdf -m "The paper."
./loom start stub-files "draw a chart" --memory paper=my-paper
```

A `workflow` step gives a file of its inner run like any other thing. A file cannot be the question of an inner run.

A file may have at most 100 MB. `LOOM_MAX_FILE_MB=500` allows 500 MB, for `loom start` and for `loom serve`. A step whose file is larger ends as `invalid` after one launch, and `loom status` names the file and the limit. A file that came in stays in its run, also when `loom serve` starts later with a lower limit. A step with a file of 100 MB took 3 to 4 seconds, and with a tiny one 1 to 2. During a launch the file also lies in the temporary folder, which is in memory on many computers. The web API takes at most 32 MB for a new revision, so add a larger file with `loom artifact add`.

### Kinds and their fields

A `kind` in `gives` says what a thing is, such as `report`. Loom writes it on the revision as the fact `loom.kind`. A workflow may declare fields of a kind, values inside its JSON by which a list can be sorted and filtered:

```json
"kinds": {
  "advisory-score": {
    "fields": {
      "severity": {"type": "one_of", "at": "/ratings/0/severity", "values": ["low", "moderate", "important", "critical"]},
      "cvss": {"type": "number", "at": "/cvss"},
      "published": {"type": "time", "at": "/published"}
    }
  }
}
```

- `type` is `text`, `number`, `time` or `one_of`. A time is a text such as `2026-12-23T10:00:00Z` or `2026-12-23`. A `one_of` sorts in the order of its `values`.
- `at` is the place of the value in the JSON, as a JSON Pointer (RFC 6901).
- Loom reads the values when it stores the revision, and keeps them beside its facts. `loom artifact facts` prints them on lines that start with `field`. A place that the JSON does not have gives no value. A value that does not fit its type fails the launch, and the reason names the thing and the field.
- `loom check` refuses a kind in `kinds` that no step gives, and one with fields on a thing that is no JSON. A kind with no field needs no entry in `kinds`.

A run that was started before steps declared anything goes on as it was: its steps get every earlier output, and may hand over anything.

## Gates, methods and pages

A gate declares its gate kind in `workflow.json` (ADR 0029). The gate kind says what the gate asks of a person. A gate lists no methods: each method answers the kinds it can.

- `choice`: the gate takes one of its answers and a comment. A gate with no `gate_kind` is a choice.
- `review`: the gate also shows artifacts. `shows` lists the names of one or more artifacts that a step of the run delivers. The inputs of a run (the question, the prompt and the snapshot) are not shown. A review may name a `page`, a module function that shows the artifact in the browser and takes comments on its passages.

- `form`: the gate also takes fields, values that a later step reads when it takes the answer of the gate. `fields` is a map from a field name to its declaration. A form needs at least one field.

A gate of each kind may also say what it asks, with a `title` and a `text`. `GET /api/gates` gives them, and `loom status <run>` prints them. Without them the title is `<workflow> waits at <step>`, and the text is the question of the run.

A question often has to name what the run found. Then a step writes it:

```json
"check": {
  "kind": "gate",
  "answers": ["approve", "send back"],
  "title": "Is this right?",
  "asks": {"step": "file", "name": "asks"},
  "on": {"approve": "deliver", "send back": "score"}
}
```

The step `file` gives a JSON object `asks` with a `title` and a `text`. Loom takes them from the last visit of the step, also when it ended as `ask`. A title or a text that is missing there comes from the gate. A step that puts text from outside into them removes its line breaks and control characters first, because a terminal prints them.

A field has a `type`: `text`, `number`, `boolean` or `one_of`. It is optional unless it says `"required": true`. A `one_of` field lists its `values`, one or more texts, and takes one of them. Only a `one_of` declares `values`: a field of any other type with `values` is refused.

A method is one way a person answers a gate. The method `command` is the command line, `viewer` is the viewer, and `annotate` is the page of a module. The command line and the viewer answer a gate of every kind. The page answers a review that names one. The journal entry `loom.gate.answer` names the method of each answer.

This is the gate `plan` of `workflows/stub`. It is a review that shows `plan.md`, with the page of Plannotator:

```json
"plan": {
  "kind": "gate",
  "answers": ["approve", "revise"],
  "gate_kind": "review",
  "shows": ["plan.md"],
  "page": {
    "module": "../../modules/plannotator",
    "results": {"approve": "approve", "feedback": "revise"}
  },
  "on": {"approve": "research", "revise": "scope"}
}
```

- `page.module` is a module reference, as the module of an agent step is. `loom start` resolves and pins it, and its digest is part of `module_digest`.
- `page.function` names the function of the module that serves the page. It is `annotate` when the gate names none.
- `page.results` maps each result of the page, `approve` and `feedback`, to an answer of the gate. Both are required.
- A page shows exactly one artifact, so a review with a page has one name in `shows`. A review with no page may show more.

This is a form. The gate `budget` asks for a number, a pick and a note before the run goes on:

```json
"budget": {
  "kind": "gate",
  "answers": ["go", "stop"],
  "gate_kind": "form",
  "fields": {
    "budget": {"type": "number", "required": true},
    "model": {"type": "one_of", "values": ["small", "large"]},
    "note": {"type": "text"}
  },
  "on": {"go": "write", "stop": "abandon"}
}
```

### Optional gates

A gate of any kind can be optional:

```json
"check": {
  "kind": "gate",
  "answers": ["approve", "reject"],
  "optional": true,
  "when_off": "approve",
  "on": {"approve": "deliver"}
}
```

A person switches it off when a run starts, with `loom start <workflow> "<question>" --without check`, or by its box on the Start screen of the viewer. For a gate of an inner run, the name is `<step>/<gate>`, such as `score/check`. The run then does not wait there. Loom writes the answer `when_off` into the journal with the method `off`, and a step that takes the answer of the gate gets it. It is no feedback of a person. An optional form has no required field.

An answer to a form gives each field a JSON value of its type. A text is no number, and `null` is no value. The answer is refused, and nothing is saved, when a required field has no value, a value has the wrong type, a `one_of` value is not one of its values, or a field is not declared. A gate that is not a form takes no fields, and the answer says that only a form takes fields. The journal entry `loom.gate.answer` holds the fields in its attributes, when the answer has any.

On the command line, `--field <name>=<value>` gives one field, and the flag can repeat. Loom splits at the first `=` and reads the value by the type of the field: a number for `number`, `true` or `false` for `boolean`, and the text as it is for `text` and `one_of`. A flag with no `=` is refused with `a field takes <name>=<value>`. In the viewer, a waiting form shows an input for each field, and marks the required ones. The run page sends a `boolean` field whose box is unticked as `false`, so the next step gets `false` for it. `loom answer` with no `--field` for a boolean gives no field.

```
./loom answer <run> go --field budget=5 --field model=large --field "note=keep it cheap"
```

A step with `{"answer": "budget"}` in its `takes` finds the fields in the answer in its bundle: `{"step": "budget", "answer": "go", "comment": "", "fields": {"budget": 5, "model": "large", "note": "keep it cheap"}}`. The key `fields` is left out when the answer has none.

`loom check` and `loom start` refuse a gate that breaks a rule of its form. The error names the gate, and no run is created. They refuse:

- an unknown `gate_kind`. The gate kind `grant` is not built yet, so it is unknown too.
- a list of `methods` on a gate. The error says that a gate declares its `gate_kind`.
- `asks` on a step that is no gate, and `asks` that names a thing that the step does not give.
- `shows` or a `page` on a gate that is not a review.
- `fields` on a gate that is not a form, and a form with no field.
- a field of an unknown type, a `one_of` field with no `values`, and `values` on a field that is not a `one_of`.
- a review that shows nothing.
- a page that shows two or more artifacts, and a page with no module.
- a page result other than `approve` and `feedback`, and a page result that maps to an answer that the gate does not declare.

A run that started before gate kinds keeps the list of `methods` of its gate in its stored topology. Loom reads that list as a gate kind. A list with a method `annotate` is a review that shows the input of that method, with the page of that method. Any other list is a choice. Such a run still answers through every method that serves its kind.

`loom status <run>` of a run that waits at a gate prints the title and the text when the workflow says what the gate asks. Then it prints the gate's answers, its gate kind and the methods that serve it, in the order `command`, `viewer`, `annotate`. It names `annotate` only for a review with a page. For a run of the stub workflow that waits at `plan`:

```text
answers   approve, revise
gate      review
methods   command, viewer, annotate
```

An artifact in the `feedback` block may list the methods through which a person gives feedback on it (ADR 0009). There, the method `command` is the command line, `viewer` is the web API of the viewer, and a method of the kind `annotate` is a page in the browser, served by a module function. `loom feedback fields <run>` prints the methods of each artifact. An artifact with no list takes the command line only. Loom refuses a record through a method that the artifact does not list.

The stub and the research workflow declare the gate `plan` as a review that shows `plan.md`, and list all three methods for `report.md`. Their plan step delivers the plan as the artifact `plan.md`. The recall workflow declares the gate `review` as a review that shows `review.md`. Each page is Plannotator, in `modules/plannotator` (ADR 0010).

- `loom open <run>` starts the page of the review gate at which the run waits, on the artifact that the gate shows. It prints the page's address. It maps the page's result to an answer of the gate, as `page.results` says, and saves that answer and the comments that the page hands in, with the method `annotate`. At a gate with no page, a choice or a review that names none, it fails with `run <run>: gate <gate> has no page` and starts no page.
- `loom review <run> <artifact>` opens the page of an artifact of a run. It stores the comments that the page hands in. An approve also stores an accept. It changes nothing in the run.
- Both commands run until the page hands in its result, and then they stop the page. Ctrl-C stops the page and saves nothing.
- A comment whose quote Loom does not find in the artifact is stored and marked as failed. The command prints it, with the `loom review` command that shows it again on the page.

A page that `loom view` opens works the same way. The page listens on a random port on every network interface, not only on the loopback address. Dagger cannot limit a forwarded port. While a page is open, a person on the same network who finds the port can read the artifact and answer in your place. Open a page only on a trusted network.

## The viewer

`loom view` serves a page of its own on `http://127.0.0.1:7420/` and prints that URL (ADR 0020). It reads `loom.db` in `LOOM_HOME` directly, so it can run beside `loom serve`. It reads the workflow folders under `LOOM_WORKFLOWS` (default `workflows`). The page and its files are part of the `loom` binary.

- It lists the runs, the newest first. For one run it shows the steps, the lanes, the feed of entries and a detail panel. A model call shows its thinking, its text and its tool calls, and its raw request and reply on demand.
- A run that is still going is followed live. The page replays a run entry by entry: it asks `api/runs/<run>?at=<seq>` for the run as it stood after each entry. Showing a run and replaying it change nothing in the store.
- It lists each workflow folder under `LOOM_WORKFLOWS` and draws each one. A folder whose `workflow.json` does not load is listed with its error, and has no drawing.
- It writes the store in four ways only: a start, a run that goes on from a step, an abandon and an answer. Its Start screen queues a run as `loom start` does, and refuses a start with the same message. It takes a workflow only by its name in the list, never by a path. A start never runs the run: `loom serve` does. It also starts the page of a review gate, as `loom open` does. That page saves its own result, with the method `annotate`.
- The header of a run that is ready, running, waiting or inside has an Abandon button. It opens a confirm dialog that names the run and takes an optional reason. Only a confirm ends the run, or gives a running run its stop request, as `loom abandon` does, with who asked `viewer`. A cancel sends nothing. A refused abandon shows its message in the dialog.
- A run that waits at a gate shows the gate's kind. While the run still waits there, the gate has an input for each field of a form (a number input, a checkbox, a pick or a text input, with the required fields marked), a comment box and one button for each answer. A button opens a confirm dialog that names the answer. Only a confirm sends it, as `loom answer` does but with the method `viewer`, together with the comment. A cancel sends nothing. A refused answer shows its message in the dialog. A replay of a run that no longer waits there shows no controls.
- A waiting review shows the text of each artifact that it shows, as plain text in a scrollable block. When the viewer cannot read an artifact, the block shows the status and the message of the refusal in place of the text.
- A waiting review that names a page has the button "Open the review page". It starts the page, as `loom open` does, and opens it in a new tab on the host of the viewer. A second press gives the page that is open and starts no second one. A refused request shows its status and message by the button, a `page_error` of the gate (a failed page, a result that could not be saved, or a store error of the viewer reading the run) shows by it too (the error of a page lasts while that gate waits, and a new page of the run clears it; the error of reading the run ends once the run can be read again), and when the browser blocks the new tab the button shows the page's address. The page saves its result in the background with the method `annotate`, then stops. The result `none` saves nothing and stops the page. A page also stops, within a few seconds, once its run no longer waits at its gate (it was answered another way, abandoned or is gone), and when `loom view` stops. Then nothing is saved, and a run that still waits still waits.
- A stopping run shows the status `stopping` in the run list and on the run page, with the note that `loom serve` ends it. It has no Abandon button. The page goes on following it until it ends. While its launch is still at work, its open step is drawn as running, and a model call of it that has no end entry is open.
- The header of a run that a person ended shows who asked, `cli` or `viewer`, and the reason they gave. A run that its workflow ended shows no one.
- The header of every run has a Start again button. It opens the Start screen filled with the run's workflow, its question, its prompt and each memory. A memory reads `<name>=<artifact>@<revision>`, or `<name>=<artifact>` when it was bound to no revision yet. A person can change any of them. Start again queues nothing: only Start on the Start screen queues the run. A run whose workflow folder is not right under `LOOM_WORKFLOWS`, or no longer holds a `workflow.json`, cannot be started again from the viewer. Its button says so. `loom start` still takes its folder.
- In a run that has ended, each step and each gate that ended has the button "Go on from here", also one that the run took over from an earlier one. So has the end of a run that a person ended, for the step at which it stood. It opens the Start screen with what the step took in there: each input, memory, answer and thing in a field of its own. Only what a person changes is sent. A thing that is no text cannot be changed there, and `loom go-on --thing` can. Go on queues the new run, as `loom go-on` does. When the workflow has changed since, the refusal shows with a box to go on all the same.
- The header of a run that goes on from an earlier one names that run, with a link, and what was changed. The feed begins with the visits that it took over, each with the run that did it.
- A run that waits before a step that may change something outside shows as a waiting gate, with what the step may do and the answers `allow` and `abandon`. The feed keeps the question with the answer, how it came and its comment.
- `loom view` runs until it is stopped. Ctrl-C ends it with the exit code 0. It ends with 1 and an error when it cannot listen on the address or open the store.

`--addr <host:port>` sets another address (ADR 0023, and ADR 0031 for how the token is carried).

- On a loopback address, the default, the viewer refuses a request whose Host or Origin is not its own, with the HTTP status 403.
- On any other address, `loom view` makes a new token, and the URL it prints holds it as `?token=`. A request to a route under `/api/` carries the token in the header `Authorization: Bearer <token>` or in the query `?token=`. A request with neither is refused with the HTTP status 401. The viewer sets no cookie and reads none, and the files of the page need no token, so a page on another port of the same host, such as a review page, gets no token. The run page keeps the token of its URL in the session storage of its tab, sends it in the header, takes `?token=` off the address bar (so the token is in no later history entry; the first visit to the printed URL stays in the browser's history, and in its synced history, an accepted risk while that `loom view` runs), and puts the token in the query only for the stream of a run, which a browser opens with no header. When a request answers 401, the page shows a message that says to open the URL that `loom view` printed. Whoever has the URL can read every prompt, and start, abandon and answer runs, and start review pages.

The page reads the HTTP API of the viewer:

| Request | What it answers |
|---|---|
| `GET /api/runs` | The run list: the id, the workflow, the status, the step and the times of each run, and who started it. The inner runs of a run stand right below it. `depth` is 0 for a run that is inside no other run, and one more for each run around it. `about` is the start of the item that an inner run is for. |
| `POST /api/runs` | Queues a run. The body is a JSON object with `workflow`, `question`, `prompt`, a list `memory` and a list `without`, as the arguments of `loom start`. `workflow` is the name of a workflow of the list, a folder right under `LOOM_WORKFLOWS`. It answers 201 with the run, as the run list shows it, or 400 with the message of `loom start`. For a program it also takes `inputs`, `started_by` and `key` ("The web API"). A path as `workflow` gets 400, also a path to a folder that holds a `workflow.json`. |
| `POST /api/runs/<run>/abandon` | Abandons a run, as `loom abandon` does with who asked `viewer`. The body is a JSON object with an optional `reason`, sent as `application/json`, at most 1 MiB. `{}` is an abandon with no reason, and `null` is no object. It answers 200 with the new `status`, `abandoned` or `stopping`. It answers 404 for an unknown run, and 409 for a run that has ended or is already stopping. It answers 400 for any other body, and 500 with the message of any other error. A refused abandon changes nothing. |
| `GET /api/runs/<run>` | The run as a document of its steps, launches, model calls and entries. Its status and its current step are those of the run's row. `run.input` holds the `question`, the `prompt` and a list `memory`, empty for a run with no bound memory. Each item of `memory` holds the `name`, `artifact` and `revision` of one bound memory. Its `value` is the memory as Start again fills it in: `<name>=<artifact>@<revision>`, or `<name>=<artifact>` for revision 0. `run.workflow_dir` is the name of the run's workflow folder when that folder lies right under `LOOM_WORKFLOWS` and holds a `workflow.json`. It is `""` otherwise. `run.end` holds `by` and `reason` when a person ended the run, and is left out otherwise. `run.input.gates_off` lists the gates that are switched off. `run.parent` names the outer `run`, `step` and `visit` of an inner run. `inner` of an item of `steps` lists the inner runs of a workflow step, each with its `item`, the start of its text as `about`, and its `run`, `status` and `state` once it has started. An item whose outer run ended before that has the `status` `never started`. `run.abandonable` is `true` for a ready, running, waiting or inside run, and `false` otherwise. The page shows the Abandon button only when it is `true`. `running` of an item of `steps` is `true` for the open visit of an agent step whose launch has not ended, while the run is running or stopping. It is `false` otherwise, and always `false` for a gate. An item of `steps` for the gate at which the run waits also holds `gate_kind`, and for a review `shows` (the artifact names) and `page` (`true` when the page can be opened), and for a form `fields`, each with its `type`, `required` and `values`. When the last page that the viewer opened for the run failed, the result that it handed in could not be saved, or the viewer could not read the run while it watched the page, the waiting gate also holds `page_error`, the message of that error. The error of a page is there until a new page of the run opens or the run leaves that gate. The error of reading the run is there until the run can be read again. `?at=<seq>` gives the document as it stood after that entry. Then the status and the step are those that the entries up to it give, and `run.abandonable` and `running` follow that status. `run.end` is there only once the end entry is among them. |
| `POST /api/runs/<run>/answer` | Answers the gate at which a run waits, as `loom answer` does, always with the method `viewer`. The body is a JSON object with `answer`, an optional `comment` and, for a form, `fields`, an object from field names to values. An optional `opened` names the gate by the time at which it opened, as `GET /api/gates` gives it. It is sent as `application/json`, at most 1 MiB. `null` is no object. It answers 200 with the new `status` and `state`. It answers 404 for an unknown run, 409 for a run that does not wait at a gate, or at another one than `opened` says, and 400 for an answer that the gate does not declare or for any other body. It answers 500 with the message of any other error, and 501 when the viewer has no way to answer. A refused answer changes nothing. |
| `GET /api/runs/<run>/artifacts/<name>` | The newest artifact of that name that a step of the run delivered, byte for byte, as `text/plain; charset=utf-8`. It answers 404 for an unknown run, for a name that no step of the run delivered, for content that the store no longer holds, and for a digest that is no bare file name. It answers 500 when the journal of the run holds a step end that it cannot read. It changes nothing. |
| `GET /api/runs/<run>/go-on?step=<step>&visit=<n>` | What the step took in at that visit, the last one with no `visit`: a list `takes`, each with `what`, such as `input/question` or `step/scope/angles`, and its `text`. `data` says that the text is JSON, and `file` that the thing is no text. `note` says when no later step takes the thing in. It changes nothing. |
| `POST /api/runs/<run>/go-on` | Queues a run that goes on from a step, as `loom go-on` does. The body is a JSON object with `step`, an optional `visit`, and what changes: `inputs`, `memory` as a list, `things` by `<step>/<name>`, `comments` by gate, `fields` by gate and name. `with_changes`, `started_by` and `key` are optional. It answers 201 with the run. It answers 404 for an unknown run, 409 for a workflow that has changed since, and 400 for any other refusal, with the reason. |
| `POST /api/runs/<run>/page` | Starts the page of the review gate at which a run waits, or gives the page that is open. It reads no body. It answers 200 with `{"address": "<host>:<port>"}`, where the host is the host of the request. It answers 404 for an unknown run, 409 for a run that waits at no review gate with a page, 500 with the message when the page does not start, and 501 when the viewer has no way to start a page. |
| `GET /api/runs/<run>/stream` | The same document as server-sent events, each time the run or an inner run of it changes, until the run is delivered or abandoned and no inner run is open. A stopping run is followed on. The document is also sent again when the `page_error` of the waiting gate changes. |
| `GET /api/bodies/<digest>` | The raw request or reply body of a model call, as it was stored. |
| `GET /api/workflows` | The workflow folders, each with its error when it does not load. |
| `GET /api/workflows/<name>/drawing` | The workflow drawing, with each shape placed. |

An unknown run, body or workflow gets 404.

## The web API

A program outside the `loom` command drives Loom over the web API of the viewer. `loom view` and `loom up` serve it. The table above holds the calls that the page makes, and this one the others.

| Request | What it answers |
|---|---|
| `GET /api/gates` | The gates that wait, over all runs, the one that has waited longest first. |
| `GET /api/artifacts?kind=&where=&sort=` | A list by rule: the newest revision of each artifact of the kind, with the values of its fields and its corrections. |
| `GET /api/artifacts/<address>` | One artifact and its revisions, each with its author and its facts, and in `counts` the number of the revision that a later run reads when it names none. |
| `GET /api/artifacts/<address>/content?revision=<n>` | The bytes of a revision with its media type, the newest with no `revision`. It answers a part to a request with `Range`. |
| `POST /api/artifacts/<address>?kind=&why=` | Adds a revision of a project artifact. The body is the content, at most 32 MiB, and `Content-Type` its media type. |
| `GET /api/feedback?artifact=<address>` | The records of feedback on every revision of an artifact. |
| `POST /api/feedback` | Stores a comment or a correction: `{"target": {"artifact", "revision", "selector": {"field"} or {"quote"}}, "kind", "value", "reason"}`. |
| `GET /api/news?after=<n>` | The news, a stream of server-sent events. |
| `POST /api/outside-calls` | Makes one call to the outside through the gateway, for a program that is no step ("A call of a program"). |
| `GET /api/costs?run=&started_by=&since=` | What runs cost ("What a run costs"). |

- **An error** is `{"error": "<sentence>"}` with a fitting status, for every route under `/api/`.
- **An address** is one part of the path, so a slash in it is written `%2F`: `/api/artifacts/loom:r-3fa91c%2Freport.md`. A name with no `loom:` works too.
- **`counts`** of a project artifact is `null` when no revision counts yet, such as a first draft that waits for its yes. It is left out for an artifact of a run, and when Loom cannot read the journal of a run that decides it.
- **A start** with a `key` can be sent again. The first start with a key answers 201, and each later one gives the same run with 200, also when it asks for something else. `inputs` holds the `question` and the `prompt`. `started_by` names who starts the run, such as `{"kind": "automation", "name": "nightly"}`. A field that Loom does not know is refused, so a misspelled `key` starts nothing.
- **An answer** should name its gate with `opened`. When a person was faster, it then gets 409, and never lands on a later gate of the run.
- **An actor** has a `kind`: `person`, `automation`, `live-data` or `program`. Without one, a run, a revision and a record come from the person of the computer, `{"kind": "person", "name": "local"}`. A new revision names its author in the header `Loom-Author`, as JSON. Loom does not check who a program says it is. A record of feedback is always that of the person.
- **A rule** filters with `where=severity:important`, and a second `where` narrows the list further. `sort=-severity,-time` sorts by a list of fields, with a `-` for high to low. `time` is the time of the revision. A row goes by its last correction where it has one, and `fields` still holds what the artifact says.
- **The kind** of an artifact is set by the first revision that names one, and stays. Its fields are declared in a manifest, and Loom takes the declaration of the newest run that has one. A list of a kind that nobody has declared or written is empty.
- **Feedback** over the web API is the method `viewer`. An artifact of a run takes it only when its workflow lists that method for it. A project artifact always takes it.
- **The news** has the events `run`, `gate`, `revision` and `feedback`. An event says that something changed, and the program then reads the thing itself. The id of an event is its number. A program that was away asks with `after=<the last number>`, or with the header `Last-Event-ID`, and misses nothing. With neither, the news begins now. The first thing on the stream is the number at which it begins. A store from before the news holds none of its past.

`examples/drive.py` uses most of these calls, in some 150 lines of Python with no library:

```
./loom up
python3 examples/drive.py stub "Why is the sky blue?"
```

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

Feedback on an artifact is feedback on what a step of the run returned. The artifacts that the run took in at its start, such as its question, take none ("Artifacts and revisions").

## Artifacts and revisions

An artifact has a name that is unique in the project, and a list of revisions (ADR 0011). A revision never changes. It records its content, who made it, when, and why. A pointer records a content id in place of the content ("Sources outside Loom"). The list only grows.

- A run's own artifact is named `<run>/<name>`, such as `<run>/plan.md`. Each artifact that a step returns adds the next revision of it, also when the content is the same. Inside its run, the short name still finds the newest delivery.
- A start gives a run up to three artifacts of its own: what the run took in. Each is revision 1, made by `person`, and its `loom.why` says what it is. Loom adds them together with the run, so a start that is refused adds none. A start from the viewer does the same. A run made before Loom kept these artifacts has none.

  | Artifact | Content | Media type | A run has it |
  |---|---|---|---|
  | `<run>/question` | The question, as the person gave it | `text/plain`, also for a question that is JSON | Always |
  | `<run>/prompt` | The text of `--prompt`, unchanged ("The prompt of a run") | `text/plain` | With `--prompt` |
  | `<run>/snapshot` | The frozen file ("Snapshots") | `application/json` | When its workflow reads a snapshot |

- A step cannot return an artifact with the name `question`, `prompt` or `snapshot`, whether or not the run has that artifact. Such an envelope is not valid, and the launch fails. A name with an ending, such as `question.md`, is free. So is an artifact that names a memory: it is a revision of a project artifact.
- A project artifact is shared across runs. Its name holds lowercase letters, digits and hyphens, starts with a letter or a digit, and has at most 64 characters.
- Each artifact in the envelope of a step has a field `why`, a text that says why this revision was written. An artifact with no `why`, or with an empty one, makes the envelope invalid, and the launch fails.
- Each artifact in the envelope of a step may hold `facts`, an object that maps the name of each fact to its value as text. An artifact with no `facts` is valid. A fact that breaks the rules below, or a value that is no text, makes the envelope invalid, and the launch fails.

A revision has facts: named values that are fixed when the revision is written. Nothing changes, adds or deletes a fact of a written revision.

- The kernel sets `loom.digest`, `loom.maker`, `loom.media_type`, `loom.storage_kind`, `loom.time` and `loom.why` on every revision. `loom.storage_kind` is `file`, `git` or `oci`. It also sets `loom.run` and `loom.step` on a revision that a step returned, `loom.source` on a capture and on a pointer, and `loom.place` on a pointer.
- A step or a person may set more facts. A name holds lowercase letters, digits, dots, hyphens and underscores, starts with a letter and has at most 64 characters. It must not start with `loom.`, because those names belong to the kernel. A value is text of one line, not empty, with at most 1000 characters.
- The stub workflow sets the fact `workflow` with the value `stub` on `report.md`.
- A store that an earlier Loom made opens as it is. Its revisions keep their number, digest, maker, time, why and facts, and have the storage kind `file`.

An artifact has one address: `loom:` and its name, such as `loom:team-lessons` or `loom:<run>/report.md` (ADR 0024). Each character of the name other than a letter, a digit, a hyphen, a dot, an underscore, a tilde and a slash is written in the percent form of a URI, so the artifact `my plan.md` of a run has the address `loom:<run>/my%20plan.md`. The address is the same for every revision. A number after `@` picks a revision, as in `loom:team-lessons@2`. `loom artifact show`, `loom artifact list` and `loom artifact facts` take an address where they take a name.

A person reads and edits revisions with `loom artifact`:

- `loom artifact show <name>[@<revision>]` prints the content of a revision, the newest by default, and nothing else. It takes a project artifact and a run's own artifact. For a pointer it prints the record that its place holds, the commit object or the manifest.
- `loom artifact list <name>` lists the revisions of an artifact, oldest first, each with its number, maker, time, why and digest. The digest of a pointer is its content id.
- `loom artifact list` with no name lists the project artifacts, each with the number of its newest revision.
- `loom artifact add <name> <source> -m "<why>" [--fact <name>=<value>]... [--media-type <type>]` adds the next revision of a project artifact, made by `person`. The source is a local file, a web page, a git commit or an OCI artifact ("Sources outside Loom"). The command prints the address with the number, such as `loom:notes@1`. It takes any file, text or not, and stores a copy under its digest, so a later change of the file changes no revision. `--fact` sets a fact and may be given more than once. Without `--media-type`, the type of a file comes from the ending of its name: `md`, `txt`, `json`, `html`, `csv`, `yaml`, `yml`, `pdf`, `png`, `jpg`, `jpeg`, `gif`, `webp`, `svg`, `mp4`, `webm`, `mov`, `mp3`, `m4a`, `wav`, `ogg` and `flac` have a type, and any other ending gives `application/octet-stream`. The command fails, and adds no revision, for a missing why, a name that is no project artifact, a missing, empty or folder path, a source that cannot be read, and a fact that breaks a rule or is given twice. When the digest, the media type, the facts, the storage kind, the place and the source equal those of the newest revision, it says that nothing changed.
- `loom artifact facts <name|address>[@<revision>]` prints the address, the number of the revision, and each fact with its name and value, one on a line, sorted by name. With no revision it prints the newest.
- `loom artifact list --run <run>` first prints one line for each revision that the run took in when it started. Then it prints one line for each revision that a step of the run wrote, in the order of the writes. What the run took in stands in this order: the question, the prompt, the snapshot, and then the revision of each bound memory. A line holds the address, the number, `in` or `out`, the step (a hyphen for `in`) and the media type. It takes no name beside `--run`.
- `loom artifact edit <name> -m "<why>"` opens the newest revision that counts of a project artifact in `EDITOR`. A changed file that is not empty becomes the next revision, made by `person`, with the given why. A new name starts with an empty file. The command refuses a run's own artifact: only the start and the steps of that run write it. It also refuses a newest revision that counts and is a pointer, before the editor starts.

A person can add any of these, but a run takes in no pointer, and a file that is not text in UTF-8 only for a memory that declares its `media_type` ("Files that are no text"). A `loom start` that binds a pointer, or a revision that the memory does not take, fails, names the artifact and the revision, and creates no run. `loom artifact edit` refuses such a revision too. A capture that is text works as a local file does.

### Sources outside Loom

The start of the source says what it is. These starts are read in lowercase only.

| A source that starts with | Is | Loom keeps |
|---|---|---|
| `https://` or `http://` | A web page | A capture: a copy of what the server sent |
| `git+https://`, `git+http://`, `git+ssh://` or `git+file://` | A git commit | A pointer: the repository and the commit id |
| `oci://` | An OCI artifact | A pointer: the registry, the repository and the digest |
| Anything else | A local file | A copy of the file |

```
./loom artifact add notes ./notes.md -m "The notes."
./loom artifact add advisory https://example.com/advisory.html -m "The advisory."
./loom artifact add tool git+https://example.com/tool.git@main -m "The tool."
./loom artifact add chart oci://example.com/charts/app:1.2 -m "The chart."
```

The line that `add` prints also says what it made:

```
loom:notes@1
loom:advisory@1 capture
loom:tool@1 git <commit id>
loom:chart@1 oci sha256:<digest>
```

A local file whose path starts like one of these sources is added as `./<path>`.

**Names.** A source outside Loom names exactly one thing and has at most 1000 characters.

- A git source ends with `@` and a branch, a tag or a full commit id of 40 or 64 hex digits. Loom looks for a branch first, then for a tag. An annotated tag gives its commit. A short commit id is refused.
- An OCI source names a registry, a repository, and a tag (`app:1.2`) or a digest (`app@sha256:<digest>`).

**Pointers.** Loom turns the name into a content id at the add, and stores no content. A branch or a tag that moves later changes no revision, and a second add of it is the next revision.

- The facts of a pointer are `loom.storage_kind` (`git` or `oci`), `loom.place` (the repository, or the registry and repository), `loom.source` (the source as typed) and `loom.digest` (the content id).
- The media type is `text/x-git-commit` for a commit, and that of the manifest for an OCI artifact. For an OCI artifact it is the one that the registry names, with any parameter cut off. It is `application/octet-stream` when the registry names none, or a text that is no media type. `--media-type` is refused.
- `loom artifact show` prints the commit object or the manifest, byte for byte. It reads the place again at each call and checks what it read against the content id. When the place cannot be reached or no longer holds the content, the command fails and names the place. The revision stays.
- When git cannot read a place, at `add` or at `show`, the message repeats the line in which git, or the ssh program that git starts, says why. The line is in English and holds no login.
  - A warning does not take its place. When git prints nothing but warnings, the message gives its exit status.
  - When ssh fails, git ends with a line of its own, such as `fatal: Could not read from remote repository.` When a connection breaks, it can be `fatal: the remote end hung up unexpectedly`. A reason of ssh that Loom knows stands in place of that line.
  - With no such reason, the message gives the line with which git ends, whichever it is. On a line of its own follows the last line of ssh that holds a letter or a digit, as `The last line before it: ...`, unless that line belongs to a warning that Loom knows. After a warning in a frame, each line that is no known reason counts as part of the warning.
  - A line that starts with `remote:` is text of the server. It follows in this way only when git ends with `fatal: Could not read from remote repository.`
- `loom artifact list` and `loom artifact facts` read the store only.
- A run and the editor refuse a pointer for now. A snapshot lists a pointer and holds no file for it.
- A git commit needs the `git` program, for `add` and for `show`. No other command needs it.

**Captures.** A capture has the storage kind `file`, and the fact `loom.source` holds the address as typed. `show` prints the stored copy, also when the page has changed or is gone. The media type is the one that the server names, without the characters that the next paragraph lists. It is `application/octet-stream` when the server names none, and `--media-type` wins over both. Loom follows at most ten redirects, and only to `http` and `https` addresses. An answer that is no success, and a page with no content, make the add fail.

**Text of a server.** No message of Loom and no fact holds a control character, a terminal code or a character that changes the direction of the text from a server. The content that `show` prints stays as the server sent it.

**Logins.** Loom stores no login, and writes none into a message.

- For git, Loom runs the `git` program of the computer, so its settings, its credential helpers and your ssh keys apply. Git asks no question: a login that needs a prompt makes the command fail. So an ssh key with a passphrase needs an ssh agent.
- For a registry, Loom reads the login files of docker and podman, and writes none. It reads `config.json` in `DOCKER_CONFIG`, else in `~/.docker`, and then the file that `REGISTRY_AUTH_FILE` names. With no `REGISTRY_AUTH_FILE`, it reads `containers/auth.json` in `XDG_RUNTIME_DIR` and then in `XDG_CONFIG_HOME`, else in `~/.config`. A file that Loom cannot read a login from is passed over. When the registry then refuses the read, the message names that file. It also names a file whose helper for every registry Loom could not ask.
  - The first file that holds a login that fits the source wins.
  - A file can hold several logins for one registry, each for a path in it, such as `example.com/charts`. A login for another path is never sent.
  - A login file may name a credential helper, a program `docker-credential-<name>`, which Loom then runs. A helper is asked for a registry and never for a path.
  - In one file, Loom goes through these in order:
    1. The helper that `credHelpers` names for the registry.
    2. The entry for the repository, or else for the longest path above it.
    3. The helper for every registry, under `credsStore`.
    4. The entry of the whole registry. With no entry under the name of the registry, an entry with a scheme, such as `https://example.com`, stands here.
  - The first of these that the file has decides, so the helper of step 1 is asked alone. The helper for every registry is the exception: when it has no login, or is not on the computer, step 4 follows. When what decides gives no login, such as an empty entry, Loom goes on to the next file.
  - For Docker Hub, the name in these steps is `docker.io`. What a file holds under an older name, such as `https://index.docker.io/v1/`, `index.docker.io` or a key with a scheme like `https://docker.io`, counts only when it holds nothing under `docker.io` that fits the source.
    - The helper for every registry is asked under `docker.io` and then under `https://index.docker.io/v1/`. It is not asked under the old address when `credHelpers` names another helper for that address.
    - A helper that `credHelpers` names under `https://index.docker.io/v1/` is asked alone, before the helper for every registry, when the file holds nothing under `docker.io` that fits the source.
    - In step 4, only one entry under an older name counts: `https://index.docker.io/v1/` first, then `index.docker.io`.
- A web page is read without a login.
- A source with a password is refused. So is a user name in a web or OCI address, also in `git+https://` and `git+http://`. `git+ssh://git@example.com/tool.git@main` is taken.

> **A secret in the query of a web address is kept.** Loom cannot tell it from any other part. It stores the source with the revision for good, and `loom artifact facts` shows it. Do not add a signed link that must stay secret.

**Limits and encryption.**

- One read of a web page, of a commit or of a manifest ends after 60 seconds.
- A web page has at most 100 MiB. A commit object or a manifest has at most 4 MiB.
- Loom asks a git server for a commit without its files. A server can send them in spite of that. So a download by git stops when it has more than 100 MiB, and the command fails and names the place and the limit.
- On Linux, git is also stopped when it and the programs that it starts use more than 1 GiB of memory together. The command fails and names the place and the limit. So a server cannot fill the memory, for example with a long list of names, which has no other limit of size.
- Git uses only the transports `https`, `http`, `ssh` and `file`.
- A registry on `localhost`, `127.0.0.1` or `::1` is read with plain `http`. Every other registry is read with `https` only, and so is each address on another computer that it sends Loom to.
- A web page and a git repository are read over plain `http` when the source says `http://` or `git+http://`, from any computer. So is each of them when a redirect of the server leads to an `http` address, also from an `https://` or a `git+https://` source. Nothing then proves who sent the content. To make git follow no redirect, set `http.followRedirects` to `false` in your git settings.

## Memory

A workflow declares its memory in the `memory` block of its manifest. Each memory has a description, and a memory that a step writes through is marked with `write`. A run binds a memory to a project artifact when it starts:

```
./loom artifact edit team-lessons -m "The first lessons."
./loom start workflows/deep-research "<question>" --memory recall=team-lessons
./loom status <run>                         # names the memory, the revision and its digest
```

- `--memory <memory>=<name>` binds the newest revision that counts. A revision counts when a person made it, or when the run that wrote it is delivered. A draft of a run that was abandoned counts too, once a person approved it as it was in a run that went on from there. `--memory <memory>=<name>@<revision>` binds that revision, whoever made it.
- The run keeps that revision to its end. Every step that takes the memory receives its content in the field `memory` of the bundle, or the place of its file, also when a newer revision is added meanwhile.
- Loom refuses a memory that the workflow does not declare, a memory named twice, a run's own artifact, and a name or a revision that does not exist. It also refuses a revision that is a pointer, and one that the memory does not take ("Files that are no text"). A memory with `write` also takes a name with no revision yet.
- A step writes the next revision of the bound project artifact when an artifact in its envelope names the memory in its field `memory`. The end record of the step names the memory in the field `memory` of that artifact.
- The run start record lists the bound memory under the key `memory`, with the `artifact`, the `revision` and the `digest` of each.
- The old names are refused, each with an error that names the new word: the manifest key `slots`, the flag `--slot` and the envelope field `slot`.
- A run stored before the rename is still read. Its stored manifest may declare its memory under `slots`, and its run start record may list its bound memory under `slots`. Such a run, also one that waits at a gate, goes on: its steps receive their memory and write through it, and `loom status` names it.

Every workflow in the repo declares the memory `recall`. Only the recall workflow marks it with `write`. Its content is a JSON object with a list `lessons`. Each role of the research, CVE and tender workflows puts the `text` of each lesson into its prompt. The stub makes no use of the content.

## The prompt of a run

`loom start` takes the flag `--prompt "<text>"`, before or after the question. It adds a text of the person to the input of the run, beside the question:

```
./loom start workflows/deep-research "<question>" --prompt "Use primary sources where they exist."
```

- The input of the run is then `{"question": "<question>", "prompt": "<text>"}`. A step that takes the input `prompt` receives it in its bundle. With no flag, the input has no field `prompt`. The text is also the artifact `<run>/prompt` ("Artifacts and revisions").
- Loom stores and passes the text unchanged. It does not read it.
- Loom refuses an empty text, a text that holds only spaces, a text that is not valid UTF-8, and a second `--prompt`. It then creates no run.
- Every workflow accepts the flag, but only `recall` has a step that takes the prompt. In the other workflows of the repo the text is kept with the run and reaches no step.

## Snapshots

A workflow that learns from feedback never reads the feedback table (ADR 0008). It reads a snapshot (`docs/snapshots.md`). A snapshot is a frozen copy of the feedback and the run records of one workflow. Loom makes it when the run starts, and the run records what was frozen.

`docs/snapshots.md` says why Loom has snapshots and how they work, stage by stage. This section holds the commands and the fields.

A workflow declares in its manifest that it reads a snapshot:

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
- A step that reads the snapshot names, in its field `snapshot`, the argument of its function that takes the snapshot folder. Only an agent or process step names one.
- The name of the argument holds lowercase letters, digits and underscores, starts with a letter, and has at most 64 characters. It is not `bundle`, and it is not a name in the `secrets` of the same step.
- Loom refuses a step that names an argument in a manifest with no `snapshot` block. A block that no step reads is allowed.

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

When the run is created, Loom writes one file, the frozen file, and stores it under its digest in the artifact folder. The file is the artifact `<run>/snapshot` of the run, and its `loom.why` names the workflow to learn from. `loom artifact show <run>/snapshot` prints it. The frozen file never changes. A feedback record that a person adds later is not in it. The run start record names the workflow and the digest, in the field `snapshot` of its attributes. `loom status <run>` prints one line for them:

```
snapshot  <workflow>, digest <digest>: <artifact folder>/<digest>
```

The frozen file is one JSON object with four fields:

- `workflow` is the name of the workflow to learn from.
- `runs` lists every run of that workflow, in any status, in the order of creation. Each entry holds `id`, `status`, `module_digest`, `input`, `created`, `memory` and `journal_end`. `memory` is an object by the name of each memory. For each memory that the run bound, it holds the `artifact`, the `revision` and the `digest`. A run whose start record lists its bound memory under `slots` gets it under `memory` here too. The recall step also reads a frozen file made before the rename, whose runs list it under `slots`. `journal_end` is the number of the last journal record of that run when the snapshot was frozen.
- `feedback` lists the feedback records of those runs, in the order of the store. Each entry is the record in the JSON format of a feedback record, with its `id`, its `time`, and the `run` and the `step` that it belongs to. A record on an artifact names it in `target.artifact` as `sha256:<digest>`. A record on a gate names the run and the gate in its target. A record that Loom marked as failed keeps its mark.
- `revisions` is an object by the name of each project artifact that the new run bound to a memory. Each value lists every revision of that project artifact, whoever made it. Each entry holds `revision`, `digest`, `maker`, `time` and `why`. The entry of a pointer also holds `storage_kind`, `git` or `oci`, and its `digest` is the content id. `maker` is `person` or `<run>/<step>`. A memory with `write` that is bound to a new name gives that name with an empty list. A run that bound no memory gets an empty object.

The frozen file holds no time of its own. So two runs that freeze the same content name the same digest, and the artifact folder holds the frozen file once.

A step that names a snapshot argument receives the snapshot as a folder, beside the bundle:

```
snapshot.json             the frozen file
journals/<run id>.jsonl   the journal of one listed run
artifacts/<digest>        the content of one artifact
```

- `journals` holds one file for each listed run. Each line is one JSON object with `seq`, `time`, `event`, `step`, `attrs` and `body`. The lines are in the order of the journal, and they end at the record that `journal_end` names. The model call entries are lines like any other, with the digests and the sizes of their bodies. The folder holds no request body and no reply body of a model call.
- `artifacts` holds one file for each artifact that a listed feedback record points at, and one for each listed revision that is not a pointer. Loom calls no repository and no registry for a pointer. `<digest>` is the name of that file in the artifact folder, with no `sha256:` before it. An artifact that no listed record and no listed revision points at is not in the folder, also when a listed journal names it.
- Loom writes the folder again for each launch of such a step, and removes it after the launch. It builds the folder from the run start record, so every launch of a run gets the same content.
- Loom passes the folder as `--<argument> <absolute folder>`, with each underscore of the argument written as a hyphen. The function takes an argument of the Dagger type `Directory`.
- A step that names no snapshot argument gets the bundle only.
- Loom reads no journal body and no artifact content. It passes them unchanged.

The manifest of the stub has no `snapshot` block. `test/modules/read-snapshot` has the function `run`, which takes the bundle and the folder as `records`. It reads `snapshot.json` and returns the name of the workflow and the ids of the feedback records. It calls no model. No step of the stub names it. An integration test calls it through a workflow of its own.

`modules/snapshot` holds the tools through which a model reads a snapshot folder (the spec `snapshot-tools`). Its object `Snapshot` holds one field, `folder`, of the type `Directory`. The tools know no workflow and no journal format, so they read any folder the same way. They have three functions:

- `files(start)` lists the files of the folder and of its sub-folders, sorted by path. Each line gives the size of one file in bytes and its path from the top of the folder. The result says how many files the folder holds.
- `read(path, start)` returns the text of one file from the character `start` on. The first lines name the path, which characters the result holds and how many characters the file has. A path that is no file of the folder, or that leaves the folder, gives a text that says that the folder holds no such file.
- `search(text, path, start)` finds a plain text, with no pattern language and no regard to case. Each line gives one place: the path, the position in characters and up to 80 characters on each side, on one line. `read` takes the position as its start. `path` names one file, or a folder whose files are searched. An empty text gives a text that says that a search needs a text.

The limits of one call: `files` lists at most 300 files, `read` returns at most 20,000 characters and 40,000 bytes, and `search` gives at most 50 places. A result that stops at a limit names the start of the next call. Each result stays under 48,000 bytes, because Dagger cuts a longer tool result. No function fails on a wrong path or an empty text. The functions are plain Python in `folder.py`, which imports nothing of Dagger, so their tests in `modules/snapshot/tests` run with no engine.

## The recall workflow

`workflows/recall` holds the workflow `recall` (ADR 0012): its manifest `workflow.json` and its step module `modules/distill`. A run distills the feedback on the runs of one workflow into lessons, which the roles of that workflow read through their memory `recall`. A person starts a run on command, or through an automation of `loom-platform` that this person wrote (ADR 0050):

```
./loom start recall <workflow> --memory recall=<project artifact> --prompt "<text>"
```

- The question names the workflow to learn from, as for any workflow that reads a snapshot. The module names no workflow of its own choice.
- `--memory recall=<project artifact>` binds the earlier lessons. A name with no revision yet starts with no lesson. `--prompt` is optional: its words go into the prompt of the distiller.
- The step `distill` reads the snapshot folder and the earlier lessons. Its model, Opus 5.5 at the effort `high`, reads the folder with the three tools of `modules/snapshot`. It has at most 40 model calls.
- The model gives its reply with six reply tools, which are functions of the recall module: `keep`, `change`, `drop`, `newLesson`, `link` and `setAside`. One call gives one entry of the reply, so each entry has a JSON Schema. A call changes nothing. The step reads the calls from the conversation. The model gets these nine tools and no other.
- Code checks the reply whole. A failed reply goes back to the model once. Then only the calls after the second request count. A second failure ends the step as `invalid`.
- The step returns `lessons.json` through the memory `recall`, as the next revision of the project artifact, and `review.md`, the review text. Code writes the why of each.
- The run then waits at the gate `review`. A person answers `approve` or `revise`, on the command line or on the Plannotator page that shows `review.md`. `approve` delivers the run, and its revision counts for later runs. `revise` runs `distill` again with the comment, from the same earlier lessons. A run writes at most three drafts.

The recall artifact is one JSON object with three lists:

- `lessons`: each lesson has an `id` of the form `lesson-<n>`, `observed`, `why`, `scope`, `records`, `text` and `expects`. A role of the workflow reads only the `text`. Code gives each new lesson an id that no revision used. It skips a revision that is a pointer, which holds no lessons in the snapshot folder.
- `links`: each entry links a `record` to a `lesson`.
- `set_aside`: each entry names a `record` and the `reason` why it fits no lesson.

A new record is a comment or a correction of the frozen file that no lesson, no link and no entry of `set_aside` names. The reply gives one of three decisions for each earlier lesson: `keep`, `change` with a reason, or `drop` with a reason. It puts each new record in one of three ways: in a new lesson, in a link to an earlier lesson, or in `set_aside` with a reason. The records of a dropped lesson are set aside with the reason of the drop.

The count of a lesson is two numbers: of the reviewed runs that had the lesson, in how many a linked record still came. Code computes it from the frozen file each time, and no file stores it. The prompt and the review text show it.

A run ends as `invalid` before any model call when it bound no memory, or when the step cannot read the snapshot or the earlier lessons. Such a run is abandoned. `loom status <run>` shows the error.

When no comment and no correction is new, there is nothing to learn, and that is no fault. The step ends as `escalate` before any model call, and the run is delivered. The lessons stay as they are, and nobody is asked. `loom status <run>` shows the sentence `says`, which tells so. So an automation can start the workflow also on a day with no correction.

## The CVE workflow

`workflows/cve` holds the workflow `cve-severity`: its manifest `workflow.json` and its step module `modules/rate` (`docs/milestones/2-feedback/recall-test.md`). A run gets one CVE as one JSON object: `{"id": "...", "title": "...", "text": "..."}`. The role reads no other field of the object. Its one step, `rate`, gives the CVE a severity on the four-point scale of Red Hat: `low`, `moderate`, `important` or `critical`. The step offers the model one tool, `answer(severity, reason)`, and the model answers with one call of it. Code checks the answer. It takes a severity in any letter case and stores it in lowercase. A failed reply goes back to the model once, and a second failure ends the step as `invalid`. A first answer that passes costs one model call. The model is `claude-sonnet-5-5` at the effort `high`. The step returns `rating.json` with one item, the severity and a reason. The workflow has no gate and no web search. The workflow declares the severity as the field `severity` that a person corrects, and it reads lessons through the memory `recall`. Its tests are in `workflows/cve/modules/rate/tests`. The look 1 results and dataset details are in `docs/milestones/2-feedback/cve-look-1/`.

## The tender workflow

`workflows/tender` holds the workflow `tender-sort`: its manifest `workflow.json` and its step module `modules/sort` (`docs/milestones/2-feedback/policy-test.md`). A run gets one public procurement notice as one JSON object: `{"id": "...", "title": "...", "text": "...", "fields": {...}}`. Each value of `fields` is a text, a number or null. The role reads no other key of the object. Its prompt shows a field with no value as `none`. Its one step, `sort`, puts the notice into one of four bins: `alder`, `birch`, `cedar` or `maple`. The names of the bins say nothing about the notices. A fixed rule decides the bin, and the agent knows the rule only through its lessons. The step offers the model one tool, `answer(bin, reason)`, and the model answers with one call of it. Code checks the answer. It takes a bin in any letter case and stores it in lowercase. A failed reply goes back to the model once, with what is wrong and the names of the four bins. A second failure ends the step as `invalid`. A first answer that passes costs one model call. The model is `claude-haiku-5-5` at the effort `high`. The step returns `bin.json` with one item, the bin and a reason. The workflow has no gate and no web search. The workflow declares the bin as the field `bin` that a person corrects, and it reads lessons through the memory `recall`. Its tests are in `workflows/tender/modules/sort/tests`. The look 1 results and dataset details are in `docs/milestones/2-feedback/policy-look-1/`.

## The advisory workflow

`workflows/advisories` holds the workflow `advisories`: its manifest `workflow.json` and two step modules, `modules/program` and `modules/score`. A run takes one published security advisory and says how bad it is for one project (the spec `advisory-workflow`).

What the project runs is a list that a person wrote, a JSON object with services and their packages. `example-inventory.json` is one, for a made-up company. List the packages that are installed, as a lock file names them. An advisory about a part of a framework names the part, such as `activestorage` and not `rails`, and a part that is not on the list is not found. Store the list once, and again after each change:

```
./loom artifact add what-we-run workflows/advisories/example-inventory.json -m "What we run."
echo '{"lessons": [], "links": [], "set_aside": []}' > lessons.json
./loom artifact add lessons-advisories lessons.json -m "No lesson yet."
```

The second artifact holds the lessons. It starts empty, so that every run can be started in the same way, also before the first lesson.

The question of a run is one advisory in the form of [GitHub's list](https://docs.github.com/en/rest/security-advisories/global-advisories). This starts a run for one of them:

```
id=GHSA-jfh8-c2jp-5v3q
./loom start advisories "$(gh api /advisories/$id | jq -c '{ghsa_id, cve_id, summary, description, severity, cvss, cwes, published_at, updated_at, withdrawn_at, vulnerabilities}')" \
  --memory inventory=what-we-run --memory score=score-$(echo $id | tr A-Z a-z) --memory recall=lessons-advisories
```

- `--memory score=score-<GHSA id in lowercase>` names the artifact that holds the scores of this advisory. A later run about it writes the next revision. Any other name is refused, and the error says the right one.
- `--memory recall=<project artifact>` gives the run the lessons of the recall workflow. It is optional. Loom refuses an artifact that does not exist yet.
- **`match`** is a program with no model. It compares the packages and the versions, by the rules of npm, pip, Maven, NuGet, RubyGems, Composer, Go, Rust and GitHub Actions. When the project runs no affected version, the run ends there with no model call and no score, and its output `says` why. A version that cannot be compared counts as one that may be affected.
- **`score`** asks the model, `claude-sonnet-5-6` at the effort `high`, for the severity, one sentence of reason, and a doubt. The severity is one of `low`, `moderate`, `important` and `critical`. The reason also says what the model took for granted. A doubt is a missing fact that decides whether the severity is `critical`. The text of the advisory is given as data, and the packages and the services come from `match`.
- **`file`** is a program. It writes the score through the memory `score`, as an artifact of the kind `advisory-score` with the fields `severity`, `package`, `advisory`, `affects` and `why`. When the severity is `critical`, or the model has a doubt, the run then waits for a person.
- **`check`** is the gate for these. `approve` lets the score stand. `send back` has it scored again, with every comment of the run. A run scores an advisory at most six times.

`GET /api/artifacts?kind=advisory-score&sort=-severity` lists the scores, the worst first. A score that waits at the gate is among them, and `about` in `GET /api/gates` names it. A person corrects a severity there with `POST /api/feedback`. A run of `recall` over the workflow `advisories` makes lessons of the corrections, and the next runs read them.

```
./loom serve                                # runs what was started, in another terminal
./loom status <run>                         # the question, when the run waits
./loom answer <run> "send back" --comment "The importer reads files of two known suppliers only."
./loom artifact show score-<id>             # the score
./loom start recall advisories --memory recall=lessons-advisories
```

A score of an advisory costs one or two cents with this model (24 December 2026).

## The shared package of the roles

`modules/role` holds the code that every role shares (ADR 0015). It is a plain Python package, `loom_role`, and no Dagger module, so `dagger.toml` does not list it. `chat.py` runs one conversation with a model on the Dagger engine. `role.py` checks a reply, sends a failed check back to the model once and builds the envelope of a step. `lessons.py` reads the lesson texts of the memory `recall` and builds the part of a prompt that holds them. `role.py` and `lessons.py` import nothing of the Dagger SDK, so their tests in `modules/role/tests` run with no engine. A module names the package in its own `pyproject.toml`: `loom-role` in its dependencies, and `loom-role = { path = "../../../../modules/role" }` under `[tool.uv.sources]`. No module holds a copy of this code.

## The code of a repo

Some steps and a package let a workflow change the code of a repo (ADR 0047). The spec `repo-code` holds the exact behaviour. The workflow `fix-bug` uses them all: from the text of a bug to a change that passes the tests. It pushes nothing.

```bash
loom artifact add shop shop.json -m "What Loom needs to know about the shop."
loom start fix-bug "An expense of 12.5 is in the report as 12.05." --memory repo=shop
loom up
loom artifact show <run>/check.md
loom artifact show <run>/change.patch > change.patch
```

`shop.json` is described below. The file of connections needs a connection `forge` to GitHub with the act `read` ("Calls to the outside"). `git apply change.patch` puts the change on the commit that it names.

**What a person writes about a repo** is one JSON object, a project artifact that a run binds to its memory `repo`:

```json
{
  "repo": "acme/shop",
  "image": "docker.io/library/python:3.14-slim",
  "setup": "pip install -e . pytest",
  "test": "pytest -q",
  "hosts": ["pypi.org", "files.pythonhosted.org"]
}
```

| Key | What it says |
|---|---|
| `repo` | The repo, as `owner/name`. |
| `image` | The image in which its commands run. It has `sh`, `timeout` and `base64`, as the usual images have. |
| `test` | The command that runs the tests. It ends with an error when a test fails. |
| `branch` | The branch to begin from. Left out, it is the default branch of the repo. |
| `setup` | A command that runs once before the tests, such as an install. What only it changed is no part of a change. |
| `hosts` | The package servers that a command may reach. Left out, a command reaches nothing. |
| `test_files` | More patterns of files that belong to the tests. The usual names are known, such as `tests/`, `test_*.py`, `*_test.go` and `*.spec.*`, and so is a file with another name that holds tests of a usual framework. A pattern with `!` before it says that a file is no test: `"!shop/spec"` for a folder with code of the product. |

- `modules/code-fetch` is a process step. It reads the newest commit of the branch through the connection `forge`, and gives `base` (the repo, the branch and the commit) and `source.tar.gz` (the files). Only this step has a way to the repo. The folder of a submodule is empty, and `base.submodules` names it. A file that git LFS holds is its short pointer.
- A **change** is the artifact `change.patch`, of the kind `change`. Its first two lines name the repo and the commit, and the rest is what `git diff --binary` prints. `git apply change.patch` puts it on that commit. It is always the whole change since the commit. What the setup wrote is not in it, and neither is a new file or folder that a run of the tests writes, such as a report or `target/`, nor one that the `.gitignore` of the project names. `summary` names these. It has 5 MB at most: a larger one ends the step as `invalid`, and the reason names the largest files.
- `modules/code-build` is an agent step: a model changes the code (ADR 0049). It has the tools `read`, `search`, `edit` and `command`. Each text that the step takes goes into the prompt, marked as data: the question, a plan, a comment of a person. It reads lessons from the memory `recall`. When the step takes a `change.patch`, the model goes on from it. The step gives `change.patch`, `summary` (what the model says that it did), `changed` (the files) and `spent` (turns and dollars). The `config` of the step may set these:

| Key | Default | What it says |
|---|---|---|
| `model` | `claude-sonnet-5-6` | One of the models in `modules/code-build/src/code_build/work.py`, because the limit in dollars needs a price. |
| `effort` | `medium` | How much the model thinks. |
| `turns` | 80 | The most calls of the model. |
| `minutes` | 20 | The most time with the model, and 25 at most. The setup before it has 10 minutes. The two together have 25, so a slow setup leaves the model less: `loom serve` ends a launch after 30 minutes, and then nothing of it is kept. |
| `dollars` | 2 | The most that the model may cost, by the list prices. |
| `instructions` | none | More rules of the workflow, after those of the step. |

  A step that reaches a limit ends as `limit`. `loom status` says which one, and `change.patch` holds the work so far. In `fix-bug` the run then ends, and nothing proves that change.
- `modules/code-check` is a process step that proves a change (ADR 0048). It takes the memory, `base`, `source.tar.gz` and `change.patch`, and believes no model. It runs the setup and the tests on clean copies: without the change, and with it. When the change passes and touches a file of the tests, they run again with these files as they are at the commit. When it touches a file that can say which tests run, such as a `Makefile` or a `package.json`, they run once more with that one as it is at the commit too. In a Rust file with code only what is under `cfg(test)` or an attribute such as `#[test]` is put back. The setup and each run of the tests have 6 minutes. It gives `result` for a program and `check.md` for a person, with the output of each run.

| Verdict | What it means | The step ends as |
|---|---|---|
| `passed` | The tests pass with the change. | `done` |
| `failed` | They do not, or no test ran. | `invalid` |
| `weakened` | They pass only with the change's own version of the test files, or fewer tests run, or more are left out than before. The reason names the files. | `invalid` |
| `does-not-apply` | The change does not fit on its commit. | `invalid` |
| `empty` | The change holds nothing. | `invalid` |

  It counts the tests of pytest, unittest, `go test -v`, cargo, jest, vitest, mocha, rspec and `node --test`. When a command starts two of them, each is compared with itself. The first tests of a repo are `passed` when they pass, and the check says that there was none before. With another output, such as that of `go test` without `-v`, it says that nobody counted them. A file that the test command names, such as `scripts/test.sh`, belongs to the tests. When it is code, as in `cc shop.c`, `"!shop.c"` in `test_files` says so. The check names a changed `Makefile`, `package.json`, `pyproject.toml` or another such file, and asks the person to read it. When the code did not load before the change, it says how many more tests are left out with it, because these may be old ones. It asks the person to read data of the tests, such as `fixtures/total.json`, and an example in the code that may run as a test, too. A feature that changes what an old test asks for is `weakened` too: a person decides that.
- `modules/code` is the plain Python package `loom_code`, for the steps that work on such code. `about.py` reads the memory, `change.py` reads and writes a change, `proof.py` counts the tests and finds the verdict, and `box.py` holds the containers. All but the last import nothing of the Dagger SDK. The commands of the project run on a plain folder, with no `.git` in it.

## Calls to the outside

A step reaches a service outside Loom through the gateway of `loom serve`, and never holds the key (ADR 0033). It takes two things: the workflow says what the step may do, and a person connects the account.

**In the workflow,** a step lists `grants`:

```json
"grants": [
  {"connection": "forge", "acts": ["read", "open-pull-request"], "on": ["acme/shop"]},
  {"connection": "forge", "acts": ["push"], "on": ["acme/shop#loom/{run}"]},
  {"hosts": ["pypi.org", "files.pythonhosted.org"]}
]
```

- An entry of `on` covers the thing that it names and every part of it after a `#`: `acme/shop` covers `acme/shop#main`. An entry that ends in `*` covers all that begins with the text before it. `{run}` stands for the id of the run.
- An entry of `on` or `hosts` may read a value of a memory: `{memory:repo/repo}` is the value at `/repo` in the memory `repo` (ADR 0046). So a person says once, in the artifact that they bind, which repo a step may read and which hosts it may reach. The step takes that memory. In `on` the value is one plain name, with no space and none of `*`, `#`, `{` and `}`. In `hosts` the entry is the value and nothing else, and the value is a list. A list that is empty or not there gives no way out. `loom start` refuses a memory that is bound to nothing, and a revision that a run or a program made. `loom go-on` checks the same for the memory that the new run is bound to. `loom check` refuses a memory with `write`.
- `hosts` is for reads with no key, such as packages. An entry is a plain name with no scheme and no `*`, and may have a port.

**On the computer,** a person writes `~/.config/loom/connections.json`, or the file that `LOOM_CONNECTIONS` names:

```json
{"connections": {
  "forge": {
    "connector": "github",
    "credential": "cmd://gh auth token",
    "acts": ["read", "push", "open-pull-request"],
    "on": ["acme/*"],
    "workflows": ["ship-it"]
  }
}}
```

- `credential` says where the key is found, and is never the key: `env://NAME` in the environment of `loom serve`, `file://PATH`, or `cmd://COMMAND`. It is read at each call and has at least 8 characters. A command has 30 seconds and no terminal, so it cannot ask for a passphrase there.
- `acts` is the most that any workflow may do through the connection. `on` and `workflows` limit it further, and may be left out.
- `url` is the address of the service. It is `https`, except on this computer.
- `loom start` refuses a workflow with a grant that the file does not cover, and one for GitHub on something that is not written `owner/name`. An entry `*` in `on` of a grant means everything that the connection allows. `loom check` does not read the file.

| Connector | Acts | On |
|---|---|---|
| `http` | The methods, such as `GET` and `POST`. A `HEAD` is a `GET`. | The path, such as `/items*`. `url` is required. The key goes out as a bearer token, as the password of `user`, or as the value of `header`. |
| `github` | `read`, `push`, `push-tag`, `delete-branch`, `open-pull-request`, `edit-pull-request`, `comment`, `merge` | `owner/repo`, or a part of it: `#main` for a branch, `#tag/v1`, `#pull/7`, `#issue/7`. With no `url` it is github.com, and a server of your own has `url` and, if it differs, `api_url`. |

`push` makes or moves a branch, by force too. git reads the list of branches before a push, so a step needs `read` as well. A grant to push on a whole repo covers `main`. The connector refuses what it does not know: GraphQL, git LFS, and writing files or branches over the REST API. So `gh` does not work in a step, and git and curl do.

**In the module,** the function `run` takes the argument `connection_<name>`, with `_` for a `-`, and the argument `gateway_proxy` when the step has `hosts`. Both are Dagger secrets that hold an address for this launch. The module sets them on its container:

```python
box = box.with_secret_variable("LOOM_CONNECTION_FORGE", connection_forge)
box = box.with_secret_variable("HTTPS_PROXY", gateway_proxy)
```

In the container, git and curl then use the address in place of that of the service:

```sh
git config --global url."$LOOM_CONNECTION_FORGE/".insteadOf https://github.com/
git clone https://github.com/acme/shop.git
curl "$LOOM_CONNECTION_FORGE/api/v3/repos/acme/shop/pulls" -d '{"title": "...", "head": "...", "base": "main"}'
```

- The address ends with the launch. A step that writes it into a file that it hands over gives away nothing that still works.
- A refused call gets the status 403 and the reason as its text. `git push` prints only the status, and the reason is in the journal.
- A step that wants its plain `http` reads on record sets `http_proxy` as well, such as for `apt`. Calls to its connections still work then.
- The gateway follows no redirect, and drops the cookies of a reply. It replaces the key in a reply with asterisks, also when the service sends it as base64 or escaped for a URL, for JSON or for HTML. To do so it holds back the last bytes of a reply, as many as the key in its longest form, until more arrives or the reply ends. It does not send a `Range` header on, so a step always gets a whole reply. It also replaces the keys that GitHub puts into a reply of its API, so a link to a file of a private repo does not work: read the file through the API or with git.
- A read from a named host stays encrypted, so the journal holds its host and its sizes. A name that leads to this computer or into a private network is refused, unless `hosts` names that address itself (ADR 0034). A read for another site than the host that the connection names is refused.
- `hosts` may hold `*`, which is every public host, and `*.example.org`, which is every host under that name. The step `research` of `deep-research` has `*`, because its model chooses the pages.
- The network of a step is closed, so a step that does not use its addresses reaches nothing ("The engine").
- Each call is in the journal, as `loom.outside_call.start` before it goes out and `loom.outside_call` after. `loom status <run>` shows each on a line. The reply is kept in `loom.db` by its digest, up to 64 MiB.
- `secrets` in a manifest works as before, and gives the step the key itself.

### A call of a program

A program that is no step, such as the check of an automation, asks the engine to make the call (ADR 0045). It needs no key, and the rules are those of a step:

```sh
curl http://127.0.0.1:7420/api/outside-calls -H 'Content-Type: application/json' -d '{
  "actor": {"kind": "automation", "name": "new advisories", "for": {"kind": "person", "name": "local"}},
  "grants": [{"connection": "forge", "acts": ["read"], "on": ["acme/shop"]}],
  "method": "GET", "connection": "forge", "path": "/api/v3/repos/acme/shop/pulls"}'
```

It answers `{"call": "o-3fa91c22b071", "outcome": "passed", "status": 200, "headers": {...}, "body": "..."}`. `status` is that of the service, so a page that the service does not have is a 200 with `"status": 404`.

- For a read with no key, `url` takes the place of `connection` and `path`, and a grant names `hosts`. Only `GET` and `HEAD` go to a host.
- `headers` is an object of texts. The body is `body` for text or `body_base64` for bytes, in the request and in the answer. A request has at most 32 MiB. A read by `url` sends no body, no `Authorization` and no `Cookie`.
- `keep_reply` set to `false` keeps the reply out of `loom.db`, such as for live data. The journal then holds its digest and its size.
- The program says who it is and what it may do, and Loom believes it. The file of connections still limits it, and a connection with `workflows` is closed to it. The key is read in the process of `loom up` or `loom view`.
- The gateway follows no redirect. The program gets the `Location`, and asks again.

| Status | When | In the journal |
|---|---|---|
| 200 | The service answered | yes |
| 400 | The request is not well formed | no |
| 403 with a `call` | No grant or no connection covers the call, and nothing went out | yes |
| 403 with no `call` | A web page sent the request, which has an `Origin` or a `Sec-Fetch-Site` | no |
| 502 with a `call` | The service gave no answer, the key or the file of connections could not be read, or the reply broke off, had more than 64 MiB or took more than two minutes. `outcome` is `failed` or `cut`. | yes |

`loom calls` lists these calls, because they belong to no run. One with `no end` was under way when you asked, or Loom stopped in the middle of it. It may have reached the service.

## What a run costs

Loom works the cost of a run out from its model calls, when somebody asks. `loom status <run>` shows it on the line `cost`, and `GET /api/costs` gives it to a program:

```sh
curl -G http://127.0.0.1:7420/api/costs --data-urlencode 'started_by=automation:new advisories' --data-urlencode 'since=2026-12-24T00:00:00+01:00'
```

```json
{"currency": "USD", "cost": null, "known_cost": 0.4213, "calls": 14, "open_calls": 0,
 "unknown": [{"model": "some-model", "calls": 2, "why": "the list of prices does not name the model"}],
 "runs": [{"run": "r-3fa91c", "workflow": "advisories", "status": "delivered", "started": "...", "started_by": {...},
           "cost": 0.4213, "known_cost": 0.4213, "calls": 12, "open_calls": 0, "unknown": []}]}
```

- **`cost` is `null` when the cost of one call is not known,** and never 0 for that reason. `known_cost` is the sum of the others, and `unknown` says why. A program that holds a budget decides what it does then.
- **While a run works,** the cost is that of the calls that have ended. `open_calls` are the others. When Loom stopped in the middle of a call, its cost is not known.
- **A run from before Loom recorded model calls has no known cost.** Each conversation of it counts as one call, and `model` is empty.
- **`since` goes by the start of a run.** So a run counts whole, on the day on which it was started.
- **The cost of a run holds that of its inner runs.** `started_by` finds the outer one. `started_by=automation` finds the runs of every automation.
- **These are list prices,** from `internal/kernel/prices.json` as it was on the day of the call. The bill can differ: by a discount, by a price that changed after the date of the list, and by what a reply that broke off had taken. An error reply counts as free. Costs outside the model, such as a search service, are not in it.

## The engine

Loom runs each step and each page on a Dagger engine of its own, a container named `loom-engine` with no network (ADR 0036). The first launch starts it, which takes some seconds, and it stays for the next run. The gateway of a running `loom` is its one way out. The spec `closed-engine` holds the exact behaviour.

- `loom engine remove` removes the container, its volume and its files under `~/.local/state/loom/engine/`. Loom touches no container and no volume without its own label.
- What a step tries past the gateway gets no answer. The journal names it as a refused `loom.outside_call`, up to 100 for a launch. It is in the journal of the run whose step tried it.
- The engine reads images through the gateway, from Docker Hub, `ghcr.io`, `registry.dagger.io` and `mirror.gcr.io`. `LOOM_ENGINE_HOSTS` adds hosts, with commas, such as `quay.io,*.quay.io`. A registry often serves the content of an image from another host, and the journal names the one that was refused. It reads from GitHub too while it builds a module, for a page, and for a step whose module is not on this computer.
- The code of a step module can have the engine read from those hosts with no grant, such as an image. A command in a container cannot. So take a module only from somebody you trust.
- Steps that run at the same moment, also of different runs, share a network inside the engine and can reach each other there.
- Loom builds the module of a step before the step runs, and only the containers of that build can read from `pypi.org` and `files.pythonhosted.org`. A step that installs a package itself needs a grant for its hosts. The reads are in the journal, with the engine as the actor. The modules that it calls through a generated Python client are built too. A module from elsewhere, or in another language, should call no module that needs packages, because Loom does not see that call.
- A command in a step module has to turn Dagger's own API off: `with_exec([...], disable_dagger_in_dagger=True)` in Python. `loom check` refuses a local module that does not, and one that calls such a module. It reads Python, Go, TypeScript and JavaScript, and follows the calls to other modules only from Python. So check a module in another language, and one that is not on this computer, yourself. The builtin tool `DangEval` is refused.
- The constructor of a module that a step uses runs while it is built, with empty values for the arguments that have no default. It takes only texts, secrets, files and folders there, and should do no work.
- When the engine stops, such as with the Docker service, the launch under way fails and the next one starts the engine again. The failed launch counts, so an engine that stops twice during one step ends the run. When the engine cannot start, `loom serve` ends with the reason, and the runs wait.
- The steps of a run are copied when it starts. So a run that began before its step got a grant in the workflow folder, such as one from before Loom closed the network, has no grant for what the step reads. `loom serve` passes it by, says so and leaves it waiting. `LOOM_ENGINE=open loom serve` finishes it, with every other run that is ready.
- The cache takes 20 GB at most, and shrinks when the disk has less than 10 GB free.
- `LOOM_ENGINE=open` runs the steps on the engine that Dagger uses, which `DAGGER_ENGINE` may name. Its network is open. `loom status` then shows `network   open`, and the journal holds the entry `loom.engine`. `DAGGER_ENGINE` alone changes nothing.
- `LOOM_ENGINE_NAME` gives the engine another name, such as for a test.
- The `loom` program also runs inside the container, so build it with `CGO_ENABLED=0`.

## Model calls

`loom serve` runs a proxy between the Dagger engine and the Anthropic API (ADR 0007). It takes Dagger's own tools out of every model call, except the ones that a step names in `builtin_tools` in the manifest. It records each model call in the journal: one entry before the call goes out, and one when its reply has ended or the call has failed (ADR 0021). The raw request and reply are kept in `loom.db`, compressed, and no header is kept (ADR 0022).

- The start entry, `loom.model_call.start`, names the call, the model, whether the reply streams, and the request by its digest and size. The stored request is the one that reached the model, without the tools that the step does not allow.
- The end entry, `loom.model_call.end`, holds the model, the status of the call, the HTTP status, the request id, the stop reason, the duration, the usage, and the reply by its digest and size. It holds the thinking of the reply apart from its text and its tool calls. A streamed reply and a JSON reply give the same entry, except for the times.
- The end entry also holds three things that nobody can work out later:
  - `first_word_ms`, the time from the sending of the call to the first word of the reply. It is missing when no word arrived.
  - `goes_on_from`, the earlier call of the launch that this one goes on from, and `changed`, the first thing that changed since: `model`, `tools`, `system`, `messages`, `settings` or `nothing`. A provider reads the start of a request from its cache only as far as nothing changed, so this says why a call missed the cache. Both are empty for a call that starts a conversation.
  - `prices`, the list prices of the model in US dollars for a million tokens, with the date of the list. `known` is `false` for a model that the list does not name. `long_prompt`, `fast` and `us_multiplier` are the other prices of the model. The `usage` of the call says which of them held. No sum is stored ("What a run costs"). The list is `internal/kernel/prices.json`, and it is only as new as its date.
- The status is `ok` for a reply that ended normally, `error` for an error reply or a model API that could not be reached, `refused` for a reply that called a tool the step does not allow, and `cut` for a stream that ended early.
- The proxy reads at most 256 MiB of a request body or a reply body. A longer request is not sent. A reply that is longer, JSON or streamed, reaches the step only up to 256 MiB and is then broken off. The call ends with the status `error`, and the journal keeps exactly the bytes that the step got, so nothing is shortened behind its back.
- A call whose start entry cannot be written is not sent, and the step gets an API error. A launch in which an end entry cannot be written fails, and the kernel retries it as any failed launch.
- A launch ends only once each of its model calls has ended, however the launch ended. So the end entry of each call comes before the end record or the retry of its launch. The wait ends early when the kernel stops, when the launch runs past its time limit, or when `loom serve` cuts the launch of a stopping run. Then the end entry of a call can come after the retry of its launch, or after the `loom.run.end` entry of its run. A call cut off when the kernel stops keeps only its start entry.
- The end record of a step still holds its conversations inline.

- The model key is `ANTHROPIC_API_KEY` in the environment of `loom serve`. A `.env` file is not read.
- The proxy listens at the door of the engine. With `LOOM_ENGINE=open` it listens on the Docker bridge address, and `LOOM_PROXY_ADDR` sets another address that the engine can reach.
- `ANTHROPIC_BASE_URL` in the environment of `loom serve` is where the proxy sends the calls. The default is the Anthropic API.
- The `research` step searches with Brave Search. Its key is `BRAVE_API_KEY` in the environment of `loom serve`.
- `LOOM_DAGGER` names the `dagger` binary that Loom calls. The default is `dagger` on the PATH.

## Tests

`sh scripts/test.sh` runs the unit tests and the integration tests in one go. It needs Docker and git, and calls no model. The integration tests start an engine of Loom named `loom-test-engine` and leave it for the next time. `LOOM_ENGINE_NAME=loom-test-engine loom engine remove` takes it away, and `LOOM_ENGINE=open` runs the tests on the engine that Dagger uses. `sh scripts/check.sh` runs the static checks: the OpenSpec pin, the OpenSpec config, the generated skills, `go vet ./...` and `loom check` over every folder under `workflows/`. It runs no test. The levels, one by one:

| Level | Command | Needs |
|---|---|---|
| Unit | `go test ./...` | Go |
| Unit, Python | `python3 -m unittest discover -s modules/tools/tests`, the same for `workflows/deep-research/modules/scope/tests`, `workflows/deep-research/modules/research/tests`, `workflows/deep-research/modules/write/tests`, `modules/plannotator/tests`, `workflows/cve/modules/rate/tests`, `workflows/tender/modules/sort/tests`, `workflows/advisories/modules/program/tests`, `workflows/advisories/modules/score/tests`, `modules/role/tests`, `modules/code/tests`, `modules/code-build/tests`, `modules/snapshot/tests` and `workflows/recall/modules/distill/tests` | Python 3 |
| Integration | `go test -tags integration ./...` | Docker, Dagger and git |
| End to end | `sh test/restart.sh` and `sh test/stop.sh` | Dagger and Docker |

`workflows/stub/` holds the research workflow with canned steps, in three step modules (`scope`, `research` and `write`). It calls no model, and the tests run on it. The helper modules of the tests are in `test/modules/`: `stub-page`, `read-snapshot`, `probe`, `outside` and `edit-code`.

## Dagger

The CLI and the engine are v1.0.0-beta.28. `dagger.toml` pins the Python SDK to a commit, because the released v1.8.0 does not compile on beta.28. Both shared modules under `modules/` and workflow step modules under `workflows/<name>/modules/<step>/` are scopes in `dagger.toml`. After a change of a module's source, run `dagger generate -y`. Run it twice after a change of the function list in `modules/tools`, in `workflows/cve/modules/rate`, in `workflows/tender/modules/sort`, in `modules/code-build`, in `workflows/recall/modules/distill` or in `workflows/advisories/modules/score`. Each of the six binds its own functions as tools, and a module's client for itself is one generation behind.
