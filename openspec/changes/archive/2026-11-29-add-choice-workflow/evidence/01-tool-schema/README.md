# PROTOTYPE: a tool call as the schema of the reply of `decide`

Throwaway code. It is never folded into product code. It answers one question for the fix round of the change `add-choice-workflow`: can the step `decide` of the choice workflow get a schema for its reply through a tool call, and what does that cost?

## Hypothesis

A role that binds an object with a method `answer(choice, reason)` through `LLM.with_tools` gets a JSON Schema for its reply in the request to the model, and it can read the answer from one tool call after one model call.

The five parts:

1. The request holds the tool `answer` with an `input_schema` whose properties are `choice` and `reason`, both required.
2. A Dagger enum of the letters a, b, c and d shows as an `enum` in that schema.
3. After one `tool_use` reply, the role reads the arguments with no second model call.
4. The tool object can be an object of the same module.
5. Nothing forces the model to call the tool.

## Setup

- Dagger v1.0.0-beta.28, the local engine, on 2026-11-29.
- `ws/` is a Dagger workspace of its own, with a git root of its own (`dagger generate` finds no generator without one). `ws/dagger.lock` and the module layout (`sdk/`, `clients/core`, `pyproject.toml`, `dagger-module.toml`) are copies from `loom-engine`, the module `modules/stub`, at commit `730d36b`. The module names are changed, and `dagger generate -y` wrote the rest.
- `ws/modules/proto` is the role. Its function `probe(which, mode)` makes one conversation and returns what it saw after each `step()`. Its own object holds the tools `answer(choice: Letter, reason: str)` and `answer_text(choice: str, reason: str)`. Its scope in `ws/dagger.toml` names two clients: itself and `modules/desk`.
- `ws/modules/desk` is a second module with the same tool. Its enum has member names in lower case.
- `check.py` starts a fake Messages API on the Docker bridge (`172.17.0.1`, a free port) for each scenario. The fake server records each request and returns canned replies, streamed as `internal/kernel/standin_test.go` of `loom-engine` streams them. The dagger subprocess gets only this address as `ANTHROPIC_BASE_URL` and the stand-in key `a-key-for-the-stand-in`, and every other model variable is taken out, as `modelEnv` in `internal/kernel/dagger.go` does. The script stops before a run when another model variable is left. No request reaches a real model.
- The kernel's model proxy is not in the path. The check shows what Dagger sends before the proxy filters it.

## In the change folder

This folder holds the check as evidence. Three kinds of file changed on the way in, so that the repo's Dagger workspace never loads the check:

- `ws/dagger.toml`, and each `dagger-module.toml` and `pyproject.toml` of a module, carry the ending `.txt`.
- The generated code of the two modules (`sdk/`, `clients/`) and `ws/dagger.lock` are left out.
- `ws/` has no git root of its own.

To run the check again, copy this folder to a scratch folder outside the repo, remove the `.txt` endings, copy `sdk/`, `clients/core` and `dagger.lock` from `modules/stub` and the repo root as the Setup says, run `git init` in `ws/`, and run `dagger generate -y` there until it says "no changes to apply".

## Run

```sh
python3 -I check.py            # every scenario, about one minute
python3 -I check.py self-one   # one scenario
```

Run it from this folder, with the Dagger engine running. The output of the last full run is `out/run.log`. Each scenario also writes `out/<name>.requests.json` (what the fake server got) and `out/<name>.probe.txt` (what the role saw). After a change of a function list in `ws/modules`, run `dagger generate -y` in `ws/` until it says "no changes to apply".

## Outcome

### 1. The request holds the tool with a schema

Scenario `self-one`, request 0. The tool as Dagger sent it:

```json
{"input_schema": {"properties": {"choice": {"description": "\nThe letter of an option.\n", "enum": ["A", "B", "C", "D"], "type": "string"},
                                 "reason": {"type": "string"}},
                  "required": ["choice", "reason"], "type": "object", "additionalProperties": false},
 "name": "answer", "eager_input_streaming": true,
 "description": "Give your answer: the letter of the option you pick, and why."}
```

With plain strings (`selftext-one`, the tool `answerText`), the properties are `{"choice": {"type": "string"}, "reason": {"type": "string"}}`, with the same `required` and `additionalProperties`.

The request has no `tool_choice` field. Its other fields are `model`, `max_tokens`, `stream` (true), `thinking` and `output_config`.

