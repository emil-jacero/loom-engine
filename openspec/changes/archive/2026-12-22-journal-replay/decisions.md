# Decisions

The context tool printed this file from the log. Do not edit it: the next print writes it again.

## Least confident

### Where does the rename from slot to memory run?

> A run of its own in another session

**Doubt:** If the rename run is not started soon, this run's plan gate waits on it, and the owner may prefer one thread for both.

### Who folds the journal into what the page shows?

> The server folds it into a view document; the page only draws

**Doubt:** Playback in the page may need finer steps than the folded document holds, pulling logic back into JavaScript.

### Where is the workflow drawing laid out?

> Go lays out the shapes and lines; the page draws them as SVG

**Doubt:** Layout in Go is new code, where v0 had a working layout in JavaScript to port.

### How does Start in the viewer queue a run?

> The same kernel function that loom start calls

**Doubt:** The viewer then holds a write handle to loom.db while loom serve runs.

### What does a snapshot export hold of a model call?

> The two entries with their digests, not the bodies

**Doubt:** The later Lab replay across projects may need the bodies inside a snapshot.

### Does the conversation stay inline in the end entry of a step?

> Yes: the call entries come beside it, nothing is removed

**Doubt:** The same text is then stored twice, inline and in the bodies.

### Which journal events does the run list and the gate view rest on?

> The runs table and the events that exist, with no gate-wait event

**Doubt:** A gate answered outside the kernel's journal path would look open forever.

### Does the viewer show cost?

> Tokens only, no price

**Doubt:** You may read cost as the main number of a run.

### How does a live run reach the page?

> Server-sent events from a tail of the journal by seq

**Doubt:** A poll every few hundred ms of loom.db could contend with loom serve's writes under busy_timeout.

### Seam of the call recorder (model proxy)

> The proxy's HTTP interface, with an httptest upstream and a real SQLite store in a temp folder

**Doubt:** An httptest stream written by hand may differ from the real stream in event order.

### How is the page looked at in verify?

> A fixed checklist in tasks.md, run with the Chrome DevTools MCP server against a fixture LOOM_HOME

**Doubt:** The DevTools server is set up on this machine only, so a verify elsewhere cannot run the list.

### How does the proxy know the run and step of a call?

> Dagger.Launch reads run and step from the bundle it already builds, and passes them to Proxy.Open

**Doubt:** Reading ids back out of the bundle couples the launch to the bundle's field names.

### What happens when a call entry cannot be written?

> Start entry fails: the proxy forwards nothing and answers an api_error. End entry fails: the launch is marked failed, as for a refused tool, and the kernel retries it

**Doubt:** A store that is busy past busy_timeout would now fail launches that used to succeed.

### How does the stream of a live run work?

> The server reads new journal rows every 250 ms and sends the whole view document as event doc, and event end when the run ends; the run list re-reads /api/runs every 2 s

**Doubt:** A run of hundreds of calls makes each resend of the whole document large.

### How is the change cut into slices?

> S1 tracer: a JSON model call through the proxy writes loom.model_call.start and .end with both bodies, and loom view shows that run with its call and its thinking in the insight view (proxy, store, fold, server, command, page; depends on none). S2 guard: Host and Origin checks, --addr with token and cookie (viewer server, command; S1). S3 streamed replies, refused, failed and cut calls (call recorder; S1). S4 write failures: no forward when the start entry fails, a failed launch when the end entry fails (call recorder; S1). S5 the full fold and insight view: steps tree, launches, retries, crashed launch, waiting gate, bodies on demand (fold, viewer server; S1, S3). S6 live runs and the run list (viewer server; S5). S7 playback and panels: play button, lanes dropdown, resize and hide (page, verify checklist; S5). S8 workflow list and drawing in style A (layout, viewer server; S1). S9 Start from the viewer (viewer server; S2, S8; waits for the memory rename). S10 Tests only: a snapshot export holds the call entries with digests and no bodies (snapshot seam; S1). S11 docs: AGENTS.md no-UI line, docs/design.md loom-frontend, the event list in docs/program-design.md, the ADRs and glossary entries (text only; S1).

**Doubt:** S1 is large for a tracer: it creates the view package, the command and the page at once.

