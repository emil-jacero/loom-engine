# Docs

- `design.md`: what Loom v1 is and why. The source of truth.
- `roadmap.md`: the twelve milestones of v1, what each contains and when it is done, and what comes after v1. Part one (milestones 1 to 9) is the single-user MVP target before part two (platform and team features).
- `mvp.md`: the initial kernel MVP plan for milestone 1, its steps and the ADRs.
- `principles.md`: the rules every diff is checked against, and how a reviewer spots a violation. Approved 2026-11-21.
- `architecture.md`: the components of milestone 1, one run traced end to end, and where the keys live. Approved 2026-11-21.
- `test-strategy.md`: what is tested at which level, when it runs, and what the single-user MVP (milestones 1 to 9) leaves out. Revised 2026-12-13.
- `program-design.md`: the file tree, the types and signatures, the envelope, one loop tick, and one line per test. Approved 2026-11-22.
- `adr/`: one record for each architectural decision. The numbers have gaps: the records that were no architectural decisions moved to `milestones/` and to `snapshots.md` on 2026-12-04, and a number is never used again.
- `milestones/`: one folder for each milestone of the roadmap that has files. Each holds a `README.md` with links, the decisions of the milestone that are no ADRs (`decisions.md`), the rules of its tests and its recorded results.
- `data.md`: which data goes in which store, and how fresh it must be. Proposed.
- `reference.md`: the commands, the files and the fields of what is built today: runs and gates, manifests, pages, the viewer, feedback, artifacts, memory, snapshots, the workflows, calls to the outside, model calls, tests and Dagger. It holds the detail that the repo `README.md` leaves out.
- `snapshots.md`: what a snapshot is, why Loom has it and how it works, from the start of a run to the launch of a step. It also holds the decisions on the form of a snapshot, and the forms that were rejected.
- `loom-v1/`: design reasoning behind v1 (report, prompt parts, feedback, runners).
- `research/feedback-loops/`: research on feedback loops and recall.

A path that starts with `ai-platform/` points to the owner's local workspace. It is not in this repo. Background research that serves the wider workspace lives in `ai-platform/research/`.
