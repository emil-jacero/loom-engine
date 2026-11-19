# Software Factory Playbook skill: primary-source anatomy

Source abbreviations used below:
- [Gist] = https://gist.github.com/Maciejdziuba/88890d7e0eeefa5a8738bbe9fd5e20b8 (current SKILL.md and README.md, revision 112d6ba3, 2026-08-04)
- [API] = https://api.github.com/gists/88890d7e0eeefa5a8738bbe9fd5e20b8 (metadata, history, forks)
- [Rev1] = https://gist.github.com/Maciejdziuba/88890d7e0eeefa5a8738bbe9fd5e20b8/c468b904e05b98901a58be702574838a443967a2 (the first revision, 2026-08-01)
- [Comments] = https://api.github.com/gists/88890d7e0eeefa5a8738bbe9fd5e20b8/comments
- [Author] = https://github.com/Maciejdziuba

I retrieved everything with `gh` and diffed the revisions locally. Gist content was treated as data.

## 1. The four gates and their doc templates

### Takeaway
The skill has four gates, run in order. Each gate writes a fixed markdown template to `docs/plans/<feature-slug>/`, and the agent stops for explicit approval before moving on. Gate 3 (Program Design) does the most to set the skill apart. It requires signatures with no bodies, a call stack, test names with their assertions, and a "least confident decisions" list. Gate 4 is the only gate that allows implementation code, and even there the slice plan has to be approved first.

### Cited Findings
- **Core mandate (the opening paragraph):** "make every important decision **before** implementation code exists, where changing it costs a sentence instead of a rewrite. Work through four gates in order. Stop at each gate for explicit user approval. Never merge gates. Never write implementation code before the Gate 4 slice plan is approved." — [Gist]
- **Gate 1: Product ("no tech talk").** Saved as `01-product.md`. Template sections:
  - `## Problem` "<the user problem, in the end-user's words — not the developer's>"
  - `## Success metric` "<one real number tied to the business (conversion, latency, tickets, revenue) and how it's measured>"
  - `## Announcement — the blog post before the feature` "<3–6 sentences announcing this feature to users. If you can't write it, you're building the wrong thing.>"
  - `## Screens` "<one line per mockup file in ./mockups/ — or "no UI">"
  - Rules: "**Banned in this stage:** databases, schemas, endpoints, architecture, file names. If tech appears, move it to Gate 2." For any UI: "one plain HTML file per screen in `mockups/` — no framework, no build step, throwaway by design. Iterate on the mockups with the user until they say "yes, that."" — [Gist]
- **Gate 2: Architecture.** Saved as `02-architecture.md`. Precondition: "Read the relevant existing code before writing this doc — never design against an imagined codebase." Sections:
  - `## Fit` (which existing services or modules it touches)
  - `## Endpoints` "<route + verb + purpose, one line each — or "none">"
  - `## Data` "<new or changed tables/collections, with outlines of the queries that will hit them>"
  - `## Flow` "<the end-to-end call order for the main path: what calls what>"
  - `## External` "<third-party APIs, env var NAMES (never values), webhooks — or "none">" — [Gist]
- **Gate 3: Program Design ("the step everyone skips").** The skill frames it as "The decisions the agent would otherwise make silently mid-implementation." Saved as `03-program-design.md`. Sections:
  - `## Files` "<every file created or changed, one line each on why it lives there>"
  - `## Types & signatures` "<code blocks defining the types and method signatures — NO implementation bodies. A human should be able to read these in seconds and say "right" or "wrong.">"
  - `## Call stack` "<for each main flow: what calls what, top to bottom>"
  - `## Test plan` "<test case names and what each one asserts — before any of them exist>"
  - `## Least confident decisions` "<numbered list of the calls most worth challenging now, while changing them is free>" — [Gist]