### How does the page replay a run?

> The page asks the server for the view document as it stood after a given journal entry (?at=<seq>), and steps through the seqs

**Doubt:** A long run replayed at speed makes one request per entry.

## Changed in the build

### How does POST /api/runs start a run?

- **Before:** cmd/loom gives the server a Start function that calls its start() with the same arguments as the command line; a start error answers 400 with its message
- **Now:** startWith with the list lookup
- **Decided by:** agent

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| What should the viewer be able to show: today's journal only, or should the kernel also record each model call as it happens? | Viewer plus a record per model call | owner |
| What part should OpenTelemetry play in this change? | No OTel in this change | owner |
| Should the viewer follow a run while it runs, or open finished runs only? | Live and finished runs | owner |
| Which word should replace slot? | Memory | owner |
| How far should the rename from slot to memory go, and when? | A rename change first, then the viewer | owner |
| Where does the rename from slot to memory run? | A run of its own in another session | agent |
| When you press Start in the viewer, what runs the run? | Viewer only queues | owner |
| Which visual language should the workflow drawing use? (after the side-by-side page) | A: a shape for each kind | owner |
| Which terms from Product design should go into GLOSSARY.md? | Journal; Model call; Replay; Viewer; Workflow drawing | owner |
| Does the viewer show cost? | Tokens only, no price | agent |

### What should the viewer be able to show: today's journal only, or should the kernel also record each model call as it happens?

> Viewer plus a record per model call

**Why:** 

**Note:** The Journal should record each model call, each return. I want it to separate reasoning thoughts that comes back from the model. Question: Would it be possible and pragmatic to save the raw message in the Journal? It will become relevant for a true replay. We need as much data as possible.

**Not chosen:**

- Viewer on today's journal: Inside a step the calls share one time, so the scrubber, playback and step lanes move only step by step; a live run shows nothing until a step ends; a crashed launch stays empty.
- Viewer now, per-call record in a later run: The viewer is reworked when the new event arrives, and the principle 5 gap stays open until then.

---

### What part should OpenTelemetry play in this change?

> No OTel in this change

**Why:** 

**Note:** Note this down so we can research this and experiment with this later. A tighter integration with Dagger to save traces and more data could become relevant

**Not chosen:**

- Pass trace context into each Dagger call: Loom's own run and step spans do not exist in the backend, so Dagger's spans hang under missing parents; the nesting is unproven until a check runs it.
- Trace context plus a span export of the journal: The most work; the GenAI names are experimental and already changed once; a second view of the run besides the viewer, which a single user may never open.
- Make the journal OTLP, as v0 did: Replaces ADR 0006 and loses the one-transaction write; no trace viewer reads OTLP logs, so nothing is gained for viewing; brings back the costs of v0.

---

### Should the viewer follow a run while it runs, or open finished runs only?

> Live and finished runs

**Why:** 

**Not chosen:**

- Finished runs only: A long run is a black box until it ends; the per-call record pays off only after the run ends.

---

### Which word should replace slot?

> Memory

**Why:** 

**Note:** It fits best with what recall does

**Not chosen:**

- Mount: It suggests a folder on disk, and the step gets the content in its input, not as a folder.
- Shared file: Two words; and Loom already calls the thing in it a project artifact, so the place and the thing sound the same.
- Keep slot, show the file: The word stays in the docs and the manifest, where it still confuses a new reader.

---

### How far should the rename from slot to memory go, and when?

> A rename change first, then the viewer

**Why:** 

**Not chosen:**

- Viewer first, rename after: Until the rename lands, the pages say memory while the files and the flag say slot, and the viewer's start code is touched twice.
- Pages and glossary only: Two words for one thing for good: the glossary rule of one word per meaning breaks, and a new reader meets slot in every workflow file.

---

### Where does the rename from slot to memory run?

> A run of its own in another session

**Why:** The owner wants the rename as its own change before the viewer. The flow lets a session hold one run in write work, so the rename runs in another session; this run designs the viewer in the new word and its build starts after the rename lands.

**Not chosen:**

- A part of this run: One session holds one run in write work, and the rename is a separate change that the viewer waits for; folding it in would mix a breaking rename with the viewer.

