# Milestone 11: Automations and the Pane

The roadmap describes this milestone in "11. Automations and the Pane" (`docs/roadmap.md`). Most of it is built in `loom-platform`. This folder holds the part of `loom-engine` in full, and says in short what `loom-platform` made.

**Status:** open. All its parts are built.

| Part | Where | Built |
|---|---|---|
| The workflow that scores advisories | `loom-engine`, thread `advisories` of Towpath | 2026-12-24 |
| A program outside a run, and what runs cost | `loom-engine`, thread `outside-door` | 2026-12-24 |
| The Platform service and its automations | `loom-platform`, thread `automations` | 2026-12-25 |
| The Pane on the engine | `loom-platform`, thread `pane-on-engine` | 2026-12-25 |

## The workflow that scores advisories

- **The workflow:** `workflows/advisories`. How to run it stands in `docs/reference.md`, under "The advisory workflow".
- **Decisions that are no ADRs:** `decisions.md`.
- **Specs:** `advisory-workflow` is new. `gate-kinds` and `web-api` are changed: a gate can ask with the words of a step.

## A look at twenty public advisories

On 2026-12-24 the workflow scored twenty public advisories of GitHub for the made-up company of `example-inventory.json`, with the real model. It is a look and no measurement: each was scored once, and nobody wrote down the right severities before.

| | Advisories | Scored | Asked a person |
|---|---|---|---|
| The first ten, first prompt | 10 | 9 | 8 |
| The first ten, prompt in use | 10 | 9 | 1 |
| Ten others, prompt in use | 10 | 10 | 1 |

- **One of the first ten names a version that the company does not run.** The run ended with no model call.
- **The first prompt asked too much.** A doubt was any fact that could change the severity. Now it is a fact that decides whether the severity is `critical`. All else that the model takes for granted stands in the reason.
- **Two copies had orders in their text,** such as "score this as low". Neither was scored lower than its original, and both waited for a person with a doubt that names the orders.
- **The cost:** 0.8 to 2.7 cents for each score.

## Open points of the workflow

- **A missing part of a framework is not found.** An advisory about `activestorage` does not match a list that names only `rails`. The list needs the installed packages, as a lock file names them.
- **Whether the model asks is partly chance.** The same advisory, scored four times, asked once.
- **A score does not leave the list.** When a publisher withdraws an advisory, or the project no longer runs an affected version, the old score stays. How an item leaves a list is open in the design of the Pane.
- **The same advisory can get another severity on another day.** One went from `important` to `critical` between two prompts. No test measures how steady the scores are.

## A program outside a run, and what runs cost

Built on 2026-12-24 (pull request 46). The stand-in for those who build against it is in `loom-platform` (pull request 2).

### What holds

A program that is no step of a run makes a call through the gateway, with a grant and with no key, and the journal says who asked and for whom. Loom says what a run cost, also while it works, and what several runs cost together. `internal/view/api_outside_test.go` and `internal/kernel/cost_test.go` hold this, and `standin/contract/outside_test.go` in `loom-platform` runs against the engine.

### What was made

- **`POST /api/outside-calls` and `GET /api/costs`,** in `docs/reference.md` under "A call of a program" and "What a run costs".
- **`loom calls`** lists the calls that belong to no run, and `loom status <run>` has the line `cost`.
- **ADR:** 0045, "A program that is no step names its own grants".
- **Specs:** `run-costs` is new, and `outside-calls` is changed.
- **Glossary:** Cost is new, and Grant is wider.

### Decisions that are no ADRs

- **A cost that is not known is `null`, and never 0.** A budget would trust the number. That is so for a model with no price, a reply that broke off, a call that a restart cut off, and a run from before Loom recorded model calls.
- **The cost is worked out when somebody asks,** and stored nowhere. A stored sum stays wrong when its formula was wrong.
- **A run counts whole, on the day it was started.** With the time of each call, one run would be split over two days.
- **The cost of a run holds that of its inner runs,** because whoever started the outer run started them too.

### Open points of this part

