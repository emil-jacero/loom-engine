# Decisions

The ledger tool printed this file from questions.yaml. Do not edit it: the next print writes it again.

## Least confident

### How do the migrated Python step modules reference modules/role and their Dagger clients?

> Each step module depends on loom-role = { path = "../../../../modules/role" }; dagger.toml binds modules/tools only to deep-research/modules/research, modules/snapshot and a self-client to recall/modules/distill, and a self-client to choice/modules/decide, cve/modules/rate and tender/modules/sort

**Doubt:** The check proved the path with one module and no self-client; a module with a self-client and loom-role together was not run.

### What are the folder, the manifest name and the step module of the tender workflow?

> workflows/tender/workflow.json named tender-sort, with one agent step sort on workflows/tender/modules/sort (exposing run and its reply tool, hiding run)

**Doubt:** Two folders whose manifests both carry the name of another folder (cve-severity, tender-sort) may confuse a reader who expects the folder name to match.

### How is the change cut into slices?

> Five slices: S1 choice as the tracer bullet (folder, step module, loom check, eval/choice.py, the test file pattern); S2 cve and tender with eval/cve.py; S3 recall with eval/policy.py and the policy-rounds paths; S4 deep-research split into three step modules with eval/loom_arm.py; S5 the stub helpers move to test/modules, legacy loading and LOOM_MODULES go, and the specs drop the topology wording

**Doubt:** S5 holds both the legacy removal and four spec rewordings, so it may be the largest slice.

### Do the specs whose scenarios say that a module returns a topology change in this change?

> Yes: the scenarios of feedback-fields, workflow-slots, gate-methods and snapshots that start with a module that returns a topology take MODIFIED requirements that start from a manifest; the word topology stays, because it still names the loaded manifest (workflow-manifests spec, line 67)

**Doubt:** Four more spec deltas make the change larger than a pure migration, and the owner may want them in a later docs change.

### What does loom serve do with a stored run whose topology is a legacy list of steps?

> It refuses to launch it: it prints an error that names the run, and leaves the run in its state

**Doubt:** No store was checked for a legacy run that still waits, so the refusal may never meet a real run, or may block one that the owner wants to finish.

## Changed in the build

### How should this branch take in the cleanup that main took during verify, which removed the choice workflow, the eval scripts and their specs?

- **Before:** How should migrate-workflows-to-manifests handle the cve workflow, which currently lives on branch cve-recall-test and is not yet on main?: It is merged now
- **Now:** Merge main into the branch, take every removal of main, and trim the change to the workflows that remain: cve, tender, recall, deep-research and the stub
- **Decided by:** owner

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| Does the change migrate the tender workflow too? | Yes: tender moves to a workflow folder with the four other workflows, and eval/policy.py follows it | rule |
| How should this branch take in the cleanup that main took during verify, which removed the choice workflow, the eval scripts and their specs? | Merge main into the branch, take every removal of main, and trim the change to the workflows that remain: cve, tender, recall, deep-research and the stub | owner |

### Does the change migrate the tender workflow too?

> Yes: tender moves to a workflow folder with the four other workflows, and eval/policy.py follows it

**Why:** The roadmap names tender among the workflows of this change, and the answer to the first question of the plan was to migrate every workflow on main.

---

### How should this branch take in the cleanup that main took during verify, which removed the choice workflow, the eval scripts and their specs?

> Merge main into the branch, take every removal of main, and trim the change to the workflows that remain: cve, tender, recall, deep-research and the stub

**Why:** The owner chose the merge and the trim in the Inbox on 2026-12-13.

**Not chosen:**

- The same trim, with a rebase on main in place of a merge: every build commit gets a new hash, so the recorded answers no longer match them
- Refine through the flow, with a new plan gate: reopens the plan gate, the build check and verify for a cut that only removes work main removed
- Stop and park the branch: the built change waits, and drifts further from main

