# PROTOTYPE: a tool call as the schema of the reply of `distill`

Throwaway code. It is never folded into product code. It answers one question for the change `add-recall`: what does Dagger send to the model as the `input_schema` of a module function that a role binds through `LLM.with_tools`, when the function takes lists, lists of objects or optional arguments, and what does the flat form cost?

## Hypothesis

A module function whose argument is a list of objects with named fields reaches the model with a nested JSON Schema, so the step `distill` can take its whole reply (the lists `decisions`, `new_lessons`, `links` and `set_aside`) through one tool call.

The five parts:

1. An argument `list[str]` is an array of strings in the schema.
2. Some way of the Python SDK to type a list of objects gives a nested schema with the field names and types.
3. An argument with a default is left out of `required`.
4. Two `with_tools` calls, one for an object of a second module and one for the module's own object, give each request the union of the tools.
5. One model reply with several `tool_use` blocks reaches the role as several tool calls, with their arguments, in order, after one model call.

## Setup

- Dagger v1.0.0-beta.28, the local engine, on 2026-12-01.
- The start is the check `openspec/changes/archive/2026-11-29-add-choice-workflow/evidence/01-tool-schema/` of `loom-engine`, at commit `dbd2a30` (branch `add-recall`). The `.txt` endings are removed. `sdk/`, `clients/core` and `.gitignore` of each module are copies from `modules/stub`, and `dagger.lock` is a copy from the repo root, at the same commit. `dagger generate -y` wrote the rest.
- `ws/` is a Dagger workspace with a git root of its own.
  - `ws/modules/proto` is the role. Its function `probe(bind, shelf_at, mode, mcp)` makes one conversation and returns what it saw after each `step()`. Its own object holds the tools under test. `bind` names the functions that the model sees, and every other function goes into `except_`.
  - `ws/modules/shelf` stands in for `modules/snapshot`. Its object takes a folder and has `files`, `read` and `search` with the signatures of the snapshot tools.
  - `ws/modules/proto/src/proto/mcp_server.py` is an MCP server over stdio with one tool, `reply`. The module runs it in a container of the base image of the Python SDK (`python:3.14-slim`, pinned by digest in `sdk/entrypoint/build.dang`).
- `ws-odd/` is a second workspace with one module, `odd`. `check.py` gives it one file of `odd-cases/` as its source, runs `dagger generate -y` twice, and calls the function `ping`. It is apart from `ws/` because some cases leave a module that no longer loads.
- `check.py` starts a fake Messages API on the Docker bridge (`172.17.0.1`, a free port) for each scenario. The fake server records each request and returns canned replies, streamed, with one content block after the other. The dagger subprocess gets only this address as `ANTHROPIC_BASE_URL` and the stand-in key `a-key-for-the-stand-in`, and every other model variable is taken out. The script stops before a run when another model variable is left. No request reaches a real model. The `gen-` scenarios set no model variable at all.
- The kernel's model proxy is not in the path. The check shows what Dagger sends before the proxy filters it.

## Run

```sh
python3 -I check.py                 # every scenario, about half a minute
python3 -I check.py flat-one-call   # one scenario
```

Run it from this folder, with the Dagger engine running. The output of the last full run is `out/run.log`. Each model scenario also writes `out/<name>.requests.json` (what the fake server got, and what it replied) and `out/<name>.probe.txt` (what the role saw). Each `gen-` scenario writes `out/<name>.generate.txt`. After a change of a function list in `ws/modules`, run `dagger generate -y` in `ws/` until it says "no changes to apply".

## Outcome

Every schema below is the `input_schema` of a tool as Dagger sent it in request 0 of the named scenario. Each tool also had `name`, `description` and `"eager_input_streaming": true`. No request had a `tool_choice` field.

### 1. A list of texts is an array of strings

Scenario `lists`. The function `tags(records: list[str])`:

```json
{"properties": {"records": {"items": {"type": "string"}, "type": "array"}}, "required": ["records"], "type": "object", "additionalProperties": false}
```

