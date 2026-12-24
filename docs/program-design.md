# Program design

Status: approved by the owner, 2026-11-22. MVP step 2 in `docs/mvp.md`. Signatures without bodies. The reasons are in `docs/principles.md` and `docs/adr/`.

## File tree

```
loom-engine/
├── go.mod                  # modernc.org/sqlite (ADR 0006), cuelang.org/go (ADR 0018), oras-go (ADR 0027)
├── cmd/loom/main.go        # start, status, answer, serve and the other commands
├── cmd/loom/view.go        # view: serves the viewer (ADR 0020, ADR 0023, ADR 0031)
├── internal/kernel/
│   ├── topology.go         # Topology, Step
│   ├── next.go             # Next(): no I/O
│   ├── envelope.go         # Envelope, ParseEnvelope
│   ├── contract.go         # Take, Give, and the checks of loom check
│   ├── contract_bundle.go  # fills the bundle with what a step takes
│   ├── files.go            # the files that are no text: the folder a step gets, the folder it returns, the limit (ADR 0040)
│   ├── contract_gives.go   # Handed: an envelope against what its step gives
│   ├── kinds.go            # the kinds of a workflow, ReadFields
│   ├── kinds_store.go      # the table field_values
│   ├── loop.go             # Tick(): one launch for one run
│   ├── store.go            # Store, Run, Record
│   ├── sqlite.go           # Store on SQLite
│   ├── visit_digest.go     # what a visit of a step was made from, as one digest
│   ├── history.go          # the journal of a run, with the visits that it took over
│   ├── go_on.go            # a new run that goes on from a step of a finished one
│   ├── hold.go             # such a run waits before a step that may change something outside
│   ├── artifacts.go        # files named by digest
│   ├── source.go           # ParseSource: what a source of loom artifact add names
│   ├── storage_kind.go     # StorageKind, Pointer and the limits of a record
│   ├── git_kind.go         # GitKind: a git commit, read with the git program (ADR 0026)
│   ├── git_memory.go       # the memory of git and the programs that it starts, on Linux
│   ├── oci_kind.go         # OCIKind: a manifest of a registry, with oras-go (ADR 0027)
│   ├── web.go              # WebReader: a web page for a capture
│   ├── inner.go            # what a manifest says about a workflow step, and its checks (ADR 0037)
│   ├── inner_store.go      # the table of the inner runs, and their start
│   ├── inner_run.go        # what the kernel does with inner runs
│   ├── gate_off.go         # optional gates that are switched off
│   ├── runner.go           # Runner
│   ├── dagger.go           # Runner: dagger api call
│   ├── proxy.go            # ModelProxy: sets the tool list of every model call (ADR 0007) and records it (ADR 0021)
│   ├── calls.go            # CallJournal: the entries and the bodies of a model call (ADR 0021, ADR 0022)
│   ├── call_since.go       # what changed since the call that a model call goes on from
│   ├── prices.go           # the list of prices, prices.json, and the prices of one call
│   ├── actor.go            # Actor: who did something, and on whose behalf
│   ├── connections.go      # Connection: the accounts of the person, and where a key is found
│   ├── grants.go           # Grant: what a step may reach outside
│   ├── connector.go        # connector: which act a call is; the connector http
│   ├── connector_github.go # the connector github: git and the REST API
│   ├── gateway.go          # Gateway: calls through a connection (ADR 0033)
│   ├── gateway_reads.go    # Gateway: reads by host (ADR 0034)
│   ├── closed_engine.go    # ClosedEngine: what leaves the engine of Loom, and for whom (ADR 0036)
│   ├── module_build.go     # builds the modules of a step before it runs
│   ├── module_commands.go  # refuses a step module whose commands keep Dagger's API
│   ├── engine_use.go       # the entry that says which engine a run used
│   ├── scrub.go            # takes the key out of a reply
│   ├── outside_calls.go    # the entries of a call to the outside
│   ├── outside_launch.go   # the addresses that a launch gets as arguments
│   ├── fake_test.go        # fake Runner, with kill points
│   └── testdata/           # a stand-in for the dagger CLI, for tests without an engine
├── internal/engine/        # the engine of Loom: start, find, remove, the door and the relay (ADR 0036)
├── internal/enginetest/    # the engine that the integration tests share
├── internal/view/          # the viewer that loom view serves (ADR 0020)
│   ├── fold.go             # Doc: FoldWhole folds a run's journal as it is now, Fold as it stood after one entry
│   ├── layout.go           # Drawing: the layout of a workflow drawing
│   ├── server.go           # Server: the HTTP API, the page and the Host, Origin and token guard
│   ├── inner.go            # the inner runs in the document of a run
│   ├── stream.go           # the live stream of a run, as server-sent events
│   ├── page/               # index.html, app.js, style.css, built into the binary
│   └── testdata/golden/    # the expected drawing of each workflow
├── modules/
│   ├── role/               # modules/role: the shared package loom_role, no Dagger module (ADR 0015)
│   │   ├── src/loom_role/  # chat.py, role.py, lessons.py
│   │   └── tests/          # role.py and lessons.py, without Dagger
│   └── tools/              # search, fetch
├── workflows/              # one folder for each workflow: workflow.json and modules/<step>/
│   ├── deep-research/      # steps scope, research, write
│   ├── stub-files/         # two process steps: one draws a picture, one reads it and a PDF
│   ├── stub-item/          # a process step and an optional gate, with no model
│   └── stub-list/          # a workflow step over a list, and a process step
├── test/modules/           # helper modules of tests: stub-page, read-snapshot, probe, outside
├── test/restart.sh         # end-to-end restart test
└── docs/
```