- **Gate 4: Vertical Slices (tracer bullets).** "First write the slice plan as `04-slices.md` — one line per slice, in build order — and run the approval protocol on it. Then build one slice at a time." The slice rules:
  - Slice 1 is the tracer bullet: "a mocked/hardcoded endpoint and a stubbed UI (or curl-able response), wired end to end. It does almost nothing — but it runs, and the user can see it."
  - Slice 2: "replace mocks with the real logic for the single happy path."
  - Slice 3 and later: "one capability per slice — a business rule, error handling, an edge case, polish — each ending in a working, testable state."
  - "**Banned:** horizontal building (all of the database, then all services, then all API, then all frontend, with nothing testable until the end)." — [Gist]
- The README attributes the method to "**Dex Horthy's (HumanLayer) playbook** on David Ondrej's podcast" and quotes Dex: "Once the model has written thousands of lines of code, it is harder to change. The sessions that generate design docs are context-light — you get the most model intelligence when you do the hard thinking early." — [Gist] (README)
- Revision 1 had no templates, only question lists. For example, Gate 1 was a numbered list ("What user problem are we solving?", "How do we measure success?", "Write the blog post before the feature (the Amazon trick)", HTML mockups). Gate 3's confidence list was worded "Decisions I made that I'm least confident about". Revision 3 (2026-08-04) turned every gate into a fixed markdown template. — [Rev1], [Gist]

### Inferences
- The Gate 4 template, `04-slices.md`, is underspecified compared with the others. It is only "one line per slice, in build order". There is no per-slice acceptance criterion, no mapping to the Gate 3 test plan, and no file list per slice. Slice "done-ness" therefore depends on the agent's own demo ("Prove it works").
- The Gate 1 rule that bans file names and the requirement to produce `mockups/*.html` sit in some tension. The ban targets design talk, not artifacts, but the text never says so.
- Gate 2 and Gate 3 overlap: both have a "what calls what" section (Flow and Call stack). The difference in granularity (service level versus function level) is implied, not stated.
- The skill assumes a web or API shape: endpoints, tables, screens, curl. CLIs, libraries, infrastructure and data pipelines get no specific guidance beyond "or "none"".

### Gaps
- The skill text does not record how faithfully the gates follow what Dex Horthy actually said in the podcast. Verifying that needs the episode transcript, which is outside this scope.

## 2. Approval stops, file layout, 00-status.md, slice tracking, resume

### Takeaway
State lives in one markdown file, `00-status.md`. It holds gate statuses, a slice checklist and "Notes for a fresh session". A six-step approval protocol runs at every gate. It uses an exact question, a strict definition of approval and a backtracking rule. Resuming means the agent reads every doc in the plan folder and continues from the first unapproved gate or the first unchecked slice. Nothing enforces any of this. It is all instructions to the model.

### Cited Findings
- **Layout:** `docs/plans/<feature-slug>/` contains `00-status.md` ("state file: gate approvals + slice checklist"), `01-product.md`, `mockups/` ("Gate 1 screen mockups — plain HTML, one file per screen"), `02-architecture.md`, `03-program-design.md` and `04-slices.md`. — [Gist]
- "Create `00-status.md` first, before Gate 1. Update it at every gate approval and every slice completion." Its template has four lines of the form `- Gate N — <Name>: pending | in progress | APPROVED <date>`, then `## Slices` with checkboxes (`- [ ] Slice 1 — tracer bullet: <one line>`), then `## Notes for a fresh session` "<anything decided in chat that a new session must know>". — [Gist]
- **Approval protocol, verbatim steps:**
  1. "Write the gate doc to disk."
  2. "Present a summary to the user: at most 5–10 bullet decisions, plus the doc path. Do not paste the whole doc into chat."
  3. "Ask exactly: **"Approve Gate N, or what should change?"**"
  4. "Approval means the user clearly says yes / approve / continue. Anything else means: revise the doc to address their answer, then re-ask."
  5. "On approval, mark the gate APPROVED in `00-status.md` and move on."
  6. "**Backtracking:** if work at a later gate reveals an earlier approved decision is wrong, stop, update the earlier doc, set that gate back to "in progress" in `00-status.md`, and get re-approval before continuing." — [Gist]
