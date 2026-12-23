# Design

## Context

See `proposal.md` for why. The facts this design rests on, checked in the code at 71f5a7e:

- A gate step holds `answers`, `on` and an optional list of `methods` (`internal/kernel/topology.go:465-477`). A method has the kind `command` or `annotate`; an `annotate` method names a module, a function, one input artifact and a map of the page results `approve` and `feedback` to answers. A gate with no list takes the command line only.
- The three gates of the repo, `plan` of `workflows/deep-research` and `workflows/stub` and `review` of `workflows/recall`, each list `command` and an `annotate` method of `../../modules/plannotator`.
- The kernel has one answer path for every method (`answer` in `internal/kernel/sqlite.go:796`). It checks that the gate lists the method and declares the answer, writes `loom.gate.answer` with the method, stores the answer as a feedback record of kind `answer`, and applies `Next`, in one transaction. `Answer` and `AnswerFromPage` wrap it for the command line and the page.
- The bundle of a step holds the last answer of a gate as its step, answer and comment (`bundleAnswer` in `internal/kernel/sqlite.go:418-432`).
- `loom open <run>` starts the page of the waiting gate through `kernel.Dagger.OpenPage`, prints its address, waits for one result and stops the page (`cmd/loom/open.go`). The page prints `127.0.0.1:<port>`, and the Dagger forward listens on every interface (`openspec/changes/archive/2026-11-28-add-gate-ui/evidence/02-page-module-call/prototype.md:36`).
- The viewer reaches the kernel through functions that `cmd/loom/view.go` hands it, such as `Abandon` (`internal/view/server.go:48-54`). Its routes are the run list, a run, its stream, start, abandon, raw bodies and workflows (`internal/view/server.go:87-95`). It shows no artifact. Its fold adds the gate that a waiting run waits at, with its answers (`internal/view/fold.go:285-301`).
- ADR 0020 says the viewer runs nothing itself. The decision record "The viewer starts the review page of a gate", written with this change, amends that.
- Another change, `outside-kinds`, is open in its own worktree and changes `internal/kernel/sqlite.go`. The second of the two to land merges that file.

## Goals / Non-Goals

**Goals:**

- A gate declares its gate kind (`choice`, `review`, `form`) and what it shows, and every method that can serve the kind answers it.
- The viewer answers a gate of every kind, shows the artifacts of a review, and starts the review page in a new tab.
- A form takes typed fields, which the kernel checks and the next step reads.
- A run that waits at a gate from before this change still answers.

**Non-Goals:**

- The gate kind `grant`, which needs the gateway of milestone 5.
- Comments on passages in the viewer; they stay on the review page.
- The methods of an artifact in the `feedback` block.
- Rendered Markdown: the page shows an artifact as plain text.

## Decisions

Each decision of this change, with its reason. The options not chosen are in `decisions.md`.

- **Scope.** The viewer answers a gate, reads the artifact of a review, and opens the review page in a new tab. The other gate kinds stay much simpler than a review. The work is two changes: this one, and a later one for the kind `grant`, which waits for the gateway (owner).
- **A gate declares its kind.** A workflow writes `gate_kind` as a flat field of the gate, and every method that can serve the kind answers it. A gate with no `gate_kind` is a choice (owner, agent).
- **The command line answers every kind**, a review too (owner).
- **The viewer starts the review page.** It does not leave this to `loom serve`. ADR 0030 records it (owner).
- **One answer function.** `AnswerGate` takes the method, the answer, the comment, the fields and the records, so a new method is no new function. `Answer` and `AnswerFromPage` go (agent).
- **The kernel holds the rule of which method serves which kind**, in one function next to the gate kinds (agent).
- **A run in flight with the old list of methods answers.** The kernel reads the old list as a gate kind when it loads a stored topology. A new `workflow.json` with a list of methods on a gate is refused (agent).
- **A form takes four field types:** text, number, yes or no, and one of a list. The kernel checks each. The step after a form reads the fields in the last answer of the gate in its bundle (agent).
- **`loom answer` takes a repeated flag** `--field <name>=<value>`, read by the type of the field (agent).
- **Three routes:** `POST /api/runs/{id}/answer`, `GET /api/runs/{id}/artifacts/{name}` and `POST /api/runs/{id}/page`. They pass the guard of every route and answer 200, 400, 404, 409 and 501 as abandon does (agent).
- **The page's address** is the host of the viewer's request with the page's port, so a tab on another device opens (agent).
- **The page shows an artifact as plain text**, in a block with no library, because a library is a new dependency (agent).
- **A second press of the page button** gives the address of the open page. One page stays open for each waiting gate (agent).
- **The run document gives a waiting gate** its kind, what it shows, its fields, whether a page can be opened and, after the fix round, its `page_error`. The page keeps its rules in Go, in the fold (agent).
- **The tests go as the Seam map says.** The page of the viewer is proven by `verify-checklist.md` (rule).
- **The change adds no library** (agent).
- **Five slices,** as in the Slices section, with S1 as the tracer bullet (agent).
- **ADR 0029 and ADR 0030** record the gate kind and the page started by the viewer. The terms Gate kind and Method go into `GLOSSARY.md` (owner).

