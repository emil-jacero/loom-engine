# How long may an EU employer keep workplace chats and meeting transcripts as AI-agent context under the GDPR?

The GDPR sets no fixed number of days or years. Raw chats and transcripts may stay identifiable only as long as their purpose needs. The employer must set that period, document it and tell staff. Reusing them as AI-agent context is a new purpose. It needs a compatibility test, notice to employees before it starts, a lawful basis other than consent in practice, and usually a DPIA (data protection impact assessment). Regulators point to short periods. Italy's Garante says email metadata should normally stay under 21 days. It fined a firm €40,000 for keeping departed staff's mailboxes for 6 months. A German state regulator wants transcripts deleted once minutes are adopted. The 6–10-year commercial duties cover business letters, not whole chat stores. Slack's paid plans keep data indefinitely by default. Teams recordings expire after 120 days by default. The Digital Omnibus AI clause is not law.

## What the Regulation requires

**Storage limitation.** Data may be kept "for no longer than is necessary for the purposes" ([Art. 5(1)(e)](https://gdpr-info.eu/art-5-gdpr/)). Recital 39 makes the controller set "time limits… for erasure or for a periodic review" ([Recital 39](https://gdpr-info.eu/recitals/no-39/)). No article fixes a period for chats or transcripts.

**Purpose limitation and reuse.** Chats are collected so people can communicate. They may not be "further processed in a manner that is incompatible" with that purpose ([Art. 5(1)(b)](https://gdpr-info.eu/art-5-gdpr/)). Turning them into AI context triggers the [Art. 6(4)](https://gdpr-info.eu/art-6-gdpr/) compatibility test. That test weighs:
- the link between the old and new purposes;
- the employer–employee relationship;
- any sensitive data;
- the consequences for employees;
- safeguards such as pseudonymisation.

**Sensitive data.** Chats and transcripts can reveal health or trade-union membership. Processing such data is prohibited unless an exception applies ([Art. 9](https://gdpr-info.eu/art-9-gdpr/)).

**Transparency.** Employees must be told the storage period or the criteria for it ([Art. 13(2)(a)](https://gdpr-info.eu/art-13-gdpr/)). They must also be told before data are reused for another purpose ([Art. 13(3)](https://gdpr-info.eu/art-13-gdpr/)).

**By default and DPIA.** Default settings must limit "the period of their storage and their accessibility" ([Art. 25(2)](https://gdpr-info.eu/art-25-gdpr/)). A DPIA is required before high-risk processing, "in particular using new technologies" ([Art. 35](https://gdpr-info.eu/art-35-gdpr/)).

**Employment rules.** Member States may adopt more specific employee-data rules. These must protect dignity, with particular regard to "monitoring systems at the work place" ([Art. 88](https://gdpr-info.eu/art-88-gdpr/)).

**Right to erasure.** Employees can demand erasure once data are "no longer necessary" ([Art. 17(1)(a)](https://gdpr-info.eu/art-17-gdpr/)). They can also do so after a successful objection or where processing is unlawful. The employer may refuse erasure in some cases ([Art. 17(3)](https://gdpr-info.eu/art-17-gdpr/)):
- a legal obligation to keep the data;
- legal claims;
- archiving or research.

## What the CJEU has decided

- **C-34/21 (30 March 2023).** National rules that merely restate the GDPR are not valid Art. 88 rules. Where no valid national rule exists, employment processing "is directly governed" by the GDPR ([C-34/21](https://www.dpcuria.eu/case?reference=C-34%2F21)).
- **C-65/23 (19 December 2024).** Even under a works agreement, processing must still meet Arts. 5, 6(1) and 9. Courts may fully review whether it is "necessary" ([C-65/23](https://www.dpcuria.eu/case?reference=C-65%2F23)). A works council deal does not by itself make long retention lawful.
- **C-77/21 Digi (20 October 2022).** Copying data into a new database is further processing. "Even initially lawful processing… may over time become incompatible" once the data are no longer needed ([C-77/21](https://www.dpcuria.eu/case?reference=C-77%2F21)). The Hungarian regulator had fined Digi about €248,000 over a test copy kept for nearly 18 months. A vector store or index built from chats is a close analogy.

No ruling deals specifically with chat logs, transcripts or AI retrieval stores.

## EDPB and Article 29 Working Party guidance

**WP29 Opinion 2/2017 on data processing at work (8 June 2017).** This is still the main EU text on workplace monitoring.
- Employees "can only give free consent in exceptional circumstances" ([WP249](https://gdpr-text.com/guidelines/dataprocessingatwork/)).
- Data "should be stored for the minimum amount of time needed with a retention period specified".
- More workplace data combined with new analysis creates "risks of incompatible further processing".
- Employers should consider private spaces the employer cannot access.

**EDPB Opinion 28/2024 on AI models (press release 18 December 2024).**
- A conversational agent can rely on legitimate interest only if "strictly necessary" and if the balancing test is passed ([EDPB](https://www.edpb.europa.eu/news/news/2024/edpb-opinion-ai-models-gdpr-principles-support-responsible-ai_en)).
- The relationship between person and controller shapes what they can reasonably expect.
- Unlawful development can taint later deployment.
- Commentary reports the opinion suggests granting unconditional erasure and objection rights as a mitigating measure ([Clyde & Co](https://www.clydeco.com/en/insights/2025/03/artificial-intelligence-and-data-protection-the-ed)).

**Guidelines 1/2024 on legitimate interest.** Processing is not necessary if a "just as effective, but less intrusive" alternative exists ([EDPB](https://www.edpb.europa.eu/news/news/2024/edpb-adopts-opinion-processors-guidelines-legitimate-interest-statement-draft_en)). The final version was adopted on 10 November 2026 ([IDPC Malta](https://idpc.org.mt/news-latest/edpb-adopts-final-guidelines-on-processing-personal-data-based-on-legitimate-interest/)).

**Right-to-erasure enforcement action (report published 18 February 2026).** 32 regulators and 764 controllers took part ([EDPB](https://www.edpb.europa.eu/news/edpb-identifies-challenges-hindering-the-full-implementation-of-the-right-to-erasure_en)). The report found three problems:
- weak anonymisation used instead of deletion;
- difficulty setting retention periods;
- failure to delete from back-ups.

Commentary describes one controller that applied its longest retention period to everything. It also says regulators asked for EDPB guidance on back-up erasure ([Reed Smith](https://www.reedsmith.com/our-insights/blogs/viewpoints/102mm9l/edpb-report-on-the-right-to-erasure-key-takeaways-from-the-2025-coordinated-enfo/)).

**Draft Guidelines 02/2026 on anonymisation (8 July 2026).** Data count as anonymous only if three tests are met: no isolating a record, no linkage and no inference ([EDPB](https://www.edpb.europa.eu/news/edpb-sheds-light-on-anonymisation-and-web-scraping-for-generative-ai-and-adopts-final-version_en)).

**Retrieval-augmented generation.** RAG means the AI fetches stored documents at query time instead of learning them. The only EDPB-published LLM report is an external expert's work and not an official EDPB position ([EDPB](https://www.edpb.europa.eu/documents/support-pool-of-experts/ai-privacy-risks-mitigations-large-language-models-llms_en)). Commentary says it treats RAG as easier for data-subject rights and recommends short log retention ([LEXIA](https://www.lexia.it/en/2025/04/14/ai-privacy-edpb-document/)).

## National regulators and statutory record-keeping

| Authority / law | Position |
|---|---|
| Italy, Garante (6 June 2024) | Email metadata normally kept "a few days", not over 21 days. Longer collection may be indirect remote monitoring, needing a union agreement or authorisation. Message content is not covered ([guidance](https://www.garanteprivacy.it/home/docweb/-/docweb-display/docweb/10026277)). |
| Italy, Garante, Unistara (27 Nov 2024) | Keeping departed employees' mailbox content for 6 months for business continuity was unlawful; €40,000 fine. Records that must be kept belong in a document-management system, not email ([decision](https://www.garanteprivacy.it/home/docweb/-/docweb-display/docweb/10101221)). |
| France, CNIL (2009, marked obsolete) | Call recordings up to 6 months, analysis documents up to 1 year. No permanent or systematic recording ([CNIL](https://www.cnil.fr/fr/lecoute-et-lenregistrement-des-appels-sur-le-lieu-de-travail)). |
| France, CNIL | Retention periods must be set for emails ([CNIL](https://www.cnil.fr/fr/le-droit-dacces-des-salaries-leurs-donnees-et-aux-courriels-professionnels)). Work on transcription tools was announced in the 2026 programme ([CNIL](https://www.cnil.fr/fr/accompagnement-des-professionnels-le-programme-de-travail-de-la-cnil-pour-2026)). |
| France, CNIL, Amazon | Reported €32m fine. Keeping raw employee data for 31 days breached data minimisation when weekly statistics would have served ([Derriennic](https://derriennic.com/amazon-france-logistique-condamnee-par-la-cnil-a-32-millions-deuros-damende/)). |
| Germany, LfDI Baden-Württemberg (10 June 2026) | AI transcription of council meetings: set a maximum storage period, or delete audio and transcript once minutes are adopted. Stop during personnel matters ([guide](https://www.baden-wuerttemberg.datenschutz.de/leitfaden-ki-transkription-von-gemeinderatssitzungen/)). |
| Norway, Datatilsynet (Nov 2024) | The M365 Copilot interaction log likely falls under the ban on monitoring employees. Copilot lacked fine-grained deletion controls. A DPIA is as a rule required ([report](https://www.datatilsynet.no/en/regulations-and-tools/reports-on-specific-subjects/reports/ntnu-copilot-through-the-lens-of-data-protection/)). |
| Norway, regulation | Mailbox closed when employment ends. Material not needed for daily operations deleted within reasonable time ([Lovdata](https://lovdata.no/dokument/SF/forskrift/2018-07-02-1108)). |
| Netherlands, AP (reported July 2026) | A municipality should not start Copilot until data and retention periods are clear ([Binnenlands Bestuur](https://www.binnenlandsbestuur.nl/digitaal/haarlemmermeer-moet-maatregelen-nemen-voor-copilot-gebruik)). |

**Statutory duties.**
- **Germany.** Business letters must be kept for 6 years, accounting vouchers for 8 and books for 10 ([§257 HGB](https://www.gesetze-im-internet.de/hgb/__257.html)). The tax duty can run longer while tax years remain open ([§147 AO](https://www.gesetze-im-internet.de/ao_1977/__147.html)).
- **France.** Commercial correspondence must be kept for 5 years and accounts for 10. Longer archiving is allowed only for documents without personal data ([Service Public](https://entreprendre.service-public.gouv.fr/vosdroits/F10029)).

These duties fall under the Art. 17(3) legal-obligation exception. They cover only business letters about transactions, not every chat. The Garante's approach is to copy required records into a proper archive, then delete the chat or mail store.

## Pending change: the Digital Omnibus

The Commission's proposal of 19 November 2025 would add an Article 88c. It would let AI development and operation rely on legitimate interest ([EUTechReg](https://research.eutechreg.com/trackers/digital-omnibus/articles/regulation-eu-2016-679.article-88c/)). The Council's text (October 2026) has an Article 88bis saying AI "may" rely on Art. 6(1)(f) ([EUTechReg](https://research.eutechreg.com/trackers/digital-omnibus/dated-provisions/st-13886-2026.regulation-eu-2016-679.article-88bis/)). A reading of the Council's mandate says it would also do two things ([EU Internet Policy blog](https://euinternetpolicy.wordpress.com/2026/10/23/the-councils-digital-omnibus-mandate-what-it-would-change-in-the-gdpr/)):
- state that AI development "does not in itself constitute a legitimate interest";
- require incidental sensitive data to be erased without undue delay.

The EDPB and EDPS (the EU institutions' own data protection supervisor) called a specific AI provision unnecessary ([EDPB](https://www.edpb.europa.eu/news/digital-omnibus-edpb-and-edps-support-simplification-and-competitiveness-while-raising-key_en)). Parliament committees are still "awaiting committee decision" after more than 1,750 amendments ([Legislative Train](https://www.europarl.europa.eu/legislative-train/theme-a-new-plan-for-europe-s-sustainable-prosperity-and-competitiveness/file-digital-package)). The current GDPR applies. Even the Council's text would not change storage limitation.

## How Slack and Microsoft Teams implement retention

| | Slack | Microsoft Teams / Purview |
|---|---|---|
| Default | Paid plans keep data for the workspace's lifetime. The Free plan deletes data older than 1 year and shows 90 days ([Slack](https://slack.com/help/articles/29414264463635-Updates-to-message-and-file-history-on-free-workspaces)) | Recordings and transcripts expire after 120 days. Call logs are kept indefinitely ([recordings](https://learn.microsoft.com/en-us/microsoftteams/manage-teams-recording-expiration-policy), [calls](https://learn.microsoft.com/en-us/purview/retention-policies-teams)) |
| Controls | Custom periods. Org-wide on Enterprise. Per-channel overrides on Business+/Enterprise ([Slack](https://slack.com/help/articles/203457187-Customize-message-and-file-retention-policies)) | Purview policies for the whole org or users. No retention labels for messages. Period counts from creation ([Teams](https://learn.microsoft.com/en-us/microsoftteams/retention-policies)) |
| Deletion time | Daily runs. Production deletion within 24 h. Backups destroyed within 14 days ([Security Practices](https://slack.com/security-practices)) | A 1-day delete may take 16 days. The Preservation Hold library takes up to 37 days, then 93 days in the recycle bin ([SharePoint](https://learn.microsoft.com/en-us/purview/retention-policies-sharepoint)) |
| Legal hold | Enterprise only. Does not survive channel deletion ([Slack](https://slack.com/help/articles/4401830811795-Create-and-manage-legal-holds)) | Any hold suspends permanent deletion |
| AI data | Recaps stored 90 days and deleted with their sources. Huddle notes are canvases ([Slack AI](https://slack.com/help/articles/28310650165907-Security-for-AI-features-in-Slack)) | Copilot prompts and responses sit in the user's mailbox and need a separate policy ([Copilot](https://learn.microsoft.com/en-us/purview/retention-policies-copilot)). Copilot Studio transcripts are bulk-deleted after 30 days by default ([Studio](https://learn.microsoft.com/en-us/microsoft-copilot-studio/admin-transcript-controls)) |
| EU | Frankfurt, Paris and Stockholm regions on Business+/Enterprise ([Slack](https://slack.com/help/articles/360035633934-Data-residency-for-Slack)) | EU Data Boundary, but Anthropic models are excluded ([Copilot privacy](https://learn.microsoft.com/en-us/copilot/microsoft-365/microsoft-365-copilot-privacy)) |

**Slack.**
- Deleting one person's profile leaves their messages in place ([Slack](https://slack.com/help/articles/360000360443-Delete-profile-information-from-Slack)).
- Slack does not train generative models on customer data without opt-in. Its non-generative models use customer data unless the customer opts out ([Slack](https://slack.com/trust/data-management/privacy-principles)).
- Third-party apps may not train LLMs on API data or bulk-export it ([API Terms](https://slack.com/terms-of-service/api)). Marketplace guidelines tell agent apps to store no Slack data ([guidelines](https://docs.slack.dev/slack-marketplace/slack-marketplace-app-guidelines-and-requirements/)).

**Microsoft.**
- Recordings and transcripts from chats need a OneDrive retention policy, not a Teams policy ([Purview](https://learn.microsoft.com/en-us/purview/retention-policies-teams)).
- Targeted erasure of Copilot data is limited to 10 items per mailbox and requires holds to be removed first. It does not delete Copilot memory ([Purview](https://learn.microsoft.com/en-us/purview/edisc-search-copilot-data)).
- Retention for Copilot interactions needs E3 or E5 plus a Copilot licence. Adaptive scopes need E5-tier licences ([service description](https://learn.microsoft.com/en-us/office365/servicedescriptions/microsoft-365-service-descriptions/microsoft-365-tenantlevel-services-licensing-guidance/microsoft-purview-service-description)).

## Meeting-note tools

| Tool | Default retention | Admin retention | Training on content | EU hosting |
|---|---|---|---|---|
| Zoom AI Companion | Follows the related service. A zero-retention summary setup exists ([Zoom](https://library.zoom.com/ai/ai-whitepaper/administrative-controls.md)) | Custom for some content | No ([Zoom](https://library.zoom.com/ai/ai-whitepaper/data-governance-and-privacy.md)) | EU accounts use Zoom-hosted models or Amazon Bedrock ([Zoom](https://library.zoom.com/ai/ai-whitepaper/models-processing-storage-and-usage.md)) |
| Google Meet / Gemini | Drive rules. Notes on by default for admins ([Google](https://workspaceupdates.googleblog.com/2024/08/take-notes-for-me-google-meet-gemini.html)) | Vault: 1–36,500 days ([Vault](https://knowledge.workspace.google.com/vault/retention/retain-google-meet-data-with-vault?hl=en&visit_id=639312074586385938-2879998576&rd=1)) | Not without permission ([Google](https://knowledge.workspace.google.com/admin/generative-ai/generative-ai-in-google-workspace-privacy-hub)) | Not confirmed |
| Otter.ai | Not stated. Trash emptied after 30 days ([Otter](https://otter.ai/privacy-security)) | Enterprise, minimum 24 h, applied within 48 h ([Otter](https://help.otter.ai/hc/en-us/articles/19500988656279-Set-a-custom-Data-Retention-policy)) | Yes, on de-identified data | US-only subprocessors ([Otter](https://otter.ai/subprocessors)) |
| Fireflies | Not stated | Enterprise: 1 week–2 years; the owner's setting decides ([Fireflies](https://guide.fireflies.ai/articles/7870593373-learn-about-the-auto-delete-meeting-feature)) | No | US processing ([Fireflies](https://guide.fireflies.ai/articles/9596505232-learn-about-data-storage-and-transfer)) |
| Read AI | Paid plans: until deleted ([Read](https://support.read.ai/hc/en-us/articles/52055801266579-What-Does-Read-AI-Do-With-My-Data)) | Enterprise+ | Opt-in only | US (Virginia) |
| tl;dv | Free 3 months; paid until the account is deleted ([tl;dv](https://intercom.help/tldv/en/articles/8460967-how-long-do-you-keep-my-recordings)) | None found | No ([tl;dv](https://tldv.io/privacy/)) | EEA hosting |

Two vendor behaviours conflict with employee rights:
- Read AI's apps can record "without joining" visibly, and Read AI refuses deletion requests from corporate IT ([Read](https://support.read.ai/hc/en-us/articles/25702259763091-Security-Privacy-Overview)).
- Fireflies ignores non-owners' wish to have a meeting deleted.

In the US, wiretap and biometric claims against Otter survived a motion to dismiss on 13 August 2026 ([Recording Law](https://www.recordinglaw.com/news/otter-ai-wiretap-lawsuit-explained/)). A similar suit was filed against Fireflies ([EBG](https://www.ebglaw.com/insights/publications/ai-meeting-assistants-and-biometric-privacy-lessons-from-the-fireflies-ai-lawsuit/)).

## Recommended approach

The following settings are a judgment drawn from the sources above, not legal limits:

1. **Treat the AI-context store as a separate purpose.** Run the Art. 6(4) test, update employee notices before ingestion, rely on legitimate interest rather than consent, and run a DPIA.
2. **Keep raw transcripts short.** Delete audio once a transcript exists. Delete raw transcripts once a summary or minutes are final, measured in days to weeks. This matches the LfDI BW and CNIL "buffer" approach.
3. **Tie index entries to their sources.** When a source message expires, its index entry or embedding must go too. Digi treats copies as their own processing.
4. **Set a fixed period for chats** rather than "lifetime". Do not apply the longest period to everything. Move records under §257 HGB or the French L110-4 into an archive instead of keeping whole chat stores for 6 years.
5. **Configure the platforms:**
   - Slack: per-channel overrides.
   - Teams: separate Purview policies for chats, OneDrive recordings and Copilot.
   - Recordings: shorten the 120-day expiry.
   - Copilot Studio: keep the 30-day transcript deletion.
6. **Exclude sensitive and personnel channels**, and offer private spaces as WP29 suggests.
7. **Prefer tools without training on content and with EU hosting.** Avoid tools that record invisibly.

The advice would change if a national Art. 88 law or a works agreement sets periods. It would also change if a sector rule requires recording, or if the Omnibus is adopted in a form that alters the lawful basis.

## What is uncertain

- No regulation, EDPB text or court ruling sets a numeric period for chats, transcripts or AI retrieval stores.
- No EU regulator has decided a case on Slack or Teams chat retention or AI transcripts. Nor has one examined the six meeting tools.
- The Garante's 21 days covers email metadata only. The CNIL's 6 months is obsolete guidance. The Amazon facts come from commentary.
- The Dutch AP advice is known only from press coverage.
- No EDPB guidance addresses AI agents or RAG. Opinion 28/2024's text on retention and erasure was available only through commentary.
- The Omnibus has no Parliament position. Its final form and timing are open.
- No source says when Slack deletes search indexes and AI embeddings after retention deletion. None gives retention for Slack agent history or Agentforce logs.
- Slack has no native way to erase one user's messages.
- Microsoft Learn does not state the Teams chat default when no policy applies. Which licences cannot set periods of 30 days or fewer is unresolved.
- The default retention of Zoom summaries is unknown. Back-up deletion times for meeting tools are unknown.
- All product timings are the vendors' own statements, not independent measurements.
- How French commercial correspondence periods (5 or 10 years) apply is disputed.