---

### When you press Start in the viewer, what runs the run?

> Viewer only queues

**Why:** 

**Not chosen:**

- Viewer is the kernel: Looking at an old run starts the kernel, which picks up any ready run and spends money; closing the viewer stops the kernel and cuts a launch short.
- Viewer starts the kernel on demand: The viewer then holds the keys and spawns processes that cost money; more process handling to get right.

---

### Which visual language should the workflow drawing use? (after the side-by-side page)

> A: a shape for each kind

**Why:** 

**Note:** It was easiest to follow A

**Not chosen:**

- B: one card with icons: A gate looks like any other step, and a loop is only a bracket at the side: the decisions do not stand out.
- Mix of A and B: Two styles in one picture, and the arc needs room at the left of the cards.

---

### Which terms from Product design should go into GLOSSARY.md?

> Journal; Model call; Replay; Viewer; Workflow drawing

**Note:** The owner gave no note.

---

### Does the viewer show cost?

> Tokens only, no price

**Why:** Usage is in every reply; prices are not in Loom.

**Not chosen:**

- Tokens and a price per model: Loom stores no prices; a price table is new data to keep current, and docs/design.md plans cost as its own milestone.

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| The kernel records a model call before it goes out | lost-data | The start entry is the only copy of what the model saw, and it must be on record before the call goes out (principle 5). | agent |
| The store keeps each body once, compressed, by its digest | lost-data | A body that is lost, or written apart from its entry, loses the raw call for good. | agent |
| The kernel records a model call before it goes out | security | The bodies pass through a proxy that also carries the model key, so a header that is kept would store a secret. | agent |
| The kernel records the reply of a model call | public-contract | Snapshots export the journal, so the event names and fields become a file format that readers outside the kernel rely on. | agent |
| Only the person who started the viewer can reach it | security | The viewer shows every prompt and reply, and its Start queues paid runs. | agent |
| loom view serves the viewer | public-contract | The new command, its flag and its exit codes are used by people outside the repo. | agent |
| The viewer queues a new run | security | A button on a web page queues a run that spends money once loom serve takes it. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| Where does the viewer's code live? | A: a command of the loom binary | owner |
| When does the kernel write a model call to the journal? | A: an entry before and an entry after | owner |
| Where are the raw request and reply bodies stored? | B: a compressed table in loom.db | owner |
| Who can reach the viewer over the network? | B: this machine, or another address with a token | owner |
| Who folds the journal into what the page shows? | The server folds it into a view document; the page only draws | agent |
| Where is the workflow drawing laid out? | Go lays out the shapes and lines; the page draws them as SVG | agent |
| How does Start in the viewer queue a run? | The same kernel function that loom start calls | agent |
| What does a snapshot export hold of a model call? | The two entries with their digests, not the bodies | agent |
| Does the conversation stay inline in the end entry of a step? | Yes: the call entries come beside it, nothing is removed | agent |
| Which journal events does the run list and the gate view rest on? | The runs table and the events that exist, with no gate-wait event | agent |
| How does a live run reach the page? | Server-sent events from a tail of the journal by seq | agent |
| What is the viewer page built with? | A: plain modules, no library | owner |
| Test seam of the page: where do the tests of what the browser does go? | A: Go seams, a look in verify | owner |
| Seam of the call recorder (model proxy) | The proxy's HTTP interface, with an httptest upstream and a real SQLite store in a temp folder | agent |
| Seam of the body store | No seam of its own: proven through the call recorder and the viewer API | agent |
| Seam of the fold | The fold function: journal entries in, view document out | agent |
| Seam of the workflow drawing layout | The layout function: a manifest in, shapes and lines out, with golden files for each workflow under workflows/ | agent |
| Seam of the viewer server | The HTTP API through httptest, against a temp loom.db filled through the kernel's store | agent |
| Seam of the loom view command | The command's entry, as cmd/loom/main_test.go tests the other commands | agent |
| Gap: which seam proves what a snapshot export holds of a model call? | A new scenario at the snapshot seam that exists (internal/kernel/snapshot_test.go) | agent |
| How is the page looked at in verify? | A fixed checklist in tasks.md, run with the Chrome DevTools MCP server against a fixture LOOM_HOME | agent |
| Which architecture answers of this run should become ADRs? | The viewer is a command of the loom binary; A model call is recorded before and after; Raw bodies live in a compressed table of loom.db; The viewer listens on loopback, or elsewhere with a token | owner |

