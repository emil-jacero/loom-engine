# Milestone 2: Feedback

The roadmap describes this milestone in "2. Feedback" (`docs/roadmap.md`).

- **The rules of the recall test:** `recall-test.md`. The test runs on CVEs that the Red Hat security data judges.
- **The rules of the policy test:** `policy-test.md`. The test sorts public notices of TED by a policy that the agent never sees.
- **The result of look 1 of the recall test:** `cve-look-1/result.md`, with its three figures. The data of the look and the script of the figures are in `eval/cve/look-1/`.
- **The result of look 1 of the policy test:** `policy-look-1/result.md`, with its four figures. The data of the look and the script of the figures are in `eval/policy/look-1/`.
- **The plans of the test that were withdrawn:** `withdrawn-plans.md`. Both ran on the choice workflow.
- **Decisions that are no ADRs:** `decisions.md`. It holds the points on the Plannotator module, on slots and on the lessons that moved out of ADR 0010, ADR 0011 and ADR 0012.
- **ADRs:** 0008, 0009, 0010, 0011, 0012 and 0015 in `docs/adr/`.
- **Reference:** `docs/snapshots.md` says what a snapshot is, and holds the decisions on its form.
- **Research:** `docs/research/feedback-loops/`, `docs/research/recall-test-data/`, and `feedback.md` and `feedback-architecture.md` in `docs/research/loom-v1/`.
- **Changes:** `add-feedback-store`, `add-gate-ui`, `add-project-artifacts`, `add-choice-workflow`, `add-snapshots`, `add-recall`, `cve-recall-test` and `recall-policy-test`, each under `openspec/changes/archive/`. The evidence of a change is in its folder there. `recall-policy-test` builds the policy test.
- **Test data and script:** `eval/cve.py` and `eval/cve/`. `eval/cve/README.md` gives the order of the steps.
- **Test data and script of the policy test:** `eval/policy.py` and `eval/policy/`. `eval/policy/README.md` gives the order of the steps of a look.