## Go: types and interfaces

```go
type Topology struct { Schema, Name, Entry string; Steps []Step /* , Feedback, Memory, Snapshot, Kinds */ }
type Step struct {
    ID, Kind   string            // Kind: "agent", "process", "workflow" or "gate"
    Module     string            // agent: the Dagger module (a local path or a pinned Git reference); it runs the function run
    Takes      []Take            // agent: what the step gets; nil only in a stored run from before the declarations
    Gives      []Give            // agent: what the step hands over; nil as above
    MaxVisits  int               // 0 means no limit
    Config     json.RawMessage   // agent: a JSON object passed unchanged in bundle.config
    Secrets    map[string]string // agent: argument name -> environment variable
    BuiltinTools []string        // agent: Dagger's own tools for its model; absent means the default (ADR 0007)
    Snapshot   string            // agent: the argument that takes the snapshot folder
    Answers    []string          // gate
    On         map[string]string // outcome or answer -> step id, "deliver" or "abandon"
    GateKind   string            // gate: "choice", "review" or "form"; absent means a choice
    Shows      []string          // gate: the artifacts that a review shows
    Page       *ReviewPage       // gate: the page of a review (optional): module, function, results
    Fields     map[string]Field  // gate: the fields of a form: type, required, values
    Methods    []Method          // gate: the old list of methods, read only from a stored run
}

type Outcome string // done, ask, escalate, limit, invalid
type Status  string // ready, running, waiting, inside, delivered, abandoned, stopping

type Run struct {
    ID, Workflow, Module, ModuleDigest string // Module: the workflow folder
    Topology Topology           // copied at start
    Input    json.RawMessage    // the question
    TookIn   []ArtifactRef      // what the run takes in, as artifacts of the run
    State    string             // a step id
    Status   Status
    Visits   map[string]int     // times each step was entered
    Launches int                // launches of the current step
    Cut      int                // how many of them a stop of the kernel cut (ADR 0039)
}

// Next returns where the run goes after result: an outcome of an agent step,
// or an answer at a gate. Entering a step past MaxVisits gives limit. No I/O.
func Next(t Topology, state string, visits map[string]int, result string) (string, Status, map[string]int)

type Envelope struct{ /* the JSON below, field for field */ }

type Store interface {
    CreateRun(Run) error
    Requeue() error                      // at startup: running -> ready
    NextReady(skip ...string) (Run, bool, error)
    Bundle(Run) ([]byte, error)          // the step's input, built from the store
    Begin(Run, bundle []byte) error      // start record, status running, Launches+1
    Retry(Run, reason string) error      // loom.retry record, status ready
    CutLaunch(Run) error                 // the same, for a launch that the stop of this kernel cut
    OpenInner(Run, bundle []byte, inputs []json.RawMessage) error // start record, status inside, one row for each item
    NextInside() (Run, bool, error)      // a run whose inner runs let it go on
    StartInner(Run) ([]InnerRun, error)  // inner runs up to the limit, each with its row in one transaction
    PassGate(Run) error                  // the answer of an optional gate that is off
    Finish(Run, Record, state string, Status, visits map[string]int) error
    AnswerGate(run string, a GateAnswer) ([]string, error) // answer record and Next(), together
    Abandon(run, by, reason string) (Status, error) // a person's end of an open run
    EndStopped(run string) error         // the end of a stopping run
    Get(id string) (Run, bool, error)    // one run
}
type Runner interface {
    Launch(ctx context.Context, module string, s Step, bundle []byte, folders Folders) ([]byte, error) // Folders: the snapshot, the files taken, and where a returned folder goes
}
```