## Risks / Trade-offs

- [The viewer now runs a Dagger process and holds a page's listener] → The page ends when its result is saved and when the viewer stops, as `loom open` does. A page left open with no result holds its process until the viewer stops.
- [The page's port is open on every interface] → ADR 0010 accepts it on a trusted network. The viewer gives the page's address on the host of the request, so the tab opens from another device too.
- [A breaking change of the gate form] → `loom check` refuses a `methods` list on a gate with a message that names `gate_kind`, and the three workflows of the repo change in the same slice. A stored run keeps its old list, and the kernel reads it as a kind.
- [A forged answer starts paid model calls] → the answer and page routes pass the Host, Origin and token checks of every route, and a refused request stores nothing.

## Migration Plan

A run that waits at a gate when the new `loom` is installed keeps its stored topology with its `methods` list. The kernel reads that list as a kind when it loads the run: a list with an `annotate` method is a review that shows its input and has its page, and any other list is a choice. No store migration runs.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| Manifest validation | `loom check` and `loom start` on workflow folders in a temp folder, and the topology checks of the kernel | Each gate kind and its refusals: an unknown kind, `shows`, `page` and `fields` on the wrong kind, a page with two artifacts or no module, a bad result map, a bad field, a `methods` list on a gate; a gate with no kind as a choice; the three workflows of the repo | How a run answers | none |
| Kernel store | The methods of the SQLite store on a real SQLite file in a temp folder | The method check against the kind, the answer check, the fields of a form, the journal entry with its method, the feedback record, nothing saved on a refusal, the bundle with the fields, an old stored `methods` list read as a kind | The HTTP answers of the viewer | The real SQLite file |
| loom commands | The `run()` of `cmd/loom` on a temp `LOOM_HOME`, with the fake page of `cmd/loom/fakepage_test.go` for `loom open` | `loom answer` with and without `--field`, its refusals and messages; `loom status` with the kind and the methods; `loom open` on a review with a page and its refusals | Nothing of the store that the Kernel store row does not catch | The real SQLite file; Dagger: a fake page stands in |
| Viewer server | HTTP requests to `view.Server` through `httptest` on a temp store, with fake answer and page functions for the answers of the routes, and the functions of `cmd/loom/view.go` on a real store with a fake page | The guard (403 and 401) on the answer and page routes, the body rules, 200, 400, 404, 409 and 501, the artifact bytes, the page address on the request's host, one page per gate, the save of the page's result and its stop, the run document of a waiting gate | A real Dagger page | The real SQLite file |
| Viewer page start | One integration test that starts `test/modules/stub-page` through the viewer's page function | The viewer starts a real page, its canned result moves the run on with the method `annotate`, and the page's address no longer answers | Plannotator itself, which the spec `plannotator-page` covers | A local Dagger engine |
| Page (not proven by a test) | Not proven by a test | | The answer buttons, the confirm, the comment box, the fields of a form, the artifact text and the page button. The page is plain JavaScript with no test runner in the repo, and its rules sit in the run document that the Viewer server row proves. Verify runs `verify-checklist.md` in a browser | A browser, driven by the Chrome DevTools server at verify |

## Interface sheet

Settled at Program design.

### Manifest validation

- A gate step of `workflow.json` takes, beside `kind`, `answers`, `on` and `max_visits`:
  - `gate_kind`: `"choice"`, `"review"` or `"form"`. Absent means `"choice"`.
  - `shows`: a list of artifact names, on a review only, with at least one name.
  - `page`: on a review only, `{"module": "<ref>", "function": "<name>", "results": {"approve": "<answer>", "feedback": "<answer>"}}`. `function` defaults to `annotate`. A review with a page shows exactly one artifact.
  - `fields`: on a form only, a non-empty map from a field name to `{"type": "text" | "number" | "boolean" | "one_of", "required": <bool>, "values": [<string>, ...]}`. `values` is required and non-empty for `one_of`, and refused on any other type.
- `methods` on a gate is refused. `methods` in the `feedback` block of an artifact stays as it is.
- Errors: each refusal of `loom check` and `loom start` names the gate, and the field or the kind where there is one, and creates no run. A `methods` list on a gate says that a gate declares its `gate_kind`.
- The kind `grant` is refused as unknown.
- Hides: the CUE schema in `internal/kernel/schema/workflow.cue` and the Go checks after it.

### Kernel store

- `kernel.Step` gains `GateKind string` (`gate_kind`), `Shows []string` (`shows`), `Page *ReviewPage` (`page`) and `Fields map[string]Field` (`fields`). `Methods` stays on `Step` only to read stored runs.
- `kernel.GateChoice`, `kernel.GateReview`, `kernel.GateForm`: the gate kinds. `kernel.MethodViewer = "viewer"` joins `MethodCommand` and `MethodAnnotate`.
- `(Step).GateKindOf()` returns the gate kind of a gate: `GateKind`, or for a stored step with `Methods` and no `GateKind`, `review` when the list holds an `annotate` method and `choice` otherwise. `(Step).GatePage() (ReviewPage, bool)` returns the page of a review and whether it has one, from `Page` or from the old `annotate` method, and `(Step).GateShows()` the artifacts it shows, from `Shows` or from that method's input.
- `kernel.Serves(method, gateKind string) bool`: `command` and `viewer` serve every kind, `annotate` serves `review`.
- `(*SQLite).AnswerGate(run string, a kernel.GateAnswer) ([]string, error)`, with `GateAnswer{Method, Answer, Comment string; Fields map[string]json.RawMessage; Rows []FeedbackRow}`. It replaces `Answer` and `AnswerFromPage`. In one transaction it checks the run waits at a gate, that the method serves the gate's kind, the answer, and the fields; writes `loom.gate.answer` with attrs `answer` and `method`, and `fields` when there are any; stores the answer as a feedback record of kind `answer` and the rows; and applies `Next`. It returns the ids of the rows given, in their order.
  - Errors, each with nothing written: an unknown run wraps `kernel.ErrRunNotFound`; a run that does not wait at a gate wraps `kernel.ErrNotWaiting`; a method that does not serve the kind, an undeclared answer, and fields that do not fit wrap `kernel.ErrAnswerRefused`. Each message names what is wrong: the methods that serve the kind, the gate's answers, the field and its type or values. A caller tells them apart with `errors.Is`.
- The bundle's last answer gains `fields`, an object, left out when the answer has none.
- Hides: the transaction, the field checks, and the read of an old `methods` list.

### loom commands

- `loom answer <run> <answer> [--comment "<text>"] [--feedback <file>] [--field <name>=<value>]...`: answers with the method `command`. Each `--field` value is read by the type of its field: a number for `number`, `true` or `false` for `boolean`, the text as it is for `text` and `one_of`. Exit 0 prints the run's new status and state; exit 1 prints the kernel's message, or `a field takes <name>=<value>` for a flag with no `=`, or the field and its type for a value that does not read as its type.
- `loom status <run>`: for a waiting gate, a line with its gate kind and the methods that serve it, in the order `command`, `viewer`, `annotate`; `annotate` only for a review with a page.
- `loom open <run>`: starts the page of the waiting review gate on the artifact it shows. A gate with no page fails with `run <run>: gate <gate> has no page`, exit 1, and starts no page. The rest is as today.
- Hides: the start and the wait of a page, which `loom open` and the viewer share in `cmd/loom`.

### Viewer server

- `view.Server` gains `Answer func(ctx context.Context, run string, a kernel.GateAnswer) (status, state string, err error)`, `Page func(ctx context.Context, run, host string) (address string, err error)` and `PageError func(run string) string`. Nil `Answer` or `Page` means the route answers 501. `PageError` gives the error of the last page that the viewer opened for the run, when that page failed or its result could not be saved. While a page of the run is open and the viewer cannot read the run from the store, it gives that read error too, after the error of a page where there is one. It gives `""` when there is none, a new page of the run has opened, or the run no longer waits at the gate whose page failed (the error of a page ends with the wait of its gate). The error of reading the run ends once the run can be read again. Nil means no page error.
- `POST /api/runs/{id}/answer`: body `{"answer": "<answer>", "comment": "<text>", "fields": {...}}`, one JSON object of `application/json`, at most 1 MiB, not `null`. The method is `viewer`. 200 `{"status": "...", "state": "..."}`; 404 for `ErrRunNotFound`; 409 for `ErrNotWaiting`; 400 for `ErrAnswerRefused` and any other body, with the message; 500 with the message for any other error.
- `GET /api/runs/{id}/artifacts/{name}`: 200 with the bytes of the newest artifact of that name that a step of the run delivered, as `text/plain; charset=utf-8`; 404 for an unknown run or name, for content that the store no longer holds and for a digest that is no bare file name; 500 when the journal of the run holds a step end that does not decode.
- `POST /api/runs/{id}/page`: no body is read. 200 `{"address": "<host>:<port>"}`, where `<host>` is the host of the request without its port; 404 for an unknown run; 409 when the run waits at no review gate with a page; 501 with no `Page`; 500 with the message when the page fails to start.
- The run document gives a waiting gate step `gate_kind`, `shows` (names), `fields` (each with `type`, `required` and `values`), `page` (true when a page can be opened) and `page_error` (the text of `PageError` for the run, left out when empty: the error of a page lasts until a new page of the run opens or the run leaves that gate, and the error of reading the run lasts until the run can be read again). `fold.go` computes the first four in Go, and the server adds `page_error`.
- `cmd/loom/view.go` gives `viewAnswer(store)` and `viewPage(store, runner)`. `viewPage` keeps one open page per run, gives its address on a second call, saves the page's result with `AnswerGate` and the method `annotate`, and stops the page then, when the result is `none`, when the gate no longer waits, and when `loom view` stops.
- Every route passes the Host, Origin and token guard of the server. On an address that is not loopback, a request to a route under `/api/` carries the token in the header `Authorization: Bearer <token>` or in `?token=`, and the guard sets no cookie and reads none. The page files need no token. The run page keeps the token in the session storage of its tab, and puts it in the query only for the stream of a run.
- Hides: the open pages, their listeners and their stop.

### Viewer page start

- The same `viewPage(store, runner)`, with the real `kernel.Dagger` runner and `test/modules/stub-page`, in an integration test of `cmd/loom`.

## Libraries

Settled at Program design.

none

## Docs

Settled at Slices and tests.

### New

- How a gate declares its kind, what it shows, its page and its fields, with an example of each kind: `docs/reference.md`.
- `loom answer --field <name>=<value>`: `docs/reference.md` and `README.md`.
- How to answer a gate, read its artifact and open its review page in the viewer: `docs/reference.md` and `README.md`.

### Changed

- The methods of a gate: search for `"methods"`, `annotate`, `kind": "command"`, `methods of a gate` and `allowed methods` in `docs/reference.md`, `README.md`, `docs/architecture.md`, `docs/program-design.md` (structure only), `docs/mvp.md` and `docs/snapshots.md`.
- `loom status` prints a waiting gate's kind and the methods that serve it: search for `loom status`.
- `loom open` starts the page that a review gate names: search for `loom open`.
- The viewer runs a page: search for `runs nothing` and `only queues` in the docs of the viewer.

### Retired

- The list of methods that a gate names in its step. An artifact keeps its own methods in its feedback block.
- `AnswerFromPage`.

### Removed

none

## Slices

### S1: Answer a choice gate in the viewer

Delivers: gate-kinds "A gate with no kind is a choice", "The viewer answers a choice", "A page does not answer a choice", "An old gate with the command line only is a choice"; gate-methods "An answer from the command line names the command line", "An answer from the viewer names the viewer"; run-viewer "A gate that waits is shown as waiting", "A delivered run is shown whole", "A request from another site answers nothing", "Another address needs the token to answer", "A waiting gate is answered from the viewer", "An answer of an unknown run is not found", "An answer to a run that does not wait is refused", "An undeclared answer is refused", "An answer that is no single JSON object is refused", "A viewer with no way to answer answers nothing", "An answer that fails for another reason is a server error", "A confirmed answer moves the run on" (verify checklist), "A cancelled answer changes nothing" (verify checklist), "In a replay the gate controls follow the run as it is now" (verify checklist).
Seam: Kernel store; Viewer server; Page (not proven by a test)
Depends on: none
Done when: a run that waits at a gate with no `gate_kind` and no `methods` moves on after `POST /api/runs/{id}/answer` with a declared answer, and its `loom.gate.answer` entry names the method `viewer`.

### S2: Declare a review gate

Delivers: gate-kinds "A review with a page starts a run", "An unknown kind is refused", "A list of methods on a gate is refused", "A choice that shows an artifact is refused", "A review with nothing to show is refused", "A page with two artifacts to show is refused", "A page with no module is refused", "A page result mapped to an undeclared answer is refused", "A page result with an unknown key is refused", "The command line answers a review", "An old gate with a page is a review"; gate-methods "An artifact that lists only a page refuses a comment from the command line", "An artifact that lists only a page refuses an imported record", "An artifact with no list takes a comment from the command line", "A waiting gate shows its methods", "A gate with no list shows the command line", "An artifact shows its methods", "A run of the stub workflow shows the methods of its plan gate", "A run of the stub workflow shows the methods of its report", "A run of the deep-research workflow shows the methods of its report"; gate-answers "A declared answer moves the run on", "An answer that the gate does not declare is refused", "A run that is not waiting is refused", "An unknown run is refused"; review-pages "An approve on the page moves the run on", "Feedback on the page gives the mapped answer and stores the comments", "The text of the page is the answer's comment", "An answer from a page records its method", "A page that is closed with no decision stores nothing", "A run that is not waiting is refused", "A gate with no page is refused", "An input that no step delivered is refused", "A module that is not there is refused", "An interrupted command stores nothing", "A page function of a module returns its result"; workflow-manifests "A valid manifest passes validation", "An unknown schema version is refused", "An agent step with a function field is refused", "An unknown outcome key in agent transitions is refused", "An undeclared answer key in gate transitions is refused", "A reserved terminal name used as a step id is refused", "An unknown step kind is refused", "Local relative module paths resolve and pin at start", "A missing local module or missing dagger-module.toml is refused", "A remote Git reference with an explicit version ref is accepted", "An unpinned remote reference or OCI reference is refused", "Editing a referenced local module changes module_digest"; recall-workflow "The gate has the answers approve and revise", "Approve delivers the run", "Revise goes back to the step distill", "The gate lists the command line and a page that shows the review text", "The envelope holds the two artifacts", "The lessons are the next revision", "The page of the gate finds the review text", "The envelope holds the conversation".
Seam: Manifest validation; Kernel store; loom commands
Depends on: S1
Done when: `loom check` passes on the three workflows of the repo with their gates declared as reviews, refuses a gate with a `methods` list, and `loom open` answers a review gate of the stub workflow through the fake page with the method `annotate`.

### S3: Read a review's artifact in the viewer

Delivers: run-viewer "The artifact of a gate is shown", "An artifact that the run did not deliver is not found", "The run document of a waiting review gives what it shows and its page".
Seam: Viewer server; Page (not proven by a test)
Depends on: S2
Done when: `GET /api/runs/{id}/artifacts/plan.md` of a run of the stub workflow that waits at `plan` answers with the bytes of its `plan.md`, and its run document gives the waiting gate the kind `review`, the artifact `plan.md` and a page.

### S4: Open the review page from the viewer

Delivers: run-viewer "A request from another site starts no page", "The page of a waiting review is opened from the viewer", "A second page request gives the open page", "A page that hands in no decision stores nothing", "A gate with no page is refused", "A viewer with no way to start a page starts none", "A page that fails to start is a server error"; review-pages "A page that the viewer opened ends with the viewer".
Seam: Viewer server; Viewer page start; Page (not proven by a test)
Depends on: S3
Done when: `POST /api/runs/{id}/page` on a run that waits at a review gate with the stub page answers with an address on the request's host, the page's canned result moves the run on with the method `annotate`, and the page's address no longer answers.

### S5: Answer a form gate

Delivers: gate-kinds "A form with fields starts a run", "Fields on a choice are refused", "A form with no field is refused", "A field of an unknown type is refused", "A pick with no values is refused", "A form answer with its fields moves the run on", "A missing required field is refused", "A value of the wrong type is refused", "A value that the pick does not declare is refused", "A field that the form does not declare is refused", "Fields at a choice are refused"; gate-answers "A form takes its fields from the command line", "A field value that does not read as its type is refused", "A field flag with no value is refused"; run-viewer "A form answer with a bad field is refused", "The run document gives a waiting form its fields".
Seam: Manifest validation; Kernel store; loom commands; Viewer server; Page (not proven by a test)
Depends on: S1
Done when: a run that waits at a form with a required `number` field moves on after `loom answer <run> go --field budget=5`, the bundle of its next step holds the field `budget` with the number 5, and the same answer with no `budget` is refused with nothing written.
