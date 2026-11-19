# Dex Horthy's four planning layers

Dex Horthy (HumanLayer) describes four **planning layers**. These are points where a human aligns with the agent before and during a build. He does not call them gates. The "Software Factory Playbook" gist is the version that turns them into four mandatory, sequential approval gates.

**Primary source:** the essay "Why Software Factories Fail" ([wsff.md](https://github.com/humanlayer/advanced-context-engineering-for-coding-agents/blob/main/wsff.md), 22 July 2026) and the [keynote of the same name](https://ai.engineer/talks/Ib5GBkD555M-why-software-factories-fail) (23 July 2026).

**Podcast:** David Ondrej, "Ex-NASA dev reveals his Agentic Engineering Workflow" ([YouTube](https://www.youtube.com/watch?v=xgkjtF89-44), about 7 August 2026). It came two weeks after the essay and covers the same material. It was checked only through a [third-party write-up](https://openclawdatabase.com/news/videos/2026-08-07-program-design-system-agentic-engineering/), not a transcript.

---

## 1. Product: what we're building and why

> "a short doc that pins down _what_ we're building and _why_" (wsff.md)

- **The user problem**, in plain terms.
- **How success is measured**, as one concrete metric.
- **No technical talk.** This layer is about the user and the business, not the implementation.
- **The announcement post comes before the feature.** This is Amazon's practice of writing the launch post first. It comes from the podcast, not the essay.
- **Plain HTML mockups of the screens.** "a rough HTML mockup of the actual screen settles an argument that three paragraphs would only prolong".

**Why it matters:** if you agree on the problem and on what success looks like before any design, you don't build the right thing for the wrong reason.

## 2. System architecture: how the pieces talk to each other

> how "the services, endpoints, schemas, queues, and stores talk to each other" (wsff.md)

- Services involved, and how a request flows end to end.
- New endpoints.
- New or changed tables and schemas.
- Query outlines.
- Queues, stores and external dependencies.

**Why it matters:** this decides how the feature fits the existing system. Dex notes that most experienced teams already work at this level, which makes it the least novel of the four layers.

## 3. Program design: the layer people skip

> "criminally underemphasized in agentic coding" (wsff.md)

- **File locations:** which files are created or changed. This is a file-tree diff.
- **Types and method signatures, without bodies.**
- **Call stack:** what calls what, as a tree.
- **Test expectations:** what each test will assert.
- **Written as code blocks or light pseudocode**, so a human can scan it quickly.

**Why it matters:** an agent that starts coding makes dozens of structural decisions without saying so, such as where code lives, how calls chain together and what the types look like. Program design brings those decisions out where a human can see and change them, while changing them costs a sentence instead of a rewrite.

**Lineage:** this matches the "structure outline" stage of Dex's QRSPI workflow (2026). There he cut an 8-page plan down to about 2 pages that read "like a C header file".

## 4. Vertical slices, also called tracer bullets

> "also referred to as tracer bullets" (wsff.md)

- **The problem:** models build horizontally by default: all the database, then all the API, then all the UI. You can be about 1,200 lines in before anything is testable.
- **First slice:** mock the endpoint, stub the front end, and wire them together end to end, so something runs through the whole stack.
- **Then:** add migrations, real business logic, and error handling and edge cases, one testable slice at a time.
- **Re-steer after each slice.** "Checking 100-200 lines and resteering is a lot cheaper" than reviewing 2,000+ lines at the end.

**Why it matters:** a small end-to-end slice shows early whether the design actually works. Correcting a small diff is cheap. Correcting a large one is expensive, because the model is biased toward its earlier choices.

---

## How Dex says to apply the layers

He scales the process to the task. He does not gate every feature.

- **About 40% of tasks are one-shots** that skip the process: copy tweaks, one-off scripts, obvious bugs.
- **Medium tasks** merge product and architecture into one document.
- **Big refactors** skip the product layer.
- **Product review is "author-opt-in".**
- **It pays off** at five or more engineers with a six-month or longer maintenance horizon. This comes from the podcast write-up.

## Two disciplines around the layers

The gist leaves both of these out. Dex treats both as central.

- **Research comes first.** His Research → Plan → Implement lineage (RPI, 2025, then QRSPI, 2026) puts objective codebase research ahead of design. He calls bad research the most expensive error: "a bad line of research could land you with thousands" of bad lines of code ([ace-fca.md](https://github.com/humanlayer/advanced-context-engineering-for-coding-agents/blob/main/ace-fca.md)).
- **Read the code.** "Read the dang code" and "for now, the judge is you". The layers exist so that reading the code is feasible, not so that it can be skipped.

## Why the thinking happens early

- Early context is where the model is sharpest per token, so structural decisions are cheapest to make there. A live planning session on the podcast sat at about 43k tokens.
- **The "dumb zone"** is the point where model quality degrades as the context fills. Dex has given it no fixed number:

| When | Dex's threshold |
|---|---|
| 2025 | 40–60% of context |
| December 2025 | About 40% |
| July 2026 | About 300–400K of a 1M window |

---

## Caveats

- No transcript of the podcast was available. It is possible Dex said "gate" on air, but the written essay still contradicts mandatory four-gate sequencing.
- Dex's evidence is anecdotal and self-reported, and he has a commercial interest. Examples include review time cut "from 6hr to 20m" and 20–50% rework on one-shot PRs. There is no controlled study.

Full analysis: [software-factory-playbook/report.html](software-factory-playbook/report.html)