`Begin`, `Retry`, `Finish` and `Answer` are one transaction each. An error from `Launch` is a failed launch.

The storage kinds are Go code inside `loom`, behind one interface (ADR 0025). The store of files under their digest is the storage kind `file`, and has no implementation of the interface. A web page is no storage kind: it is read once and stored as a file.

```go
// ParseSource reads what a person typed. No I/O.
func ParseSource(text string) (Source, error)

type StorageKind interface { // GitKind, OCIKind
    Resolve(ctx context.Context, src Source) (Pointer, error)         // a name to a place and a content id
    Read(ctx context.Context, place, contentID string) ([]byte, error) // the record, checked against the id
}

type WebReader struct { Timeout time.Duration; MaxBytes int64 }
func (WebReader) Read(ctx context.Context, address string) (content []byte, mediaType string, err error)
```

## Store

`revisions` holds one row for each revision of an artifact. `facts(artifact, number, name, value)` holds the open facts of a revision, one row for each fact, keyed by the artifact, the number and the name. The columns of a revision stay as they are. The storage kind, the place and the source of a revision are rows of `facts` too, written by the kernel as `loom.storage_kind`, `loom.place` and `loom.source`. A revision with no row for a storage kind is a file. The column of the digest of a pointer holds its content id, and the artifact directory holds no file for it.

`field_values(artifact, number, name, type, value, rank)` holds the values of the declared fields of a kind, one row for each field of a revision. `rank` is a number to sort and compare by: the number itself, the time, or the place in the list of a `one_of`.

`runs` holds the fields of `Run`, one row per run. The artifacts of what a run takes in are rows of `revisions`. `journal(seq INTEGER PRIMARY KEY, run_id, time, event, step, attrs, body)` holds one row per record. `bodies(digest TEXT PRIMARY KEY, size, data)` holds the raw request and reply body of each model call once, gzip compressed, keyed by the SHA-256 digest of its raw bytes (ADR 0022).

Events: `loom.run.start`, `loom.step.start` (the bundle), `loom.step.end` (outcome, output, conversations, tool calls, artifact digests), `loom.retry` (why a launch failed), `loom.gate.answer`, `loom.stop_request.start` (`by` and `reason`) and `loom.run.end` (the status, and `by` and `reason` for a run that a person ended). The model proxy writes two more for each model call (ADR 0021): `loom.model_call.start` (the call id, the model, whether the reply streams, and the request by digest and size) and `loom.model_call.end` (the model, the status, the HTTP status, the request id, the stop reason, the duration, the usage, a refused tool or an error, the reply by digest and size, and the thinking, text and tool calls of the reply).

## The bundle and the envelope

A step gets what its `takes` name, and nothing else of the run. The kernel fills the bundle from the store without knowing the workflow. The bundle of a step `scope` that takes the question, its own `angles` and the answer of `plan`, at its second visit:

```json
{"run": "r-01", "step": "scope",
 "input":   {"question": "…"},
 "outputs": {"scope": {"angles": []}},
 "answer":  {"step": "plan", "answer": "revise", "comment": "…"},
 "answers": {"plan": {"step": "plan", "answer": "revise", "comment": "…"}}}
```

`outputs` holds data by step and name, from the last visit of the step that ended as `done`. `files` holds the taken files in the same way. A file that is no text has a `path` in the folder `files` in place of its `content` (ADR 0040). A stored run whose steps declare nothing gets the bundle of before: the whole input, every output, the last answer and every memory. Every step returns the envelope, with no Dagger-specific field:

```json
{"outcome": "done",
 "output": {"angles": [{"question": "…", "why": "…"}]},
 "artifacts": [{"name": "report.md", "media_type": "text/markdown", "content": "…", "why": "…", "facts": {"topic": "sky"}}],
 "conversations": [{"model": "claude-opus-5-5", "system": "…", "tools": [], "messages": [],
                    "usage": {"input": 0, "output": 0, "cache_read": 0, "cache_write": 0}}],
 "tool_calls": {"search": 0, "fetch": 0},
 "error": ""}
```