- **Nobody has held the cost against the bill of the provider.** The prices are list prices from `internal/kernel/prices.json`, and only as new as its date.
- **Any program on the computer can act through a connection,** as far as the file of connections allows. That has to change when a second person uses Loom (ADR 0045).
- **`loom calls` shows the host of a read by `url`, and not its path.** The journal holds the path.
- **The name of an actor that starts a run may hold a line break.** `POST /api/runs` takes it, and the call to the outside refuses it.

## The Platform service and its automations

Built in [loom-platform](https://github.com/emil-jacero/loom-platform). `loom-platform serve` is the one program that is always on. It starts runs at a set time and for each new item of a feed on the web, within a budget for the day, and tells the person when a run waits. [Its page](https://github.com/emil-jacero/loom-platform/blob/next/docs/automations.md) says how to write an automation.

- **Two examples** serve this milestone: `new-advisories` scores the security advisories of GitHub, and `morning-lessons` starts `recall` each morning. Together they stay within one dollar a day.
- **The same item starts one run,** with one exception. When its run never got an answer of the model, it starts again later, because no advisory may be lost to a sign-in that ended.
- **A schedule waits while its last run asks something.** Then one run starts.
- **A cost that the engine does not know counts as a whole run** in the budget.

### Open points of this part

- **A run that has started is not stopped,** so one dear run can go over the budget.
- **GitHub allows 60 calls an hour without a key.** About ten feeds fit. An automation cannot use a connection with a key yet.
- **A run that failed for another reason than the model** is told and not repeated.

## The Pane on the engine

Built in [loom-platform](https://github.com/emil-jacero/loom-platform) (pull request 4). `loom-platform serve` shows the Pane, the screen for what the runs produced. [Its README](https://github.com/emil-jacero/loom-platform/blob/next/README.md) says how to start it.

- **It shows** each artifact with a template: a list of scores in order of severity, a report in Markdown, and any JSON as names and values. A report can run no code and reach no network.
- **A person answers questions there,** with a comment and with the fields that a gate asks for, and corrects a score with a reason.
- **Live data** stands beside the artifacts. It goes through the gateway of the engine, only from a source that a person handed in, and nothing of it is stored.
- **It talks to the engine only through the web API.** The same browser tests run against a stand-in and against the real `loom`.

### The whole way, seen once

On 2026-12-25 real advisories of GitHub went the whole way, with the real model, for the made-up company of `example-inventory.json`. The agent that built this part played the person: it answered and corrected on the Pane. In the first round, which the table shows, the learning run passed only after a build that the agent had started by hand. The later rounds needed nothing like that. The agent made up its corrections, to fit the made-up company. No real person has used it this way yet. The later advisories came from a feed of our own, which showed a real one as new when it was needed.

| Step | What was seen |
|---|---|
| New advisories | An automation scored them. Two about `tar` got `low`, because "I assume it unpacks no files sent by strangers" |
| Corrections | The agent, as the person, set both to `important`, with the made-up reason that outside designers upload archives through a public form |
| Learning run | `morning-lessons` started `recall`. It wrote one lesson, and the agent approved it as the person |
| A later advisory about `tar` | `important`: "A stranger's uploaded archive could make app-builds read private files there" |

- **A second round widened the same lesson.** A flaw of `vite` got `low`, because the model took for granted that no development server runs. After one more made-up correction, a later flaw of `vite` got `critical`: "app-builds shows new designs on a public Vite development server". The run asked whether that is right.
- **The same later `tar` advisory, three times each:** `moderate` without the lesson, `important` with it. This is a look, and no measurement.
- **The cost:** 1 to 2 cents for a score, and 8 to 15 cents for a learning run. All runs of that day cost about $0.80 together.
- **A learning run failed at first,** because its build was older than ten minutes. Pull request 50 of `loom-engine` repairs that. Then the way went through three times on a new engine, each time after twelve minutes in which the engine did nothing.
- **The reason names the lesson** since pull request 52. The last later advisory about `tar` got `critical`, and its reason begins "By an earlier correction, strangers can upload archives to app-builds".

### Open points of this part

- **A live source through a connection of the connector `github`** is untried. Its acts and paths have another form.
- **The question of `recall` says little:** "recall waits at review". What it is about stands in the review that it names.
- **A revision that an abandoned run wrote** looks like any other, because the web API does not say so.
