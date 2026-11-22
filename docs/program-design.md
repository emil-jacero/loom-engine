# Program design

Status: approved by the owner, 2026-11-22. MVP step 2 in `docs/mvp.md`. Signatures without bodies. The reasons are in `docs/principles.md` and `docs/adr/`.

## File tree

```
loom-engine/
├── go.mod                  # one dependency: modernc.org/sqlite (ADR 0006)
├── cmd/loom/main.go        # start, status, answer, serve
├── internal/kernel/
│   ├── topology.go         # Topology, Step, Jump
│   ├── next.go             # Next(): no I/O
│   ├── envelope.go         # Envelope, ParseEnvelope
│   ├── loop.go             # Tick(): one launch for one run
│   ├── store.go            # Store, Run, Record
│   ├── sqlite.go           # Store on SQLite
│   ├── artifacts.go        # files named by digest
│   ├── runner.go           # Runner
│   ├── dagger.go           # Runner: dagger api call
│   ├── proxy.go            # ModelProxy: sets the tool list of every model call (ADR 0007)
│   ├── fake_test.go        # fake Runner, with kill points
│   └── testdata/           # a stand-in for the dagger CLI, for tests without an engine
├── modules/
│   ├── research/           # workflow module: scope, research, write, workflow
│   │   ├── src/research/   # __init__.py (the steps), prompts.py, checks.py, role.py, chat.py
│   │   └── tests/          # checks.py and role.py, without Dagger
│   ├── tools/              # search, fetch
│   └── stub/               # the same topology, canned envelopes
├── test/restart.sh         # end-to-end restart test
├── eval/
└── docs/
```

## Go: types and interfaces

```go
type Topology struct { Name string; Steps []Step }
type Step struct {
    ID, Kind   string            // Kind: "agent" or "gate"
    Function   string            // agent: the module function
    MaxVisits  int               // 0 means no limit
    Secrets    map[string]string // agent: argument name -> environment variable
    BuiltinTools []string        // agent: Dagger's own tools for its model; absent means the default (ADR 0007)
    Answers    []string          // gate
    ContinueOn string            // gate: the answer that goes on
    Jumps      []Jump            // {On, To}: outcome or answer, step id
}

type Outcome string // done, ask, escalate, limit, invalid
type Status  string // ready, running, waiting, delivered, abandoned

type Run struct {
    ID, Workflow, Module, ModuleDigest string // Module: where the workflow module is
    Topology Topology           // copied at start
    Input    json.RawMessage    // the question
    State    string             // a step id
    Status   Status
    Visits   map[string]int     // times each step was entered
    Launches int                // launches of the current step: 0, 1 or 2
}

// Next returns where the run goes after result: an outcome of an agent step,
// or an answer at a gate. Entering a step past MaxVisits gives limit. No I/O.
func Next(t Topology, state string, visits map[string]int, result string) (string, Status, map[string]int)

type Envelope struct{ /* the JSON below, field for field */ }

type Store interface {
    CreateRun(Run) error
    Requeue() error                      // at startup: running -> ready
    NextReady() (Run, bool, error)
    Bundle(Run) ([]byte, error)          // the step's input, built from the store
    Begin(Run, bundle []byte) error      // start record, status running, Launches+1
    Retry(Run, reason string) error      // loom.retry record, status ready
    Finish(Run, Record, state string, Status, visits map[string]int) error
    Answer(runID, answer, comment string) error // answer record and Next(), together
}
type Runner interface {
    Workflow(ctx context.Context, module string) (Topology, string, error) // topology, module digest
    Launch(ctx context.Context, module string, s Step, bundle []byte) ([]byte, error)
}
```

`Begin`, `Retry`, `Finish` and `Answer` are one transaction each. An error from `Launch` is a failed launch.

## Store

`runs` holds the fields of `Run`, one row per run. `journal(seq INTEGER PRIMARY KEY, run_id, time, event, step, attrs, body)` holds one row per record.

Events: `loom.run.start`, `loom.step.start` (the bundle), `loom.step.end` (outcome, output, conversations, tool calls, artifact digests), `loom.retry` (why a launch failed), `loom.gate.answer` and `loom.run.end`.

## The bundle and the envelope

Every step gets the same bundle. The kernel fills it from the store without knowing the workflow, and the function takes what it needs.

```json
{"run": "r-01", "step": "scope",
 "input":   {"question": "…"},
 "outputs": {"scope": {"angles": []}, "research": {"findings": []}},
 "answer":  {"step": "plan", "answer": "revise", "comment": "…"}}
```

`outputs` holds the last output of each step that ended as `done`. Every step returns the envelope, with no Dagger-specific field:

```json
{"outcome": "done",
 "output": {"angles": [{"question": "…", "why": "…"}]},
 "artifacts": [{"name": "report.md", "media_type": "text/markdown", "content": "…"}],
 "conversations": [{"model": "claude-opus-5-5", "system": "…", "tools": [], "messages": [],
                    "usage": {"input": 0, "output": 0, "cache_read": 0, "cache_write": 0}}],
 "tool_calls": {"search": 0, "fetch": 0},
 "error": ""}
```

## Python: signatures

```python
# modules/research. Each step returns the envelope as a JSON string.
@function(cache="never")
async def scope(self, bundle: dagger.File) -> str: ...     # output: angles (question, why)
@function(cache="never")
async def research(self, bundle: dagger.File, search_key: dagger.Secret) -> str: ...
                                                            # output: findings (claim, url, quote)
@function(cache="never")
async def write(self, bundle: dagger.File) -> str: ...     # artifact: report.md
@function
def workflow(self) -> str: ...                              # the topology JSON

def check_plan(plan: dict) -> list[str]: ...                # the errors; empty means valid
                                                            # also check_findings and check_report (shape only)

# modules/tools
@object_type
class Tools:
    search_key: dagger.Secret
    @function
    async def search(self, query: str) -> str: ...   # {"links": [{"title", "url"}], "summary", "source": digest}
    @function
    async def fetch(self, url: str) -> str: ...      # {"url", "text", "source": digest}
```

A step runs its role with a turn and token budget. A budget that runs out gives `limit`. A failed check goes back to the model once, and a second failure gives `invalid`.

A role's reply is its output. `scope` replies with the plan as one JSON object, and the step parses and checks it. It uses no `submit` tool (open point 3): the plan needs nested values, which a tool's arguments cannot hold, and without it the model call carries no tool at all. Built in step 4, with `scope`.

## One tick

```
loom serve
├─ store.Requeue()                       # once, at startup
└─ Tick()                                # repeated
   ├─ run := store.NextReady()
   ├─ if run.Launches == 2: store.Finish(run, invalid, …); return     # ADR 0003
   ├─ bundle := store.Bundle(run)
   ├─ store.Begin(run, bundle)
   ├─ out, err := runner.Launch(ctx, module, step, bundle)            # with a time limit
   ├─ env, err2 := ParseEnvelope(out)
   ├─ if err or err2: store.Retry(run, reason); return
   ├─ digests := artifacts.Put(env.Artifacts)
   ├─ state, status, visits := Next(run.Topology, run.State, run.Visits, env.Outcome)
   └─ store.Finish(run, endRecord(env, digests), state, status, visits)
```

`loom answer` calls `store.Answer`, which applies `Next()` to the gate's answer.

## Test expectations

The number in brackets is the principle a test checks.

**Unit, Go**

- `Next`: `done` goes to the next step or to `delivered`. A gate's `ContinueOn` goes on, and another answer follows its jump.
- `Next`: a step past `MaxVisits` gives `limit`. `limit` or `invalid` with no jump gives `abandoned`.
- A toy topology with step names of its own runs to `delivered` (7).
- `ParseEnvelope` rejects bad JSON, an unknown outcome, and `done` without an output (2).
- `Tick`: a failed launch is launched again with the same bundle. A second ends the step as `invalid`. An `invalid` envelope is not launched again (2).
- `Tick` never picks a `delivered` or `abandoned` run (3).
- `Bundle` gives the same bytes from a new kernel on the same store (6).
- `artifacts.Put` twice gives one file, named by its SHA-256 (9).

**Unit, Python**

- Each check accepts a valid value and names each error in a bad one.
- A step returns `invalid` after a second failed check (8).

**Integration**

- `Launch` on the stub module returns an envelope that parses.
- A run survives closing and reopening the SQLite file.
- A non-zero exit, bad JSON and a timeout each count as a failed launch (2).
- The stub's conversation is in the journal unchanged (5).

**Crash injection.** Kill at five points: before `Begin`, during `Launch`, after `Launch`, and before and after the commit in `Finish`. After `Requeue`, each case has an unbroken `seq`, at most two start records for the step, and no end record without its change of state (4).

**End to end**

- `restart.sh`: start, wait at the gate, stop the kernel and the engine, start both, answer, `delivered`.
- Killing `loom serve` ends its `dagger api call` process group.

## Open points