An artifact may hold `facts`, an optional object of text values. The kernel holds the envelope against the `gives` of the step (`Handed`). A thing that is not declared fails the launch. Each member of `output` becomes an artifact of the run, as each entry of `artifacts` does.

## Python: signatures

```python
# workflows/deep-research/modules/<step>. Each step module exposes one function, run,
# and returns the envelope as a JSON string.
# scope:
@function(cache="never")
async def run(self, bundle: dagger.File) -> str: ...       # output: angles (question, why)
# research:
@function(cache="never")
async def run(self, bundle: dagger.File, search_key: dagger.Secret,
                   search_url: str = "", private_hosts: bool = False) -> str: ...
                                                            # output: findings (angle, claim, url, quote, source), gaps, dropped
                                                            # search_url and private_hosts are for the tests
# write:
@function(cache="never")
async def run(self, bundle: dagger.File) -> str: ...       # artifact: report.md. output: title, words, sources, shortened, unmatched_figures

def check_plan(plan: dict) -> list[str]: ...                # the errors; empty means valid
def check_findings(reply: dict) -> list[str]: ...           # the same for a researcher's reply (shape only)
def check_quotes(findings: list, pages: dict) -> dict[int, str]: ...
                                                            # the findings whose quote is not on its fetched page
def check_report(report: str, urls: set[str]) -> list[str]: ...
                                                            # a title, some length, and no address that is not a finding's

# modules/tools. Every function is cached for the session (open point 9).
@object_type
class Tools:
    search_key: dagger.Secret
    search_url: str = BRAVE        # a test has a search service of its own
    private_hosts: bool = False    # and a page on a local address
    @function(cache="session")
    async def search(self, query: str) -> str: ...          # for the model: the summary, then each result's title and address
    @function(cache="session")
    async def fetch(self, url: str, start: int = 0) -> str: ...
                                                            # for the model: address, title, range, then up to 20,000 characters
    @function(cache="session")
    async def search_record(self, query: str) -> str: ...   # for the step: Brave's answer as it came, and the small model's conversation
    @function(cache="session")
    async def fetch_record(self, url: str) -> str: ...      # for the step: the page as it came, and as text
```

A run's digest covers the workflow manifest, every module folder that the workflow pins, and each local path dependency of those modules (`[tool.uv.sources]` in their `pyproject.toml`). A step also runs the code and the prompts of the modules it reaches through a Dagger client. The summary prompt of `search` is in `modules/tools`, and `research` reaches it through a client. Such a module is not in the digest today, so an edit to `modules/tools` leaves the digest unchanged. The scored round of milestone 1 ran under the old layout, where the digest covered every module in the modules folder. So the digest of that round shows that `modules/tools` was frozen too (`docs/milestones/1-mvp/judging.md`).

A step runs its role with a turn and token budget. A budget that runs out gives `limit`. A failed check goes back to the model once, and a second failure gives `invalid`.

A role's reply is its output. `scope` replies with the plan as one JSON object, and the step parses and checks it. It uses no `submit` tool (open point 3): the plan needs nested values, which a tool's arguments cannot hold, and without it the model call carries no tool at all. Built in step 4, with `scope`.

`research` runs one researcher for each angle, all at once. A researcher has `search` and `fetch` and a budget of 24 model calls, and is told when 4 are left. One reply has 32,000 output tokens, thinking included. A reply that hits that cap is asked for once more with twice the room, because Dagger keeps nothing of a cut-off reply and the researcher's work would be lost. Its reply is one JSON object with findings and gaps. Built in step 4:

- **The quote of every finding is checked by code.** The step looks for the quote in the text of the page that the researcher fetched. A finding that fails goes back to the model once. One that fails again is left out and listed under `dropped` with the reason.
- **An angle that fails does not fail the step.** An angle that ends as `limit` or `invalid` becomes a gap. The step is `done` when at least one angle gave a finding.
- **The step asks the tools for the record of each call** when the researchers are done. Every page and every search answer goes into the envelope as an artifact, as it came (principles 5 and 9). A finding's `source` is the digest of the page that holds its quote, and each tool result names the digest of what it was made from. Each call of the small model in `search` is a conversation in the envelope, and a failed one carries its error.
- **`fetch` refuses an address that is not public,** because a model picks the address after it has read pages that anyone may have written. It reads HTML and plain text. It does not read PDF files.

