# Decisions

The context tool printed this file from the log. Do not edit it: the next print writes it again.

## Least confident

### Which runs can be abandoned?

> Every open run: ready, waiting and running

**Doubt:** A stop request for a running run depends on loom serve honouring it; with no serve running, the run stays running until serve starts again.

### Where do the run buttons sit in the viewer?

> In the header of the run page

**Doubt:** Abandoning many old runs needs one page visit each.

### What does the page show between a stop request and the end of a running run?

> The run as stopping, until loom serve ends it

**Doubt:** With no loom serve running, the run shows stopping until serve starts again.

### Which part ends a run from outside a step?

> One kernel store function, called by loom abandon and by the viewer through a function that cmd/loom gives the server

**Doubt:** The viewer process holds a write handle on the store, as it already does for Start.

### What does loom serve do when a run's status changed under it?

> Skip that run and go on: a run abandoned between pick and launch is left alone

**Doubt:** A real fault of the store could hide behind a skip; the skip covers only a run that is now final or stopping.

### Where does Start again take the earlier run's inputs from?

> The run document of the viewer gains the run's question, prompt, memory and workflow folder name, and the page fills the Start screen from it

**Doubt:** The workflow folder name comes from the folder of the run's module; a run started from a path outside the workflow list cannot be started again from the viewer.

### Does the change guard against two loom serve processes on one store?

> No, out of scope

**Doubt:** Two serves would both watch the same running run, which is harmless for a stop but not guarded.

### How does loom serve honour a stop request while a launch runs?

> A watcher reads the run's row at the poll interval during the launch and cancels the launch context when the row says stopping; after the launch returns, the kernel ends the run abandoned

**Doubt:** Whether the Dagger engine also stops a model call in flight when the dagger process group is killed is open; the proxy's upstream request ends when its client connection drops.

### What happens to a stopping run when loom serve is not running or starts again?

> On start, loom serve ends each stopping run abandoned, with no launch

**Doubt:** With no serve started, a stopping run shows stopping until one starts.

### Gap check: is the cut of a real dagger launch proven?

> Not proven by a new test: the stop cancels the same launch context as the timeout, which test/stop.sh and the launch tests prove

**Doubt:** If the engine keeps a model call running after the kill, the stop saves less money than it seems.

### What is the interface of the store for an abandon?

> Store.Abandon(run, by, reason) (Status, error): a ready or waiting run ends abandoned at once; a running run becomes stopping; any other status is an error

**Doubt:** A caller that needs to tell 'not found' from 'ended' reads it from typed errors, ErrRunNotFound and ErrRunEnded and ErrRunStopping.

### How does the kernel end a stopping run?

> Store.EndStopped(run): stopping to abandoned, with loom.run.end holding status, by and reason copied from the run's stop request

**Doubt:** Copying by and reason reads the newest loom.stop_request.start of the run, a read of the journal for text, not for state.

### How does the loop watch the row during a launch?

> Kernel gains Poll (the --poll of serve); Tick starts a watcher that reads the run's status every Poll and cancels the launch context on stopping; the watcher stops when the launch returns

**Doubt:** The store has one open connection; a status read of the watcher waits behind a write of the proxy, which may delay a stop by a little.

### What does the run document add for Start again and for an ended run?

> The run gains input (question, prompt, memory as name, artifact and revision) and workflow_dir (the folder name, empty when the folder is not in the workflow list), and the end's by and reason

**Doubt:** A run whose workflow folder moved has an empty workflow_dir; the page then says it cannot be started again from the viewer.

### How is run-actions cut into slices?

> S1 Abandon a waiting run (tracer bullet): Store.Abandon ends a ready or waiting run abandoned with loom.run.end holding status, by and reason; loom abandon <run> [--reason]; POST /api/runs/{id}/abandon; the Abandon button with its confirm and reason on the run page; loom serve skips a run that ended under it. Seams: store, CLI, view server, page checklist. Depends on: none. S2 Request a stop of a running run: the status stopping; Store.Abandon on a running run sets stopping with loom.stop_request.start; loom abandon and the route answer stopping; the refusals of an ended or stopping run; loom status and the page show stopping. Seams: store, CLI, view server. Depends on: S1. S3 loom serve honours a stop: the watcher cancels the launch of a stopping run; Store.EndStopped ends it abandoned with by and reason from the request; a step end or a retry that finds the row stopping ends it abandoned; serve ends each stopping run at its start. Seams: loop, store. Depends on: S2. S4 Start again: the run document gives input, workflow_dir and the end's by and reason; the page's Start again fills the Start screen; the page shows who ended a run and why. Seams: view server, page checklist. Depends on: S1.