Lists of lists, of numbers, of booleans and of enum members keep their element type. The function `grid(rows: list[list[str]], counts: list[int], flags: list[bool], letters: list[Letter])`:

```json
{"properties": {"rows": {"items": {"items": {"type": "string"}, "type": "array"}, "type": "array"},
                "counts": {"items": {"type": "integer"}, "type": "array"},
                "flags": {"items": {"type": "boolean"}, "type": "array"},
                "letters": {"items": {"enum": ["A", "B"], "type": "string"}, "type": "array"}},
 "required": ["rows", "counts", "flags", "letters"], "type": "object", "additionalProperties": false}
```

The tool ran with the lists as the fake model gave them: its result holds `"records": ["f-12", "f-14"]`.

Hypothesis held. `records` is `{"items": {"type": "string"}, "type": "array"}` in the request.

### 2. No type of the Python SDK gives a nested schema

Seven ways were run. None gives a schema with the field names of an entry.

| Way | What Dagger did |
| --- | --- |
| `list[Entry]` or `Entry`, where `Entry` is an `@object_type` of the module with three fields | `dagger generate` passes. The function is not offered to the model at all. |
| `dagger.JSON` (the scalar `JSON` of the core client) | The schema says `"type": "string"`. Only a text that holds JSON runs the tool. |
| `list[JSON]` | The schema says an array of strings. Only texts run the tool. |
| `list[Entry]`, where `Entry` is a plain `dataclass` | `dagger generate` fails: `TypeError: unsupported type: <class 'odd.Entry'>`. |
| `list[Entry]`, where `Entry` is a `TypedDict` | `dagger generate` fails with the same error. |
| `list[dict[str, str]]` | `dagger generate` fails: `TypeError: unsupported type: dict[str, str]`. |
| `list[Entry]`, where `Entry` is a subclass of the SDK's `Scalar` | `dagger generate` passes, and then the module no longer loads. |

**An object of the module** (`object-nested`, `object-by-id`). The object `Proto` had `byObject(entries: list[Entry])`, `oneObject(entry: Entry)` and `makeEntry(lesson, decision, reason) -> Entry` bound. The request listed `makeEntry` and Dagger's own tools only. `byObject` and `oneObject` were missing from `tools`, and from the text of `LLM.tools()`. A `tool_use` for either one gives the tool result `tool "byObject" is not available`, with a nested object as the argument and also with the text that `makeEntry` returned. `makeEntry` returns the entry to the model as a text and gives no id. The text, here on one line: `{"data": {"decision": "keep", "lesson": "lesson-1", "reason": ""}, "type": "ProtoEntry"}`.

**The scalar JSON** (`json`):

```json
{"properties": {"entries": {"description": "\nAn arbitrary JSON-encoded value.\n", "type": "string"}}, "required": ["entries"], "type": "object", "additionalProperties": false}
```

```json
{"properties": {"entries": {"items": {"type": "string"}, "type": "array"}}, "required": ["entries"], "type": "object", "additionalProperties": false}
```

A text that holds JSON runs the tool: the function got `"[{\"lesson\": \"lesson-1\", \"decision\": \"keep\"}]"` as a `JSON` value. The list itself gives the errored result `arg "entries": decode []interface {}: cannot create String from []interface {}`. One object gives `cannot create String from map[string]interface {}`. So the model would write its lists as JSON inside a string, and the schema tells it nothing about them.

**The types that do not generate** (`gen-dataclass`, `gen-typeddict`, `gen-dict`). Both runs of `dagger generate -y` end with exit 1, `types.dang` is left as it was, and the module still loads.

**A scalar of the module** (`gen-scalar`). Both runs end with exit 0 and write `typeDef.withListOf(typeDef.withScalar("Entry", ...))` to `types.dang`. A call of any function of the module then fails: `failed to create function "take": find mod type for function "take" arg "entries" type: "[Entry!]!"`. In a module that has a client for itself, `dagger generate` then fails too, until the entry is taken out of `types.dang` by hand. That happened once in `ws/modules/proto` while this check was built.

