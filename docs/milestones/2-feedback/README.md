# Milestone 2: Feedback

The roadmap describes this milestone in "2. Feedback" (`docs/roadmap.md`).

**Status:** closed by the owner on 2026-12-12. The done-when of the roadmap held on look 1 of the recall test. One question stays open, and "Left open at the close" below holds it. The tests go on in milestone 6 (`docs/milestones/6-recall-verification/`).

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

## Left open at the close

The owner closed the milestone on 2026-12-12 with these points open. None of them has a plan yet.

- **A test of recall that can end between broken and perfect.** The owner said on 2026-12-12 that no test so far proves that feedback and recall work as the design claims. In the policy test each correction states its clause, and every wrong bin gets a correction. So the lessons hold the whole policy after one round, and the score is close to 100%. `policy-test.md` names this outcome as a reason to review the test. Three ways to open the test are known:
  - a pass of the policy test in which the reason of a correction names one fact of the notice and no clause, which `policy-test.md` names, or in which a correction has no reason at all;
  - a pass in which only a part of the wrong bins gets a correction;
  - a third experiment: a task whose wanted answer goes against what the model does by itself, with corrections that do not state the rule. The owner asked for it on 2026-12-08, and it has no design.
- **A pass that shows what the distiller adds.** No pass gave the agent the raw corrections in place of the lessons. So no number says whether the lessons beat a plain list of corrections.
- **The rest of the small policy.** Its rounds 3 to 6, its final batch and its probes did not run. They need about 1,600 runs.
- **`eval/policy.py` cannot tell a failed sign-in from a wrong answer.** Two rounds of look 1 had to run a second time because of it (`policy-look-1/result.md`).
- **The important CVEs.** With recall, the role of the CVE workflow still rates most of the important test cases as moderate (`cve-look-1/result.md`).