### Where does the viewer's code live?

> A: a command of the loom binary

**Why:** 

**Not chosen:**

- B: a Dagger module: Dagger opens the port on every network interface (ADR 0010, Consequences), a live run must be streamed into a container, and the page dies with its command.
- C: a separate loom-frontend repo: Two repos and a workspace run, a data API to keep stable between them, and not where you asked for it.

---

### When does the kernel write a model call to the journal?

> A: an entry before and an entry after

**Why:** 

**Not chosen:**

- B: one entry when the reply ends: A live run shows nothing while a long call runs, and a crash or a killed launch loses the request entirely.

---

### Where are the raw request and reply bodies stored?

> B: a compressed table in loom.db

**Why:** 

**Not chosen:**

- A: inline in the journal: The journal grows by megabytes per step, and every read of the journal reads the bodies too.
- C: compressed files beside loom.db: A body and its entry can no longer be written together, so a crash can leave one without the other.

---

### Who can reach the viewer over the network?

> B: this machine, or another address with a token

**Why:** 

**Not chosen:**

- A: this machine only: You cannot open the viewer from a phone or another computer, for example over your tailnet.
- C: every interface, no check: Anyone on the network can read every prompt and start paid runs; ADR 0010 accepted that only for a page that lives a few minutes.

---

### Who folds the journal into what the page shows?

> The server folds it into a view document; the page only draws

**Why:** The fold holds the rules (pairing calls, open gates, retries), so it belongs where go test reaches it; the page contract is then the view document, as in v0.

**Not chosen:**

- The page folds the raw entries: The fold would be JavaScript with no Go test, and every page would carry the journal's format.

---

### Where is the workflow drawing laid out?

> Go lays out the shapes and lines; the page draws them as SVG

**Why:** Positions from a manifest are a pure function that golden tests can hold; the page only places shapes.

**Not chosen:**

- The page lays them out in JavaScript: The layout of loops and gates is the hardest logic of the drawing and would have no Go test.

---

### How does Start in the viewer queue a run?

> The same kernel function that loom start calls

**Why:** One code path for every start, so the manifest check and the memory binding are the same; loom serve then runs it.

**Not chosen:**

- The viewer runs the loom start command as a process: A second process, its output parsed, and errors as text.

---

### What does a snapshot export hold of a model call?

> The two entries with their digests, not the bodies

**Why:** Snapshots feed recall, which reads lessons and outputs, not raw calls; the bodies stay in loom.db.

**Not chosen:**

- The entries and their bodies: A snapshot that a recall run freezes would grow by megabytes per step, and recall reads none of it.

---

### Does the conversation stay inline in the end entry of a step?

> Yes: the call entries come beside it, nothing is removed

**Why:** Principle 9 says a conversation stays inline in the journal; keeping it leaves every reader as it is.

**Not chosen:**

- No: the end entry points to its calls: Breaks principle 9 and every reader of loom.step.end, recall's snapshot included.

---

### Which journal events does the run list and the gate view rest on?

> The runs table and the events that exist, with no gate-wait event

**Why:** A gate step that has started and has no answer is waiting; the fold can say so.

**Not chosen:**

- A new event when a gate starts to wait: One more public event for a state the runs table and the gate's step start already show.

---

### How does a live run reach the page?

> Server-sent events from a tail of the journal by seq

**Why:** The standard library serves SSE, v0 proved a tail of the journal on a short timer, and WAL lets the viewer read while loom serve writes.

**Not chosen:**

- The page polls a JSON endpoint: Every poll sends the whole state or needs its own cursor protocol; SSE gives the cursor for free.
- WebSocket: Two-way channel not needed; needs a library or hand-written framing.

---

### What is the viewer page built with?

> A: plain modules, no library

**Why:** 

**Note:** Start simple, can always replace later

**Not chosen:**

- B: Preact with htm, vendored: A new dependency (an ADR under principle 10), and a library to update by hand.
- C: a framework with a Node build: A Node toolchain in a Go repo, a build before every go build, and the most to maintain for one person.

