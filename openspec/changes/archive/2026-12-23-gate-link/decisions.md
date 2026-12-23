# Decisions

The context tool printed this file from the log. Do not edit it: the next print writes it again.

## Least confident

### Which fields can a form gate take?

> Text, number, yes or no, one of a list

**Doubt:** A real form may need a list of values or a date, and adding a type later is a change of the public gate form.

### How does the step after a form gate read the form's fields?

> With the gate's answer in the bundle

**Doubt:** The settled rule that a step gets only what it declares may later want the fields as a declared input, which would move them.

### Which address does the viewer give the new tab of a page?

> The host name of the viewer's request with the page's port

**Doubt:** A viewer behind a proxy or a Tailscale name that maps only the viewer's port would give a tab that opens nothing.

### How does the page show a gate's artifact?

> As plain text in a pre block

**Doubt:** A long report in plain text may read badly enough that the owner asks for rendering at verify.

### What happens when the page button is pressed while a page of that gate is open?

> The viewer gives the address of the open page

**Doubt:** A page left open with no result holds a Dagger process until the viewer stops, and the viewer has no button to close it.

### How is Gate Link cut into slices?

> Five slices: S1 a choice gate answered in the viewer (the tracer bullet), S2 the review gate form in workflow.json, S3 the viewer shows the artifact and answers a review, S4 the viewer starts the review page, S5 the form gate

**Doubt:** S2 is the largest slice: it rewrites three workflows, the schema and loom open together, and may need to be split during the build.

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| What should acting on a gate in the viewer cover in this change? | Answer and read the artifact, as well as being able to open a plannotator review by clicking on a button which opens a new tab. The other types of gates should be much simpler | owner |
| How should the work on gates in the viewer be cut into changes? | Two changes | owner |
| Which fields can a form gate take? | Text, number, yes or no, one of a list | agent |

### What should acting on a gate in the viewer cover in this change?

> Answer and read the artifact, as well as being able to open a plannotator review by clicking on a button which opens a new tab. The other types of gates should be much simpler

**Why:** 

**Not chosen:**

- Answer with a comment: You approve a plan that the viewer does not show as such; you read it from inside a model call's text.
- Answer and read the artifact: A second new route, to read an artifact of a run, and a view for Markdown on the page.
- Full review in the viewer: The viewer rebuilds what Plannotator does, the reason ADR 0010 picked a page program; a much bigger change.

---

### How should the work on gates in the viewer be cut into changes?

> Two changes

**Why:** Keep it simpler: grant waits for the gateway.

**Not chosen:**

- One change: A long build and a large review; the grant kind is built with no gateway to enforce it, and a fault in one kind holds up the rest.
- Three changes: Three plan gates; the base must leave room for form and grant before they are built, so its shape is a bet on them.

---

### Which fields can a form gate take?

> Text, number, yes or no, one of a list

**Why:** Four field types cover the examples (a budget, a model pick, a missing value), and the kernel can check each one; the owner asked that the other kinds stay much simpler than review.

**Not chosen:**

- Text only: Text only: a step must parse a number or a pick out of free text, and the form cannot refuse a wrong value.
- A JSON schema: A JSON schema: a large contract for authors and a schema library or own checker, against the owner's 'much simpler'.

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| The viewer answers a gate only for the person who started it | security | A forged answer at a gate moves a run on and can start paid model calls, so the route must pass the Host, Origin and token checks of every viewer request. | agent |
| A workflow declares the kind of a gate | public-contract | The gate form of workflow.json is read by every workflow author and by loom check, so its fields and refusals are a public contract. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| How does a workflow say how its gate may be answered? | Declare the kind | owner |
| Who starts the Plannotator page when you press its button in the viewer? | The viewer starts it | owner |
| How does the step after a form gate read the form's fields? | With the gate's answer in the bundle | agent |
| May the command line answer a review gate? | Yes, every kind | owner |
| Seam of the gate form: where do its tests go? | Manifest validation through loom check and loom start, unit tests | rule |
| Seam of the answer by kind: where do its tests go? | The store functions of the kernel against a temp SQLite store, unit tests | rule |
| Seam of the viewer's answer, artifact and page routes: where do their tests go? | The viewer HTTP API through httptest against a temp store, unit tests | rule |
| Seam of the page started by the viewer: where does its test go? | One integration test through test/modules/stub-page | rule |
| Seam of the page of the viewer: buttons, comment box, form fields, artifact view | The run document of the fold in Go, and the browser checklist at verify | rule |
| Seam of loom answer for a form gate (--field name=value) | The loom answer command against a temp store, unit tests in cmd/loom | rule |
| Which decisions of Gate Link get a decision record in docs/adr/? | A gate declares its kind; The viewer starts the review page | owner |
| Which terms of Gate Link go into GLOSSARY.md? | Gate kind; Method | owner |