`write` is one model call without tools. Its prompt holds the request, and each angle with its findings and gaps. Its reply is the report. Built in step 4:

- **The step checks every address in the report.** An address that is not a finding's address goes back to the model once, and a second failure ends the step as `invalid`. The check also wants a title on the first line and at least 200 words. The shape that a request asks for, such as a word limit, is left to the model.
- **The step checks the figures next to each link.** A sentence that links to a finding's page holds only the figures of that page's findings, in their claims or quotes. One report put three discount rates next to a link to a page that held only one of them. Where a sentence links to several pages, a figure passes if one of them holds it. The check reads `1,000` as `1000` and `90 %` or `90 percent` as `90%`. It skips a year alone, a date, the number of a list item and a version after a name, such as Gemini 2.5. A sentence that fails goes back to the writer once, with the findings of its page. A second report that fails is kept, and the output lists each such sentence under `unmatched_figures`. The step does not end as `invalid` for it, because the rest of the report may serve.
- **The step counts the report's words and tells the writer.** A request may set a word limit, and a model counts badly: one report had 2,800 words against a limit of 2,500. The writer compares the count with the request and replies with a shorter report or with `OK`. A shorter report is taken if it passes the same check and has no more unmatched figures. The step itself knows no limit, because the limit belongs to the request.
- **The output counts the report:** its title, its words, the number of findings' pages it links to, and whether it was shortened. It lists `unmatched_figures` only when there are some.

## One tick

```
loom serve
├─ store.Requeue()                       # once, at startup
└─ next()                                # repeated, with up to --parallel launches at work, each of another run
   ├─ if run := store.NextInside(): start its inner runs, or end its step; return      # inner_run.go
   ├─ run := store.NextReady()
   ├─ if its gate is off: store.PassGate(run); return                 # gate_off.go
   ├─ if a workflow step: store.OpenInner(run, bundle, inputs); return
   ├─ if run.Launches - run.Cut == 2: store.Finish(run, invalid, …); return     # principle 2
   ├─ bundle := store.Bundle(run)
   ├─ store.Begin(run, bundle)
   ├─ out, err := runner.Launch(ctx, module, step, bundle)            # with a time limit
   ├─ if the kernel stops and cut it: store.CutLaunch(run); return
   ├─ env, err2 := ParseEnvelope(out)
   ├─ things, err3 := Handed(env, step, kinds)                        # what the step gives, with kinds and fields
   ├─ if err, err2 or err3: store.Retry(run, reason); return
   ├─ digests := artifacts.Put(things)
   ├─ state, status, visits := Next(run.Topology, run.State, run.Visits, env.Outcome)
   └─ store.Finish(run, endRecord(env, digests), state, status, visits)
```

`loom answer` and the viewer call `store.AnswerGate`, which applies `Next()` to the gate's answer. `loom abandon` and the viewer call `store.Abandon`.

## Test expectations

The number in brackets is the principle a test checks.

**Unit, Go**

- `Next`: a step's result, `done` too, follows the `on` map of that step to the next step, to `delivered` or to `abandoned`. A gate's answer follows the `on` map the same way. A result with no entry gives `abandoned`.
- `Next`: a step past `MaxVisits` gives `limit`. `limit` or `invalid` with no `on` entry for that outcome gives `abandoned`.
- A toy topology with step names of its own runs to `delivered` (7).
- `ParseEnvelope` rejects bad JSON, an unknown outcome, and `done` without an output (2).
- `Tick`: a failed launch is launched again with the same bundle. A second ends the step as `invalid`. An `invalid` envelope is not launched again (2).
- `Tick` never picks a `delivered` or `abandoned` run (3).
- `Bundle` gives the same bytes from a new kernel on the same store (6).
- `artifacts.Put` twice gives one file, named by its SHA-256 (9).

**Unit, Python**

- Each check accepts a valid value and names each error in a bad one.
- A report's words are counted without link addresses and table rules.
- A report passes with links to findings, also with a fragment or brackets in the address. An address that is no finding's is named.
- A quote is found on its page whatever the quote marks, dashes, line breaks and link targets are, and a quote that is not there is named.
- A page's HTML becomes text with its headings, lists, tables and links. A long line is broken at a space. An address that is not public is refused.
- A step returns `invalid` after a second failed check (8).