Not run, read from the SDK source (`sdk/src/dagger/mod/_describe.py`, `_api.py`): the SDK knows the kinds string, integer, float, boolean, void, list, enum, scalar, interface and object. It has no input kind, so a module cannot define an input type.

Hypothesis refuted. Of the seven ways, the two that reach the model at all (`JSON` and `list[JSON]`) say `"type": "string"`, and the other five give no tool.

**Outside the SDK's types: a tool of an MCP server** (`mcp-nested`). `LLM.with_mcp_server("reply", service)` takes the schema of the tool as the server states it. The request listed `files`, `read`, `search` of the second module, then `reply`, then Dagger's own tools. The `input_schema` of `reply`:

```json
{"properties": {"decisions": {"items": {"additionalProperties": false, "properties": {"decision": {"enum": ["keep", "change", "drop"], "type": "string"}, "expects": {"type": "string"}, "lesson": {"type": "string"}, "observed": {"type": "string"}, "reason": {"type": "string"}, "scope": {"type": "string"}, "text": {"type": "string"}, "why": {"type": "string"}}, "required": ["lesson", "decision"], "type": "object"}, "type": "array"},
                "links": {"items": {"additionalProperties": false, "properties": {"lesson": {"type": "string"}, "record": {"type": "string"}}, "required": ["record", "lesson"], "type": "object"}, "type": "array"},
                "new_lessons": {"items": {"additionalProperties": false, "properties": {"expects": {"type": "string"}, "id": {"type": "string"}, "observed": {"type": "string"}, "records": {"items": {"type": "string"}, "minItems": 1, "type": "array"}, "scope": {"type": "string"}, "text": {"type": "string"}, "why": {"type": "string"}}, "required": ["observed", "why", "scope", "records", "text", "expects"], "type": "object"}, "type": "array"},
                "set_aside": {"items": {"additionalProperties": false, "properties": {"reason": {"type": "string"}, "record": {"type": "string"}}, "required": ["record", "reason"], "type": "object"}, "type": "array"}},
 "required": ["decisions", "new_lessons", "links", "set_aside"], "type": "object", "additionalProperties": false}
```

It is the schema of `mcp_server.py` with the properties sorted by name. The enum, `minItems` and the inner `required` lists are kept. After one `step()` the role read one `tool_call` block, `reply`, whose arguments are the whole nested reply as JSON. The server got the same arguments. What this way costs, as the runs showed it:

- The step starts a container as a service for the conversation, and the server is a program of its own, not a function of the module.
- Dagger does not check the arguments against the schema. A reply with no `links`, a decision `maybe`, a field too many and a text in place of a list (`mcp-outside-schema`) went to the server unchanged, with no error. For a module function Dagger does check (part 5).
- The text of the tool result is empty in `LLMContentBlock.text()`. The server's answer is in the block's `content()`.

### 3. An argument with a default is left out of `required`

Scenario `optional`. The function `opt(lesson: str, reason: str = "", text: str | None = None, count: int = 3, flag: bool = False, records: list[str] | None = None, letter: Letter | None = None)`:

```json
{"properties": {"lesson": {"type": "string"},
                "reason": {"default": "", "type": "string"},
                "text": {"anyOf": [{"type": "string"}, {"type": "null"}], "default": null},
                "count": {"default": 3, "type": "integer"},
                "flag": {"default": false, "type": "boolean"},
                "records": {"anyOf": [{"items": {"type": "string"}, "type": "array"}, {"type": "null"}], "default": null},
                "letter": {"anyOf": [{"enum": ["A", "B"], "type": "string"}, {"type": "null"}], "default": null}},
 "required": ["lesson"], "type": "object", "additionalProperties": false}
```