**Doubt:** S3 touches the loop of loom serve, the riskiest part; a fault there could stop serve or lose a step's result.

### What does the watch of a launch do with a failed read of the store (verify finding F49, principle 2)?

> Stop the watch and have Tick return the read error after the launch result is written

**Doubt:** A passing read error (a busy store) now stops serve where the build passed it over

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| What does Start again do when you press it? | Fill the Start screen | owner |
| Should Abandon take a reason? | An optional reason | owner |
| Which runs can be abandoned? | Every open run: ready, waiting and running | agent |
| Where do the run buttons sit in the viewer? | In the header of the run page | agent |
| Does Abandon ask for a confirm? | Yes, a confirm dialog that names the run | agent |
| What does the page show between a stop request and the end of a running run? | The run as stopping, until loom serve ends it | agent |
| Which new terms of Product design go into GLOSSARY.md? | Abandon; Stop request | owner |
| Should loom abandon refuse an unknown flag, and a --reason with no value, with its usage line? | Keep the refusal and write it into the spec | owner |
| Should the step graph draw the open step of a stopping run as running? | Keep it and write it into the spec | owner |
| Should the abandon dialog close when you move to another run? | Keep it and write it into the spec | owner |

### What does Start again do when you press it?

> Fill the Start screen

**Why:** 

**Not chosen:**

- Queue at once after a confirm: No chance to change the question or the memory; a slip queues a paid run.

---

### Should Abandon take a reason?

> An optional reason

**Why:** 

**Not chosen:**

- A required reason: A forced reason is often filler, and it slows the common case.
- No reason: Later you cannot tell why a run was ended.

---

### Which runs can be abandoned?

> Every open run: ready, waiting and running

**Why:** The owner agreed to one Abandon verb for any open run, with a stop request for a running one.

**Not chosen:**

- Only ready and waiting runs: A running step is the one that spends money, and it could not be ended.

---

### Where do the run buttons sit in the viewer?

> In the header of the run page

**Why:** The run page shows the run before you act on it, and the list stays a list.

**Not chosen:**

- In each row of the run list as well: A row click opens the run, so a button there invites a stray abandon.

---

### Does Abandon ask for a confirm?

> Yes, a confirm dialog that names the run

**Why:** Every end is final (principle 3), so the one click that ends a run is confirmed.

**Not chosen:**

- No confirm: Abandon is final; a stray click ends a run for good.

---

### What does the page show between a stop request and the end of a running run?

> The run as stopping, until loom serve ends it

**Why:** The request is recorded at once, but only loom serve can end the launch, so the page shows the wait.

**Not chosen:**

- Nothing until the run ends: The person cannot tell that the request was taken.

---

### Which new terms of Product design go into GLOSSARY.md?

> Abandon; Stop request

**Note:** The owner gave no note.

---

### Should loom abandon refuse an unknown flag, and a --reason with no value, with its usage line?

> Keep the refusal and write it into the spec

**Why:** 

**Not chosen:**

- Take an unknown flag as the run id: `loom abandon --force r-1` would look up a run called --force and fail with a confusing not-found message.

---

### Should the step graph draw the open step of a stopping run as running?

> Keep it and write it into the spec

**Why:** 

**Not chosen:**

- Remove it: The open step of a stopping run would show as idle while it still runs.

---

### Should the abandon dialog close when you move to another run?

> Keep it and write it into the spec

**Why:** 

**Not chosen:**