---

### Test seam of the page: where do the tests of what the browser does go?

> A: Go seams, a look in verify

**Why:** 

**Not chosen:**

- B: browser tests with chromedp: Misses: little, but adds a Go dependency (an ADR) and needs Chrome on every machine that runs the tests; such tests are slow and can flake.
- C: Playwright: Misses: little, but brings Node into the repo's tests, with the most to install and keep.

---

### Seam of the call recorder (model proxy)

> The proxy's HTTP interface, with an httptest upstream and a real SQLite store in a temp folder

**Why:** Catches: the request entry written before the call goes out, the reply entry after it (JSON and stream), thinking apart from text, no header kept, the request id, a failed upstream, bodies stored once by digest. Misses: quirks of the real Anthropic stream and of Dagger's client. proxy_test.go already tests this way.

---

### Seam of the body store

> No seam of its own: proven through the call recorder and the viewer API

**Why:** It is reached only through those two parts; their tests read the bodies back.

---

### Seam of the fold

> The fold function: journal entries in, view document out

**Why:** Catches: pairing of call entries, a call still open, a crashed launch, retries, a gate that waits, a run that ended. Misses: the JSON the page receives, which the viewer API row catches.

---

### Seam of the workflow drawing layout

> The layout function: a manifest in, shapes and lines out, with golden files for each workflow under workflows/

**Why:** Catches: a shape for each kind, the gate's exits, each loop with its limit, every workflow of the repo laid out. Misses: how the drawing looks, which the page row covers.

---

### Seam of the viewer server

> The HTTP API through httptest, against a temp loom.db filled through the kernel's store

**Why:** Catches: the run list, a run's view document, the live stream of a run, the workflow list and drawing, Start leaving a queued run, and the guard refusing a wrong Host, Origin or token. Misses: the page in the browser.

---

### Seam of the loom view command

> The command's entry, as cmd/loom/main_test.go tests the other commands

**Why:** Catches: the flags, the default loopback address, the token and URL printed with --addr, the exit codes. Misses: a real browser.

---

### Gap: which seam proves what a snapshot export holds of a model call?

> A new scenario at the snapshot seam that exists (internal/kernel/snapshot_test.go)

**Why:** The gap check found that no row of the map reaches the snapshot export, which carries the new events to readers outside the kernel (a critical mark: public contract). The existing snapshot tests read the exported JSONL; one scenario checks the two entries are there with digests and no bodies.

---

### How is the page looked at in verify?

> A fixed checklist in tasks.md, run with the Chrome DevTools MCP server against a fixture LOOM_HOME

**Why:** The owner asked which tools verify uses; a fixed list of screens and actions, with screenshots, console errors and a state check after each, makes every pass the same.

**Not chosen:**

- A free look by the agent: Each verify would check other things, and a regression could pass unseen.

---

### Which architecture answers of this run should become ADRs?

> The viewer is a command of the loom binary; A model call is recorded before and after; Raw bodies live in a compressed table of loom.db; The viewer listens on loopback, or elsewhere with a token

**Note:** The owner gave no note.

**Not picked:**

