# Organisational Knowledge Capture: Decisions, Meetings, Chat, Documents

Scope: practices and products for collecting team knowledge, tiering it (raw / distilled / discarded), and keeping provenance and access control. Current date context: November 2026. Sources are mostly vendor docs or practitioner blogs; where a source is old or vendor-authored, this is stated. No independent accuracy benchmark for meeting-note tools was found.

## 1. Decision records (ADRs) and decision logs

### Takeaway
ADRs are a low-tech, well-established pattern (since 2011) for keeping a decision record next to the code, with the rule that old decisions are superseded rather than edited. The durable value is in the Context and Consequences sections, not the Decision line. Automated tools can draft these, but no source found shows AI-extracted decision records are reliable without review.

### Cited Findings
- Nygard's original ADR format (2011, old but the primary source): five parts, Title, Status (proposed / accepted / deprecated / superseded), Context ("value-neutral", describing forces), Decision (active voice, "We will..."), Consequences (must list negative and neutral outcomes, not only positive ones) — [Nygard, "Documenting Architecture Decisions"](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions)
- Nygard stores ADRs in the project repository (example path `doc/arch/adr-NNN.md`), numbers are never reused, and a reversed decision stays in the record marked superseded and pointing to its replacement — [Nygard](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions)
- Red Hat: storage location matters more than the concrete format; ADRs should not be a substitute for a change log or good commit messages — [Red Hat](https://www.redhat.com/architect/architecture-decision-records) (search snippet only, not fetched)
- A lightweight ADR variant was listed at "adopt" in the ThoughtWorks Technology Radar (secondary source reports November 2017; not verified against the radar itself) — [Architecture Decision Records overview, search result](https://www.softwareseni.com/how-to-write-and-implement-architecture-decision-records) (secondary)
- MADR is a common extended template that adds considered options and trade-offs (secondary source; search snippet only)
- Practitioner consensus in search results: ADRs are for significant decisions, not every change — [Red Hat](https://www.redhat.com/architect/architecture-decision-records) (search snippet)

### Inferences
- The decision-log failure mode is not the format but the lifecycle: records without a status field and without a superseded link become misleading, because readers cannot tell whether a decision is still in force. This is the decision-layer equivalent of stale knowledge.
- Storing ADRs in the repo ties them to the code's version history, which gives provenance for free (who, when, which commit) but limits them to decisions that touch code. Cross-functional decisions (pricing, hiring, process) usually have no equivalent home.
- Tiering implication: an ADR is a "gold"-tier artifact in the sense of being distilled and curated, while the meeting or thread where it was argued is raw. The ADR should link back to the raw source; the raw source should not be deleted when the ADR is accepted.

### Gaps
- No current (2025–2026) empirical study found on how often ADRs are actually kept current in practice. Evidence is practitioner opinion.
- Did not verify the ThoughtWorks radar entry directly.
- Did not find data on ADR adoption rates or on whether AI-drafted ADRs get reviewed.

## 2. AI meeting-note tools (Otter, Fireflies, Granola, Fathom, Zoom AI Companion)

### Takeaway
These tools produce transcripts plus summaries plus action items. Vendor and review claims about accuracy are unreliable; the search found no independent benchmark with a published methodology. Upstream errors (transcription, speaker attribution) propagate into summaries, so action-item owners and deadlines are the riskiest fields. Treat their output as a draft requiring review, with the transcript kept as the provenance layer.

### Cited Findings
- Meeting summarisation is harder than general summarisation: a 2025 preprint (Kirstein et al., "FRAME" pipeline) reportedly found GPT-4o still errs on meeting-specific summarisation benchmarks. Reported via a secondary blog; not verified against the paper — [Suprmind/meeting-summary search result](https://suprmind.ai/hub?p=2050) (secondary; the preprint itself was not fetched)
- A widely repeated claim that "97% of summaries are missing information" is attributed to a study the source could not locate; treat as unverified — [memx.app](https://memx.app/blog/why-ai-meeting-notes-get-details-wrong/) (search snippet, unverified)
- Upstream errors (crosstalk, accents, speaker labelling) cause the largest error risk, especially for "who said what" — [memx.app](https://memx.app/blog/why-ai-meeting-notes-get-details-wrong/) (search snippet)
- Suggested evaluation method used by vendors: measure action-item precision (flagged items that are real commitments) and recall (real commitments captured), plus owner and deadline accuracy, against a pilot with human ground truth — [Circleback](https://circleback.ai/blog/how-ai-meeting-notes-work) (vendor; search snippet)
- Vendor-published multi-model accuracy claims (70–80% single-model, >90% multi-model) cite no study — [Suprmind](https://suprmind.ai/hub?p=2050) (unsupported marketing; do not use)
- Fathom is reported to have the highest action-item recall (94%) and fewest invented items in one 10-meeting blog test; methodology not verifiable — [DEV community comparison](https://dev.to/pickuma/ai-meeting-notes-accuracy-granola-vs-fireflies-vs-otter-benchmarked-2026-2e9d) (self-published, unverified)
- Reviewers disagree on transcript accuracy: one review rates Otter best for pure transcription and captions; another rates Granola ahead on multi-speaker post-meeting transcripts and Fathom ahead on summary polish. One article argues transcription accuracy has largely converged across leaders — [Granola vs Otter comparison, zackproser.com](https://zackproser.com/blog/granola-vs-otter-ai-meeting-showdown) and [gilricardo.com comparison](https://www.gilricardo.com/blog/granola-vs-fireflies-fathom-otter-ai-notetaker-2026) (both self-published reviews)
- Practical difference that matters for consent and org policy: Granola captures audio without a visible bot; Otter's bot joins as a named participant; Fathom's default is a visible bot, with bot-free capture in beta on Mac — [review aggregation, search results](https://www.gilricardo.com/blog/granola-vs-fireflies-fathom-otter-ai-notetaker-2026) (reviews, not product docs)
- One review states Granola uses meeting data for AI training unless on an Enterprise tier. Not verified against Granola's privacy policy; check before relying on it — [search snippet, web3aiblog/gilricardo aggregation](https://www.gilricardo.com/blog/granola-vs-fireflies-fathom-otter-ai-notetaker-2026) (unverified)
- Consensus across reviews: Granola's summaries rated highest for polish; Otter preferred for verbatim/live captions; Fathom often recommended as best free option (reviews, low confidence)
- Vendor guidance across the category: AI action items are a strong starting point that benefits from quick human review, not a finished deliverable — [Circleback](https://circleback.ai/blog/how-ai-meeting-notes-work) and [Granola](https://www.granola.ai/blog/what-is-the-best-ai-for-summarizing-meeting-notes) (vendor blogs; the advice is reasonable but self-interested)

Not researched in depth due to budget: Zoom AI Companion and Fireflies product documentation on retention, and recording-consent law by jurisdiction. Both are relevant to the "raw vs discard" decision and should be covered separately.

### Inferences
- Accuracy numbers for these tools are not decision-grade. A team should run its own test: 5–10 real meetings, human-labelled action items, measure precision and recall per tool, and specifically check owner attribution.
- The raw transcript is the only artifact that lets a reader verify a summary claim. Discarding it after summarisation removes the ability to audit errors. Tiering suggestion: keep transcripts for a short window (to verify disputes), keep summaries and action items longer, and keep decisions (ADR-style) indefinitely.
- Bot-visible capture is an organisational-trust decision as much as a technical one.

### Gaps
- No independent, peer-reviewed accuracy benchmark for commercial meeting tools found.
- Did not verify any tool's retention defaults or training-data policy from its own documentation.
- Zoom AI Companion not searched.

## 3. Enterprise knowledge and search products (connectors, permission-aware retrieval, freshness, de-duplication)

### Takeaway
All major products claim permission mirroring from the source system; the mechanism differs. Indexed connectors snapshot ACLs at sync time, so permission changes lag. Live/federated connectors fetch permissions at query time, which is fresher but slower and depends on the source API. Notion and Glean both document a split between indexed and live paths. The lag between a source permission change and enforcement is the least-documented and most important reliability question, and no vendor found states a guaranteed SLA for it.

### Cited Findings
**Glean**
- Indexed connectors sync source access rules and attach them to indexed content; enforcement happens at serve time: "Glean checks source-derived permissions when it serves a result and shows the result only to authorized users." — [Glean key terms](https://docs.glean.com/connectors/key-terms) (fetched, current)
- Live/federated mode: "Glean calls a source API to retrieve current data and permissions, often when a user makes a request." — [Glean key terms](https://docs.glean.com/connectors/key-terms) (fetched)
- Permission update rate "vary[ies] by deployment" and "depends on the connector"; no fixed schedule given — [Glean key terms](https://docs.glean.com/connectors/key-terms) (fetched)
- Vendor claim of 275+ out-of-the-box connectors — [Glean connectors](https://docs.glean.com/connectors/) (search result; a staging page says 80+, likely outdated)
- A third-party guide (NHI Mgmt Group) claims indexed connectors store a permission snapshot so changes apply only after the next crawl. Glean's own page does not mention lag or snapshots, so this is unconfirmed and conflicts in emphasis with "serve-time enforcement" — [NHI guide, search result](https://nhimg.org/glean-security-guide) (third-party, unverified)

**Microsoft 365 Copilot / Graph connectors**
- Connectors import each item's permissions and build an ACL at import time; admins can see whether the connector "respects source system ACLs" — [Microsoft Learn, Graph connectors ACL module](https://learn.microsoft.com/en-us/training/modules/copilot-graph-connectors/7-ensure-secure-access) (search snippet; the page was not fetched)
- Grounding returns only content the current user is authorised to see, including ingested connector content — [Microsoft Learn, data privacy and security](https://learn.microsoft.com/en-us/microsoft-365-copilot/extensibility/data-privacy-security) (search snippet)
- Permissions are evaluated at ingestion; a third-party connector vendor notes dynamic macros ("NOW", "TODAY") are unsupported because of this, and ACLs go stale without resync — [Therefore connector docs](https://help.therefore.net/tfo/en-us/sd/sd_r_integrations_copilot_permissions.htm) (third-party vendor; search snippet)
- Microsoft itself warns that connectors often reach systems whose access models do not align natively with M365 permissions — [Microsoft security guidance, search snippet](https://learn.microsoft.com/en-us/microsoft-365-copilot/extensibility/data-privacy-security) (partially confirmed)

**Atlassian Rovo**
- Rovo "mirrors the permissions set in your third-party apps"; permission handling varies by connector build: Atlassian-built vs third-party — [Atlassian Rovo third-party connectors guide](https://www.atlassian.com/software/rovo/guides/admin-guide/rovo-connectors) (search snippet)
- Smart Link connectors use the individual user's permissions at query time and need no admin setup — [Atlassian Rovo connectors guide](https://www.atlassian.com/software/rovo/guides/admin-guide/rovo-connectors) (search snippet)
- Agent knowledge sources: "default" and "custom"; custom agents use only hand-picked sources. A Jira feature request notes agent knowledge sources cover far fewer connectors than Rovo Search — [Atlassian community / ROVO-846](https://jira.atlassian.com/browse/ROVO-846) (old-ish, unresolved, may be outdated)
- Atlassian publishes a page on how Teamwork Graph connector permissions are kept in sync — [Atlassian support](https://support.atlassian.com/organization-administration/docs/how-connector-permissions-are-kept-in-sync/) (URL found; contents not fetched, so the sync interval is unknown)

**Notion AI / Enterprise Search**
- Notion honours existing permissions; users cannot receive responses based on resources they cannot access. Guests are excluded from AI connector access — [Notion Enterprise Search security & privacy](https://www.notion.com/help/enterprise-search-security-and-privacy-practices) (search result; regional copies differ)
- Permissions "continuously validated" during sync; source permission changes "reflected within 1 hour (can take longer for large workspaces)" — same Notion help page (search snippet). Regional versions of the same page describe query-time filtering in addition to periodic sync; the page is internally inconsistent on whether checks happen at index time, query time, or both
- Notion's indexed corpus is not permission-aware; an optional Live Mode calls Notion via MCP at query time — [Glean connector docs for Notion, search snippet](https://docs.glean.com/connectors/native/notion/about) (cross-vendor description; treat as secondary)
- Connector list: Slack, Teams, Drive, SharePoint, OneDrive, Jira, GitHub, Linear, Gmail, Outlook, Calendar — [Notion AI connectors help, search snippet](https://www.notion.com/help/notion-ai-connectors-beta) (beta; may change)

**Slack AI**
- Slack AI "only use[s] Slack data that members have access to at the time of request" — [Slack, Security for AI features](https://slack.com/help/articles/28310650165907) (fetched, current)
- AI search never returns results regular search would not; summaries exclude content the user could not see — same page (fetched)
- Conversation summaries and search answers are "ephemeral" and "not stored on devices or servers"; recap data is stored 90 days; workflow channel summaries posted as messages or canvases follow org retention settings — same page (fetched)
- "Customer data is never used to train third-party LLMs" — same page (fetched). Note: the wording is about third-party LLMs; check whether Slack's own models are covered by the same sentence
- Coverage is limited to Slack's own content; Slack AI does not index other tools

**Dust.tt**
- Two-step model: ingest via a connection, then make data available company-wide or within a space for tighter control — [Dust docs, connections](https://docs.dust.tt/docs/user-documentation/data-sources/connections.md) (search snippet)
- Managed connections sync automatically; custom connections are built via API — same source (snippet)
- Beta Salesforce personal connection: queries run with the connected user's permissions; the user's Salesforce email must match their Dust email — [Dust Salesforce beta guide](https://docs.dust.tt/docs/beta-salesforce-personal-connection-admin-guide) (snippet)
- Admins can enable or disable data sources but cannot choose which sources a given agent uses (per search result; this is a notable constraint and should be verified against the current access-control page, which was not fetched) — [Dust access controls](https://docs.dust.tt/docs/access-controls-and-permissions) (URL only)

**Guru**
- Verification model: cards carry a verified/unverified state with an expiry (e.g., every 90 days); verifiers are notified when content goes stale; verification takes about 1–2 minutes; Knowledge Agents run daily to flag stale and duplicate content — [Guru verification](https://getguru.com/features/verification) and [Guru Knowledge Agents](https://getguru.com/blog/knowledge-agents-improve-your-info) (vendor marketing; search snippets)
- Agent decisions are logged and can be overridden by admins — same Guru source (vendor claim)
- Independent commentary (Unblocked, 2026) calls this a reference model for human-in-the-loop freshness and notes the blind spot: content that changes faster than the review cadence slips through — [Unblocked, stop agents using stale documentation](https://getunblocked.com/blog/stop-agents-using-stale-documentation/) (third-party, search snippet)

### Cross-cutting comparison
- Permission model: Glean, Notion, Microsoft, Atlassian, Slack all claim source-mirrored permissions. Differences are in when they are checked (sync vs query) and how fast changes propagate. Only Glean (fetched) and Slack (fetched) have primary-source text I verified in this session.
- De-duplication and freshness: no product page found documents cross-source de-duplication in enough detail to cite. Guru is the only product with an explicit stale-content workflow. Freshness for the others is "sync frequency," which varies per connector.
- Retention of AI outputs: Slack documents ephemeral vs stored outputs clearly. Most other products' retention of generated answers was not checked.

### Inferences
- Permission leaks in these systems are most likely at the boundary: a user removed from a source but still able to see indexed content until the next sync, or group membership flattening (external groups, guests). Vendor documentation of sync lag is the thing to test in a pilot.
- A permission-aware design for an internal platform should record, per indexed item, the source ACL snapshot and its timestamp, so that retrieval can refuse or re-check when the snapshot is older than a threshold. This is an inference from the lag findings above, not something any vendor documents.
- Connector-level inconsistency (Atlassian's note that third-party connectors vary) suggests permission handling should be tested per connector, not assumed platform-wide.

### Gaps
- No vendor found states a guaranteed maximum permission-propagation lag, except Notion's "within 1 hour (can be longer)" language.
- Did not fetch Microsoft Learn ACL page, Atlassian permission-sync page, or Dust access-control page; their contents are from search snippets only.
- Copilot connector staleness on ACLs is supported by a third-party vendor statement, not a Microsoft-stated SLA.
- Glean's "snapshot lag" claim (from third party) is unconfirmed by Glean's own docs.
- Did not look at Confluence, Google Drive, or SharePoint-native permission inheritance in detail.

## 4. Tiering and retention: raw vs summary vs index (medallion applied to knowledge)

### Takeaway
The bronze/silver/gold medallion pattern (Databricks-popularised, a logical design rather than a product) maps reasonably onto knowledge: raw source as received (bronze), cleaned/deduplicated/permission-tagged (silver), curated and business-ready (gold). Its value for knowledge is the rule that each higher tier is derivable from the one below, which allows replay when a summary is wrong. Its limitation is that knowledge is not tabular and "quality" is judged by people, not by schema validation. No source found applies it to organisational knowledge directly; the mapping below is an inference.

### Cited Findings
- Medallion tiers: bronze holds data as the source sent it (supports replay); silver adds validation, standardisation and deduplication; gold serves consumption with modelling and aggregation — [Databricks medallion docs](https://docs.databricks.com/aws/lakehouse/medallion) (search snippet; official; not fetched)
- Databricks describes the pattern as a recommended best practice, not a requirement — [Databricks](https://docs.databricks.com/aws/lakehouse/medallion) (search snippet)
- Audiences: engineers work in bronze/silver, analysts in silver, business users and applications in gold — [DataCamp, what is medallion architecture](https://www.datacamp.com/blog/what-is-medallion-architecture) (search snippet)
- Some sources add optional pre-bronze and platinum layers; some treat tiers as loose conventions — [blog overviews, search results](https://www.endjin.com/blog/what-is-the-medallion-architecture) (secondary)
- GDPR Art. 5(1)(c) data minimisation: data must be "adequate, relevant and limited to what is necessary"; Art. 5(1)(e) storage limitation: kept "no longer than is necessary" for the processing purpose — [GDPR Art. 5](https://gdpr-info.eu/art-5-gdpr/) (fetched; current law text, not dated)
- Slack's model is effectively tiered: ephemeral answers (not stored), recaps (90 days), posted summaries (org retention) — [Slack AI security](https://slack.com/help/articles/28310650165907) (fetched)

### Inferences (proposed tier mapping for knowledge)
- **Raw (bronze)**: transcripts, chat threads, document revisions, as received, with source ID, timestamp, speaker, and the ACL snapshot. Retention: time-boxed by purpose and legal need; this is where GDPR storage limitation bites hardest for personal data in chat and meeting audio. Kept so summaries can be audited and replayed.
- **Distilled (silver)**: per-meeting summaries, extracted claims, action items, deduplicated document chunks, each with a pointer to its raw span. Retention: longer, but every item must carry provenance.
- **Curated (gold)**: decision records (ADR-style), verified runbooks, policy pages. Each has an owner, a review date, and a status (current / superseded). Retention: indefinite while in force; superseded items kept as history.
- **Index layer**: embeddings and search indexes are derived, not sources of truth. They should be rebuildable from silver/gold and should carry the source ACL, because an index that outlives its source permissions is a leak path.
- **Discard**: ephemeral chat chatter, duplicate copies, drafts superseded with no decision attached. Pruning criteria can use last-view date rather than last-edit date (see section 5), which is a practitioner suggestion rather than a standard.

### Gaps
- No source found applying medallion tiers to organisational knowledge or to AI meeting notes specifically.
- No authoritative guidance found on specific retention periods for meeting transcripts or chat; these are policy and legal decisions per jurisdiction.
- Did not verify the Databricks page directly.

## 5. Known failures: staleness, wrong summaries, permission leaks, noise, "nobody reads the raw data"

### Takeaway
The failure modes are well-documented in practitioner writing but rarely measured. The sharpest claim in the sources is that stale documentation can be worse than none, because it misdirects rather than prompting a question. The "nobody reads raw data" objection is real for wikis (last-view data shows most pages are never read), but it cuts differently for AI systems, where the raw layer is read by a model at query time, not by people. Keeping raw data is therefore a question of auditability, not readership.

### Cited Findings
- Wiki decay drivers: ownership lapses after reorganisation; wiki maintenance is outside the sprint and PR workflow; trust collapses so people route around the wiki to Slack — [Slite, institutional knowledge](https://slite.com/learn/institutional-knowledge) and [Falconer, company knowledge base guide](https://falconer.com/guides/company-knowledge-base/) (vendor content; search snippets)
- "Outdated docs are worse than no docs" is argued by Fabric; the argument is that outdated docs direct people with false confidence — [Fabric, outdated docs are worse than no docs](https://fabric.so/blog/outdated-docs-are-worse-than-no-docs) (vendor argument; the argument is plausible but not measured)
- An engineer's account of deleting a 400-page wiki that nobody read reports success with aggressive pruning, tracking last view date instead of last edit date, and requiring an owner, review date and deprecation policy per page — [Anshul Bisen, mass-deleted internal wiki](https://anshulbisen.pages.dev/blog/mass-deleted-internal-wiki-started-over-twice) (single practitioner account; anecdotal)
- Guru's verification and Unblocked's critique: review cadence misses fast-changing content — [Unblocked](https://getunblocked.com/blog/stop-agents-using-stale-documentation/) (third-party)
- Wrong summaries: upstream transcription and speaker errors propagate; summaries can drop content entirely — [memx.app](https://memx.app/blog/why-ai-meeting-notes-get-details-wrong/) (unverified figures; the directional claim is consistent with the FRAME preprint's reported finding)
- Permission leaks: indexed permission snapshots and connector-specific permission handling (see section 3); Microsoft and Atlassian both warn about connector variance
- Noise: no source found that quantifies noise in meeting or chat summarisation. Action-item recall and invented-item rates are the only proxies cited, and they come from unverified blog tests

### Inferences
- "Nobody reads the raw data" is a valid argument against maintaining a raw wiki for humans, but the relevant test for AI-era systems is whether a claim can be traced to its source when disputed. That requires the raw layer to exist, even if no human reads it routinely.
- A decay policy based on last-view date (not last-edit date) is a usable signal for both wikis and AI-indexed content: content that is retrieved often by agents but never verified is a risk; content never retrieved is a pruning candidate.
- Wrong-summary risk is highest where the summary is the only surviving artifact. Keeping pointers from each summary claim to the raw span is the cheapest mitigation available and is not documented as a feature in any meeting-note product found.

### Gaps
- No peer-reviewed or large-scale measurement of wiki staleness rates, or of how often people read raw meeting transcripts.
- Quantitative noise and error rates for enterprise AI summarisation not found from independent sources.
- Did not search for specific permission-leak incident reports; the failure is described from vendor documentation rather than documented incidents.

## Source quality summary
- Primary and verified this session (fetched): Glean key terms; Slack AI security page; Nygard ADR post (2011, old); GDPR Art. 5.
- Official but from search snippets only: Microsoft Learn (Graph connectors, data privacy); Atlassian Rovo connector guide; Notion Enterprise Search help; Dust docs; Databricks medallion docs.
- Vendor or self-published, use with caution: Guru, Fabric, Falconer, Slite, Circleback, Granola, Suprmind, all meeting-tool review blogs.
- Unverified figures to exclude from any report unless independently confirmed: "97% of summaries missing information"; Suprmind 70–80%/90%+ accuracy; Fathom 94% action-item recall; Glean permission snapshot lag (NHI guide); 30–90 day staleness windows cited by vendors.

## Date and recency notes
- Nygard ADR format: 2011 (old, still the common reference).
- ThoughtWorks radar ADR entry: 2017 per secondary source.
- Medallion naming: Databricks-popularised; older than 2024, exact origin not verified here.
- Current-state claims (Glean, Slack, Notion, Microsoft, Atlassian, Dust, Guru, meeting tools): taken from pages returned by search and dated 2026 where stated; the search results did not give page dates in most cases, so product behaviour should be re-checked before design decisions.
- FRAME preprint: 2025, per secondary source.