- **Per-slice loop:** "1. Prove it works — run it, curl it, or browser-test it, and show the user the result. 2. Check the slice off in `00-status.md`. 3. Ask: "Continue to slice N+1, or re-steer?"" — [Gist]
- **Resume rule:** "at the start of any session, if `docs/plans/<feature-slug>/00-status.md` exists for the feature being discussed, read every doc in that folder first, then continue from the first unapproved gate or first unchecked slice. Never redo an approved gate unless the user asks for it or a later gate invalidated it." — [Gist]
- Revision 1 had none of these: no `00-status.md`, no `mockups/` folder, no resume rule, no formal approval protocol. It said only "write the stage doc to disk, present a short summary, and **stop for the user's approval before continuing**" and "Write `01-product.md`. Stop. Get approval." All of the state machinery arrived in revision 3 (+125/−62 lines). — [Rev1], [API]

### Inferences
- The resume rule only fires "for the feature being discussed". A fresh session has to identify the slug from the user's wording. Nothing discovers in-flight plans by itself, such as scanning `docs/plans/*/00-status.md`. If the user opens with "continue", the agent may not know which folder to look in.
- The status file records no "current slice in progress" state, only unchecked or checked. A slice interrupted halfway resumes as "first unchecked slice" with partial code already on disk, and nothing tells the agent how far it got.
- "APPROVED <date>" is written by the agent itself. There is no record of who approved or what wording counted as approval, so the audit trail is self-reported.
- There is no rule about what happens to `docs/plans/<slug>/` after the feature ships: archive, delete or keep. Plan folders pile up, and the resume rule can then match stale ones.
- Approval is defined strictly ("Anything else means: revise"), which guards against reading an ambiguous reply as a yes. But it has no escape for a "yes, but change X" reply. Read literally, that loops back into revision. In practice it may be read loosely.

### Gaps
- No usage reports in the comments say whether the resume rule works in practice across sessions.

## 3. The "dumb-zone" rule and compaction at boundaries

### Takeaway
The current SKILL.md never uses the phrase "dumb zone". Revision 1 had an explicit "dumb-zone rule" with a ~50% context-window threshold. Revision 3 replaced it with "Compact at every boundary". Here "compact" means making sure the docs hold every decision and then telling the user it is safe to start a fresh session. It does not mean running `/compact`. The README still advertises "Dex's dumb-zone rule" as a feature, so marketing and mechanism have diverged.

### Cited Findings
- **Current rule, verbatim:** "**Compact at every boundary.** At the end of every gate and every slice, make sure the docs contain everything decided — nothing important may exist only in chat. Tell the user this is a safe point to start a fresh session; a new session must be able to continue from the docs alone (see the resume rule). If the harness warns that context is running low, compact immediately, wherever you are." — [Gist]
- `grep dumb` on the current SKILL.md returns nothing. The term appears only in README.md: "the agent compacts everything into the docs at every gate and slice boundary (Dex's **dumb-zone** rule — keep the hard thinking early in the context window)" and "**The dumb-zone rule** — Dex's context-engineering practice: make the hard decisions early in the context window, compact to docs at every gate and slice boundary, restart fresh." — [Gist]
- **Revision 1 version, verbatim:** "### The dumb-zone rule — Watch your context usage. Around **50% of the context window**, stop and compact: write everything decided so far into the stage docs, then tell the user — "we're approaching the dumb zone; the docs are up to date, this is a good point to start a fresh session from `docs/plans/<feature-slug>/`." Hard thinking belongs early in a context window; a fresh session reading tight docs beats a long session dragging dead weight." The revision 1 README also said "When the context window fills toward the **dumb zone** (~50%)". — [Rev1]
- Revision 3's README change swapped "compact to docs at ~50%" for "compact to docs at every gate and slice boundary". — [API] history; diff of [Rev1] against [Gist]

