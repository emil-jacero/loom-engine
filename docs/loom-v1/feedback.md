# The feedback system

Status: proposed, 2026-11-17. Decided by the owner: recall comes first; the Lab comes after v1 and improves both loops; the project owner approves recall changes. The roadmap in `docs/roadmap.md` reflects this. Summarised in `report.html` (Feedback).

## What it is for

People react to what a run produces. They comment on a paragraph of a research report, or they disagree with the severity a CVE triage run gave an advisory. The feedback system keeps each reaction attached to the exact part it is about, and uses it to change what happens next.

It has two loops:

- **Recall, the in loop (v1).** A project's feedback goes back into the context of that project's next runs.
- **Workflow improvement, the out of loop (milestone 9).** Feedback that recurs across runs becomes a proposed change to the workflow, which the workflow's author approves.

The **Lab** is the experiment engine both loops use. It tests workflow changes for the out of loop, and tunes the recall process and the project's context for the in loop.

## Why recall comes first

The owner's view is that feedback which goes back into the context is both faster and more useful, so it is the primary feature.

What supports that:

- **It takes effect on the next run.** A workflow change needs evidence, a Lab test and a review first.
- **Most feedback is about one project:** its taste, its systems, its tolerance for risk. Context is the right place for that. A new workflow version for everyone is not.
- **It needs no Lab.** Hearsay, a declared slot and the run manifest are enough.

What recall cannot do:

- **It cannot fix structure.** A missing step, a wrong tool or a budget that is too small needs a new workflow version.
- **A defect in a shared workflow is relearned in every project.** Each project has to hit it and comment on it first, and each one carries its own patch in context.
- **"More useful" is still a hypothesis.** Milestone 2 tests it: in a blind comparison, runs with recall have to beat runs without it.

## The feedback record

| Field | What it holds | Example |
|---|---|---|
| Target | The artifact's digest, plus a selector for the part | report `sha256:ab12…`, section "Pricing"; advisory list `sha256:cd34…`, item `CVE-2026-1234`, field `severity` |
| Type | One of four (below) | `correction` |
| Value | Depends on the type | `"MEDIUM"` |
| Reason | Why. Required whenever the feedback disagrees. | "We don't run the affected module." |
| Author | A person or an agent, with their role in the project | owner; chief of staff on behalf of the owner |
| When | At a gate during the run, or after delivery | after delivery |

### Four types

| Type | Example | Reason required |
|---|---|---|
| Verdict | A gate answer: approve or revise | When the answer sends the work back |
| Rating | A report rated 4 of 5; a severity rated "too high" | When the rating disagrees: "too high", "too low", or below the mark the workflow sets |
| Correction | "Severity should be MEDIUM" | Always |
| Comment | "The pricing section is the most useful part" | The comment is its own reason |

**Agreeing takes one click. Disagreeing takes a reason.** The reason is what lets the system tell a defect ("we don't run that module") from a preference ("we treat this vendor as low risk"). Asking for a reason means fewer records, but each one says what to change.

### The workflow declares what can be rated

Each artifact type declares which fields can be rated or corrected, the scale, and the key that identifies an item. This works the same way gates declare closed answers.

- **CVE advisory.** `severity` can be corrected, on the scale "too low / right / too high". Each item is identified by its CVE id.
- **Research report.** An overall rating from 1 to 5.

Free comments are allowed on any part of any artifact.

### Selectors

- **Selectors never drift.** Artifacts never change, so a comment on lines 40 to 52 of a digest points at the same text forever. A new version of a report is a new digest, and the old comments stay on the old one.
- **Use the W3C Web Annotation selector types:** the whole artifact, quoted text (`TextQuoteSelector`), text position (`TextPositionSelector`) and fragment (`FragmentSelector`, for a section). Add a JSON path for structured artifacts, and a file plus line range for directory artifacts.
- **Structured items carry stable keys.** Feedback on `CVE-2026-1234` in last week's run can then be matched against the same CVE in this week's run. "Someone corrected this and the workflow still gets it wrong" becomes visible.

### Tracing feedback to its cause

Each feedback record leads through the journal to what caused it:

1. the artifact
2. the step that produced it
3. that step's role, prompt parts (with their digests), model, tools and inputs

Tracing a line back to the step that produced it is free. Tracing it to a specific source or finding works only if the workflow records where each item came from: citations in a report, or the child run behind each CVE.

## Recall (v1)

1. **Feedback is written to the feedback store** exactly as given.
2. **Hearsay condenses a project's feedback into a recall set.** Each statement in it links to the feedback records behind it.
3. **The recall set is rebuilt at most once a day** and gets a digest.
4. **A role that declares a `recall` slot receives the statements** that apply to its artifact types. The run manifest records the digest.

Rules:

- **Rebuild in batches, not on every record.** Within one day, every run of a workflow version gets the same recall set. That keeps runs comparable and lets prompt caching work.
- **Recall follows the precedence rules in `prompt-parts.md`.** Each statement is project context, with the authority `constraint` (as in "keep reports under two pages") or `evidence` (as in "we don't run module X"). The framework contract still wins. When recall conflicts with the workflow or the executor, the role ends with `ask`.
- **Recall is visible and capped.** The recall slot has a token budget. A person can see every statement and the feedback behind it, and can delete a statement.

### How often each loop runs

