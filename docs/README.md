# Docs

- `design.md`: what Loom v1 is and why. The source of truth.
- `mvp.md`: the MVP plan, its steps and the ADRs.
- `data.md`: which data goes in which store, and how fresh it must be. Proposed.
- `research/loom-v1/`: design reasoning behind v1 (report, prompt parts, feedback, runners).
- `research/durable-kernel-options/`: the evidence for ADR 5, "No workflow engine". The judge's verdict is in `judge.md`.

A path that starts with `ai-platform/` points to the owner's local workspace. It is not in this repo. That includes the general research reports that `eval/questions.md` uses to check facts. They stay outside on purpose, so that a workflow with access to this repo can never read the answers.
