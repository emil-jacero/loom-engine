# Test strategy

Status: revised for the single-user MVP (milestones 1 to 9 in `docs/roadmap.md`), 2026-12-13. Replaces the milestone 1 strategy approved on 2026-11-22. What is tested at which level, when it runs, and what the single-user MVP leaves out for platform and team features.

| Level | What it covers | When it runs | What it needs |
|---|---|---|---|
| Static checks | OpenSpec pin, config and generated skills, `go vet ./...`, and `loom check` over every workflow folder under `workflows/` (CUE manifest schema, graph reachability, bounded cycles and module references, with no store write and no Dagger call). | Before every non-tests commit (`sh scripts/check.sh`) | Go, Node (pinned OpenSpec) and the repo files. No Dagger engine. |
| Unit | Kernel and CLI logic with no side effects: manifest validation, `Next()` on every edge and gate answer, `max_visits` turning into `limit`, envelope parsing, launch counting (principle 2), digest and artifact storage (and storage kind handlers from milestone 4), feedback records and field checks, memory binding, snapshot freezing, and seal and replay checks (milestones 6 and 7). The model proxy's record of each model call, against a stand-in model API on `httptest` and a real SQLite store in a temp folder. The viewer: the fold of a journal, the layout of a workflow drawing against a golden file for each workflow, and its HTTP API through `httptest` against a temp store. One test runs a toy workflow that no kernel code names. In Python: shared role checks (`loom_role`), snapshot folder tools (`modules/snapshot`), step prompt and output checks, and `invalid` after a second failed check. | Every change, in seconds (`go test ./...` and Python `unittest`) | Nothing outside the process. Fake runners return canned envelopes. |
| Integration | Each boundary once: the kernel calling real Dagger modules on stub workflows and on real workflows against a local stand-in for the model API (no real model call); SQLite persistence across restarts; module reference pinning and remote `--allow-llm` gating; review page serving (`modules/plannotator`); snapshot folder mounting; storage kind boundaries (local file, URL, Git commit and OCI in milestone 4); and the Go SDK runner and recorded external tool replay (milestone 5). Also checks that a non-zero exit, bad JSON and a timeout each count as a failed launch, and two of them end the step as `invalid`. | Every commit that changes code (`sh scripts/test.sh`), under a minute | A local Dagger engine, git and local stand-in endpoints |
| Crash injection | Interrupt the kernel between `Begin` and `Finish` inside a step. After `Requeue`, the run recovers with one unbroken journal, at most two start records for the step, and no end record without its change of state. | Every commit, in seconds (`go test ./...`) | The fake runner |
| End to end | Milestone done-when criteria that cross processes or engine restarts: `test/restart.sh` (wait at a gate, stop and restart the kernel and the engine, answer, deliver) and `test/stop.sh` (killing `loom serve` ends its Dagger subprocess group), run on stub workflows so they stay fast, free and repeatable. Extended in milestones 4 and 6 for general artifact reads and full software factory runs on stubs at different involvement levels. | Before a milestone or a boundary-crossing change is called done | A local Dagger engine, Docker and the scripts in `test/` |
| Offline evaluation (not a CI test) | Model output, recall learning and workflow quality vary, so tests never assert them. They are measured offline against fixed datasets, held-out replay sets, baselines and pass marks set before the first run: recall verification experiments in milestone 8 (`docs/milestones/8-recall-verification/`) and local Lab replay, cost-budget and release gating in milestone 9 (`docs/milestones/9-workflow-lab/`). | On owner demand in milestones 8 and 9, and before releasing a candidate workflow version | Frozen datasets or recorded runs, a cost budget, and a paid model key approved by the owner |

## Rules

- **Unit tests for decisions, integration tests for boundaries, end-to-end tests for the "done when" criteria.**
- **OpenSpec scenarios stand for test expectations.** Each change writes its behaviour and test scenarios in its delta spec under `openspec/changes/`, never in `docs/program-design.md`.
- **No canned model text in prompt tests.** A test that passes on a fake model answer says nothing about the prompt.
- **Every principle that a test can check has a test.** That is every principle in `docs/principles.md` except 1 and 10, which are checked in review.
- **A test never calls a real model or the live web.** Stub workflows, fake runners and local stand-in servers stand in for both.
- **The page of the viewer has no browser test.** Its rules sit in Go, in the fold and the layout, where `go test` reaches them. Verify of a change to the page looks at each screen in a browser, by a fixed checklist in the change folder (ADR 0020).
- **Evaluation and Lab runs stay outside `sh scripts/test.sh`.** Automated tests stay deterministic, fast and free. Paid model runs happen only offline, on the owner's word.

## Left out of the single-user MVP (milestones 1 to 9)

These belong to part two (platform and team features, milestones 10 to 12) or after v1.

- **Tests that call real models in CI.** They cost money and their results are unstable. Prompt and workflow checks run offline in the local Lab (milestone 9) on owner command, not on every commit.
- **Multi-tenant and cluster isolation tests.** Per-run microVM sandboxes, Kubernetes scheduling, Postgres concurrency and self-hosted remote cache warming belong to milestone 12 (Teams).
- **Access control and project-role routing tests.** Project members, shared project grants, Hearsay permission filtering and multi-person profiles belong to milestone 12.
- **Load, soak and automation-throughput tests.** Scheduled triggers, event webhooks, sustained project budgets and cross-project Lab rollouts belong to milestone 11 and after v1.