- Remove it: A dialog left open could confirm an abandon of a run you left.

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| loom abandon ends an open run | public-contract | A new command with its arguments, output and exit codes, and a new form of the loom.run.end entry that readers of the journal rely on. | agent |
| The viewer abandons a run only for the person who started it | security | The route ends runs for good, so it must sit behind the Host, Origin and token guard of the viewer. | agent |
| A run ends once, with its row and its journal in step | lost-data | An abandon that races loom serve could leave the row and the journal apart, or make serve stop with an error mid-run. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| Where does a stop request for a running run live? | A new status, stopping | owner |
| Which part ends a run from outside a step? | One kernel store function, called by loom abandon and by the viewer through a function that cmd/loom gives the server | agent |
| What does loom serve do when a run's status changed under it? | Skip that run and go on: a run abandoned between pick and launch is left alone | agent |
| Where does Start again take the earlier run's inputs from? | The run document of the viewer gains the run's question, prompt, memory and workflow folder name, and the page fills the Start screen from it | agent |
| What does the end entry of an abandoned run hold? | The status, who asked (viewer or cli) and the optional reason | agent |
| Does the change guard against two loom serve processes on one store? | No, out of scope | agent |
| How does loom serve honour a stop request while a launch runs? | A watcher reads the run's row at the poll interval during the launch and cancels the launch context when the row says stopping; after the launch returns, the kernel ends the run abandoned | agent |
| Which wins when a step ends just as a stop is requested? | The stop: a run whose row says stopping ends abandoned, and the step's result is not applied | agent |
| What happens to a stopping run when loom serve is not running or starts again? | On start, loom serve ends each stopping run abandoned, with no launch | agent |
| Seam: the kernel store | The store's methods on a real SQLite store in a temp folder: abandon of a ready, waiting and running run, the end entry, the refusal of a final run, the start of serve on a stopping run | agent |
| Seam: the kernel loop | Kernel.Tick with a fake Runner that blocks until its context is cancelled, on a real store | agent |
| Seam: the loom abandon command | The run() of cmd/loom on a temp store: arguments, output, exit codes, an unknown run and a final run | agent |
| Seam: the viewer's abandon route and the run document | HTTP requests to the view server with a fake abandon function: the guard, the body, the answers, and the inputs that the run document gives for Start again | agent |
| Seam: the page buttons, the stopping display and Start again | Not proven by a test: checked in a browser by the change's verify checklist, as the page of journal-replay was | agent |
| Gap check: is the cut of a real dagger launch proven? | Not proven by a new test: the stop cancels the same launch context as the timeout, which test/stop.sh and the launch tests prove | agent |
| Which decisions of Architecture design get a decision record (ADR)? | A run waits for its stop as stopping | owner |
| How should a step cut by a stop square with principle 2? | Amend principle 2 for a person's abandon | owner |

### Where does a stop request for a running run live?

> A new status, stopping

**Why:** 

**Not chosen:**

- A journal entry only, the run stays running: The kernel and the viewer would have to replay the journal to know a stop is pending, which principle 3 names as a violation, and loom status would show running.

---

### Which part ends a run from outside a step?

> One kernel store function, called by loom abandon and by the viewer through a function that cmd/loom gives the server

**Why:** It follows the Start seam of the viewer and principle 4: the kernel writes the state change and its journal entry in one transaction.

**Not chosen:**

- The viewer writes the store itself: A second writer of the journal outside the kernel breaks principle 4.

---

### What does loom serve do when a run's status changed under it?

> Skip that run and go on: a run abandoned between pick and launch is left alone

**Why:** Abandon makes an outside status change a normal event, and the guarded writes already detect it; serve must treat it as a skip, not a fault.

**Not chosen:**

- Stop with an error, as today: Any abandon from the viewer could stop loom serve.

---

### Where does Start again take the earlier run's inputs from?

> The run document of the viewer gains the run's question, prompt, memory and workflow folder name, and the page fills the Start screen from it

**Why:** The Start screen and POST /api/runs exist; Start again only needs the inputs, which the row and the loom.run.start entry hold.

**Not chosen:**

- A new route that returns a ready start request: A second shape of the same inputs to keep in step.

---

### What does the end entry of an abandoned run hold?

> The status, who asked (viewer or cli) and the optional reason

**Why:** The owner chose an optional reason, and the journal should say who ended a run.

**Not chosen:**

- The status only, as today: The journal could not say why a run ended.

---

### Does the change guard against two loom serve processes on one store?

> No, out of scope

**Why:** Loom is single user first, and nothing today runs two serves; the stop request assumes one serve.

**Not chosen:**

- Yes, a lease on the store: A new mechanism that this change does not need.

---

### How does loom serve honour a stop request while a launch runs?

> A watcher reads the run's row at the poll interval during the launch and cancels the launch context when the row says stopping; after the launch returns, the kernel ends the run abandoned

**Why:** Cancelling the launch context is the path the launch timeout already uses: it kills the dagger process group.

**Not chosen:**