1. **Closed in the scaffold:** `dagger api call` takes the bundle as a file argument. A `File` argument accepts a path on the host (checked on beta.28).
2. **Closed in the scaffold:** a tool function can make its own model call through the engine (ADR 0002). `search` in a tools module, called as a tool from a role's loop, called `core().llm(model="claude-haiku-5-5")` and got a reply. The tools module held only the search key. This was checked on beta.28 against a local stand-in for the Anthropic API, which records each request that Dagger sends. No model key was at hand, so the real API has not seen these requests (point 8).
3. **Closed in the scaffold,** with the same stand-in:
   - **The `Tools` object.** `dagger module client add ../tools`, run in the role's module, generates a client. `tools(search_key)` gives the object and `with_tools()` takes it. Each function becomes a tool, and its docstring is the tool's description.
   - **The `submit` tool.** It is an object type in the role's module with a `submit` function. To pass it to `with_tools()` the module needs a client for itself (`dagger module client add .`). An argument is a string, a number, a boolean or a list of these. A nested value is not possible, so the angles of a plan are parallel lists or one JSON string. The role reads the submitted values from the tool call in `messages()`.
   - **A failed check.** An exception in `submit` reaches the model as `exit code: 2`, without its message. So the role runs the check itself and sends the errors as the next prompt.
   - **The budget.** `loop(max_steps=N)` raises at its cap and the conversation is lost. A role calls `step()` in a loop of its own until `has_pending()` is false, which keeps the conversation for a `limit` envelope.
   - **The conversation.** `messages()` gives every block, tool call and tool result, and the token usage of each message. Reading 9 messages took about 1 second.
4. **Step 4:** how a raw source travels from a tool to the envelope, and whether artifacts stay inline or leave as an exported directory. Measure the largest envelope first.
5. **Closed in the scaffold:** the engine starts on beta.28, which holds the upstream fix. The released Python SDK (v1.8.0) does not compile on beta.28, so `dagger.toml` pins the SDK to a commit after it. That commit changed the SDK's Python API, so step 4 rechecks the agent-loop facts of `docs/research/loom-v1/report.html`.
6. **New:** Dagger reads a module's function list from generated files (`sdk/`, `clients/` and `sdk/entrypoint/types.dang`, about 1.2 MB per module). They are committed, and a change of a module's source needs `dagger generate -y`.
7. **Decided in ADR 0007 and built in the scaffold:** the kernel runs a proxy that removes them, and a step's topology names the ones it keeps. The facts behind it: Dagger adds 13 tools of its own to every model call. One of them, `DangEval`, runs code against the Dagger API. Their definitions are 20 KB, about 5,000 tokens in each call. Neither beta.28 nor Dagger's main branch has an option that leaves them out (`MCP.Tools` in `core/mcp.go`). So a role's tool list is not only what its workflow gives it, and the model call inside `search` carries the 13 tools too. Two ways around it were tried in the scaffold:
   - **A function with a built-in's name does not replace it.** Dagger lowers the first letter (`DangEval` becomes `dangEval`), so both tools are sent.
   - **A proxy that removes them works.** Dagger sends its model calls to `ANTHROPIC_BASE_URL`. A proxy on the host took the 13 tools out of each request and passed it on. The endpoint received only the module's tools (1.7 KB in place of 22 KB) and Dagger's loop ran to its end unchanged. This ran against the stand-in, so streaming from the real API through a proxy is not checked.
   - **The proxy can leave a chosen tool in.** With `ListSkills` kept, the stand-in called it and Dagger ran it.
   - **A hidden tool still runs.** The stand-in called `ListServices` by name after the proxy had removed it, and Dagger ran it. When the proxy closed the connection on such a reply, Dagger tried three times and the function failed with exit code 2.
   - **Each launch can have its own address.** Dagger accepts a path in `ANTHROPIC_BASE_URL` and calls `<address>/v1/messages`.
8. **Step 4:** with a real model key, confirm that the API accepts the requests as Dagger sends them: `max_tokens` of 128000 for `claude-opus-5-5` and 8192 for `claude-haiku-5-5`, prompt caching on the system prompt and the last message, and no thinking setting. Dagger reads `ANTHROPIC_API_KEY` from the environment of the `dagger` command, or from a `.env` file in the directory where it runs. The runner starts `dagger` in an empty directory (ADR 0007), so for Loom the key is in the environment of `loom serve`. Its default model is `claude-sonnet-4-6`, so a role names its model. Seen in step 4 against the stand-in: `with_reasoning_effort("high")` on `claude-opus-5-5` makes Dagger send adaptive thinking and `output_config.effort`, and `step(max_tokens=)` sets the request's `max_tokens`. By Dagger's source, a reply that the cap cuts off raises `model finished: max_tokens`, and a role ends that as `limit`. This path has not run. **Checked in step 4 with a real model:** `scope` ran on the three tuning questions. The model took the request as Dagger sends it (adaptive thinking, effort, `max_tokens` of 16000, caching on the system prompt and the last message), and its streamed reply with thinking came back through the kernel's proxy. The upstream was a local proxy of the owner's in front of the API (`ANTHROPIC_BASE_URL` of `loom serve`), not the API itself. Still open: the request of `claude-haiku-5-5`, a call with tools, and a long reply.
