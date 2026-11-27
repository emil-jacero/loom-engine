# Design

## Context

See `proposal.md` for the reason. The decisions that are hard to change are in ADR 0009 (methods) and ADR 0010 (Plannotator). The store that every method writes to is in ADR 0008. Every question and every choice of the explore is in `questions.yaml` in this folder.

What exists today:

- A gate is a step with `answers`, `continue_on` and `jumps`. `loom answer` is the only way to answer it. `SQLite.Answer` saves the journal record, the answer's feedback record, the records of a file and the run's new state in one transaction.
- `CheckRecord` is a pure function. It refuses a record whose quote is not in the artifact exactly once.
- The kernel runs every step as `dagger api call --silent -m <module> <function>`, in its own process group. `loom serve` has a listener for model calls with one token for each launch. No other listener exists.
- Both workflow modules have one gate, `plan`, after the step `scope`. That step returns the plan as JSON output and delivers no artifact. The report comes from the last step, so no gate shows it.
- The bundle of a step carries the last gate answer and its comment.

What the side steps of explore found. The files are in `evidence/`:

- `evidence/01-plannotator-service/`: Plannotator 0.28.32 runs in a container and its page reaches the browser of the host. Its result is `{"decision": ..., "feedback": "<Markdown>"}`. `run2/host-result.json` is a real result.
- `evidence/02-page-module-call/`: `dagger api call ... up --ports <host>:<container>` keeps a module function's service up. A listener of the host that is passed as a service argument gets the result. A file argument arrives. Killing the process group closes the host port at once. `up` listens on all interfaces, and this Dagger version cannot limit it to `127.0.0.1`. A new module is ignored until the workspace `dagger.toml` names it.
- `evidence/03-plannotator-research/`: the quote that Plannotator returns is the browser's selection string. The line that it names is the first line of the paragraph. The results are `approved`, `annotated` and `dismissed`. An approve keeps its comments. The comment types are a general comment, a comment on a selection and a deletion, and a direct edit arrives as a diff. Plannotator's server takes comments from outside at `POST /api/external-annotations`. The release has `plannotator-linux-x64` with a `.sha256` file.

## Goals / Non-Goals

**Goals:**

- A workflow gets a page with one entry in its topology and no code.
- One contract between the kernel and every page module.
- The kernel checks every result, whatever the method, and saves it in one transaction.
- A person never loses a comment.

**Non-Goals:**

- No guard on the page's port.
- No second kind, and no page with more than one artifact.
- No engine test that runs Plannotator.
- No change to the bundle format, and no change to a prompt.

## Decisions

### Decided by the owner in explore

1. **The page opens at a gate, and on an artifact of a run that is delivered** (q1).
2. **A gate is answered through methods that the workflow declares.** The workflow's author owns the list. Plannotator is the one page program for now (q2, ADR 0009).
3. **The command line is a method like any other.** A gate with no list allows the command line only. A gate with a list allows exactly the methods on it (q3).
4. **Plannotator lives in a Dagger module of its own** that a workflow reuses (q4, ADR 0010).
5. **A method names the module and its function, and the kernel calls that module.** The value is a plain name now. It becomes a reference to a published Dagger module later (q8).
6. **A comment whose quote is not found stays attached to its quote.** The record is marked as failed, with the reason. It is never moved to the whole artifact (q7).
7. **After such a comment the run goes on.** Loom asks the person to review again, and the page opens with that comment in it. The first record and the repaired record are both kept (q6).
8. **The open port is accepted.** The page gets a random port, the docs say to open a page only on a trusted network, and Loom adds no confirmation and no guard (q13, ADR 0010).
9. **Two decision records,** 0009 and 0010 (q9).
10. **The engine tests only its own interfaces.** The tests of a module belong to that module (q15).

### Assumptions from explore