### How does a workflow say how its gate may be answered?

> Declare the kind

**Why:** 

**Not chosen:**

- List surfaces by name: Every new surface (the viewer now, the Pane later) means an edit of every workflow; form needs a method of its own too, so the list grows per surface and per kind.

---

### Who starts the Plannotator page when you press its button in the viewer?

> The viewer starts it

**Why:** 

**Note:** Plannotator is still running from a Dagger module right?

**Not chosen:**

- loom serve starts it: More parts: a page request and its address in the store, serve must be running, and the tab waits for serve's next poll; a new state that the kernel must keep and clean up.

---

### How does the step after a form gate read the form's fields?

> With the gate's answer in the bundle

**Why:** A step already gets the last answer of a gate in its bundle as step, answer and comment (internal/kernel/sqlite.go:418-432); the fields join that record.

**Not chosen:**

- As a memory artifact: As a memory artifact: a new revision per answer and a binding to declare, far more than a step needs to read a budget or a pick.

---

### May the command line answer a review gate?

> Yes, every kind

**Why:** 

**Not chosen:**

- No, review needs a surface that shows it: loom answer at the plan gates of deep-research, recall and stub is refused, so test/restart.sh and the docs change; a person on a terminal must start loom view or loom open.
- The gate decides: One more field in the public gate form, and two behaviours of review to test and to explain.

---

### Seam of the gate form: where do its tests go?

> Manifest validation through loom check and loom start, unit tests

**Why:** Manifest validation is a decision with no side effect, a unit test by the test strategy. Catches: each refused gate form and its message, the old methods form refused in a new workflow. Misses: how a run answers.

---

### Seam of the answer by kind: where do its tests go?

> The store functions of the kernel against a temp SQLite store, unit tests

**Why:** The store is reached in process by the test strategy. Catches: a surface that cannot serve the kind is refused, a form's fields are checked, the journal names the surface, the bundle carries the fields, a run in flight with the old methods form still answers. Misses: the HTTP answer of the viewer.

---

### Seam of the viewer's answer, artifact and page routes: where do their tests go?

> The viewer HTTP API through httptest against a temp store, unit tests

**Why:** The test strategy puts the viewer's API there. Catches: the guard on each route, 200, 404, 409 and 400 answers, nothing stored on a refusal, the artifact bytes, the page address and its stop, with a fake page opener. Misses: a real Dagger page.

---

### Seam of the page started by the viewer: where does its test go?

> One integration test through test/modules/stub-page

**Why:** Review page serving is a boundary, an integration test by the test strategy, as loom open has. Catches: the viewer starts a real page, the canned result moves the run on and the page stops. Misses: Plannotator itself, which its own spec covers.

---

### Seam of the page of the viewer: buttons, comment box, form fields, artifact view

> The run document of the fold in Go, and the browser checklist at verify

**Why:** The page of the viewer has no browser test; its rules sit in Go in the fold (docs/test-strategy.md, ADR 0020). Catches: which kind, answers, fields and surfaces the run document gives a waiting gate. Misses: the drawing of the controls, which the checklist looks at.

---

### Seam of loom answer for a form gate (--field name=value)

> The loom answer command against a temp store, unit tests in cmd/loom

**Why:** The CLI logic is a unit by the test strategy, as answer_test.go does today. Catches: a field flag is parsed and passed, a bad value refused with the kernel's message. Misses: nothing that the store seam does not catch.

---

### Which decisions of Gate Link get a decision record in docs/adr/?

> A gate declares its kind; The viewer starts the review page

**Note:** The owner gave no note.

**Not picked:**

- The command line answers every kind

---

### Which terms of Gate Link go into GLOSSARY.md?

> Gate kind; Method

**Note:** The owner gave no note.

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| How does a gate write its kind in workflow.json? | Flat fields on the gate | owner |
| What kernel function takes an answer from every method? | One function AnswerGate with the method, the answer, the comment, the fields and the records | agent |
| Where does the rule of which method serves which gate kind live? | In the kernel, one function next to the gate kinds | agent |
| How does a run in flight with the old methods list answer? | The kernel reads the old list as a gate kind when it loads a stored topology | agent |
| What routes does the viewer add for gates? | POST /api/runs/{id}/answer, GET /api/runs/{id}/artifacts/{name}, POST /api/runs/{id}/page | agent |
| Which address does the viewer give the new tab of a page? | The host name of the viewer's request with the page's port | agent |
| How does the page show a gate's artifact? | As plain text in a pre block | agent |
| How does loom answer take a form's fields? | A repeated flag --field <name>=<value>, parsed by the field's type | agent |
| What does the run document give a waiting gate? | Its gate kind, what it shows, its fields, and whether a page can be opened | agent |
| Which libraries does the change add? | None | agent |
| What happens when the page button is pressed while a page of that gate is open? | The viewer gives the address of the open page | agent |
| What is a gate with no gate_kind? | A choice | agent |