The whole `tools` list of the request: `answer`, `ListSkills`, `ReadSkill`, `FindArtifacts`, `DangCheck`, `DangEval`, `LoadTrace`, `ReadLogs`, `ReadTrace`, `FindSpans`, `InspectCall`, `FindCalls`, `ListServices`, `Timeout`. Dagger adds the 13 after `answer` on its own. With no `with_tools` call (`none-one`) it adds the same list without `FindArtifacts`.

Hypothesis held. The request to the model carries `choice` and `reason` as required properties of the `input_schema` of the tool `answer`.

### 2. An enum shows as an `enum`, in upper case

The schema holds `"enum": ["A", "B", "C", "D"]`. It holds the member names, never the values `a` to `d`. The module `desk` declares the members in lower case (`a = "a"`, and `types.dang` holds `withEnumMember("a", value: "a")`), and Dagger still sent `["A", "B", "C", "D"]` (`desk-one`).

A reply with `"choice": "B"` runs the tool, which gets the member with the value `b`. A reply with `"choice": "b"` gives a tool result with an error: `invalid enum member "b" for ProtoLetter` (`self-lower-value`, `desk-one`).

The enum is fixed in the code. It holds all four letters for every question, so it cannot say that a question with two options offers only `a` and `b`.

Hypothesis held, with a limit. The schema has an `enum`, but its values are `A` to `D` in upper case, and the role must turn the letter into lower case.

### 3. One model call is enough

One `step()` makes one model call and then runs the tool itself. After it (`self-one`):

- the fake server got 1 request;
- the messages hold the user prompt, the assistant's `tool_call` with the arguments as JSON text (`{"choice": "B", "reason": "Blue fits."}`), and a `tool_result`;
- `has_pending()` is `true`, because the tool result waits for the model;
- `last_reply()` is `(no reply)`.

A role that stops there has the arguments, and the model was called once. A role that goes on while `has_pending()` is true, as `chat.send` of the product does, makes a second call that only hands the tool result back (`self-loop`: 2 requests, and the last reply is the model's closing text).

The arguments can be read also when the tool failed. A letter outside the enum (`self-bad-enum`, the choice `e`) gives a `tool_call` with `"choice": "e"` and an errored `tool_result`.

A failed check that goes back costs one more call, not two: the tool result and the new prompt go in one user message of request 1 (`self-retry`: 2 requests for two answers).

Hypothesis held. After one `step()` the conversation holds the tool call and its arguments, and the fake server got one request.

### 4. The tool object can be an object of the same module

`self-one` binds `proto()`, the module's client for itself, with `with_tools(proto(), except_=["probe", "answerText"])`. The request holds `answer` and none of the excluded functions. The wiring needs:

- `dagger.toml`: the line `clients = ["./modules/<module>"]` in the scope of the module;
- the module source: the method `answer` on the module's object, the import of the client (`from dagger_clients.<module> import <module>`), and the `with_tools` call with every other function of the object in `except_`, by its camel-case name;
- `dagger generate -y`, run until it changes nothing (the client for itself is one generation behind). It writes `clients/<module>/`, adds the client to `pyproject.toml`, and rewrites `sdk/entrypoint/types.dang`.

A second module (`desk-one`) gives the same tool in the request. It needs one more module folder and no `except_` list.

In both ways `answer` is a public function of a module, which `dagger call` can also call.

Hypothesis held. The same request went out with the tool on the module's own object and with the tool in a second module.

### 5. Nothing forces the tool call

The request has no `tool_choice`, and the type `LLM` has no function that sets one. When the fake model replies with a text and no tool call (`self-text-reply`), `step()` returns with `has_pending()` false, the messages hold one assistant text, and no tool ran. The role has to treat that as a reply that failed its check.

Hypothesis held. A plain text reply ends the step of the conversation with no tool call and no error.

## What this means for a `decide` step with a tool

- The step must not use `chat.send` as it is: its loop makes a second model call after the tool call. One `step()` and a read of the messages keeps the run at one call.
- Dagger runs the tool whatever the role does. The tool's own return value is of no use to the role, which reads the arguments from the `tool_call` block.
- The letter comes back in upper case when the type is an enum. With a plain string the schema says only "a string".
- The check in code stays: the schema cannot name the letters that one question offers, and a text reply with no tool call is possible.
- Not run, read from `internal/kernel/proxy.go`: the kernel's proxy takes a tool out of a request when its name starts with an upper-case letter and the step's topology does not name it. `answer` starts in lower case, so the proxy keeps it, and it takes out the 13 tools of Dagger's own. The model then sees `answer` alone.
- Not run: a real model. Whether Sonnet 5.5 calls the tool every time, with thinking on and no `tool_choice`, shows only in a paid run.