- **A1. The plan step also delivers the plan as an artifact, `plan.md`** (c1). A record on a passage needs the digest of an artifact (ADR 0008), and only a step delivers one. The module renders the plan in code. No prompt changes.
- **A2. After a revise from the page, the next step gets all remarks as the answer's comment** (c2). The page's result carries one text, and the bundle already carries the comment. The records are stored as well.
- **A3. The workflow maps the results of a page to the gate's answers,** in the method's entry (c3).
- **A4. The Plannotator module tries a second, tolerant search** before it gives up on a quote (c4). It takes the Markdown syntax out of the paragraph that Plannotator names, finds the quote there with runs of spaces as one, and sends the matching span of the file as the quote.
- **A5. The kernel sets the mark, from its own check, and only for a result from a page** (c6). A file on the command line with such a quote is still refused, because a person can correct the file.
- **A6. The command that opens a page holds the listener** (c7). It runs in the foreground, starts the page, listens with a random token that it keeps in memory, saves the result and stops the page. No journal record and no table holds a token. This differs from `docs/research/loom-v1/feedback-architecture.md`, which records a token when the run reaches the gate.
- **A7. Two commands:** `loom open <run>` at a waiting gate, and `loom review <run> <artifact>` for an artifact of a run (c8).
- **A8. The list of methods for an artifact lives in the `feedback` block,** under the artifact's name (c9).
- **A9. What each result gives** (c10). At a gate, the mapping of A3 gives the answer. On an artifact, an approve gives a record of kind `accept` and the comments, and feedback gives the comments only. A page that is closed with no decision stores nothing, and a gate still waits.
- **A10. The parser runs in the page's container,** after Plannotator exits (c11). A deletion becomes a comment on its quote. A direct edit becomes one comment on the whole artifact that holds the diff.
- **A11. The second review gets the marked comments through Plannotator's own endpoint for comments from outside** (c12). The kernel hands them to the page function as a file.
- **A12. The tests of the methods list and of the mark go at `ParseTopology` and at the record check,** as in `add-feedback-store` (c13).

### Assumptions from propose

- **A13. The entry of a method.** A gate:

  ```json
  {"id": "plan", "kind": "gate", "answers": ["approve", "revise"], "continue_on": "approve",
   "jumps": [{"on": "revise", "to": "scope"}],
   "methods": [
     {"kind": "command"},
     {"kind": "annotate", "module": "plannotator", "function": "annotate",
      "inputs": ["plan.md"], "results": {"approve": "approve", "feedback": "revise"}}
   ]}
  ```

  An artifact, in the `feedback` block:

  ```json
  "report.md": {
    "ratings": {"overall": {"scale": [1, 5], "pass": 4}, "useful": "thumbs"},
    "methods": [{"kind": "command"}, {"kind": "annotate", "module": "plannotator", "function": "annotate"}]
  }
  ```

- **A14. The rules of a list.** A kind is `command` or `annotate`. A list that is present and empty is refused. A list holds `command` at most once. A method of the kind `annotate` names a module and a function. At a gate it names exactly one input, and its `results` map `approve` and `feedback` each to an answer that the gate declares. On an artifact it has no `inputs` and no `results`. A list on an agent step is refused. `ParseTopology` checks all of this, so a wrong list stops `loom start`.
- **A15. The rule of the command line covers every command.** `loom answer` is refused at a gate that does not list `command`. The `loom feedback` commands and `loom feedback import` are refused for a target, an artifact or a gate, that has a list without `command`. A target with no list takes them as today.
- **A16. The contract of the kind `annotate`.** The kernel calls the page function with these arguments and adds `up --ports <host port>:8080`:

  | Argument | Meaning |
  |---|---|
  | `--artifact <file>` | the artifact to show |
  | `--name <name>` | its name in the run, such as `plan.md` |
  | `--callback tcp://127.0.0.1:<port>` | the kernel's listener, as a service |
  | `--callback-port <port>` | the port of that listener |
  | `--token <token>` | the token of this page |
  | `--comments <file>` | optional: the marked comments to show again, as `{"records": [...]}` |

  The function returns a service that serves the page on port 8080 of its container. The page sends one result, as a `POST` to `/result` of the listener:

  ```json
  {"token": "…", "result": "approve", "comment": "…", "records": [ … ]}
  ```

  `result` is `approve`, `feedback` or `none`. `none` means that the page was closed with no decision. `comment` is one text with all remarks. `records` are in the record format of `add-feedback-store`, each with the artifact's name as its target and the author kind `person`. A page sends records of kind `comment` only. The kernel answers 403 to a wrong token and saves nothing.