### How does a gate write its kind in workflow.json?

> Flat fields on the gate

**Why:** 

**Not chosen:**

- One kind per step: The step kind gate goes away: the drawing, the fold, the kernel and every doc that test for a gate change, and an old run's topology needs a second mapping.
- A nested gate block: Two keys named kind on one step, and answers and on stay outside the block, so the split is half done.

---

### What kernel function takes an answer from every method?

> One function AnswerGate with the method, the answer, the comment, the fields and the records

**Why:** The answer path is already one (answer in internal/kernel/sqlite.go:796); one entry with the method as a value makes a new method no new function. Answer and AnswerFromPage go.

**Not chosen:**

- A function per method, as Answer and AnswerFromPage are: A function per method: each new method adds a function, against the modular shape.

---

### Where does the rule of which method serves which gate kind live?

> In the kernel, one function next to the gate kinds

**Why:** The kernel checks every answer (ADR 0009, point 7); the command line and the viewer serve every kind, the page of a module serves a review.

---

### How does a run in flight with the old methods list answer?

> The kernel reads the old list as a gate kind when it loads a stored topology

**Why:** The store already reads old forms of a stored run (internal/kernel/old_topology_test.go); a list with annotate reads as a review with its page and shows its inputs, any other list as a choice. A new workflow.json with methods on a gate is refused.

**Not chosen:**

- Refuse the old runs: Refuse the old runs: a run that waits at a gate today could not move on after the update.

---

### What routes does the viewer add for gates?

> POST /api/runs/{id}/answer, GET /api/runs/{id}/artifacts/{name}, POST /api/runs/{id}/page

**Why:** They follow the routes of the viewer (internal/view/server.go:87-95) and the guard and the answers of abandon (openspec/specs/run-viewer/spec.md:173-206): 200, 400, 404, 409 and 501, and a refusal stores nothing.

---

### Which address does the viewer give the new tab of a page?

> The host name of the viewer's request with the page's port

**Why:** The page's port listens on every interface (openspec/changes/archive/2026-11-28-add-gate-ui/evidence/02-page-module-call/prototype.md:36), so the host that reached the viewer reaches the page.

**Not chosen:**

- 127.0.0.1 and the port, as loom open prints: 127.0.0.1: a browser on another device opens nothing.

---

### How does the page show a gate's artifact?

> As plain text in a pre block

**Why:** The page has no library today, and a plan in Markdown reads well as text.

**Not chosen:**

- Rendered Markdown with a library: A Markdown library: a new dependency of the page, which principle 10 asks a decision record for.

---

### How does loom answer take a form's fields?

> A repeated flag --field <name>=<value>, parsed by the field's type

**Why:** It follows the flags of loom start (--memory <name>=<artifact>) and loom feedback; the kernel checks the value.

---

### What does the run document give a waiting gate?

> Its gate kind, what it shows, its fields, and whether a page can be opened

**Why:** The page of the viewer keeps its rules in Go, in the fold (docs/test-strategy.md, Rules); the fold already adds the waiting gate with its answers (internal/view/fold.go:285-301).

---

### Which libraries does the change add?

> None

**Why:** The Go standard library, the store and the page code that loom open has cover every part (principle 10).

---

### What happens when the page button is pressed while a page of that gate is open?

> The viewer gives the address of the open page

**Why:** One page per waiting gate, as loom open has; it stops when its result is saved, when the gate no longer waits, or when the viewer stops.

**Not chosen:**

- The viewer refuses with 409: Refuse: a tab closed by mistake cannot be opened again until the viewer stops.

---

### What is a gate with no gate_kind?

> A choice

**Why:** A gate with no list of methods takes the command line only today (internal/kernel/topology.go MethodKinds), which is what a choice is.

**Not chosen:**

- Refused: Refused: every simple gate must write gate_kind choice, and a gate with no methods today already takes only an answer and a comment.

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is Gate Link cut into slices? | Five slices: S1 a choice gate answered in the viewer (the tracer bullet), S2 the review gate form in workflow.json, S3 the viewer shows the artifact and answers a review, S4 the viewer starts the review page, S5 the form gate | agent |

### How is Gate Link cut into slices?

> Five slices: S1 a choice gate answered in the viewer (the tracer bullet), S2 the review gate form in workflow.json, S3 the viewer shows the artifact and answers a review, S4 the viewer starts the review page, S5 the form gate

**Why:** S1 crosses the manifest, the kernel's answer, the viewer's API and its page with the least behaviour; each later slice adds one kind or one route.

**Not chosen:**

- Three slices by layer: kernel, CLI, viewer: By layer: no slice before the last makes a scenario true through the viewer, against the cut rule that each slice delivers a scenario.