**Integration**

- `Launch` on the stub module returns an envelope that parses.
- A run survives closing and reopening the SQLite file.
- A non-zero exit, bad JSON and a timeout each count as a failed launch (2).
- The stub's conversation is in the journal unchanged (5).
- `scope` against the model stand-in: the request has the step's model, budget and prompt and no tool, and a plan that fails its check twice ends as `invalid` (8).
- `research` against the stand-in, with a search service and a page on a local address: the model sees only `search` and `fetch` and gets the page to its end, each source is requested once and is an artifact as it came, and a wrong quote goes back once and is then dropped (5, 8, 9).
- `write` against the stand-in: the prompt holds the request, the findings and the gaps, the report is the artifact, and an address that is no finding's goes back once and then ends as `invalid` (8). A figure that no finding of its page holds goes back once, and a second failure is kept and listed. The writer is told the report's length, and a shorter report is taken only if it passes the check.
- A researcher is told when 4 model calls are left. A reply that is cut off is asked for once more with twice the room, and a second cut-off ends as `limit`. A cut-off summary is on record.

**Crash injection.** A kernel that dies inside a step leaves one of three states. Before `Begin`, the run is `ready` and nothing is recorded. Between `Begin` and the commit in `Finish`, the run is `running` with an open start record. After the commit, the run is at its next state. Only the second state needs recovery, so one test covers it: a run left `running` is launched again after `Requeue`, with an unbroken journal and at most two start records for the step (4).

**End to end**

- `restart.sh`: start, wait at the gate, stop the kernel and the engine, start both, answer, `delivered`.
- Killing `loom serve` ends its `dagger api call` process group.

## Open points

1. **Closed in the scaffold:** `dagger api call` takes the bundle as a file argument. A `File` argument accepts a path on the host (checked on beta.28).
2. **Closed in the scaffold:** a tool function can make its own model call through the engine (`docs/milestones/1-mvp/decisions.md`). `search` in a tools module, called as a tool from a role's loop, called `core().llm(model="claude-haiku-5-5")` and got a reply. The tools module held only the search key. This was checked on beta.28 against a local stand-in for the Anthropic API, which records each request that Dagger sends. No model key was at hand, so the real API has not seen these requests (point 8).
3. **Closed in the scaffold,** with the same stand-in:
   - **The `Tools` object.** `dagger module client add ../tools`, run in the role's module, generates a client. `tools(search_key)` gives the object and `with_tools()` takes it. Each function becomes a tool, and its docstring is the tool's description.
   - **The `submit` tool.** It is an object type in the role's module with a `submit` function. To pass it to `with_tools()` the module needs a client for itself (`dagger module client add .`). An argument is a string, a number, a boolean or a list of these. A nested value is not possible, so the angles of a plan are parallel lists or one JSON string. The role reads the submitted values from the tool call in `messages()`.
   - **A failed check.** An exception in `submit` reaches the model as `exit code: 2`, without its message. So the role runs the check itself and sends the errors as the next prompt.
   - **The budget.** `loop(max_steps=N)` raises at its cap and the conversation is lost. A role calls `step()` in a loop of its own until `has_pending()` is false, which keeps the conversation for a `limit` envelope.
   - **The conversation.** `messages()` gives every block, tool call and tool result, and the token usage of each message. Reading 9 messages took about 1 second.