- **A17. Ports and the life of a page.** The kernel asks the system for two free ports: one for its listener on `127.0.0.1`, and one host port for the page. It starts the page and prints `page: http://127.0.0.1:<port>` when the port answers. It opens no browser. It waits for a result with no time limit. An interrupt stops the page, stores nothing and leaves a gate waiting. After a result the kernel ends the process group of the Dagger command.
- **A18. The mark.** The record format gets one field, `failed`, which holds the reason. The `feedback` table gets one column of that name, and a store that lacks the column gets it when it is opened. The kernel sets the field for a comment from a page whose quote is in the artifact not at all, or more than once with no text before or after it. A record that comes from a file and holds `failed` is refused. `loom feedback list` prints the mark and the reason.
- **A19. Which page, and which module.** `loom open` uses the first method of the kind `annotate` in the gate's list. The kernel resolves the `module` value when the page opens, as a path or as a name in `LOOM_MODULES`, as `loom start` does. A module that is not there fails the command and names the module.
- **A20. What the commands print.** `loom open` prints the page's address, then `<run>: <status> at <state>` as `loom answer` does, then the ids of the stored records. `loom review` prints the address and the ids. For each marked record both print its id, its quote and its reason, and one line that names the command to review again.
- **A21. A comment that is shown again.** The kernel hands a page every record of the run that is marked, targets the same artifact name, and is named by no later record in `repeats`. The Plannotator module posts each one as a general comment whose text starts with its id in brackets, such as `[f-12]`, then the quote and the first text. In the result, a comment on a passage whose text holds such an id becomes a record with `repeats` set to that id, and the id leaves the text. A general comment that still holds an id is left out of the result, because the person did not attach it.
- **A22. The Plannotator module.** It is `modules/plannotator`, entered in the workspace `dagger.toml`. Its container is a slim Python image with the Plannotator binary 0.28.32 for Linux x86-64, fetched from the release and checked against the release's SHA-256. It runs `plannotator annotate <file> --gate --json --result-file <path>` with `PLANNOTATOR_REMOTE=1` and `PLANNOTATOR_PORT=8080`. `sh scripts/test.sh` runs the module's Python tests. A machine with another processor type gets no page.
- **A23. The journal record of an answer names its method,** `command` or `annotate`, in its attributes.
- **A24. The stand-in page.** `modules/stub` gets a function `page` that keeps the contract of A16 with no Plannotator. It serves on port 8080, and it sends a canned result when a request asks it to. The kernel's integration test names it in a toy topology. The stub's real topology names the Plannotator module, as the deep-research workflow does.

### How a page result is saved

1. The command reads the run and its topology, and finds the method and the artifact's file by its digest.
2. It starts the listener and the page, and waits.
3. A result arrives. The kernel checks the token, then the result name.
4. For each record it runs the record check with the rule for a page: a quote that is not found gives a mark, and every other fault refuses the whole result.
5. It checks that each `repeats` names a stored record.
6. At a gate, `SQLite.Answer` writes the journal record, the answer's row with the page's text as its comment, the rows of the records and the run's new state in its one transaction. For an artifact, `AddFeedback` writes the rows in one transaction, and the run and its journal do not change.
7. The command stops the page and prints.

### Check against the ten principles

- **1 and 2:** the change adds no path and no outcome. A method is a way to give an answer that the topology already declares.
- **3:** `loom review` on a delivered run changes neither the run nor its journal.
- **4:** only the kernel writes. An answer from a page is saved with its records in one transaction.
- **5 and 6:** no model call changes. The next step reads the answer's comment from the journal, as today.
- **7:** the kernel reads the list of methods from the topology. It names no workflow and no page program. The stand-in page proves that.
- **8:** every result is checked in code before it is stored. The mark is the result of that check.
- **9:** the plan is a new artifact under its digest. A page reads an artifact and never changes it.
- **10:** Plannotator is a new dependency, with its reason in ADR 0010. The Go program gets none.

## Risks / Trade-offs

- **The page's port is open to the local network** → anyone there who finds the port can read the artifact and answer in the person's place, and a forged approve can start paid model calls. The owner accepts this for one person's machine (ADR 0010). The docs say so.
- **The data shape of Plannotator's endpoint for comments from outside is read from source and was not run** → slice 7 keeps it behind one function with a test against a fake server, and the real page is checked by hand at the result gate.
- **The change has eight slices** → each one leaves the tests green, and slices 5 to 7 can move to a later change with no rework of slices 1 to 4.
- **The parser depends on the text format of one Plannotator version** → the version is pinned, and a test holds a real result as a fixed sample.
- **A gate that lists only a page has no way out when the page cannot start** → Loom has no command that ends a waiting run. Both workflows of this repo list the command line too.
- **No automated test runs Plannotator in a browser** → the owner checks the real page by hand once, at the result gate.
- **The store's schema changes** → one column is added. A store of `add-feedback-store` gets it when it is opened.
- **A new run has a new digest** → the digest of a run covers the modules folder, which gets one more module.

