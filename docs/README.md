# Docs

- `design.md`: what Loom v1 is and why. The source of truth.
- `roadmap.md`: the eight milestones of v1, what each contains and when it is done, and what comes after v1.
- `mvp.md`: the MVP plan for milestone 1, its steps and the ADRs.
- `principles.md`: the rules every diff is checked against, and how a reviewer spots a violation. Approved 2026-11-21.
- `architecture.md`: the components of milestone 1, one run traced end to end, and where the keys live. Approved 2026-11-21.
- `test-strategy.md`: what is tested at which level, when it runs, and what the MVP leaves out. Approved 2026-11-22.
- `program-design.md`: the file tree, the types and signatures, the envelope, one loop tick, and one line per test. Approved 2026-11-22.
- `adr/`: one record for each architectural decision. The numbers have gaps: the records that were no architectural decisions moved to `milestones/` and to `snapshots.md` on 2026-12-04, and a number is never used again.
- `milestones/`: one folder for each milestone of the roadmap that has files. Each holds a `README.md` with links, the decisions of the milestone that are no ADRs (`decisions.md`), and the rules of its test.
- `data.md`: which data goes in which store, and how fresh it must be. Proposed.
- `snapshots.md`: what a snapshot is, why Loom has it and how it works, from the start of a run to the launch of a step. It also holds the decisions on the form of a snapshot, and the forms that were rejected.
- `research/loom-v1/`: design reasoning behind v1 (report, prompt parts, feedback, runners).
- `research/eval-questions/durable-kernel-options/`: the evidence for ADR 5, "No workflow engine". The judge's verdict is in `judge.md`.
- `research/agent-workflow-platforms/`: the comparison with the competition behind "Risks" in `design.md`.
- `research/dex-horthy-four-layers.md` and `research/software-factory-playbook/`: Dex Horthy's planning layers and the software factory playbook. `mvp.md` and "Forward pressure and back pressure" in `design.md` build on them.
- `research/osmia-hearsay-architecture/`, `research/dagger-container-use/` and `research/dagger-substrate-sandboxing/`: background for the v1 report.
- `research/eval-questions/data-collection-and-recall/`: the evidence for `data.md`.
- `research/eval-questions/llm-workflow-evaluation/`, `research/eval-questions/comment-anchoring-prior-art/`, `research/eval-questions/contextual-cve-scoring/` and `research/eval-questions/llm-prompt-caching/`: general research. Each report closes with what it means for Loom.

The research was copied in from the owner's workspace on 2026-11-19, without the raw run journals. A report can still name an absolute path on the owner's machine.

Six of these reports are the references that `eval/questions.md` uses to check facts: `durable-kernel-options` and the last five above. A scored run must not be able to read them. It starts from an empty directory outside this repo. If this repo is public when the scored runs happen, a run with web search can find them.

A path that starts with `ai-platform/` points to the owner's local workspace. It is not in this repo. What is left there is v0 code and its task files.