These are estimates from assumed volumes, not measurements. The assumptions: a team runs deep research 10 times a week, and a scheduled CVE triage run assesses about 50 advisories a day, of which people correct 2 to 5.

| | Recall (in loop) | Workflow improvement (out of loop) |
|---|---|---|
| Started by | Every new feedback record | A pattern across runs that passes a Lab test |
| How often it changes | Rebuilt about daily, so about 5 times a week | Deep research: a version every 2 to 4 weeks. CVE triage: every 1 to 2 weeks. |
| Applies to | Every run in that project | Every run in every project on that version |
| Approved by | No one, per change. Precedence rules and the token budget limit it. | The workflow's author, at a gate |

Per project, recall changes about 10 to 20 times as often as a new workflow version ships, and the gap grows with every project added. Early on it is the other way round: in the MVP and milestone 2, the out of loop is the owner editing prompts several times a day.

## The Lab (after v1)

The Lab runs experiments on recorded runs and scores them against the feedback store. It improves both loops, not only the workflow.

| Area | What an experiment changes | Who approves the winner |
|---|---|---|
| Workflow (out of loop) | prompts, models, tools, budgets, topology | the workflow's author, at a gate |
| Recall (in loop) | which feedback becomes a statement, its wording, the slot's token budget, how often the set is rebuilt, which roles receive it | the project owner |
| Context | the contents of project slots, the order parts are assembled in | the project owner |

### Two ways to replay

- **From the start, N times.** Measures the whole effect of a change. The repeats are needed because model output varies, so one replay per variant proves nothing.
- **Fork at a step and resume.** Reuse the recorded run up to step k, change its context, and run the rest. It costs less, isolates one change, and reuses the prompt cache for the unchanged prefix. Forking at a step boundary works because every step rebuilds its context from the record. Forking inside a turn, after a tool call, needs the conversation up to that call rebuilt. Dagger v1.0.0-beta.27 can rebuild one from stored messages (`withResponse`, `withToolResult`), but nobody has tested it.

### Several changes at once

One experiment can vary several things, but the cost multiplies: 4 changes, each on or off, make 16 variants, and 5 repeats on 20 recorded runs is 1,600 runs. Experiments therefore test a chosen subset of the combinations or drop losing variants early, and each experiment has a cost budget (milestone 11 tracks cost).

### Replays never act on the outside world

A replayed `publish` step, pull request or message would reach real people. Programs declare their side effects, and in the Lab they are stubbed or served from recorded results.

### What v1 must get right so the Lab works later

1. **Playback becomes fork and resume** (milestone 3), not only re-running one step.
2. **Programs declare side effects, and external tool calls are recorded** (milestone 3).
3. **The run manifest records every input that can vary,** including slot contents and the recall set's digest (milestone 2).

Milestone 2's blind comparison of runs with and without recall is the first Lab experiment, run by hand.

### Shipping a workflow change

1. **Distill.** Group feedback across runs ("too long", 14 times) into proposed changes: a prompt diff, a rubric line, a new gate.
2. **Test.** The Lab replays recorded runs with the proposed change and scores them.
3. **Approve.** The workflow's author answers a gate.
4. **Ship.** The new version goes to a share of runs first, and is rolled back if feedback gets worse.

These steps can run as a Loom workflow themselves.

The two loops connect through promotion. When the same recall statement appears in several projects, it is probably a defect, not a preference, and it becomes a proposal for the out of loop.

## Where feedback is stored

- **The feedback store is the source of truth.** Every record is kept exactly as given and never edited, and records are found by artifact digest. It belongs to the project, sits next to the journal, and the Lab reads it.
- **Hearsay condenses feedback for recall.** It summarises with a small model when it ingests, so its copy loses detail. It is the right place for recall and the wrong place for scoring.
- **Sharing across projects needs a grant.** A workflow's author sees another project's feedback only if that project grants it. Without grants, the out of loop has little data for a widely used workflow.

## Risks

1. **Feedback is sparse and skewed.** People comment on what annoys them. One comment must never change a workflow for everyone. That is why the out of loop has a Lab test.
2. **Pleasing the rater.** If people always complain that severity is too high, a workflow tuned on their feedback learns to rate too low. Where the real outcome becomes known later (was the CVE exploited, did it affect us), score against the outcome, not the opinion.
3. **Recall piles up.** Statements that are never condensed turn into contradictory instructions. The daily rebuild, the token budget and deleting by hand keep it in check.
4. **Implicit signals are noisy.** Edits, the revise rate and ignored items add volume, but each one means less than an explicit correction. v1 records explicit feedback only.

## Open questions

1. **Is recall per project or per person?** One member may want long reports and another short ones. Profiles (milestone 12) are a candidate home for personal preferences.
2. **Who may delete a recall statement:** its author, the project owner, or anyone?
3. **Should the MVP store its evaluation judgments as feedback records?** The blind choices from evaluation steps 1 and 7 of `docs/mvp.md` would be the first data in this format, at almost no cost.

## Sources

- The owner's proposal and decisions, 2026-11-17.
- `prompt-parts.md`: declared slots, authority and precedence.
- `docs/roadmap.md`: the roadmap.
- `docs/design.md`: Hearsay and the Lab.
- W3C Web Annotation Data Model (W3C Recommendation, 2017): selector types.