A default of `""` keeps the type and adds `"default": ""`. A type `... | None` with the default `None` becomes an `anyOf` with `{"type": "null"}`. A call with `lesson` alone ran, and the function got the defaults. A call with `"text": null` ran too. A call without `lesson` gave the errored result `missing required argument: "lesson"`.

A function whose arguments all have defaults (`files(start: int = 0)` of the second module) has no `required` key at all:

```json
{"properties": {"start": {"default": 0, "type": "integer"}}, "type": "object", "additionalProperties": false}
```

Hypothesis held. `required` is `["lesson"]` for a function with one argument without a default and six with one.

### 4. Two `with_tools` calls give the union of the tools

Scenarios `two-shelf-first` and `two-own-first`. The role calls `with_tools(shelf(folder))` and `with_tools(proto(), except_=[...])` on one conversation, and the fake model calls `read` of the second module, then `keep` of the own object, then replies with a text. All three requests of each scenario listed the same tools:

- second module first: `files`, `read`, `search`, `change`, `drop`, `keep`, `link`, `newLesson`, `setAside`, then Dagger's own 13 tools;
- own object first: `change`, `drop`, `keep`, `link`, `newLesson`, `setAside`, `files`, `read`, `search`, then Dagger's own 13 tools.

The objects come in the order of the `with_tools` calls. Within one object the tools came sorted by name. None of the nine functions that `except_` named was in a request. Both tools ran: `read` returned the text of the file of the folder that the role made, and `keep` returned its result. The schemas of `files`, `read` and `search` are the same with the own object bound and without it (`shelf-only`).

Hypothesis held. Requests 0, 1 and 2 of both scenarios list the three tools of the second module and the six of the own object.

### 5. Several tool calls of one reply reach the role in order

The flat form: the own object has one function for each kind of entry. Scenario `flat-one-call`, with the tools of the second module bound too. The six schemas:

```json
{"name": "keep",      "input_schema": {"properties": {"lesson": {"type": "string"}}, "required": ["lesson"], "type": "object", "additionalProperties": false}}
{"name": "change",    "input_schema": {"properties": {"lesson": {"type": "string"}, "reason": {"type": "string"}, "observed": {"default": "", "type": "string"}, "why": {"default": "", "type": "string"}, "scope": {"default": "", "type": "string"}, "text": {"default": "", "type": "string"}, "expects": {"default": "", "type": "string"}}, "required": ["lesson", "reason"], "type": "object", "additionalProperties": false}}
{"name": "drop",      "input_schema": {"properties": {"lesson": {"type": "string"}, "reason": {"type": "string"}}, "required": ["lesson", "reason"], "type": "object", "additionalProperties": false}}
{"name": "newLesson", "input_schema": {"properties": {"observed": {"type": "string"}, "why": {"type": "string"}, "scope": {"type": "string"}, "records": {"items": {"type": "string"}, "type": "array"}, "text": {"type": "string"}, "expects": {"type": "string"}, "id": {"default": "", "type": "string"}}, "required": ["observed", "why", "scope", "records", "text", "expects"], "type": "object", "additionalProperties": false}}
{"name": "link",      "input_schema": {"properties": {"record": {"type": "string"}, "lesson": {"type": "string"}}, "required": ["record", "lesson"], "type": "object", "additionalProperties": false}}
{"name": "setAside",  "input_schema": {"properties": {"record": {"type": "string"}, "reason": {"type": "string"}}, "required": ["record", "reason"], "type": "object", "additionalProperties": false}}
```

(Here `name` and `input_schema` are put side by side for reading. The other keys of each tool are left out.)

The fake model replied once, with eight `tool_use` blocks. After one `step()` the fake server had 1 request, `has_pending()` was `true`, and the role read these `tool_call` blocks, as `chat.Chat.call` of the product reads them:

```
keep      {"lesson": "lesson-1"}
change    {"lesson": "lesson-2", "reason": "The team moved to pnpm.", "text": "Use pnpm, never npm."}
drop      {"lesson": "lesson-3", "reason": "The tool is gone."}
newLesson {"observed": "The build broke twice.", "why": "The lock file was stale.", "scope": "every repo", "records": ["f-12", "f-14"], "text": "Refresh the lock file first.", "expects": "No stale lock file."}
newLesson {"observed": "A second thing.", "why": "A second cause.", "scope": "one repo", "records": ["f-15"], "text": "A second lesson.", "expects": "A second check.", "id": "lesson-9"}
link      {"record": "f-13", "lesson": "lesson-1"}
keep      {"lesson": "lesson-4"}
setAside  {"record": "f-16", "reason": "It says nothing new."}
```

That is the order and the content of the reply. The same tool can stand in it more than once. The arguments are the ones the model gave: the `change` block holds no `observed`, `why`, `scope` or `expects`, so the role can tell a field that was not given from an empty one. The messages then hold one user message with eight `tool_result` blocks, in the same order.

Hypothesis held. One request, eight `tool_call` blocks in the order of the reply, each with its arguments.

What the flat form costs, as the runs showed it:

- Six tools in every request in place of one. Together they are about 2,100 characters of JSON. The nested MCP tool of part 2 is about 1,500.
- Dagger gives the tools camel-case names: `newLesson`, `setAside`.
- Dagger runs each function, and checks each call on its own (`flat-mixed`). A `drop` without `reason` gives the errored result `missing required argument: "reason"`. An argument outside the schema gives `unknown arguments: extra`. An unknown tool, or a function that `except_` hides, gives `tool "nope" is not available`. The other calls of the same reply still run, and the role still reads all the `tool_call` blocks, the failed ones too.
- Nothing ties the calls to one reply. A text block and a call of `read` can stand in the same reply as the entries (`flat-mixed`), and the role reads the call of `read` in one list with the entries. Every check over the whole reply stays in code: one decision for each earlier lesson, each new record used once.
- In a loop (`flat-loop`: two snapshot calls, then the eight entries, then a text) the role reads ten tool calls in order from the messages, and request 2 hands all eight results back in one user message. A role that stops after the step with the entries saves that request.
- An optional text of `change` shows as `"default": ""` in the schema. The schema cannot say "at least one of the five fields".

## What this means for the step `distill`

- A reply with a JSON Schema through `with_tools` has to be flat. The four lists of objects cannot be one tool of a module function.
- The flat form works beside the snapshot tools with two `with_tools` calls, and one model call can carry the whole reply.
- The one way to a nested schema that a run showed is an MCP server through `with_mcp_server`. It needs a service container and a server program, and Dagger checks nothing of its arguments.
- With either form, `chat.send` as it is makes one more model call after the reply. `chat.call` reads the tool calls after one step.
- Inference, not run here: the kernel's proxy keeps the six tools and `reply`, because their names start in lower case, and takes out Dagger's own 13. This is read from the earlier check's note on `internal/kernel/proxy.go`.

Not settled:

- A real model. Whether it gives all entries in one reply, or spreads them over several, or mixes them with snapshot calls, shows only in a paid run.
- Two objects with a function of the same name.
- For the MCP way: the time the service takes to start, whether the engine pulled the image or had it, and whether the kernel lets a step start a service.

## In the change folder

This folder holds the check as evidence. Three kinds of file changed on the way in, so that the repo's Dagger workspace never loads the check:

- Each `dagger.toml`, and each `dagger-module.toml` and `pyproject.toml` of a module, carry the ending `.txt`.
- The generated code of the modules (`sdk/`, `clients/`) and each `dagger.lock` are left out.
- `ws/` and `ws-odd/` have no git root of their own.

To run the check again, copy this folder to a scratch folder outside the repo, remove the `.txt` endings, copy `sdk/`, `clients/core` and `dagger.lock` from `modules/stub` and the repo root as the Setup says, run `git init` in `ws/` and in `ws-odd/`, and run `dagger generate -y` in each until it says "no changes to apply".