- Only between launches: A running step would go on until it ends or times out, up to 30 minutes, spending money.

---

### Which wins when a step ends just as a stop is requested?

> The stop: a run whose row says stopping ends abandoned, and the step's result is not applied

**Why:** The person's request is final, and the step's entries stay in the journal either way.

**Not chosen:**

- The step's result: The person asked to end the run; going on to the next step spends more.

---

### What happens to a stopping run when loom serve is not running or starts again?

> On start, loom serve ends each stopping run abandoned, with no launch

**Why:** Today a running run left by a dead serve is requeued at start; a stopping one has nothing left to do but end.

**Not chosen:**

- It is launched again: The person asked to stop it.

---

### Seam: the kernel store

> The store's methods on a real SQLite store in a temp folder: abandon of a ready, waiting and running run, the end entry, the refusal of a final run, the start of serve on a stopping run

**Why:** The store is where the row and the journal change in one transaction; its tests already run on a real store. Catches: the row and the journal in step, the guards. Misses: the timing of loom serve.

---

### Seam: the kernel loop

> Kernel.Tick with a fake Runner that blocks until its context is cancelled, on a real store

**Why:** The loop tests already use a fake Runner. Catches: the watcher cancels the launch, the run ends abandoned, a run changed under serve is skipped, the stop wins over a step end. Misses: the kill of the real dagger process, which the launch timeout already proves.

---

### Seam: the loom abandon command

> The run() of cmd/loom on a temp store: arguments, output, exit codes, an unknown run and a final run

**Why:** The commands of loom are tested through run(). Catches: the public contract of the command. Misses: nothing of the store that the store seam does not catch.

---

### Seam: the viewer's abandon route and the run document

> HTTP requests to the view server with a fake abandon function: the guard, the body, the answers, and the inputs that the run document gives for Start again

**Why:** The server tests already go through HTTP with a fake Start. Catches: 403 and 401, the refusals, the status codes, the inputs of a run. Misses: the page.

---

### Seam: the page buttons, the stopping display and Start again

> Not proven by a test: checked in a browser by the change's verify checklist, as the page of journal-replay was

**Why:** The page is plain JavaScript with no test runner in the repo; its behaviour rests on the routes, which the server seam proves.

---

### Gap check: is the cut of a real dagger launch proven?

> Not proven by a new test: the stop cancels the same launch context as the timeout, which test/stop.sh and the launch tests prove

**Why:** Every critical behaviour and owner answer is caught by a row; only the real process kill is left, and it is the existing timeout path.

---

### Which decisions of Architecture design get a decision record (ADR)?

> A run waits for its stop as stopping

**Note:** The owner gave no note.

---

### How should a step cut by a stop square with principle 2?

> Amend principle 2 for a person's abandon

**Why:** 

**Not chosen:**

- Write a step end with the outcome invalid: The journal would say the step was invalid when a person stopped it; and the skip of a run ended before launch still logs and drops.

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| Which journal event records a stop request? | loom.stop_request.start, with attrs by and reason, written in the transaction that sets the row to stopping | rule |
| What is the interface of the store for an abandon? | Store.Abandon(run, by, reason) (Status, error): a ready or waiting run ends abandoned at once; a running run becomes stopping; any other status is an error | agent |
| How does the kernel end a stopping run? | Store.EndStopped(run): stopping to abandoned, with loom.run.end holding status, by and reason copied from the run's stop request | agent |
| How does the loop watch the row during a launch? | Kernel gains Poll (the --poll of serve); Tick starts a watcher that reads the run's status every Poll and cancels the launch context on stopping; the watcher stops when the launch returns | agent |
| What does loom abandon print and exit with? | loom abandon <run> [--reason "<text>"]: prints '<run>: abandoned at <state>' or '<run>: stopping, loom serve ends it', exit 0; 'run <run>: not found', 'run <run>: has ended as <status>' or 'run <run>: is already stopping' on standard error, exit 1 | agent |
| What is the viewer's abandon route? | POST /api/runs/{id}/abandon with an optional JSON body {"reason"}, under the same guard and body rules as POST /api/runs; 200 {"status"}, 404 unknown run, 409 ended or already stopping, 501 with no Abandon function | agent |
| What does the run document add for Start again and for an ended run? | The run gains input (question, prompt, memory as name, artifact and revision) and workflow_dir (the folder name, empty when the folder is not in the workflow list), and the end's by and reason | agent |
| Where does the code go? | The store methods in internal/kernel/sqlite.go with their interface in store.go; the status in next.go; the watcher in loop.go; the command in cmd/loom/abandon.go; the route in internal/view/server.go; the buttons and the dialog in internal/view/page | agent |
| Does the change add a library? | No: the standard library and the repo's code are enough | agent |
| Is the body of the abandon route always JSON? | Yes: one application/json object up to 1 MiB, {} for no reason | agent |
| Where do by and reason stand in loom.run.end? | In the attrs beside status, body {}; reason left out when empty; an end written by Next holds status only | agent |
| Is the step's loom.step.end written when the stop wins? | No: only loom.run.end; no step end, no revision and no loom.retry | agent |
| Which errors may loom serve skip? | Only ErrRunEnded and ErrRunStopping from Begin, Retry and Finish; any other error still stops serve | agent |
| How does the fold show a call with no end entry in a stopping run? | Open while its launch has not ended; cut once the run has ended | agent |
| Which runs offer Start again? | Every run that has a workflow folder name in the list, ended or not; otherwise the page says it cannot be started again | agent |
| What happens to a stopping run under an older loom serve? | It is left alone: an older serve picks only ready runs and requeues only running ones | agent |
| What does the watch of a launch do with a failed read of the store (verify finding F49, principle 2)? | Stop the watch and have Tick return the read error after the launch result is written | agent |

