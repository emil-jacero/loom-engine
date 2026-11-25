# How long can an EU company keep workplace chats and meeting transcripts it uses as AI-agent context under the GDPR?

The GDPR sets no fixed retention period for workplace chats or meeting transcripts kept as context for AI agents. Under the storage-limitation principle, the company may keep them only as long as a stated purpose needs them, then must delete or anonymise them. It has to set and document that period itself. Neither the EDPB nor the WP29 opinion on workplace data gives a number of days. Both expect a defined period, the shortest storage that serves the purpose, and deletion once the data is no longer needed. Supplying an AI agent is a separate purpose that needs its own justification. Employees can still request erasure, and the company must answer within one month. The closest benchmarks from regulators concern ex-employees' mailboxes. Belgium's DPA treats about one month after departure as reasonable. Slack and Teams do not apply limits by default.

## What the regulation requires

The governing rule is [GDPR Art. 5(1)(e)](https://eur-lex.europa.eu/eli/reg/2016/679/oj). Data that identifies people may be kept "for no longer than is necessary for the purposes for which the personal data are processed." The only exceptions are public-interest archiving and scientific, historical or statistical purposes under Art. 89(1). Supplying an AI agent with context is none of these.

The EDPB's guide for small businesses opens its retention FAQ with [“You cannot store personal data forever”](https://www.edpb.europa.eu/sme-data-protection-guide/faq-frequently-asked-questions_sk?page=4). It explains that data may be kept only as long as its purpose requires, and that specific laws may set the period. Its example is payroll records under labour law. It also says organisations should adopt retention policies. The EDPB adds that personal data [“must be deleted or anonymised once this data is no longer necessary”](https://www.edpb.europa.eu/sme-data-protection-guide/data-protection-basics_en), and that an internal policy should set retention periods for each purpose.

This per-purpose rule matters for AI context stores. One Slack message may be held for daily collaboration, for a legal hold, and as context for an agent. Each purpose needs its own period and its own justification. The regulation does not answer "how long?" with a number. Its answer is "as long as you can justify, and you must write it down."

## EDPB and WP29 guidance on employees' data

The most specific EU-level text on technology at work is still the Article 29 Working Party's [Opinion 2/2017 on data processing at work (WP249)](https://ec.europa.eu/newsroom/article29/items/610169), adopted in June 2017. It says employers "must take the principle of data minimisation into account when deciding on the deployment of new technologies." Information "should be stored for the minimum amount of time needed with a retention period specified," and "whenever information is no longer needed it should be deleted" ([WP249](https://ec.europa.eu/newsroom/article29/items/610169)).

The opinion also tells employers to enable data-subject rights, "including the rights of access and, as appropriate, the rectification, erasure or blocking of personal data." They should not keep data "any longer than necessary" ([WP249](https://ec.europa.eu/newsroom/article29/items/610169)). None of its scenarios sets a fixed number of days. Those scenarios cover ICT monitoring, time and attendance, video and vehicles.

The opinion has limits. It was written under the old Data Protection Directive, although it anticipates the GDPR. It is a WP29 opinion rather than a current EDPB guideline. Most of its retention duties use "should."

## AI agents: a separate purpose with its own necessity test

The EDPB's [Opinion 28/2024 on AI models](https://edpb.europa.eu/system/files/2024-12/edpb_opinion_202428_ai-models_en.pdf), adopted in December 2024, is about trained models rather than retrieval stores. Three of its points still apply to agent context stores.

- **Using data for AI does not make it anonymous.** AI models trained on personal data "cannot, in all cases, be considered anonymous." A model is anonymous only if extracting personal data from it, directly or through queries, is "insignificant" ([Opinion 28/2024](https://edpb.europa.eu/system/files/2024-12/edpb_opinion_202428_ai-models_en.pdf)). Raw chat logs and transcripts plainly identify people, so the GDPR and its erasure right apply to them in full.
- **Necessity must be shown.** Where a company relies on legitimate interest, supervisory authorities should look at "the amount of personal data processed and whether it is proportionate" in light of data minimisation ([Opinion 28/2024, para. 73](https://edpb.europa.eu/system/files/2024-12/edpb_opinion_202428_ai-models_en.pdf)). Copying every channel and every transcript into an agent's memory with no time limit is hard to square with this test.
- **Going beyond the minimum on erasure counts in the company's favour.** Among its mitigating measures, the EDPB lists allowing erasure "even when the specific grounds listed in Article 17(1) GDPR do not apply." It also lists techniques for removing or suppressing data after training ([Opinion 28/2024, paras. 102, 107](https://edpb.europa.eu/system/files/2024-12/edpb_opinion_202428_ai-models_en.pdf)).

An expert report published under the EDPB's Support Pool of Experts in April 2025 is more direct. It names "unlawful unlimited storage of personal data" as one of 11 privacy risks of LLM systems, including agentic ones, and ties it to Arts. 5(1)(e) and 25 ([AI Privacy Risks & Mitigations – LLMs](https://www.edpb.europa.eu/our-work-tools/our-documents/support-pool-experts-projects/ai-privacy-risks-mitigations-large_en)). Its proposed fix gives no number either. Deployers should agree with the provider, in the contract or data processing agreement, how long inputs and outputs are kept. For data they hold themselves, they should "establish retention rules and/or a mechanism for the deletion of data." The report reflects its author's views, not an official EDPB position.

## Employees' right to erasure

Employees are data subjects like anyone else. The controller must answer an erasure request "without undue delay and at the latest within one month." For complex requests, it can extend this by two months if it tells the person within the first month ([EDPB SME guide](https://www.edpb.europa.eu/sme-data-protection-guide/faq-frequently-asked-questions/answer/how-do-i-respond-request-erasure_en)).

For an AI context store, the company must be able to find and delete one person's messages and transcript segments. That should cover any derived copies too, such as chunks, embeddings and summaries, not only the original in Slack or Teams. No source here addresses embeddings directly. Extending erasure to them is an inference from the EDPB's position that the GDPR applies wherever personal data can still be extracted.

## What national regulators have done

No national authority found here has ruled on chat or transcript stores used for AI. The nearest enforcement concerns employee mailboxes, and it gives the only concrete time benchmarks.

| Authority and case | Facts | Time benchmark |
|---|---|---|
| Italy, Garante, final decision of 18 Dec 2025, EUR 40,000 fine ([EDPB](https://www.edpb.europa.eu/news/the-italian-sa-imposed-a-40-000-eur-fine-on-a-company-for-violating-the-confidentiality-of-a_fi)) | After dismissal, the employee's mailbox stayed active and mail was forwarded for about two months, beyond the company's own 30-day rule. Arts. 5, 12 and 15 were breached. | Provide access, then delete. Keep only what is needed to defend legal claims. |
| Belgium, DPA, reported May 2026, about EUR 176,000 ([Baker McKenzie](https://www.bakermckenzie.com/en/insight/publications/2026/05/belgium-unlawful-mailbox-retention-leads-to-eur-176000-fine)) | A former employee's mailbox was still active six months after they left. The company relied on manual processes without adequate safeguards. | Legitimate interest covers a transitional period, "typically up to one month." Blocking access is not deletion. |
| Belgium, Litigation Chamber, reported Oct 2020, EUR 15,000 ([CMS](https://cms.law/en/bel/legal-updates/how-to-handle-your-ex-employees-mailboxes-the-belgian-data-protection-authority-provides-guidelines-and-a-eur-15-000-fine)) | A former CEO's named addresses were deleted 2.5 years after his departure. | An auto-reply for about one month, up to three months for senior staff, then deletion. |

These cases show three things. Regulators hold companies to the limits the companies set for themselves. Communications on company systems are still employees' personal data. And a carve-out for legal claims permits targeted retention, not keeping everything. The Belgian details come from law-firm summaries rather than the decisions themselves.

## How the tools implement retention

| Product and data | Default | What admins can configure | Holds and deletion lag |
|---|---|---|---|
| Slack, free plan | Data older than one year is deleted on a rolling basis | 90 days or one year only ([Slack](https://slack.com/help/articles/203457187-Customize-data-retention-in-Slack)) | Not applicable |
| Slack, paid plans | Kept "for the lifetime of your workspace" ([Slack](https://slack.com/help/articles/203457187-Customize-data-retention-in-Slack)) | Custom periods for messages, files, canvases and lists. Members may be allowed to override per channel. | Enterprise legal holds keep content regardless of retention settings or member deletion ([Slack](https://slack.com/help/articles/4401830811795)) |
| Teams chat and channel messages | Kept until a Purview policy deletes them | Delete a set period after creation ([Microsoft](https://learn.microsoft.com/purview/retention-policies-teams)) | Up to about 16 days to purge. Any hold suspends deletion. |
| Teams recordings and transcripts | Expire after 120 days (A1 licences: 30 days maximum) ([Microsoft](https://learn.microsoft.com/en-ca/microsoftteams/manage-teams-recording-expiration-policy)) | 1–99,999 days, or never via PowerShell | Expired files go to the recycle bin, which auto-deletes after 93 days |
| Copilot prompts and responses | Stored in a hidden mailbox folder | Purview retention policies for AI apps ([Microsoft](https://learn.microsoft.com/en-us/purview/retention-policies-copilot)) | Same lag of up to about 16 days |
| Zoom AI Companion output | Follows the retention of the Zoom service it belongs to ([Zoom](https://library.zoom.com/ai/ai-whitepaper/data-governance-and-privacy)) | Custom retention for some content. Transcript retention can be set to 0 days. | No general figure published |

**Slack.** On paid plans, nothing is deleted unless someone sets a period. Org Owners can delegate retention settings to Workspace Owners, who can let members override them for individual channels or direct messages ([Slack](https://slack.com/help/articles/203457187-Customize-data-retention-in-Slack)). An Enterprise legal hold keeps every member's messages and files in the covered conversations, even ones members have edited or deleted ([Slack](https://slack.com/help/articles/4401830811795)).

**Teams chats.** When a Purview policy expires a message, it moves to a hidden SubstrateHolds folder for at least a day. A timer job that runs every 1–7 days then purges it, so "a delete action after 1 day could take 16 days" ([Microsoft Learn](https://learn.microsoft.com/purview/retention-policies-teams)). Permanent deletion is "always suspended" while another retention policy, a Litigation Hold, a delay hold or an eDiscovery hold applies. In that time the content can still be found by search ([Microsoft Learn](https://learn.microsoft.com/purview/retention-policies-teams)).

**Teams transcripts.** Transcripts are files, so chat retention policies do not cover them. They need policies on the organiser's OneDrive or the team's SharePoint site, or auto-applied labels ([Microsoft Learn](https://learn.microsoft.com/purview/retention-policies-teams)). The 120-day default expiry only moves files to the recycle bin, which empties after 93 days ([Microsoft Learn](https://learn.microsoft.com/en-ca/microsoftteams/manage-teams-recording-expiration-policy)). Under defaults, a transcript can therefore survive for about 213 days.

**Copilot.** Prompts and responses sit in a hidden folder in the user's Exchange mailbox. Compliance staff can search it with eDiscovery, but users and admins cannot open it directly. AI apps other than Microsoft 365 Copilot and Copilot Studio are captured only if a collection policy is set up ([Microsoft Learn](https://learn.microsoft.com/en-us/purview/retention-policies-copilot)).

**Zoom.** Zoom says it does not use customer audio, video or chat to train its own or third-party models, and that third-party model providers work under zero-data-retention terms ([Zoom](https://library.zoom.com/ai/ai-whitepaper/data-governance-and-privacy)). If transcript retention is set to zero, temporary transcript data is discarded once the summary has been generated.

## What this means for an AI-agent context store

1. **Write down a retention period for the AI-context purpose.** Keep it separate from the periods for legal holds or statutory records, and base it on what the agent actually needs ([EDPB](https://www.edpb.europa.eu/sme-data-protection-guide/data-protection-basics_en); [WP249](https://ec.europa.eu/newsroom/article29/items/610169)).
2. **Do not inherit platform defaults.** Paid Slack and Teams chats are kept indefinitely unless configured. Teams transcripts follow a separate 120-day clock plus 93 days in the recycle bin ([Slack](https://slack.com/help/articles/203457187-Customize-data-retention-in-Slack); [Microsoft](https://learn.microsoft.com/en-ca/microsoftteams/manage-teams-recording-expiration-policy)).
3. **Make deletion reach every copy.** That includes the agent's store, its index and the provider's logs. Fix the provider's retention in the data processing agreement ([LLM report](https://www.edpb.europa.eu/our-work-tools/our-documents/support-pool-experts-projects/ai-privacy-risks-mitigations-large_en)).
4. **Handle leavers on a short clock.** Mailbox cases point to about one month after departure, longer only if documented ([Baker McKenzie](https://www.bakermckenzie.com/en/insight/publications/2026/05/belgium-unlawful-mailbox-retention-leads-to-eur-176000-fine); [Garante](https://www.edpb.europa.eu/news/the-italian-sa-imposed-a-40-000-eur-fine-on-a-company-for-violating-the-confidentiality-of-a_fi)).
5. **Disclose deletion lags and the effect of holds** in the retention policy and in privacy notices ([Microsoft](https://learn.microsoft.com/purview/retention-policies-teams)).

## What is uncertain

- **No authority gives a number for AI context.** None of these sources sets a period for chats or transcripts kept for AI agents. "Necessary" is left to the controller and to enforcement case by case.
- **Mailbox benchmarks may not carry over.** The one-month figures concern ex-employees' email, not chat history kept as knowledge for current work. The Belgian figures come from law-firm summaries, not the decision texts.
- **Retrieval stores versus trained models.** Opinion 28/2024 addresses trained models. How erasure applies to embeddings, vector indexes and summaries derived from chats is inferred, not stated.
- **The status of the guidance.** WP249 predates the GDPR. No newer EDPB guideline on workplace monitoring turned up. The LLM risk report is an expert's view, not EDPB policy.
- **National law was not covered.** Labour law, works-council agreements and guidance from authorities such as CNIL, the German DPAs or the Dutch AP were not reviewed. Art. 88 lets member states set stricter rules.
- **Meeting-note tools beyond Zoom.** The defaults and deletion behaviour of dedicated AI note-takers, and of Slack's own AI features, were not examined.
- **Vendor documentation changes.** The figures of 120 days, 93 days and about 16 days, and the Slack plan options, come from vendor pages updated in 2025–2026. How far admins can change the 93-day recycle-bin period is unclear.
- **Legal holds versus erasure.** No vendor or regulator source here explains how to reconcile broad eDiscovery holds with storage limitation and erasure requests.
