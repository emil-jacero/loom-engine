# workflow-manifests Specification

## Purpose

How a workflow is declared and started: a folder under `workflows/` with a `loom.workflow/v1` manifest, whose agent steps are Dagger modules that expose `run`, and which `loom check` validates and `loom start` takes.

## Requirements

### Requirement: A workflow manifest declares a schema, an entry step, and a map of steps

A manifest (`workflow.json`) SHALL declare `"schema": "loom.workflow/v1"`, `"name"`, `"entry"`, and a non-empty `"steps"` map (step ids MUST NOT be `"deliver"` or `"abandon"`). Steps SHALL be `"agent"` (with `"module"`, `"takes"` and `"gives"`, no `"function"` or `"methods"`, `"on"` limited to closed outcomes) or `"gate"` (`"on"` limited to declared `answers` plus optional `limit`, and no `"methods"`). The kernel SHALL validate manifests against its CUE schema and refuse unknown fields.

#### Scenario: A valid manifest passes validation
- **WHEN** a manifest declares `"schema": "loom.workflow/v1"`, `"name": "toy"`, `"entry": "scope"`, an `agent` step `scope` with `"module"`, `"takes"`, `"gives"` and `"on": {"done": "plan"}`, a `gate` step `plan` with `"answers": ["approve", "revise"]` and `"on": {"approve": "write", "revise": "scope"}`, and an `agent` step `write` with the same members and `"on": {"done": "deliver"}`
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

### Requirement: Manifest graph checks refuse broken flows

After CUE schema validation passes, the kernel SHALL check the manifest graph. `"entry"` SHALL exist in `"steps"`. Every target in every step's `"on"` map SHALL be either a step id in `"steps"`, `"deliver"`, or `"abandon"`. Every step in `"steps"` SHALL be reachable from `"entry"`. Every cycle in the graph SHALL contain at least one step with `max_visits > 0`. The kernel MUST refuse any manifest that fails a graph check.

#### Scenario: A missing entry step is refused
- **WHEN** a manifest sets `"entry": "missing"` and `"steps"` does not hold `"missing"`
- **THEN** validation fails and names the missing entry step

#### Scenario: A dangling transition target is refused
- **WHEN** a step declares `"on": {"done": "ghost"}` and `"steps"` does not hold `"ghost"`
- **THEN** validation fails and names the unknown target `"ghost"`

#### Scenario: An unreachable step is refused
- **WHEN** a manifest defines a step `"orphan"` that no path from `"entry"` reaches
- **THEN** validation fails and names the unreachable step `"orphan"`

#### Scenario: An uncapped cycle is refused
- **WHEN** step `scope` transitions to `plan` and `plan` transitions back to `scope`, and neither step sets `max_visits`
- **THEN** validation fails and reports an uncapped cycle

#### Scenario: A cycle with max_visits on one step passes
- **WHEN** step `scope` sets `"max_visits": 3` and transitions to `plan`, which transitions back to `scope` on `"revise"`
- **THEN** validation succeeds

### Requirement: An agent step carries optional opaque configuration

An `agent` or `process` step in a workflow manifest SHALL accept an optional `"config"` field whose value is a JSON object. A non-object `"config"` or a `"config"` on a `gate` step MUST be refused. When building the bundle for a step, the kernel SHALL include `"config"` verbatim when the step declares one, and MUST omit `"config"` when the step declares none. The kernel MUST NOT inspect or interpret keys inside `"config"`.

#### Scenario: Step config reaches the step bundle unchanged
- **WHEN** an `agent` step declares `"config": {"model": "claude-sonnet-5-5", "max_steps": 4}`
- **THEN** the bundle built for that step holds `"config": {"model": "claude-sonnet-5-5", "max_steps": 4}` unchanged

#### Scenario: A step with no config omits config from its bundle
- **WHEN** an `agent` step declares no `"config"` field
- **THEN** the bundle built for that step has no `"config"` key

#### Scenario: A non-object config is refused
- **WHEN** an `agent` step declares `"config": ["a", "b"]`
- **THEN** manifest validation fails and names `"config"`

### Requirement: Module references are resolved, checked, and pinned before a run starts

