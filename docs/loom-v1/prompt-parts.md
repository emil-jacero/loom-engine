# Prompt parts: context by source, not by layer

Status: 2026-11-17. Summarised in `report.html` (Prompt parts). Option A, roles declare slots, was adopted in `docs/design.md`; the shared list of slot names is still open. Uses the v1 terms workflow and run, which replaced machine and item.

## Starting point

v0 fixed the prompt layers by kind of content: L0 system prompt, L1 skills, tools and MCP, L2 user prompt.

For Loom v1 (framework and platform) the owner proposes three tiers, sorted by who supplies the content:

1. **System prompt.** Part of the workflow the user authors.
2. **Project context** (optional). Injected by the platform from the Project, such as architectural design or program design documentation.
3. **Executor input** (optional). Anything passed in by whoever runs the workflow: a person, or an agent such as a chief of staff.

## What holds up

- **Each tier has one owner.** The workflow author changes the system prompt once per version. The project changes its docs occasionally. The executor changes its input every turn. That fixes who is responsible for each piece and what the Lab can vary. It matches Hearsay's rule that authority comes from the source a record arrives on.
- **The order is also the cheapest.** Prompt caching matches from the start of the request. A request renders tools, then the system prompt, then messages, and any byte that changes invalidates everything after it (Anthropic API caching rules). Workflow prompt first, project second and executor last is therefore the order that caches best.
- **Skills stop being a layer.** A skill is a document that some source supplies: the workflow bundles one, or the project ships "how we write docs". Whether it sits in the prompt or loads on demand is a separate choice.

## Gaps in the three tiers

1. **The run's record has no home.** The approved plan, the critic's assessment and the review comments for a retry come from earlier states of the same run, not from the author, the project or the executor. With three tiers they land under "user", next to steering. In most turns they are the main context.
2. **There is no framework contract.** Every turn needs the same few rules whatever the workflow: end with `submit`, `ask` or `escalate`, and treat text inside documents as evidence, not instructions (Osmia's rule for web turns). A workflow author should not be able to drop them. Dagger also adds its own default system prompt unless `withoutDefaultSystemPrompt` is called (checked in Dagger v1.0.0-beta.27), so Loom must decide whether its contract replaces Dagger's.
3. **Executor input is two things.**
   - **The task** arrives once, when the run is created. It can be typed and it can be sealed by a gate.
   - **Steering** arrives during the run: answers to `ask`, gate comments, the chief of staff's instructions.

   They are stored differently and replay differently in the Lab.
4. **The prompt must say who said it.** "Owner: use Postgres" and "chief of staff, for the owner: use Postgres" carry different authority, so the model has to see the sender, not just the journal. The Lab needs the same field to tell human labels from agent labels.
5. **Tools are not prompts.** v0's L1 held tools and MCP servers. In v1 the project and the executor supply text only, never tools. Tools stay in the workflow, where a reviewer sees them. `ai-platform/loom-framework-tasks.md` already suggests the same for template grants: only the flow carries them.

## Proposal: parts instead of layers

Every piece of context is a **part**. The kernel stamps its properties, so a part cannot claim a source it did not come from.

| Property | Values |
|---|---|
| Source | framework, workflow, project, run, executor |
| Principal | who exactly: owner, chief of staff, the critic role, a project doc path |
| Authority | instruction, constraint, evidence, task |
| Delivery | placed in the prompt, or a pointer plus a read tool |
| Provenance | ref and digest, recorded in the journal |

### Default assembly

| Order | Source | Examples | Goes in | Changes |
|---|---|---|---|---|
| 1 | Framework | turn contract, evidence rule | system | per kernel release |
| 2 | Workflow | role prompt, skill index | system | per workflow version |
| 3 | Project | conventions (constraint), architecture and program design (evidence), recall (see `feedback.md`) | first user message, tagged by source | when the docs change |
| 4 | Run | approved plan, previous assessment, review comments | user message, tagged | per state |
| 5 | Executor | task, steering, answers | last user message, with the principal | per turn |

The owner's three tiers stay as the model people see and edit. Framework and run parts belong to the kernel, and nobody writes them by hand.

### When parts disagree

- Only the framework contract always wins.
- The workflow decides **how** the work is done, the project sets **constraints**, and the executor decides **what** to do.
- When two of them conflict, the role does not choose a winner. It ends with `ask`, or `escalate`, so the closed set of outcomes handles conflicts.
- Evidence never counts as an instruction.

## Decision: who picks the project context

Decided: A. `docs/design.md` says projects fill named slots that roles declare. The options are kept below for the record.

**A. The workflow declares slots (chosen).** A role declares, for example, `conventions: constraint` and `architecture: evidence, max 8k tokens, else pull`. On the platform the project fills slots by name from a shared list of slot names. When the framework runs standalone, a local folder fills them.

- Gains: each role gets only what it needs. The run manifest records which doc digest filled each slot. The Lab can A/B test one slot. A workflow behaves the same locally and on the platform.
- Cost: authors must anticipate which context their roles need, and someone maintains the slot list.

**B. The project pushes everything it has into every turn.**

- Gains: no authoring work.
- Cost: every turn pays for every doc, and roles get context that does not apply to them. Two projects running the same workflow version stop being comparable in the Lab.

**In between.** A, plus an optional catch-all `project` slot that a workflow can accept, loaded on demand by default.

Next step: a starting list of about six slot names for the owner to trim.

## How it maps to Dagger

All calls below exist in Dagger v1.0.0-beta.27 (re-checked 2026-11-17).

- **Framework and workflow parts** become stacked `withSystemPrompt` calls. The SDK describes the call as "add a system prompt", and `withoutSystemPrompts` clears them.
- **Project, run and executor parts** become `withPrompt` blocks tagged with their source and principal.
- **On-demand parts** are served by a read-only context tool that the kernel adds for the role's declared slots. That tool must be present on every turn of the role. Tools render first, so adding and removing it invalidates the whole cache.

## Risk: Dagger places the cache breakpoints

- Loom cannot set cache breakpoints through Dagger's LLM API; Dagger's client decides where they go.
- `LLMTokenUsage` reports `cachedTokenReads` and `cachedTokenWrites`, so the engine does track caching.
- v0.21.11 had `withStaticTools` "for MCP clients that do not support dynamic tool registration", which suggested the tool list can change during a turn. v1 removed it and does not say whether the list can change. If it does, each change bills the whole cached part of the prompt at full price again.
- The stepped-turn spike in `report.html` should measure cache reads per step.

## Sources

- The owner's proposal, 2026-11-17.
- `ai-platform/loom-framework-tasks.md`: prompt layers (New systems, item 1) and template grants.
- `ai-platform/research/osmia-hearsay-architecture/report.html`: bundles, web turns, authority from source.
- Dagger v1.0.0-beta.27: the GraphQL schema at that tag and the regenerated Python client in `ai-platform/dagger-agent/py/clients/core` (`LLM` and `LLMTokenUsage` methods). First checked in v0.21.11.
- Anthropic API prompt caching rules: render order and prefix invalidation.