- The page is plain modules with no library
- The page is tested at Go seams and looked at in verify

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| Where does the viewer's code go? | A package internal/view (fold, layout, server, page files under internal/view/page), and cmd/loom/view.go for the command | agent |
| How does the proxy write to the journal? | Through a narrow interface of two methods (CallStart, CallEnd) that *SQLite implements, given to StartModelProxy | agent |
| How does the proxy know the run and step of a call? | Dagger.Launch reads run and step from the bundle it already builds, and passes them to Proxy.Open | agent |
| Which request does the start entry hold? | The request as forwarded, after the tool filter of ADR 0007 | agent |
| What does the end entry of a call hold? | Status (ok, error, refused, cut), HTTP status, request id, model, stop reason, usage, duration, the content split into thinking, text and tool calls, and the reply's digest and size | agent |
| What happens when a call entry cannot be written? | Start entry fails: the proxy forwards nothing and answers an api_error. End entry fails: the launch is marked failed, as for a refused tool, and the kernel retries it | agent |
| What is the viewer's HTTP API? | GET /api/runs, GET /api/runs/{id}, GET /api/runs/{id}/stream (SSE), POST /api/runs, GET /api/bodies/{digest}, GET /api/workflows, GET /api/workflows/{name}/drawing; internal to the page, no public contract | agent |
| How does the stream of a live run work? | The server reads new journal rows every 250 ms and sends the whole view document as event doc, and event end when the run ends; the run list re-reads /api/runs every 2 s | agent |
| How does the token work when --addr opens the viewer? | The printed URL holds ?token=; the first request with it sets an HttpOnly, SameSite=Strict cookie; every request needs the cookie or the token | agent |
| What is the schema of the body table? | bodies(digest TEXT PRIMARY KEY, size INTEGER NOT NULL, data BLOB NOT NULL), data gzip, written with INSERT OR IGNORE in the transaction of its entry | agent |
| What is the default address of loom view? | 127.0.0.1:7420 | agent |
| Which libraries does the change add? | None: net/http, embed, compress/gzip and crypto/sha256 of Go's standard library | agent |
| What are the two new journal events called? | B: loom.model_call.start / loom.model_call.end | owner |
| Keep the naming of journal events as a rule of the repo? | As a rule of the repo | owner |
| How does the page replay a run? | The page asks the server for the view document as it stood after a given journal entry (?at=<seq>), and steps through the seqs | agent |
| How does POST /api/runs start a run? | startWith with the list lookup | agent |

### Where does the viewer's code go?

> A package internal/view (fold, layout, server, page files under internal/view/page), and cmd/loom/view.go for the command

**Why:** The kernel stays free of UI code; internal/view reads the store through kernel types; the command only parses flags and wires the store and Start.

**Not chosen:**

- All in cmd/loom: The fold and the layout would sit beside the command parsing, and cmd/loom is already the largest package.

---

### How does the proxy write to the journal?

> Through a narrow interface of two methods (CallStart, CallEnd) that *SQLite implements, given to StartModelProxy

**Why:** Only the proxy writes call entries; the tests give it a real SQLite in a temp folder.

**Not chosen:**

- Through new methods on the Store interface: Every fake store in the tests would need the two methods, though only the proxy calls them.

---

### How does the proxy know the run and step of a call?

> Dagger.Launch reads run and step from the bundle it already builds, and passes them to Proxy.Open

**Why:** The bundle holds run and step by contract (bundle type in sqlite.go); the launch a call belongs to follows from journal order, since each launch writes its own step start.

**Not chosen:**

- Runner.Launch gets the run id as a new argument: Changes the Runner interface and every fake runner in the tests.

---

### Which request does the start entry hold?

> The request as forwarded, after the tool filter of ADR 0007

**Why:** Principle 5: the journal holds what the model saw. No header is kept.

**Not chosen:**

- The request as Dagger sent it: That is not what the model saw: it holds Dagger's tools that the proxy removed.

---

### What does the end entry of a call hold?

> Status (ok, error, refused, cut), HTTP status, request id, model, stop reason, usage, duration, the content split into thinking, text and tool calls, and the reply's digest and size

**Why:** The owner asked for thinking apart from the answer; a streamed reply is put together from its events, and the raw stream text is the stored reply body.

---

### What happens when a call entry cannot be written?

> Start entry fails: the proxy forwards nothing and answers an api_error. End entry fails: the launch is marked failed, as for a refused tool, and the kernel retries it

**Why:** Record, then act: no call goes out unrecorded, and a step never counts on a call whose reply is not on record.

**Not chosen:**

- Log the failure and go on: A call would then exist that the journal does not hold, against principles 4 and 5.

---

### What is the viewer's HTTP API?

> GET /api/runs, GET /api/runs/{id}, GET /api/runs/{id}/stream (SSE), POST /api/runs, GET /api/bodies/{digest}, GET /api/workflows, GET /api/workflows/{name}/drawing; internal to the page, no public contract

**Why:** The page is built into the same binary, so the API and the page change together; only the command and the journal events are public.

---

### How does the stream of a live run work?

> The server reads new journal rows every 250 ms and sends the whole view document as event doc, and event end when the run ends; the run list re-reads /api/runs every 2 s

