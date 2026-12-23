# Tasks

## 1. Answer a choice gate in the viewer

The scenarios "A confirmed answer moves the run on", "A cancelled answer changes nothing" and "In a replay the gate controls follow the run as it is now" are proven by `verify-checklist.md`, not by a test.

- [x] 1.1 Write the tests: store tests in `internal/kernel` on a temp SQLite file for `AnswerGate` at a gate with no `gate_kind` through the methods `command` and `viewer`, its refusal of the method `annotate` at a choice, an unknown run and a run that does not wait, and an old stored gate that lists only `command`; viewer server tests through `httptest` with a fake answer function for the guard, the body rules and each answer of `POST /api/runs/{id}/answer`, a test of the answer function of `cmd/loom/view.go` on a real store, and a fold test of the run document of a waiting gate with its gate kind; covering the scenarios of S1.
- [x] 1.2 Add the gate kinds, `MethodViewer`, `Serves`, `(Step).GateKindOf()` with the reading of an old `methods` list, `ErrNotWaiting`, `ErrAnswerRefused`, `GateAnswer` and `AnswerGate` to `internal/kernel`, and make `Answer` and `AnswerFromPage` call it until S2 removes them. Check that the kernel tests of 1.1 pass.
- [x] 1.3 Add `Answer` and `POST /api/runs/{id}/answer` to `internal/view/server.go` with the body rules and the answers of the interface sheet, give the run document of a waiting gate its `gate_kind` in `internal/view/fold.go`, and give the server its answer function in `cmd/loom/view.go`. Check that the viewer tests of 1.1 pass.
- [x] 1.4 Add to the run page in `internal/view/page` the gate kind of a waiting gate, a button for each answer, a comment box and a confirm that names the answer, which shows the message of a refused answer, and no controls in a replay of a run that no longer waits. Check that `sh scripts/test.sh` passes.

## 2. Declare a review gate

- [x] 2.1 Write the tests: manifest tests through `loom check` and `loom start` for a review with a page, each refusal of a review and of a page, an unknown kind and a `methods` list on a gate, and the three workflows of the repo; store tests for an answer of the command line at a review and an old stored gate with an `annotate` method; command tests through `run()` for `loom answer` at a review, `loom status` with the kind and its methods, and `loom open` on a review with the fake page and its refusals; covering the scenarios of S2.
- [x] 2.2 Add `gate_kind`, `shows` and `page` to the gate step of `internal/kernel/schema/workflow.cue` and the Go checks of the topology, refuse `methods` on a gate, resolve and pin the module of a `page` as an `annotate` module is today, and add `(Step).GatePage()`, which gives a `ReviewPage` and whether the gate has one, and `(Step).GateShows()`. Check that the manifest tests of 2.1 pass.
- [x] 2.3 Declare the gate `plan` of `workflows/deep-research/workflow.json` and `workflows/stub/workflow.json`, and the gate `review` of `workflows/recall/workflow.json`, as reviews with their `shows` and `page`, and change each test fixture that writes a gate with `methods`.
- [x] 2.4 Make `loom open` start the page of the gate's `GatePage()` on its `GateShows()`, make `loom answer` and `loom open` call `AnswerGate`, remove `Answer` and `AnswerFromPage`, and make `loom status` print the gate kind and the methods that serve it. Check that `sh scripts/test.sh` passes.
- [x] 2.5 Write the gate form with an example of a review, `loom status` with the kind and its methods, and `loom open` on a review into `docs/reference.md`, and change each place that the Docs section of the design names for the methods of a gate.

## 3. Read a review's artifact in the viewer

The page's text view of an artifact is proven by `verify-checklist.md`, not by a test.

- [x] 3.1 Write the tests: viewer server tests through `httptest` on a temp store for `GET /api/runs/{id}/artifacts/{name}` of a delivered artifact, an unknown run and an unknown name, and a fold test of the run document of a waiting review with `shows` and `page`; covering the scenarios of S3.
- [x] 3.2 Add `GET /api/runs/{id}/artifacts/{name}` to `internal/view/server.go`, and give a waiting gate `shows` and `page` in `internal/view/fold.go`. Check that the viewer tests of 3.1 pass.
- [x] 3.3 Show the text of each artifact that a waiting review shows on the run page in `internal/view/page`, as plain text. Check that `sh scripts/test.sh` passes.

## 4. Open the review page from the viewer

The page button and its new tab are proven by `verify-checklist.md`, not by a test.

- [x] 4.1 Write the tests: viewer server tests through `httptest` with a fake page function for the guard and each answer of `POST /api/runs/{id}/page`; tests of the page function of `cmd/loom/view.go` on a real store with the fake page for the address on the request's host, one page per gate, the save of the result with the method `annotate`, a result `none`, and the stop when the viewer stops; one integration test of the page function with `test/modules/stub-page`; covering the scenarios of S4.
- [x] 4.2 Move the start and the wait of a page out of `cmd/loom/open.go` into a part that `loom open` and the viewer share, add `Page` and `POST /api/runs/{id}/page` to `internal/view/server.go`, and give the server `viewPage(store, runner)` in `cmd/loom/view.go`, which keeps one open page per run and stops each page when `loom view` stops. Check that the tests of 4.1 pass.
- [x] 4.3 Add a button that opens the review page in a new tab to a waiting review with a page on the run page in `internal/view/page`. Check that `sh scripts/test.sh` passes.
- [x] 4.4 Write the answer controls, the artifact view and the page button of the viewer, and the routes `POST /api/runs/<run>/answer`, `GET /api/runs/<run>/artifacts/<name>` and `POST /api/runs/<run>/page`, into `docs/reference.md` and the list "What Loom does today" of `README.md`, and change the places that say that the viewer runs nothing.

## 5. Answer a form gate

The fields of a form on the run page are proven by `verify-checklist.md`, not by a test.

- [x] 5.1 Write the tests: manifest tests for a form with fields and each refusal of a field; store tests for `AnswerGate` at a form with its fields, each refused field, fields at a choice, and the bundle of the next step with the fields; command tests through `run()` for `loom answer --field` and its refusals; a viewer server test of a form answer with a bad field and a fold test of the run document of a waiting form; covering the scenarios of S5.
- [x] 5.2 Add `fields` to the gate step of `internal/kernel/schema/workflow.cue` and its Go checks, the field checks to `AnswerGate`, `fields` to the attrs of `loom.gate.answer` and to the last answer of the bundle, and `--field` to `loom answer`. Check that the kernel and command tests of 5.1 pass.
- [x] 5.3 Give a waiting form its `fields` in `internal/view/fold.go`, and add an input for each field by its type to the run page in `internal/view/page`, sent with the answer. Check that `sh scripts/test.sh` passes.
- [x] 5.4 Write the form gate with an example, its field types, `loom answer --field` and the `fields` of the bundle's last answer into `docs/reference.md`, and `--field` into `README.md`.