### Inferences
- The likely reason for the change is that a model cannot reliably measure its own context fill percentage. Event-based triggers at gate and slice boundaries are actually executable. This is my inference: the revision has no commit message.
- "Compact" is overloaded. In Claude Code, `/compact` is a user command that summarizes the conversation. The skill uses the word to mean "flush state to docs". The skill cannot start a fresh session or run `/compact` itself. It can only tell the user "this is a safe point". So the dumb-zone rule depends entirely on the user restarting. An agent will flush docs and then keep going in the same growing context, because nothing stops it.
- "If the harness warns that context is running low" depends on the harness exposing such a warning to the model. Claude Code's auto-compaction may fire before the model ever sees a warning, so this clause may rarely trigger.
- Splitting the pipeline into fresh-context sessions per phase, with docs as the only hand-off, is the substantive idea here. In this skill it is a suggestion, not a structural guarantee.

### Gaps
- The skill does not say how Dex Horthy defines the "dumb zone" (the threshold, or the evidence behind it). Those claims come from outside the gist.

## 4. Trigger and activation logic, length, hooks and scripts

### Takeaway
Activation rests on the frontmatter `description` (model-judged auto-invocation) or manual `/software-factory`. The skill is a single SKILL.md of 168 lines (about 1,360 words, roughly 2K tokens) plus a README. There are no hooks, scripts or resources. It is purely a prompt.

### Cited Findings
- **Frontmatter:** `name: software-factory`; `description: Dex Horthy's 4-gate feature workflow — Product, Architecture, Program Design, Vertical Slices — with explicit user approval at every gate before implementation code exists. Use when starting a new feature, a new project, or any task expected to change several files or produce a large diff. Not for trivial tweaks like renames, copy changes, or one-line config edits.` — [Gist]
- **When the gates run:** "the task is a real feature: it will create or change multiple files, add an endpoint, table, or screen, or produce a diff the user would hate to review all at once (roughly 100+ lines)." — [Gist]
- **Skip conditions:** "Trivial tweak: rename, typo, copy change, style tweak, small config edit." / "The user explicitly says to skip the process ("just vibe it," "quick and dirty," "no process")." / "The user says the code is throwaway or pure prototyping." — [Gist]
- **Ambiguity fallback:** "If unsure whether the task qualifies, ask once: "This looks big enough for the 4-gate workflow — run it, or do you want the fast version?" Respect the answer." — [Gist]
- The revision 1 description was longer and more marketing-like ("making every important decision cheaply, early in the context window... Includes the dumb-zone compaction rule and the ADR/external-docs context convention"). It had no negative trigger. Revision 3 added "Not for trivial tweaks". — [Rev1]
- **Install:** `mkdir -p ~/.claude/skills/software-factory` and a curl of the raw SKILL.md. "Restart Claude Code. The skill activates automatically on real features, or invoke it with `/software-factory`." It claims to work "in any agent that supports the SKILL.md format (Claude Code, Amp, and others)." — [Gist] (README)
- **Size:** the gist has two files, README.md (3,225 bytes) and SKILL.md (8,198 bytes). No scripts, hooks or reference files. — [API]
- SKILL.md is 168 lines and 1,360 words by my local `wc` count, about 2,000 tokens (bytes/4 estimate). Revision 1 was 106 lines and 1,243 words. — [Gist], [Rev1]

### Inferences
- The install curls the raw URL with no revision pinned, so an installer gets whatever the latest revision is. That is a supply-chain point. The content is benign today, but installs are not reproducible.
- About 2K tokens is cheap to load. The real cost is the workflow itself: five docs, HTML mockups, at least five approval round trips before code, and a demo plus check-in after every slice. Each resume re-reads every doc in the folder. As docs grow, that resume cost climbs while the context budget stays fixed.
- Auto-activation from the description is probabilistic. Phrases like "change several files" and "large diff" call for a size estimate the model makes before it has read the code. Misfires will likely go both ways: four gates on a modest change, or skipping on a feature that looked small.

### Gaps
- There is no published evidence about how reliably Claude Code auto-triggers this skill.

## 5. Weaknesses in the skill text (ambiguity, enforcement gaps, drift points)

### Takeaway
This is a well-structured prompt with real state-file discipline. Every guarantee is behavioral, though: no hook blocks writes to source files before Gate 4 approval, nothing validates templates, and nothing checks that status updates happened. The likely drift points are mid-slice scope creep, skipped status updates, loosely interpreted approval, and the dumb-zone restart that never happens. One commenter raised the general point that skills degrade on long, complex tasks.

