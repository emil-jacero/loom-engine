# Loom data design

Status: proposed, 2026-11-18. Decisions 1 to 4 at the end are still open. This file extends "Hearsay and artifacts" in `design.md`. Evidence: `ai-platform/research/data-collection-and-recall/report.md`.

## What Loom keeps

Besides its own run records, Loom keeps two kinds of knowledge:

1. **Design:** architecture and program design. It changes rarely and grows over time.
2. **Reference:** what models do not know: research and software documentation.

## The rule

- The **type** of data picks the store.
- Its **freshness** picks the key and when it is refreshed.
- A role's **memory** decides what is loaded into a turn. Everything else is fetched by a tool, by reference.

## Freshness classes

| Class | Changes | Key | Fresh means | Examples |
|---|---|---|---|---|
| Fixed | never | digest | always | journal, raw research notes, feedback as given |
| Versioned | per commit or release | commit or version | matches the version the run uses | architecture, program design, code, software docs |
| Dated | true as of a day, then decays | as-of date and review-by date | younger than its review-by date | research findings, "who owns X" |
| Live | all the time | none, fetch it | fetched now | CVE feeds, service health, permissions |

Design and software docs are versioned: a software doc is fresh when it matches the library version in use, not when it is recent. Research is dated. One freshness dial for all three would fit none of them.

## Where each type lives

| Type | Store | Indexed | Shown to a model |
|---|---|---|---|
| Run output: journal, artifacts, raw research notes, fetched pages | Journal, artifact store | No | Only by pointer from a citation, or in playback |
| Testimony: feedback, gate verdicts, comments, meetings, chat | Feedback store, Hearsay raw events | Hearsay distils it when it is written | Recall set, decision bundles |
| Design: architecture, program design, decisions | git is the source of truth. Hearsay indexes decisions with `file@commit#section` pointers | Hearsay decisions, structured | Memory: selected sections, current decisions only |
| Reference: research reports, software docs | Library: a catalogue and full-text index over the artifact store | Final reports and doc snapshots only | On demand by tool, with its as-of date or version |
| Derivations: code graph, embeddings, indexes | Cache keyed to a commit | Rebuildable | Fetched at read time |
| Live: feeds, status | Sources (milestone 11) | No | In a view, or fetched at read time |

## Rules

1. **Raw is kept, not indexed.** Raw research notes, fetched pages and workspace directories stay in the artifact store. They are reachable only through a citation in the report that used them.
2. **Distil testimony, select design.** A small model distils testimony when it is written. Design docs are not summarised: a memory takes whole sections by heading, because summaries drop decisions.
3. **Supersede, never edit.** A decision has a status (proposed, accepted, superseded) and a superseded-by link. Memory and decision bundles show only current decisions.
4. **Every item served carries its key.** A design section carries its commit, a software doc its version, a research report its as-of date and the versions it is about. A report past its review-by date is served marked stale, not hidden.
5. **Live data is never stored as truth.** It is fetched at read time, or through a Source with a time to live.

## Design: gathered from testimony, kept in git

The loop that gathers and distils design ends in git, not in a database.

1. Hearsay collects testimony (meetings, Slack, gate verdicts) and distils the decisions in it, each with a pointer to where it came from.
2. When new decisions touch a design doc, a workflow proposes the change as a pull request. This has the same shape as the software factory.
3. A person approves it at a gate. Git history is the version record.
4. A memory reads the doc at the commit the run uses, and the run manifest records that commit.

## Reference: the Library

- **A catalogue, not a new content store.** Each entry is an artifact digest with its kind, project, source, version or as-of date, and review-by date. The content stays in the artifact store.
- **Full-text search first.** The Library indexes final reports and doc snapshots with full-text search (BM25). Embeddings come only after a measurement shows that full text misses.
- **Research reports** enter when a research run finishes. Their raw notes never enter.
- **Software docs** enter when an agent fetches them. The tool reads the version from the project's lockfile, fetches the docs for that version, and caches them by package and version. Nothing is crawled. An MCP docs server can be the fetcher.
- **Library entries are project data**, shared with another project only through a grant, like everything else.

## What a turn sees

- **Loaded:** the role's memory (charter, architecture, recall). Small and current, each with its source and version, recorded in the run manifest.
- **On demand:** tools for Library search, Hearsay lookup, artifact fetch by digest, and code search in the repo.
- **Never by default:** raw notes, the journal and chatter.

## Roadmap placement (proposed)

- **MVP:** nothing new. Reports and raw sources are already stored by digest, and the journal records when each report was made.
- **Milestone 6:** the architecture memory, filled from git by section, and the version-pinned docs tool. The software factory needs both.
- **Milestone 12:** the Library, alongside Hearsay.

## Decisions

Open until the owner answers. Each lists the recommendation first.

1. **Source of truth for design:** git (recommended), or Loom and Hearsay.
2. **Library:** a separate index over the artifact store (recommended), or documents inside Hearsay. The freshness rules differ (as-of date and version, against supersession), and Hearsay's distiller skips descriptive material anyway.
3. **Software docs:** fetched for the lockfile version and cached (recommended), or whole doc sites ingested.
4. **Milestones:** as in "Roadmap placement" (recommended), or the Library after v1.

## Open questions

1. **How long is raw chat and meeting content kept?** GDPR requires a time limit for personal data. Decisions and curated records can be kept indefinitely.
2. **When are access lists checked again?** Hearsay records them at write time, and no vendor guarantees how fast a permission change reaches an index. Proposed: record when each list was captured, and check it again past an age limit.
3. **Structured lookup or full-text search for decisions?** No evidence compares them. Measure in a pilot.