A workflow folder SHALL hold `workflow.json` and resolve by path or short name under `LOOM_WORKFLOWS` (default `workflows`). Loading SHALL resolve every `agent`, `process`, `page` and `annotate` `"module"`: local paths relative to the workflow folder MUST hold `dagger-module.toml`; remote Git refs MUST carry a version ref (`<repo>@<ref>`); OCI and unpinned refs MUST be refused. `loom start` SHALL store the combined `module_digest` and record per-step refs and digests in `loom.run.start`.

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

### Requirement: Each agent step runs the fixed entry function on its own Dagger module

When launching a manifest `agent` step, the runner SHALL invoke `dagger api call --silent -m <resolved-module> run --bundle <file>` (with any declared `--<snapshot>` and `--<secret>` arguments, and those of its grants, which the spec `outside-calls` describes). For a remote Git `agent` module, the runner SHALL pass `--allow-llm <resolved-module>`. For a local `agent` module or any `annotate` page module, the runner MUST NOT pass `--allow-llm`.

#### Scenario: A local manifest step launches run on its own module without --allow-llm
- **WHEN** the kernel launches a manifest `agent` step resolved to a local directory `/abs/path/to/scope`
- **THEN** the runner invokes `dagger api call --silent -m /abs/path/to/scope run --bundle <file>` with no `--allow-llm` flag

#### Scenario: A remote Git manifest step launches run with --allow-llm
- **WHEN** the kernel launches a manifest `agent` step resolved to `github.com/acme/loom-steps/scoper@v1.0.0`
- **THEN** the runner invokes `dagger api call --silent --allow-llm github.com/acme/loom-steps/scoper@v1.0.0 -m github.com/acme/loom-steps/scoper@v1.0.0 run --bundle <file>`

#### Scenario: An annotate page module never receives --allow-llm
- **WHEN** `loom open` or `loom review` starts a page from a resolved `annotate` method module
- **THEN** the Dagger command does not include `--allow-llm`

### Requirement: loom check validates a workflow folder without starting a run

`loom check <workflow>` SHALL resolve `<workflow>` as a folder path or short name under `LOOM_WORKFLOWS`, run CUE schema validation, graph checks, and module reference checks, and exit 0 on a valid workflow without creating a store database, creating a run, or invoking Dagger. On any error, `loom check` SHALL exit non-zero and print the reason.

#### Scenario: loom check succeeds on a valid workflow folder without creating state
- **WHEN** a person runs `loom check stub` with `LOOM_HOME` pointing to an empty directory
- **THEN** the command exits 0, confirms the workflow is valid, and creates no `loom.db` file

#### Scenario: loom check fails on an invalid manifest
- **WHEN** a person runs `loom check` on a workflow folder whose `workflow.json` has a dangling transition target or missing local module
- **THEN** the command exits non-zero and prints the validation error

### Requirement: The stub workflow runs as a manifest folder across three step modules

The repository SHALL include `workflows/stub/workflow.json` and three standalone Dagger step modules (`scope`, `research`, and `write`) under `workflows/stub/modules/`, each exposing `run`. The manifest SHALL declare the `plan` gate, the `recall` memory, and the `feedback` block of the deep-research workflow. `loom check stub` SHALL pass, and `workflows/stub` SHALL run end to end on a local Dagger engine.

#### Scenario: workflows/stub passes loom check and delivers a run across three step modules
- **WHEN** a person runs `loom check stub`, `loom start stub "Why is the sky blue?"`, `loom serve --drain`, `loom answer <run> approve`, and `loom serve --drain` on a local Dagger engine
- **THEN** the run pauses at `plan` with `plan.md`, resumes after `approve`, executes `research` and `write` as separate Dagger modules, and ends as `delivered` with `report.md`

#### Scenario: workflows/stub passes step config through bundle.config
- **WHEN** a manifest sets `"config"` on a step pointing to `workflows/stub/modules/scope`
- **THEN** the step executes `run` and receives the `"config"` object in its bundle

### Requirement: The kernel advances runs through entry and on transitions

`Next()` SHALL start a run at `"entry"`, follow `step.on[result]` for each step outcome or gate answer, end the run as `delivered` on `"deliver"`, and end the run as `abandoned` on `"abandon"` or any unmapped outcome or answer. Entering a step past its `max_visits` SHALL turn into outcome `"limit"` on that step and follow its `"on": {"limit": ...}` edge (or abandon if unmapped).