### Which journal event records a stop request?

> loom.stop_request.start, with attrs by and reason, written in the transaction that sets the row to stopping

**Why:** docs/principles.md names a new event loom.<glossary term in snake_case>.<start or end>, and Stop request is a term of the glossary now; the run's end stays loom.run.end.

**Not chosen:**

- A new event of another form

---

### What is the interface of the store for an abandon?

> Store.Abandon(run, by, reason) (Status, error): a ready or waiting run ends abandoned at once; a running run becomes stopping; any other status is an error

**Why:** One method that hides the three cases; its callers (loom abandon and the viewer) only print the status it returns.

---

### How does the kernel end a stopping run?

> Store.EndStopped(run): stopping to abandoned, with loom.run.end holding status, by and reason copied from the run's stop request

**Why:** One guarded move from stopping; the loop calls it after a cancelled launch, after a step end or retry that finds the row stopping, and Requeue calls it at the start of serve.

---

### How does the loop watch the row during a launch?

> Kernel gains Poll (the --poll of serve); Tick starts a watcher that reads the run's status every Poll and cancels the launch context on stopping; the watcher stops when the launch returns

**Why:** It reuses the launch context that the timeout cancels, and the poll interval the person already sets.

---

### What does loom abandon print and exit with?

> loom abandon <run> [--reason "<text>"]: prints '<run>: abandoned at <state>' or '<run>: stopping, loom serve ends it', exit 0; 'run <run>: not found', 'run <run>: has ended as <status>' or 'run <run>: is already stopping' on standard error, exit 1

**Why:** It follows loom answer: one positional run, one flag, one line out, exit 1 with a message on a refusal.

---

### What is the viewer's abandon route?

> POST /api/runs/{id}/abandon with an optional JSON body {"reason"}, under the same guard and body rules as POST /api/runs; 200 {"status"}, 404 unknown run, 409 ended or already stopping, 501 with no Abandon function

**Why:** It mirrors the Start route and its refusals, which the owner kept in journal-replay; the server gets an Abandon func(ctx, run, reason) (string, error) from cmd/loom, which calls Store.Abandon with by viewer.

---

### What does the run document add for Start again and for an ended run?

> The run gains input (question, prompt, memory as name, artifact and revision) and workflow_dir (the folder name, empty when the folder is not in the workflow list), and the end's by and reason

**Why:** The page fills the Start screen from input and workflow_dir and shows who ended a run and why; all of it comes from the row and the run's start and end entries.

---

### Where does the code go?

> The store methods in internal/kernel/sqlite.go with their interface in store.go; the status in next.go; the watcher in loop.go; the command in cmd/loom/abandon.go; the route in internal/view/server.go; the buttons and the dialog in internal/view/page

**Why:** Each part sits beside its kin; no new package.

---

### Does the change add a library?

> No: the standard library and the repo's code are enough

**Why:** Nothing new is needed.

---

### Is the body of the abandon route always JSON?

