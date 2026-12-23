# Spec Delta

## MODIFIED Requirements

### Requirement: A workflow manifest declares a schema, an entry step, and a map of steps

A workflow manifest (`workflow.json`) SHALL declare `"schema": "loom.workflow/v1"`, `"name"`, `"entry"`, and a non-empty `"steps"` map (step ids MUST NOT be `"deliver"` or `"abandon"`). Steps SHALL be `"agent"` (with `"module"`, no `"function"` or `"methods"`, `"on"` limited to closed outcomes) or `"gate"` (`"on"` limited to declared `answers` plus optional `limit`, and no `"methods"`). The kernel SHALL validate manifests in-process against its embedded CUE schema and refuse unknown fields.

#### Scenario: A valid manifest passes validation
- **WHEN** a manifest declares `"schema": "loom.workflow/v1"`, `"name": "toy"`, `"entry": "scope"`, an `agent` step `scope` with `"module"` and `"on": {"done": "plan"}`, a `gate` step `plan` with `"answers": ["approve", "revise"]` and `"on": {"approve": "write", "revise": "scope"}`, and an `agent` step `write` with `"on": {"done": "deliver"}`
- **THEN** manifest validation succeeds

#### Scenario: An unknown schema version is refused
- **WHEN** a manifest declares `"schema": "loom.workflow/v99"`
- **THEN** manifest validation fails and names the schema

#### Scenario: An agent step with a function field is refused
- **WHEN** an `agent` step in a manifest declares `"function": "scope"`
- **THEN** manifest validation fails because agent steps use the fixed `run` entry function

#### Scenario: An unknown outcome key in agent transitions is refused
- **WHEN** an `agent` step declares `"on": {"finished": "deliver"}`
- **THEN** manifest validation fails and names the invalid outcome key

#### Scenario: An undeclared answer key in gate transitions is refused
- **WHEN** a `gate` step declares `"answers": ["approve", "revise"]` and `"on": {"reject": "abandon"}`
- **THEN** manifest validation fails and names the undeclared answer

#### Scenario: A reserved terminal name used as a step id is refused
- **WHEN** a manifest defines a step with the id `"deliver"` or `"abandon"`
- **THEN** manifest validation fails and names the reserved step id

#### Scenario: An unknown step kind is refused
- **WHEN** a step declares `"kind": "webhook"`
- **THEN** manifest validation fails and names the step kind

### Requirement: Module references are resolved, checked, and pinned before a run starts

A workflow folder SHALL hold `workflow.json` and resolve by path or short name under `LOOM_WORKFLOWS` (default `workflows`). Loading SHALL resolve every `agent`, `page` and `annotate` `"module"`: local paths relative to the workflow folder MUST hold `dagger-module.toml`; remote Git refs MUST carry a version ref (`<repo>@<ref>`); OCI and unpinned refs MUST be refused. `loom start` SHALL store the combined `module_digest` and record per-step refs and digests in `loom.run.start`.

#### Scenario: Local relative module paths resolve and pin at start
- **WHEN** a workflow folder holds `workflow.json` referencing `"./modules/scope"` and `"../../modules/plannotator"`, and both folders hold `dagger-module.toml`
- **THEN** loading resolves both to absolute paths, computes a digest covering `workflow.json` and each local module directory, and records per-step resolved refs and digests in `loom.run.start`

#### Scenario: A missing local module or missing dagger-module.toml is refused
- **WHEN** a manifest references `"./modules/missing"` or a directory with no `dagger-module.toml`
- **THEN** `loom check` and `loom start` fail, name the step and path, and create no run

#### Scenario: A remote Git reference with an explicit version ref is accepted
- **WHEN** an `agent` step references `"github.com/acme/loom-steps/scoper@v1.0.0"`
- **THEN** loading accepts the reference as a pinned remote module and records it in the run start record

#### Scenario: An unpinned remote reference or OCI reference is refused
- **WHEN** an `agent` step references `"github.com/acme/loom-steps/scoper"` (no `<repo>@<ref>`) or `"oci://ghcr.io/acme/scoper:v1"`
- **THEN** `loom check` and `loom start` fail, name the step and reference, and create no run

#### Scenario: Editing a referenced local module changes module_digest
- **WHEN** a file inside one referenced local step module changes
- **THEN** loading the workflow produces a different `module_digest`