**Why:** The view document holds no bodies, so it stays small; one message form keeps the page simple.

**Not chosen:**

- Send each new journal row and fold in the page: Puts the fold back into JavaScript, against the decision that the server folds.

---

### How does the token work when --addr opens the viewer?

> The printed URL holds ?token=; the first request with it sets an HttpOnly, SameSite=Strict cookie; every request needs the cookie or the token

**Why:** EventSource cannot set a header, a cookie reaches it; SameSite=Strict keeps other sites from using it.

**Not chosen:**

- The token in every request's query only: The page would add it to every link and the token would show in every URL of the history.

---

### What is the schema of the body table?

> bodies(digest TEXT PRIMARY KEY, size INTEGER NOT NULL, data BLOB NOT NULL), data gzip, written with INSERT OR IGNORE in the transaction of its entry

**Why:** The digest is of the raw bytes, so a body seen twice is one row; size is the raw size, for the viewer to show before it loads a body.

---

### What is the default address of loom view?

> 127.0.0.1:7420

**Why:** Port 7420 was v0's viewer port; the loopback address is the owner's default.

---

### Which libraries does the change add?

> None: net/http, embed, compress/gzip and crypto/sha256 of Go's standard library

**Why:** The owner chose plain modules for the page; the server needs nothing beyond the standard library.

---

### What are the two new journal events called?

> B: loom.model_call.start / loom.model_call.end

**Why:** 

**Not chosen:**

- A: loom.call.start / loom.call.end: A reader can take call for a tool call inside a reply.
- C: loom.model.request / loom.model.reply: Breaks the start and end form of every other pair, and model alone is no glossary term.

---

### Keep the naming of journal events as a rule of the repo?

> As a rule of the repo

**Why:** 

**Not chosen:**

- For this change only: The next event may be named in another form.

---

### How does the page replay a run?

> The page asks the server for the view document as it stood after a given journal entry (?at=<seq>), and steps through the seqs

**Why:** The fold of a prefix of the journal is the replay, so the fold tests prove it; the page only times the steps.

**Not chosen:**

- The page rebuilds earlier states itself: The replay would be JavaScript logic with no Go test, against the decision that the server folds.

---

### How does POST /api/runs start a run?

> startWith with the list lookup

**Why:** cmd/loom gives the server a Start function that calls startWith with the same arguments as the command line, but resolves the workflow only as a name under LOOM_WORKFLOWS (listedWorkflowDir); a start error answers 400 with its message. The earlier choice handed the workflow to loom start's path-first lookup, which let a request reach any folder on the host (F7, CWE-22); the owner answered that the viewer takes only a name of its list.

**Not chosen:**

- start() with loom start's lookup

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is the change cut into slices? | S1 tracer: a JSON model call through the proxy writes loom.model_call.start and .end with both bodies, and loom view shows that run with its call and its thinking in the insight view (proxy, store, fold, server, command, page; depends on none). S2 guard: Host and Origin checks, --addr with token and cookie (viewer server, command; S1). S3 streamed replies, refused, failed and cut calls (call recorder; S1). S4 write failures: no forward when the start entry fails, a failed launch when the end entry fails (call recorder; S1). S5 the full fold and insight view: steps tree, launches, retries, crashed launch, waiting gate, bodies on demand (fold, viewer server; S1, S3). S6 live runs and the run list (viewer server; S5). S7 playback and panels: play button, lanes dropdown, resize and hide (page, verify checklist; S5). S8 workflow list and drawing in style A (layout, viewer server; S1). S9 Start from the viewer (viewer server; S2, S8; waits for the memory rename). S10 Tests only: a snapshot export holds the call entries with digests and no bodies (snapshot seam; S1). S11 docs: AGENTS.md no-UI line, docs/design.md loom-frontend, the event list in docs/program-design.md, the ADRs and glossary entries (text only; S1). | agent |
| A call with no end entry in a launch that is over: show it as cut, even while a later launch of the same run still runs? | Cut once its launch ended | owner |
| F7: should Start in the viewer refuse a workflow given as a folder path, and take only a name from the workflow list? | Only a name from the list | owner |
| F6 (a lead): fix Launch so that it waits for calls in flight after a refused tool or a module error? | Fix it in this round | owner |
| F10: keep commit 8cff4b4 'docs: describe loom view and the recorded model calls' as it is? | Keep it as it is | owner |
| F11: keep commit feffacc 'docs: describe the viewer API, the call entries and the view package' as it is? | Keep it as it is | owner |
| F12: keep commit 74ece36 'chore(openspec): record the build of journal-replay' as it is? | Keep it as it is | owner |
| F32: keep the extra refusals of POST /api/runs, and write them into the spec? | Keep them and write them in | owner |
| F63: keep commit 177c27b with its scope view, or stop? | Keep it as it is | owner |
| F72: keep merge commit 9acea74 with its scope merge, or stop? | Keep it as it is | owner |