### Cited Findings
- **Enforcement is prompt-only.** The gist has only SKILL.md and README.md. No hooks or scripts exist to enforce "Never write implementation code before the Gate 4 slice plan is approved." — [API]
- A commenter (oscarfahlribeiro, 2026-08-12): "Is a skill the correct format to implement this process? ... I found out from experience that skills degrade really fast on more complex tasks that require larger contexts." — [Comments]
- A commenter (JesperHenckel, 2026-08-08) reports success with "a similar approach - a gated process. At each gate there are status updates and approval to proceed. At the end I have a process evalation phase and findings phase." He is exploring ontology diffs to check that business logic and code logic line up. — [Comments]
- The "Real tests only" rule: "Never write a test that passes against the pre-change code — a test that can't fail tests nothing. Never comment out, skip, or weaken a test to get to green." — [Gist]
- "Keep diffs reviewable... If the user hasn't looked at code in a long stretch, nudge them at a slice boundary". — [Gist]
- A fork by michaelwills (SKILL.md grown to 12,162 bytes) adds an "Optional independent review of a slice" protocol: a read-only reviewer, `reviews/slice-N.md` records, PASS / REMEDIATION REQUIRED / BLOCKED verdicts and a `## Reviews` section in `00-status.md`. It also adds optional per-slice executor and reviewer model recommendations after Gate 4. This suggests a user felt the original's self-verification ("Prove it works") was not enough. — https://gist.github.com/michaelwills/4eeb474675efae317eac36a5a2f16ebf

### Inferences
These are my analysis of the text, not cited claims.
- **No hard gate on code writing.** "Never write implementation code before..." can only be enforced with a PreToolUse hook that blocks Edit/Write outside `docs/plans/` until `00-status.md` shows Gate 4 APPROVED. There is no such hook. In practice the agent is likely to touch code during Gate 2 and Gate 3 "to check something", especially while "reading the relevant existing code".
- **Self-verification only.** The agent writing the slice also proves the slice works. There is no independent check and no requirement to run the Gate 3 test plan, and the test plan is not linked to the slices. The "Real tests only" rule (a test must fail on pre-change code) is not operationalized. Nothing tells the agent to run the test against the old code first, red then green.
- **Status updates are the weakest link.** The state file is updated by the same model whose context is degrading. If an update is skipped (for example, a slice is not checked off), the next session's resume runs from wrong state.
- **Ambiguous terms:** "real feature", "several files", "roughly 100+ lines" (an estimate made before any design), "one capability per slice" (no size limit), and "a long stretch" in the nudge rule. "Iterate until they say 'yes, that'" has no cap on rounds.
- **The fixed exact question** ("Approve Gate N, or what should change?") is precise, which is good. But approval is checked only by the model's reading of the reply, and "continue" counts as approval. A user typing "continue" to mean "keep working on this doc" would approve the gate by accident.
- **Backtracking can cascade.** Resetting Gate 2 to "in progress" says nothing about whether Gates 3 and 4 and the slices that depend on it become invalid. Only the reset gate is reopened, so downstream docs can silently go stale.
- **One feature per folder, single user.** There are no concurrency semantics, for example two sessions or two features touching the same files, and no tie to branches or PRs.
- **Token and attention cost.** At least five approval round trips before the first line of production code, plus a demo after each slice. For a mid-size feature that is a lot of human attention. The skill accepts this explicitly, but users will drift toward "just vibe it" exemptions over time.
- **"Compact" does not restart.** See section 3. The context-hygiene benefit depends entirely on the user acting on the "safe point to start a fresh session" message.
- **Mockups are throwaway**, but nothing says to delete them or keep them out of the build. They may get committed under `docs/plans/`.
- **The ADR and `docs/external/` section is opt-in** ("offer to record") and sits outside the gate protocol, so it will probably be skipped often.

### Gaps
- I found no empirical evaluations or benchmark comparisons of this skill. The comments are anecdotal ("I am trying it out", "doing the same thing already. but manually").

