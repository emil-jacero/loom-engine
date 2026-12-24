# A research run goes on with a better plan

The first real run that went on from a step, on 2026-12-24, with the workflow `deep-research` and the model `claude-opus-5-5`. The costs are at the list prices of 2026-12-23. The runs had no key for the web search, so they opened pages that the model knew.

**The question:** "What did Go 1.24 change in the go command, by its release notes?"

**The first run** made a plan of four angles. Two of them asked for more than the question: what stands in other parts of the notes and whether the page was changed since, with the fixes of later versions. The report got three sections that nobody had asked for.

**The second run** went on from `research` with a changed plan: the first two angles, and in the second one a sentence more, "Name for each item what a person who upgrades must do". The steps `scope` and `plan` were taken over, with no launch and no model call. The new report has none of the three sections, and a table that says for each change what to do.

| Step | First run | Second run |
|---|---|---|
| `scope` | $0.04, 1 call, 24 s | taken over |
| `research` | $2.31, 44 calls, 213 s | $1.13, 22 calls, 108 s |
| `write` | $0.47, 3 calls, 119 s | $0.18, 2 calls, 44 s |
| All | $2.83, 48 calls | $1.31, 24 calls |

## What this shows, and what not

- Going on works on a real run: the plan changed, and nothing before it was run again.
- **The second run is cheaper because of its smaller plan, and hardly because of the step that it left out.** `scope` is the cheap step of this workflow, so going on from `research` saved $0.04 of $2.83. Going on from `write` would have saved $2.36, which is 83 percent.
- It is one pair of runs. It says nothing about how good the reports are in general.
- The second run was not asked anything. Since then Loom also asks before a step that holds a key itself, and `research` holds one for the web search. So such a run now waits once for `loom answer <run> allow`.