> Yes: one application/json object up to 1 MiB, {} for no reason

**Why:** It keeps the same body rules as POST /api/runs, so a plain form post from another site never reaches Abandon.

---

### Where do by and reason stand in loom.run.end?

> In the attrs beside status, body {}; reason left out when empty; an end written by Next holds status only

**Why:** The attrs already hold status, and the step end leaves an empty error out the same way.

---

### Is the step's loom.step.end written when the stop wins?

> No: only loom.run.end; no step end, no revision and no loom.retry

**Why:** The step's result is not applied, so no end of the step is recorded; files the step stored stay unnamed in the artifact folder.

---

### Which errors may loom serve skip?

> Only ErrRunEnded and ErrRunStopping from Begin, Retry and Finish; any other error still stops serve

**Why:** The skip covers the outside change that Abandon makes and hides no other fault of the store.

---

### How does the fold show a call with no end entry in a stopping run?

> Open while its launch has not ended; cut once the run has ended

**Why:** A call of a stopping run may still be in flight until serve cuts the launch.

---

### Which runs offer Start again?

> Every run that has a workflow folder name in the list, ended or not; otherwise the page says it cannot be started again

**Why:** Start again only fills the Start screen, so it is safe on any run.

---

### What happens to a stopping run under an older loom serve?

> It is left alone: an older serve picks only ready runs and requeues only running ones

**Why:** The new status is unknown to it, so it neither launches nor ends the run.

---

### What does the watch of a launch do with a failed read of the store (verify finding F49, principle 2)?

> Stop the watch and have Tick return the read error after the launch result is written

**Why:** Tick already returns every other store error and serve stops on it; writing the launch result first keeps the run whole, and the error is not dropped

**Not chosen:**

- Log the error and keep watching: principle 2 names a logged and dropped error as a violation
- Cancel the launch on a failed read: a read error would cut a launch that nobody asked to stop

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is run-actions cut into slices? | S1 Abandon a waiting run (tracer bullet): Store.Abandon ends a ready or waiting run abandoned with loom.run.end holding status, by and reason; loom abandon <run> [--reason]; POST /api/runs/{id}/abandon; the Abandon button with its confirm and reason on the run page; loom serve skips a run that ended under it. Seams: store, CLI, view server, page checklist. Depends on: none. S2 Request a stop of a running run: the status stopping; Store.Abandon on a running run sets stopping with loom.stop_request.start; loom abandon and the route answer stopping; the refusals of an ended or stopping run; loom status and the page show stopping. Seams: store, CLI, view server. Depends on: S1. S3 loom serve honours a stop: the watcher cancels the launch of a stopping run; Store.EndStopped ends it abandoned with by and reason from the request; a step end or a retry that finds the row stopping ends it abandoned; serve ends each stopping run at its start. Seams: loop, store. Depends on: S2. S4 Start again: the run document gives input, workflow_dir and the end's by and reason; the page's Start again fills the Start screen; the page shows who ended a run and why. Seams: view server, page checklist. Depends on: S1. | agent |

### How is run-actions cut into slices?

> S1 Abandon a waiting run (tracer bullet): Store.Abandon ends a ready or waiting run abandoned with loom.run.end holding status, by and reason; loom abandon <run> [--reason]; POST /api/runs/{id}/abandon; the Abandon button with its confirm and reason on the run page; loom serve skips a run that ended under it. Seams: store, CLI, view server, page checklist. Depends on: none. S2 Request a stop of a running run: the status stopping; Store.Abandon on a running run sets stopping with loom.stop_request.start; loom abandon and the route answer stopping; the refusals of an ended or stopping run; loom status and the page show stopping. Seams: store, CLI, view server. Depends on: S1. S3 loom serve honours a stop: the watcher cancels the launch of a stopping run; Store.EndStopped ends it abandoned with by and reason from the request; a step end or a retry that finds the row stopping ends it abandoned; serve ends each stopping run at its start. Seams: loop, store. Depends on: S2. S4 Start again: the run document gives input, workflow_dir and the end's by and reason; the page's Start again fills the Start screen; the page shows who ended a run and why. Seams: view server, page checklist. Depends on: S1.

**Why:** S1 crosses the store, the CLI, the viewer route and the page with the least behaviour (a waiting run holds no process); each later slice adds one capability: the stop request, serve honouring it, and Start again.