## Slices

### S1: The topology takes a list of methods
Delivers: every scenario of "A workflow declares the methods of a gate" and of "A workflow declares the methods of an artifact".
Seam: `ParseTopology`, a pure function in `internal/kernel` (decided by the owner for `add-feedback-store`, reused here).
Depends on: none
Done when: `ParseTopology` reads a well-formed list on a gate and on an artifact, and refuses each malformed one with an error that names the part.

### S2: The command line is a method
Delivers: every scenario of "A method that is not listed is refused", of "An answer records its method" and of "A person sees the allowed methods", and the scenario "A gate that does not list the command line refuses the answer".
Seam: the `loom` commands through `run(ctx, args, out)` in `cmd/loom`, on a real SQLite file (decided by the owner for `add-feedback-store`, reused here).
Depends on: S1
Done when: `loom answer` is refused at a toy gate that lists only a page, and is accepted at a gate with no list.

### S3: The kernel opens a page and takes its result
Delivers: every scenario of "A person opens the page of a waiting gate", of "A page hands in its result with a token", of "A page ends with its command" and of "The kernel starts a page through Dagger".
Seam: the `loom` commands through `run(ctx, args, out)` on a real SQLite file, with a fake page that posts a canned result, and one integration test with the stand-in page function of `modules/stub` on a real Dagger engine (decided by the owner in this explore, q14 and q15).
Depends on: S2
Done when: `loom open` on a run that waits at a toy gate saves the answer and the records of a canned result, and the integration test gets the stand-in page's result through Dagger.

### S4: A quote that is not found is kept and marked
Delivers: the three new scenarios of "A feedback record has one target", and every scenario of "A marked record shows its mark".
Seam: the record check, a pure function in `internal/kernel`, and the `loom` commands through `run(ctx, args, out)` with a fake page (decided by the owner for `add-feedback-store`, reused here).
Depends on: S3
Done when: a canned page result with one quote that is not in the artifact saves every record, and `loom feedback list` shows that one with its mark.

### S5: A person reviews an artifact of a run on a page
Delivers: every scenario of "A person reviews an artifact of a run on a page".
Seam: the `loom` commands through `run(ctx, args, out)` on a real SQLite file, with a fake page (decided by the owner in this explore, q14).
Depends on: S4
Done when: `loom review` on a delivered run stores the records of a canned result, and the run's status, state and journal are the same as before.

### S6: The Plannotator module
Delivers: every scenario of "The Plannotator module turns a review into the result of a page", of "Each comment type becomes a comment record", of "A quote is found in the file's source" and of "The module pins Plannotator".
Seam: pure Python functions with fixed samples, in `modules/plannotator/tests/` (decided by the owner in this explore, q10).
Depends on: none
Done when: the parser turns the real result of `evidence/01-plannotator-service/run2/host-result.json` into three comment records, and `sh scripts/test.sh` runs the module's tests.

### S7: The second review
Delivers: every scenario of "A person is asked to review again" and of "A comment that is shown again names its first record".
Seam: the `loom` commands through `run(ctx, args, out)` with a fake page, and pure Python functions in `modules/plannotator/tests/` (decided by the owner in this explore, q10 and q14).
Depends on: S5, S6
Done when: a fake page gets the marked comments of the run as a file, and a repaired record names the first one in `repeats`.

### S8: The workflows declare their methods and deliver the plan
Delivers: every scenario of "The deep-research workflow declares its methods" and of "The deep-research workflow delivers its plan as an artifact".
Seam: the `loom` commands through `run(ctx, args, out)` on a real SQLite file, with the real modules and a local Dagger engine (decided by the owner for `add-feedback-store`, reused here).
Depends on: S3, S6
Done when: a run of the stub workflow that waits at its plan gate lists the artifact `plan.md`, and `loom status` names the methods `command` and `annotate` for that gate.