4. **Closed in step 4:** a raw source travels through Dagger's session cache, and artifacts stay inline. `search` and `fetch` call `search_record` and `fetch_record` through the module's own client. The step calls the same two functions with the same arguments when its model is done, and gets the cached records. A test asserts that each source is requested once. A function that returned 60 MB as a string came back through `dagger api call --silent` in 3.3 seconds. The first real run of `research` returned 90 pages and 37 search answers, about 13 MB in all.
5. **Closed in the scaffold:** the engine starts on beta.28, which holds the upstream fix. The released Python SDK (v1.8.0) does not compile on beta.28, so `dagger.toml` pins the SDK to a commit after it. That commit changed the SDK's Python API, so step 4 rechecks the agent-loop facts of `docs/loom-v1/report.html`.
6. **New:** Dagger reads a module's function list from generated files (`sdk/`, `clients/` and `sdk/entrypoint/types.dang`, about 1.2 MB per module). They are committed, and a change of a module's source needs `dagger generate -y`.
7. **Decided in ADR 0007 and built in the scaffold:** the kernel runs a proxy that removes them, and a step's topology names the ones it keeps. The facts behind it: Dagger adds 13 tools of its own to every model call. One of them, `DangEval`, runs code against the Dagger API. Their definitions are 20 KB, about 5,000 tokens in each call. Neither beta.28 nor Dagger's main branch has an option that leaves them out (`MCP.Tools` in `core/mcp.go`). So a role's tool list is not only what its workflow gives it, and the model call inside `search` carries the 13 tools too. Two ways around it were tried in the scaffold:
   - **A function with a built-in's name does not replace it.** Dagger lowers the first letter (`DangEval` becomes `dangEval`), so both tools are sent.
   - **A proxy that removes them works.** Dagger sends its model calls to `ANTHROPIC_BASE_URL`. A proxy on the host took the 13 tools out of each request and passed it on. The endpoint received only the module's tools (1.7 KB in place of 22 KB) and Dagger's loop ran to its end unchanged. This ran against the stand-in, so streaming from the real API through a proxy is not checked.
   - **The proxy can leave a chosen tool in.** With `ListSkills` kept, the stand-in called it and Dagger ran it.
   - **A hidden tool still runs.** The stand-in called `ListServices` by name after the proxy had removed it, and Dagger ran it. When the proxy closed the connection on such a reply, Dagger tried three times and the function failed with exit code 2.
   - **Each launch can have its own address.** Dagger accepts a path in `ANTHROPIC_BASE_URL` and calls `<address>/v1/messages`.
8. **Step 4:** with a real model key, confirm that the API accepts the requests as Dagger sends them: `max_tokens` of 128000 for `claude-opus-5-5` and 8192 for `claude-haiku-5-5`, prompt caching on the system prompt and the last message, and no thinking setting. Dagger reads `ANTHROPIC_API_KEY` from the environment of the `dagger` command, or from a `.env` file in the directory where it runs. The runner starts `dagger` in an empty directory (ADR 0007), so for Loom the key is in the environment of `loom serve`. Its default model is `claude-sonnet-4-6`, so a role names its model. Seen in step 4 against the stand-in: `with_reasoning_effort("high")` on `claude-opus-5-5` makes Dagger send adaptive thinking and `output_config.effort`, and `step(max_tokens=)` sets the request's `max_tokens`. A reply that the cap cuts off raises `model finished: max_tokens`. The role asks once more with twice the cap, and a second cut-off ends as `limit`. This ran against the stand-in and with real models: a cap of 16,000 cut off one researcher's last reply on tuning question T2, and a cap of 1,024 cut off most search summaries (point 9). The cut-off call is not in the conversation, so its tokens are not counted. **Checked in step 4 with a real model:** `scope` ran on the three tuning questions. The model took the request as Dagger sends it (adaptive thinking, effort, `max_tokens` of 16000, caching on the system prompt and the last message), and its streamed reply with thinking came back through the kernel's proxy. The upstream was a local proxy of the owner's in front of the API (`ANTHROPIC_BASE_URL` of `loom serve`), not the API itself. The first real run of `research` added calls with tools and the requests of `claude-haiku-5-5`. Still open: a refused call (ADR 0007).
9. **Found in step 4,** on beta.28:
   - **Dagger cuts each line of a tool result at 2,000 bytes.** By its source (`core/mcp.go`) it also cuts a whole result at 48 KiB. `fetch` first returned a page as one line of JSON, so a researcher got the first 2,000 bytes of a page and a note that the others were cut. The first real run showed it: 199 of 207 fetch results were cut. `search` and `fetch` now return plain text, with lines of at most 1,800 bytes and at most 40,000 bytes for a result. An engine-level test asserts that the model gets a page to its end. The stand-in could not show this before, because it does not read what a tool returns.
   - **Dagger's default function cache lasts across runs.** A function with the default cache returned the same value in two separate `dagger api call` commands. `cache="session"` keeps a result for one session, which is one launch. An argument that is left out and one that is given with its default value are the same call.
   - **`claude-haiku-5-5` thinks by default, and thinking counts toward `max_tokens`.** A summary of 110 words used 780 output tokens. With a cap of 1,024, the reply was cut off in 27 of 37 searches of the first real run, and the researcher got the links without a summary. The cap is 4,096 now.
   - **`with_tools(object, except_=[...])` hides functions from the model.** It takes the names as the Dagger API has them (`searchRecord`, not `search_record`).