### How is the change cut into slices?

> S1 tracer: a JSON model call through the proxy writes loom.model_call.start and .end with both bodies, and loom view shows that run with its call and its thinking in the insight view (proxy, store, fold, server, command, page; depends on none). S2 guard: Host and Origin checks, --addr with token and cookie (viewer server, command; S1). S3 streamed replies, refused, failed and cut calls (call recorder; S1). S4 write failures: no forward when the start entry fails, a failed launch when the end entry fails (call recorder; S1). S5 the full fold and insight view: steps tree, launches, retries, crashed launch, waiting gate, bodies on demand (fold, viewer server; S1, S3). S6 live runs and the run list (viewer server; S5). S7 playback and panels: play button, lanes dropdown, resize and hide (page, verify checklist; S5). S8 workflow list and drawing in style A (layout, viewer server; S1). S9 Start from the viewer (viewer server; S2, S8; waits for the memory rename). S10 Tests only: a snapshot export holds the call entries with digests and no bodies (snapshot seam; S1). S11 docs: AGENTS.md no-UI line, docs/design.md loom-frontend, the event list in docs/program-design.md, the ADRs and glossary entries (text only; S1).

**Why:** S1 crosses every layer with one non-streamed call; each later slice adds one capability; the guard comes second so no later slice serves without it.

**Not chosen:**

- Recorder first, viewer after (no tracer): Nothing runs end to end until the viewer slices land, so a wrong event shape shows late.

---

### A call with no end entry in a launch that is over: show it as cut, even while a later launch of the same run still runs?

> Cut once its launch ended

**Why:** 

**Not chosen:**

- Keep the spec as written: A dead call from before a restart shows as open while the run runs again.

---

### F7: should Start in the viewer refuse a workflow given as a folder path, and take only a name from the workflow list?

> Only a name from the list

**Why:** 

**Not chosen:**

- Keep paths as loom start: A request past the guard can name any folder on the host.

---

### F6 (a lead): fix Launch so that it waits for calls in flight after a refused tool or a module error?

> Fix it in this round

**Why:** 

**Not chosen:**

- Leave it as a lead: A crashed launch can show a call entry after its retry.

---

### F10: keep commit 8cff4b4 'docs: describe loom view and the recorded model calls' as it is?

> Keep it as it is

**Why:** 

**Not chosen:**

- Stop: Verify cannot pass while it is open.

---

### F11: keep commit feffacc 'docs: describe the viewer API, the call entries and the view package' as it is?

> Keep it as it is

**Why:** 

**Not chosen:**

- Stop: Verify cannot pass while it is open.

---

### F12: keep commit 74ece36 'chore(openspec): record the build of journal-replay' as it is?

> Keep it as it is

**Why:** 

**Not chosen:**

- Stop: Verify cannot pass while it is open.

---

### F32: keep the extra refusals of POST /api/runs, and write them into the spec?

> Keep them and write them in

**Why:** 

**Not chosen:**

- Remove them: The route relies on the Origin check alone against a cross-site form, and reads a body of any size.

---

### F63: keep commit 177c27b with its scope view, or stop?

> Keep it as it is

**Why:** 

**Not chosen:**

- Stop: Verify cannot pass, and Ship waits.

---

### F72: keep merge commit 9acea74 with its scope merge, or stop?

> Keep it as it is

**Why:** 

**Not chosen:**

- Stop: Verify cannot pass, and the push waits.