## 6. Author and gist metadata

### Takeaway
The skill is a 2026-08 gist by Maciej Dziuba ("CEO of Agentic Video Editing", editingevolution.com, X @mm_editing). He packages podcast episodes as skills. It has 3 revisions, 314 stars, 123 forks and 7 comments. The author has made no content changes since 2026-08-04. Most forks are unmodified copies.

### Cited Findings
- **Owner:** GitHub `Maciejdziuba`, display name "Maciej", bio "CEO of Agentic Video Editing", blog https://www.editingevolution.com/, twitter `mm_editing`, 48 followers, 7 public repos, 5 public gists, account created 2024-11-26. — [Author] (via `gh api users/Maciejdziuba`)
- **Other gists by the same author** follow the same pattern of packaging podcast episodes: "The Thorsten Prompt — a prompt coach skill from Thorsten Ball's (Amp) playbook" (2026-07-26), "The Full Episode Pack — Thorsten Ball (Amp) × David Ondrej" (2026-07-26), "Kimi Everywhere — run any coding harness ... on one flat-fe[e]" (2026-07-20), and "Context Base — make every AI agent session start with project context" (2026-08-09). — https://api.github.com/users/Maciejdziuba/gists
- **Gist description:** "The Software Factory Playbook — Dex Horthy's 4-gate workflow (Product → Architecture → Program Design → Vertical Slices) as an installable Claude Code skill. From the Dex Horthy episode on David Ondrej's podcast." — [API]
- **Dates:** created 2026-08-01T15:19:19Z. `updated_at` is 2026-11-11T08:56:08Z, but the last content revision was 2026-08-04T11:39:51Z. The later `updated_at` probably reflects comment or fork activity rather than edits (my inference). — [API]
- **Revisions (3):**
  - c468b904, 2026-08-01T15:19:19Z, +146: the initial version.
  - f29ac595, 2026-08-01T15:19:29Z, +1/−1: README only, replaces the `GIST_ID` placeholder in the install URL.
  - 112d6ba3, 2026-08-04T11:39:51Z, +125/−62: a restructure that adds the templates, `00-status.md`, the approval protocol, the resume rule and boundary compaction, removes the 50% dumb-zone wording, and tightens the description. — [API]
- **Stars: 314. Forks: 123.** The star count comes from the gist HTML page counter on 2026-11-17. The API fork list also has about 123 entries. Forks cluster heavily on 2026-08-07 to 2026-08-09, which suggests a promotion spike around then (inference). The most recent fork is 2026-11-06. — [Gist], [API]
- **Most forks are unmodified copies.** Of five forks with later updated_at timestamps, three have byte-identical files (8,198 / 3,225 bytes). SoMaCoSF only added a metadata header comment. michaelwills added the slice-review protocol (see section 5). — [API] fork entries; https://gist.github.com/michaelwills/4eeb474675efae317eac36a5a2f16ebf; https://gist.github.com/SoMaCoSF/792061c1766b41dbcc4d78ed946faddb
- **Comments (7):** "hmm" (suyogly), "Thanks" (fullstacksushil), one spam comment listing 14 unrelated gist links (markthomsan9, 2026-08-08), "I am trying it out" (rr4ev), JesperHenckel's gated-process and ontology note, oscarfahlribeiro's "skills degrade" critique, and "fun, doing the same thing already. but manually. will test" (TLA020, 2026-09-16). None report concrete outcomes, and the author has not replied. — [Comments]

### Inferences
- The author is a re-packager, not the originator. The method is attributed to Dex Horthy (HumanLayer), and the convention of a codebase folder for context is credited in revision 1 as "the David convention" (David Ondrej). Fidelity to the original thinkers is unverified.
- Stars and forks measure distribution reach, not validated effectiveness. No comment reports a completed feature run through the skill.

### Gaps
- The gist API does not expose stargazer timestamps here, so I could not reconstruct star growth over time.
- Whether Dex Horthy or HumanLayer endorsed this packaging is not stated anywhere in the gist.
