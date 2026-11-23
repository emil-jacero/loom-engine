---
name: domain-modeling
description: Build and sharpen a project's domain model. Use when discussing codebase terminology, writing or editing a GLOSSARY.md, or recording or editing an ADR.
---

# Domain Modeling

Actively build and sharpen the project's domain model as you design. This is the *active* discipline: challenging terms, inventing edge-case scenarios, and writing each settled term or decision down at once, as soon as the owner agrees. (Merely *reading* `GLOSSARY.md` for vocabulary is not this skill: that's a one-line habit any skill can do. This skill is for when you're changing the model, not just consuming it.)

## File structure

Most repos have a single context:

```
/
├── GLOSSARY.md
├── adr/
│   ├── 001-event-sourced-orders.md
│   └── 002-postgres-for-write-model.md
└── src/
```

If a `GLOSSARY-MAP.md` exists at the root, the repo has multiple contexts. The map points to where each one lives:

```
/
├── GLOSSARY-MAP.md
├── adr/                              ← system-wide decisions
├── src/
│   ├── ordering/
│   │   ├── GLOSSARY.md
│   │   └── adr/                      ← context-specific decisions
│   └── billing/
│       ├── GLOSSARY.md
│       └── adr/
```

Create files lazily: only when you have something to write. The repo's glossary is `GLOSSARY.md`, or the file its `AGENTS.md` names; write every term there. When the repo has neither, create `GLOSSARY.md` when the owner agrees to write the first term.

## During the session

Put every question and every capture offer to the owner in the form of the `grilling` skill: one lettered question per message. The quoted lines below show what to ask, not how to ask it.

### Challenge against the glossary

When the user uses a term that conflicts with the existing language in the repo's glossary, call it out immediately. "Your glossary defines 'cancellation' as X, but you seem to mean Y. Which is it?"

### Sharpen fuzzy language

When the user uses vague or overloaded terms, propose a precise canonical term. "You're saying 'account': do you mean the Customer or the User? Those are different things."

### Discuss concrete scenarios

When domain relationships are being discussed, stress-test them with specific scenarios. Invent scenarios that probe edge cases and force the user to be precise about the boundaries between concepts.

### Cross-reference with code

When the user states how something works, check whether the code agrees. If you find a contradiction, surface it: "Your code cancels entire Orders, but you just said partial cancellation is possible. Which is right?"

### Write a settled term at once

When a term is resolved, put its write to the owner as a capture question. On the owner's yes, write it into the repo's glossary at once, before the change is built, so the test writer, the code writer and the reviewer all read it. When the repo's own rules require a term to be backed by its spec or code (as in `core`), the term reaches `main` in the same PR as its backing, and a term whose backing the change dropped is removed before that PR merges. Inside a read-only step such as OpenSpec explore, pause that step for the write and resume it after. Commit nothing there: the file stays uncommitted like the change folder, and the build's first commit carries it into the change's own pull request. When explore ends with no change, report the uncommitted file, and commit it or open a pull request only when the owner asks. Don't batch these up. Use the format in [GLOSSARY-FORMAT.md](./GLOSSARY-FORMAT.md), or, in a glossary file the repo's `AGENTS.md` names, that file's own form and the guide's rules for it.

`GLOSSARY.md` should be totally devoid of implementation details. Do not treat `GLOSSARY.md` as a spec, a scratch pad, or a repository for implementation decisions. It is a glossary and nothing else.

### Put ADRs to the owner sparingly

Only put an ADR-sized decision to the owner, as a capture question, when all three are true:

1. **Hard to reverse**: the cost of changing your mind later is meaningful
2. **Surprising without context**: a future reader will wonder "why did they do it this way?"
3. **The result of a real trade-off**: there were genuine alternatives and you picked one for specific reasons

If any of the three is missing, skip the ADR.

A decision that binds more than one repo is not an ADR. When it shapes a major feature, it goes into an enhancement entry in the `open-platform-model/enhancements` store repo; a smaller change that touches several repos is tracked by one issue in the `open-platform-model/.github` repo. Either way it is not written into this repo: name it to the owner as an open next step. An ADR may record this repo's own rule that follows from it.

On the owner's yes, write the ADR at once, in the same way as a term, in the form of [ADR-FORMAT.md](./ADR-FORMAT.md). Never create `adr/` or `docs/adr/`.

In a repo with no `adr/` folder, write the same decision, on the owner's yes and at once, into the place the repo's `AGENTS.md`, `CONSTITUTION.md` or `openspec/config.yaml` names for decisions a future maintainer needs (for example a `SPEC.md` Rationale section, `docs/DESIGN.md`, a `DESIGN.md` Decisions table, `DESIGN_PATTERNS.md` or a `references/` file), in that place's form, and list it under the change design's Durable decisions where the repo has that section. Never write it only into the change's design: that is archived with the change. Where the guide names no place, use a file in the repo's `references/` folder and route to it from its `CONTEXT.md`.