#### Scenario: A manifest run starts at entry and delivers on terminal deliver
- **WHEN** a manifest run starts at `"entry": "first"`, `"first"` ends with `"done"` mapped to `"second"`, and `"second"` ends with `"done"` mapped to `"deliver"`
- **THEN** the run enters `"first"` as `ready`, moves to `"second"` as `ready`, and ends as `delivered`

#### Scenario: An unmapped outcome abandons the run
- **WHEN** a step maps only `"done"` and ends with `"invalid"`
- **THEN** the run ends as `abandoned`

#### Scenario: Exceeding max_visits routes through limit
- **WHEN** step `scope` has `"max_visits": 2`, has already been visited twice, and gate `plan` answers `"revise"` mapped to `"scope"`
- **THEN** `Next()` applies `"limit"` on `scope`, following `scope.on["limit"]` if present or ending as `abandoned` otherwise

### Requirement: loom start accepts only workflow folders

`loom start` SHALL take a workflow as a folder path that holds `workflow.json`, or as a short name of such a folder under `LOOM_WORKFLOWS` (default `workflows`). It SHALL refuse every other argument, with an error that names `workflow.json`, and create no run. `loom` SHALL NOT read `LOOM_MODULES`.

#### Scenario: A folder with no workflow.json is refused
- **WHEN** a person runs `loom start` on a Dagger module folder that holds no `workflow.json`
- **THEN** `loom start` exits non-zero, the error names `workflow.json`, and no run is created

#### Scenario: A short name resolves under LOOM_WORKFLOWS only
- **WHEN** `LOOM_MODULES` names a folder that holds a module `choice`, `LOOM_WORKFLOWS` names a folder with no `choice`, and a person runs `loom start choice "<question>"`
- **THEN** `loom start` exits non-zero, the error names `workflow.json`, and no run is created

### Requirement: The kernel refuses a legacy topology

The kernel SHALL refuse a topology whose `steps` is a list. `loom serve` SHALL refuse to launch a stored run whose topology is such a list: it prints an error that names the run, and leaves the run as it is.

#### Scenario: A legacy array topology is refused
- **WHEN** the kernel parses a topology whose `steps` is a list, with no `"schema": "loom.workflow/v1"`
- **THEN** the parse fails and names the legacy form

#### Scenario: A stored run of a legacy module is not launched
- **WHEN** a store holds a ready run whose topology is a list of steps, and a person runs `loom serve --drain`
- **THEN** `loom serve` prints an error that names the run, launches no Dagger call for it, and the run keeps its state

### Requirement: Every workflow of the repo is a workflow folder

Each workflow of the repo SHALL be a folder under `workflows/`: `stub`, `stub-files`, `stub-item`, `stub-list`, `cve`, `tender`, `recall`, `fix-bug` and `deep-research`. `sh scripts/check.sh` SHALL run `loom check` on each of them. The root `modules/` folder SHALL hold only the shared modules `tools`, `snapshot`, `plannotator`, `code-fetch`, `code-build` and `code-check`, and the Python packages `role` and `code`. The test helper modules SHALL stand under `test/modules/`.

#### Scenario: Every workflow folder passes loom check
- **WHEN** `sh scripts/check.sh` runs
- **THEN** `loom check` passes on `stub`, `stub-files`, `stub-item`, `stub-list`, `cve`, `tender`, `recall`, `fix-bug` and `deep-research`

#### Scenario: The root modules folder holds only shared modules
- **WHEN** a person lists `modules/`
- **THEN** it holds `tools`, `snapshot`, `plannotator`, `role`, `code`, `code-fetch`, `code-build` and `code-check`, and no other module there is an agent step of a workflow

### Requirement: The end-to-end scripts start workflow folders

`test/restart.sh` and `test/stop.sh` SHALL run on `workflows/stub`.

#### Scenario: The restart and stop scripts run on workflows/stub
- **WHEN** `sh test/restart.sh` and `sh test/stop.sh` run after `modules/stub` is removed
- **THEN** both scripts pass on `workflows/stub`
