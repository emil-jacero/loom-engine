# Milestone 11: Automations and the Pane

The roadmap describes this milestone in "11. Automations and the Pane" (`docs/roadmap.md`). Most of it is built in `loom-platform`. This folder holds the part of `loom-engine`.

**Status:** open. The third workflow is built (2026-12-24), as the thread `advisories` of Towpath.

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

## Open points

- **A missing part of a framework is not found.** An advisory about `activestorage` does not match a list that names only `rails`. The list needs the installed packages, as a lock file names them.
- **Whether the model asks is partly chance.** The same advisory, scored four times, asked once.
- **A score does not leave the list.** When a publisher withdraws an advisory, or the project no longer runs an affected version, the old score stays. How an item leaves a list is open in the design of the Pane.
- **The same advisory can get another severity on another day.** One went from `important` to `critical` between two prompts. No test measures how steady the scores are.