---

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| loom start accepts only workflow folders | public-contract | People and the eval scripts start runs with loom start, and a module path or LOOM_MODULES that stops working breaks their commands. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| Where does the spec of the legacy removal live, now that the spec workflow-manifests is on main? | MODIFIED and REMOVED deltas on workflow-manifests for the legacy statements, a new capability deep-research-workflow for the split deep-research, and the eval script paths as deltas on the specs that own each script | agent |
| What happens to LOOM_MODULES when legacy loading goes? | loom no longer reads LOOM_MODULES; loom start takes a folder path or a short name under LOOM_WORKFLOWS, and refuses anything else with an error that names workflow.json | agent |
| Seam of the migrated workflow folders (choice, cve, tender, recall, deep-research): where do their tests go? | A Python unittest suite in each step module, and a Go integration test that runs the folder with loom on the local Dagger engine with the stand-in key (cmd/loom/*_workflow_integration_test.go, internal/kernel/*_integration_test.go). Catches: the manifest loads, each step module builds and runs, the envelope and artifacts. Misses: the answers of a real model. | agent |
| Seam of the eval scripts (choice, cve, policy, loom_arm): where do their tests go? | The unit tests in eval/test_*.py on the loom start command that each script builds, with no run. Catches: the workflow folder and the arguments that the script passes. Misses: a real run, which costs money and needs the owner's word. | agent |
| Seam of the legacy removal in loom start, loom open, loom review and the kernel: where do its tests go? | Go unit tests in cmd/loom and internal/kernel: a folder with no workflow.json, a legacy array topology and a module path are refused. Catches: each refusal and its message. Misses: nothing that a real engine adds, since a refusal calls no Dagger. | agent |
| Seam of the relocated stub test helpers (page, read_snapshot, probe): where do their tests go? | The Go integration tests that use them today (review pages, snapshots, the probe), pointed at test/modules/{stub-page,read-snapshot,probe}. Catches: each helper module builds and serves or answers as before. Misses: nothing new, since the helpers keep their code. | agent |
| Do the specs whose scenarios say that a module returns a topology change in this change? | Yes: the scenarios of feedback-fields, workflow-slots, gate-methods and snapshots that start with a module that returns a topology take MODIFIED requirements that start from a manifest; the word topology stays, because it still names the loaded manifest (workflow-manifests spec, line 67) | agent |
| Seam of the specs that move from topology to manifest wording (feedback fields, slots, gate methods, snapshots): where do their tests go? | The existing Go tests of each block, run on manifest workflows (workflows/stub for feedback, slots and gate methods; workflows/recall for the snapshot). Catches: each block still works when a manifest declares it. Misses: nothing that the code changes, since the kernel already reads these blocks from manifests. | agent |
| What does loom serve do with a stored run whose topology is a legacy list of steps? | It refuses to launch it: it prints an error that names the run, and leaves the run in its state | agent |

### Where does the spec of the legacy removal live, now that the spec workflow-manifests is on main?

> MODIFIED and REMOVED deltas on workflow-manifests for the legacy statements, a new capability deep-research-workflow for the split deep-research, and the eval script paths as deltas on the specs that own each script

**Why:** When the old plan was written, workflow-manifests was not on main, so it could not take a delta. Now it is, and it states the legacy behaviour in three places (spec.md lines 67, 81, 127 and 155).

**Not chosen:**

- Keep the old new capability legacy-workflow-removal, which holds the deep-research split, the eval scripts and the removal: workflow-manifests would keep saying that legacy topologies and workflow() runs work, so two main specs would contradict each other after the archive

---

### What happens to LOOM_MODULES when legacy loading goes?

> loom no longer reads LOOM_MODULES; loom start takes a folder path or a short name under LOOM_WORKFLOWS, and refuses anything else with an error that names workflow.json

**Why:** LOOM_MODULES is read only for legacy modules (cmd/loom/main.go:80, :117, open.go:97), so it has no use after the removal. The removal is breaking, and the owner approved the breaking change in the old plan gate.

**Not chosen:**

- Keep LOOM_MODULES as a second place to look for workflow folders: Two roots for one kind of folder, and a name that says modules for workflows

---

### Seam of the migrated workflow folders (choice, cve, tender, recall, deep-research): where do their tests go?

> A Python unittest suite in each step module, and a Go integration test that runs the folder with loom on the local Dagger engine with the stand-in key (cmd/loom/*_workflow_integration_test.go, internal/kernel/*_integration_test.go). Catches: the manifest loads, each step module builds and runs, the envelope and artifacts. Misses: the answers of a real model.

**Why:** The owner chose these two seams for the migrated step modules in the first plan (questions 2 and 3). Tender has the shape of choice and cve, so it takes the same seams.

---

### Seam of the eval scripts (choice, cve, policy, loom_arm): where do their tests go?

> The unit tests in eval/test_*.py on the loom start command that each script builds, with no run. Catches: the workflow folder and the arguments that the script passes. Misses: a real run, which costs money and needs the owner's word.

**Why:** eval/test_choice.py, eval/test_cve.py and eval/test_policy.py already test the scripts this way, and AGENTS.md forbids eval runs without the owner's word.

---

### Seam of the legacy removal in loom start, loom open, loom review and the kernel: where do its tests go?

> Go unit tests in cmd/loom and internal/kernel: a folder with no workflow.json, a legacy array topology and a module path are refused. Catches: each refusal and its message. Misses: nothing that a real engine adds, since a refusal calls no Dagger.

**Why:** The owner chose Go unit tests for the legacy refusal in the first plan (question 3).

---

### Seam of the relocated stub test helpers (page, read_snapshot, probe): where do their tests go?

> The Go integration tests that use them today (review pages, snapshots, the probe), pointed at test/modules/{stub-page,read-snapshot,probe}. Catches: each helper module builds and serves or answers as before. Misses: nothing new, since the helpers keep their code.

**Why:** The helpers exist only for those tests, so those tests are their seam.

---

### Do the specs whose scenarios say that a module returns a topology change in this change?

> Yes: the scenarios of feedback-fields, workflow-slots, gate-methods and snapshots that start with a module that returns a topology take MODIFIED requirements that start from a manifest; the word topology stays, because it still names the loaded manifest (workflow-manifests spec, line 67)

**Why:** The sweep narrowed the set from five specs to four.

**Not chosen:**

- No: leave the wording, and fix it in a later docs change: After the removal no module returns a topology, so those scenarios would describe a path that no longer exists

---

### Seam of the specs that move from topology to manifest wording (feedback fields, slots, gate methods, snapshots): where do their tests go?

> The existing Go tests of each block, run on manifest workflows (workflows/stub for feedback, slots and gate methods; workflows/recall for the snapshot). Catches: each block still works when a manifest declares it. Misses: nothing that the code changes, since the kernel already reads these blocks from manifests.

**Why:** The same seam, for four specs in place of five.

---

### What does loom serve do with a stored run whose topology is a legacy list of steps?

> It refuses to launch it: it prints an error that names the run, and leaves the run in its state

**Why:** Old runs live only in eval stores under .loom/, which the owner keeps by hand; a refusal changes no stored data, and the owner can end such a run with the commands that exist.

**Not chosen:**

- It ends the run as abandoned: Ending a run is a decision of the workflow, and it writes to the store for a run that no person asked to end
- It keeps a reader for the legacy form, only to serve old runs: It keeps the legacy code that the change removes

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| Where do the unit tests of the migrated Python step modules (choice, cve, recall, deep-research) and eval scripts go for migrate-workflows-to-manifests? | Plain Python unittest suites inside each migrated step module (workflows/choice/modules/decide/tests, workflows/cve/modules/rate/tests, workflows/recall/modules/distill/tests, workflows/deep-research/modules/{scope,research,write}/tests) plus eval/test_*.py, wired into scripts/test.sh with no Dagger engine. | owner |
| Where do the tests of migrated workflow integration, relocated stub test helpers, and legacy workflow() removal go for migrate-workflows-to-manifests? | Go integration tests (-tags integration) in cmd/loom and internal/kernel against real workflows/{choice,cve,recall,deep-research,stub} and standalone test helper Dagger modules (page, read-snapshot, probe) on the local Dagger engine, plus Go unit tests in internal/kernel and cmd/loom asserting that legacy workflow() loading and legacy array topologies are refused. | owner |
| How is the small page_key URL helper shared between deep-research's research and write step modules? | Keep the 10-line pure-Python page_key helper locally inside both workflows/deep-research/modules/research and workflows/deep-research/modules/write so each step module stays standalone with no sibling cross-import. | agent |
| Where do the three relocated test-only helpers from modules/stub (page, read_snapshot, probe) live after modules/stub is deleted? | Standalone Dagger modules under test/modules/{stub-page,read-snapshot,probe} (with stub-page exposing annotate, and read-snapshot and probe exposing run). | agent |
| How does the test lock cover the Python unit tests of the migrated step modules? | Add workflows/*/modules/*/tests/test_*.py to repo.commands.test_files in i2c.yaml, and discover those folders in scripts/test.sh | agent |
| How do the migrated Python step modules reference modules/role and their Dagger clients? | Each step module depends on loom-role = { path = "../../../../modules/role" }; dagger.toml binds modules/tools only to deep-research/modules/research, modules/snapshot and a self-client to recall/modules/distill, and a self-client to choice/modules/decide, cve/modules/rate and tender/modules/sort | agent |
| What are the folder, the manifest name and the step module of the tender workflow? | workflows/tender/workflow.json named tender-sort, with one agent step sort on workflows/tender/modules/sort (exposing run and its reply tool, hiding run) | agent |
| How do the eval scripts name the workflows they start? | Folder paths from the repo root: workflows/choice, workflows/cve, workflows/tender, workflows/recall and workflows/deep-research | agent |
| How does eval/loom_arm.py change? | It starts workflows/deep-research by path, drops LOOM_MODULES from its environment, and adds workflows to its clean-tree list (FROZEN) | agent |

### Where do the unit tests of the migrated Python step modules (choice, cve, recall, deep-research) and eval scripts go for migrate-workflows-to-manifests?

> Plain Python unittest suites inside each migrated step module (workflows/choice/modules/decide/tests, workflows/cve/modules/rate/tests, workflows/recall/modules/distill/tests, workflows/deep-research/modules/{scope,research,write}/tests) plus eval/test_*.py, wired into scripts/test.sh with no Dagger engine.

**Why:** Keeping plain Python unittest suites inside each step module preserves fast, Dagger-free coverage of prompts, lesson reading, quote/figure checks, distiller reply checks, NOT_TOOLS=('run',), and eval scripts, matching docs/test-strategy.md and scripts/test.sh. Sources: docs/test-strategy.md, scripts/test.sh, and modules/{research,recall,choice,cve}/tests/.

**Not chosen:**

- Only Go integration tests (-tags integration) running each migrated workflow on the local Dagger engine, dropping the per-module Python unittest suites.

---

### Where do the tests of migrated workflow integration, relocated stub test helpers, and legacy workflow() removal go for migrate-workflows-to-manifests?

> Go integration tests (-tags integration) in cmd/loom and internal/kernel against real workflows/{choice,cve,recall,deep-research,stub} and standalone test helper Dagger modules (page, read-snapshot, probe) on the local Dagger engine, plus Go unit tests in internal/kernel and cmd/loom asserting that legacy workflow() loading and legacy array topologies are refused.

**Why:** Running real local Dagger integration tests on every migrated workflow (with stand-in model keys, no paid model calls) proves each split module builds, loads via dagger api call -m <step> run, and preserves existing behaviour, while unit tests verify the breaking removal of legacy workflow() loading. Sources: docs/test-strategy.md, cmd/loom/*_integration_test.go, and internal/kernel/*_integration_test.go.

**Not chosen:**

- Unit tests with FakeRunner only, keeping real local Dagger verification only in manual end-to-end scripts.

---

### How is the small page_key URL helper shared between deep-research's research and write step modules?

> Keep the 10-line pure-Python page_key helper locally inside both workflows/deep-research/modules/research and workflows/deep-research/modules/write so each step module stays standalone with no sibling cross-import.

**Why:** page_key is specific to deep-research URL matching, not generic across all Loom roles; keeping it local avoids coupling research and write or polluting loom_role with deep-research logic. Sources: modules/research/src/research/checks.py and ADR 0015.

**Not chosen:**

- Move page_key into modules/role so research and write import it from loom_role.

---

### Where do the three relocated test-only helpers from modules/stub (page, read_snapshot, probe) live after modules/stub is deleted?

> Standalone Dagger modules under test/modules/{stub-page,read-snapshot,probe} (with stub-page exposing annotate, and read-snapshot and probe exposing run).

**Why:** Keeping test-only helper modules under test/modules/ keeps root modules/ strictly to shared runtime capabilities (tools, snapshot, plannotator, role) per ADR 0019. Sources: modules/stub/src/stub/__init__.py and ADR 0019.

**Not chosen:**

- Under root modules/ beside production capability modules.

---

### How does the test lock cover the Python unit tests of the migrated step modules?

> Add workflows/*/modules/*/tests/test_*.py to repo.commands.test_files in i2c.yaml, and discover those folders in scripts/test.sh

**Why:** The patterns now live in i2c.yaml.

**Not chosen:**

- Keep the test file patterns unchanged: The test lock of the build and of verify would miss every test under workflows/*/modules/*/tests

---

### How do the migrated Python step modules reference modules/role and their Dagger clients?

> Each step module depends on loom-role = { path = "../../../../modules/role" }; dagger.toml binds modules/tools only to deep-research/modules/research, modules/snapshot and a self-client to recall/modules/distill, and a self-client to choice/modules/decide, cve/modules/rate and tender/modules/sort

**Why:** Same rule as before, now proven by a run, with tender added.

**Not chosen:**

- Copy loom_role into each workflow folder: ADR 0015 keeps one shared loom_role package, and copies drift

---

### What are the folder, the manifest name and the step module of the tender workflow?

> workflows/tender/workflow.json named tender-sort, with one agent step sort on workflows/tender/modules/sort (exposing run and its reply tool, hiding run)

**Why:** The same rule as cve: the folder takes the short name, and the manifest keeps the old topology name, so stored runs and the recall question tender-sort still match (openspec/specs/policy-rounds/spec.md:106).

**Not chosen:**

- workflows/tender-sort/, named after the manifest: The folders of the other workflows take the short name (workflows/cve holds cve-severity), and a new folder name changes every command line for no gain

---

### How do the eval scripts name the workflows they start?

> Folder paths from the repo root: workflows/choice, workflows/cve, workflows/tender, workflows/recall and workflows/deep-research

**Why:** The scripts pass module paths today (eval/policy.py:208, :219), and a path is the same in every shell.

**Not chosen:**

- Short names under LOOM_WORKFLOWS: A short name depends on the environment of the shell, and the scripts already pass paths

---

### How does eval/loom_arm.py change?

> It starts workflows/deep-research by path, drops LOOM_MODULES from its environment, and adds workflows to its clean-tree list (FROZEN)

**Why:** eval/loom_arm.py:47 and :66 name modules and LOOM_MODULES; a scored run must also freeze the workflow folders that now hold the steps.

**Not chosen:**

- It sets LOOM_WORKFLOWS and starts the short name deep-research: It adds an environment variable for a run that a path already names

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is the change cut into slices? | Five slices: S1 choice as the tracer bullet (folder, step module, loom check, eval/choice.py, the test file pattern); S2 cve and tender with eval/cve.py; S3 recall with eval/policy.py and the policy-rounds paths; S4 deep-research split into three step modules with eval/loom_arm.py; S5 the stub helpers move to test/modules, legacy loading and LOOM_MODULES go, and the specs drop the topology wording | agent |

### How is the change cut into slices?

> Five slices: S1 choice as the tracer bullet (folder, step module, loom check, eval/choice.py, the test file pattern); S2 cve and tender with eval/cve.py; S3 recall with eval/policy.py and the policy-rounds paths; S4 deep-research split into three step modules with eval/loom_arm.py; S5 the stub helpers move to test/modules, legacy loading and LOOM_MODULES go, and the specs drop the topology wording

**Why:** CUT.md wants a thin first slice that crosses every layer; choice is the smallest workflow, and cve and tender then repeat its pattern. Legacy removal comes last, after every workflow runs from a folder.

**Not chosen:**

- The four slices of the first plan, with tender added to S1 and the policy script to S2: The first S1 moves two workflows at once, so it is no thin tracer bullet, and a third workflow makes it larger
