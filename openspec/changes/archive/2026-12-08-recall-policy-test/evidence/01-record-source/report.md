<!-- Saved by the session from the final report of the research side step, 2026-12-04. The side step was not allowed to write a file, so the session saved its text unchanged. -->

# Which public source should supply the records of the sorting test?

Read date of every source below: 2026-12-04. Every count is a live answer of the source's own API on that day, taken with an anonymous client and no key.

## Answer

Use **EU TED procurement notices, limited to notices whose official language is English and whose type is `cn-standard` (a call for tenders)**. In the window 2026-07-01 to 2026-11-30 the TED search API reports 15,661 English notices, of which 8,290 are `cn-standard`. The API needs no account and no key. Each notice has a title, a description and well over five structured fields of mixed kinds. The TED legal notice says the notices "can be freely reused, for commercial or non-commercial purposes".

Second choice: the US Federal Register (10,754 documents in the window, no restriction on reuse, but few structured fields on four of five documents). arXiv metadata is the safest licence (CC0) but has few structured fields and every record lists persons. GitHub issues and openFDA recalls each fail one hard requirement.

## Terms used in this note

- **Window**: 2026-07-01 to 2026-11-30, both days included.
- **Notice** (TED): one published procurement document of a public buyer. A `cn-standard` notice is a contract notice: the buyer asks companies for offers. A `can-standard` notice is a contract award notice: the buyer names the winner.
- **Lot**: one part of a procurement that can be awarded on its own. Many TED fields exist once for each lot, so their value is a list.
- **CPV code**: the EU's eight-digit code for what is bought, for example `39130000` for office furniture.
- **Sample of 750**: three pages of 250 English TED notices (pages 5, 30 and 55 of the result list, publication dates 2026-07-08 to 2026-11-12) that I downloaded to measure how often a field is filled. It is a spot check, not a random sample.

---

## (a) EU TED public procurement notices

**1. Volume.** The search API returns `totalNoticeCount` for a query.

| Query | Count |
|---|---|
| `publication-date>=20260701 AND publication-date<=20261130` | 382,620 |
| the same `AND official-language=ENG` | 15,661 |
| the same `AND official-language=ENG AND notice-type=cn-standard` | 8,290 |

English notices by month: July 3,131; August 2,730; September 3,154; October 3,399; November 3,247. Source: `POST https://api.ted.europa.eu/v3/notices/search`, read 2026-12-04.

Most TED notices are in the buyer's own language, so only about 4% are in English. In the sample of 750, the buyers came mostly from Norway (258) and Ireland (224), then Malta (47), Belgium (35) and North Macedonia (31). Source: same endpoint.

**2. Text and fields.** One real record, publication number `449445-2026`, fetched from the endpoint above:

| Field | Kind | Value |
|---|---|---|
| `publication-number` | id | `449445-2026` |
| `publication-date` | date | `2026-07-01+02:00` |
| `dispatch-date` | date | `2026-06-29+01:00` |
| `deadline-receipt-tender-date-lot` | date, list | `["2026-08-04+01:00"]` |
| `title-proc` | text | `2026 AHRRA RFT for Brand Design and Visual Identity Services` |
| `description-proc` | text | `The Assisted Human Reproduction Regulatory Authority ("AHRRA" or "the Contracting Authority") invites tenders for the provision of professional design services to develop: 1) A primary organisational logo for AHRRA 2) A comprehensive set of brand guidelines ...` (about 80 words) |
| `notice-type` | category | `cn-standard` |
| `form-type` | category | `competition` |
| `contract-nature-main-proc` | category | `services` |
| `procedure-type` | category | `open` |
| `main-classification-proc` | category (CPV) | `["79415200"]` |
| `buyer-country` | category | `["IRL"]` |
| `buyer-legal-type` | category | `["body-pl-cga"]` |
| `main-activity` | category | `["health"]` |
| `framework-agreement-lot` | category, list | `["none"]` |
| `eu-fund-lot` | yes/no as code, list | `["no-eu-funds"]` |
| `procedure-accelerated` | yes/no | `"false"` |
| `electronic-auction-lot` | yes/no, list | `[false]` |
| `electronic-submission-lot` | category, list | `["required"]` |
| `estimated-value-proc` | number | `"75000"` |
| `estimated-value-cur-proc` | category | `EUR` |
| `duration-period-value-lot` | number, list | `["24"]` |
| `duration-period-unit-lot` | category, list | `["MONTH"]` |

The API offers 1,830 field names in total. It lists them in its own error message when a request names an unknown field. Source: same endpoint, read 2026-12-04.

How often the fields are filled, measured on the 373 `cn-standard` notices of the sample of 750:

- Filled on 95% to 100%: `title-proc`, `description-proc`, `description-lot`, `main-classification-proc`, `contract-nature-main-proc`, `procedure-type`, `buyer-country`, `buyer-legal-type`, `main-activity`, `framework-agreement-lot`, `electronic-auction-lot`, `electronic-submission-lot`, `procedure-accelerated`, `eu-fund-lot`, `dispatch-date`.
- Filled on 86% to 89%: `deadline-receipt-tender-date-lot`, `place-of-performance-country-proc`.
- Filled on 62% to 68%: `estimated-value-proc`, `estimated-value-cur-proc`, `duration-period-value-lot`.
- Title plus description has 30 words or more on 306 of 373 (82%). Over all 750 the median is 68 words.

Spread of values:

- `contract-nature-main-proc` (all 750): services 439, supplies 244, works 65.
- `procedure-type` (all 750): open 499, negotiated with call 67, negotiated without call 44, restricted 37, other 25, none 78.
- `framework-agreement-lot`, first lot (373): none 247, a kind of framework 124.
- `eu-fund-lot`, first lot (373): no EU funds 301, EU funds 53.
- `procedure-accelerated` (373): false 360, true 5. `electronic-auction-lot` (373): false 368, true 3. These two yes/no fields are almost constant and are of little use for a policy.
- Currency of the estimated value (all 750): EUR 339, NOK 118, SEK 8, DKK 8, none 268. A policy that uses the value has to deal with the currency.
- 52 of 373 notices have more than one lot, so their lot fields hold several values.

**3. Access.**

- Endpoint for the window: `POST https://api.ted.europa.eu/v3/notices/search` with the JSON body
  `{"query":"publication-date>=20260701 AND publication-date<=20261130 AND official-language=ENG AND notice-type=cn-standard","fields":[...],"limit":250,"scope":"ALL","paginationMode":"ITERATION"}`. It answered HTTP 200 without a key on 2026-12-04.
- Account or key: none. "TED API allows anonymous access to all services manipulating published notices" and "The Search API does not require a key." Source: https://docs.ted.europa.eu/api/latest/index.html, read 2026-12-04.
- Page limits, taken from the API's own error messages on 2026-12-04: `limit` is at most 250. With `paginationMode: PAGE_NUMBER`, page times limit is at most 15,000. With `paginationMode: ITERATION` the answer carries an `iterationNextToken` for the next page. I fetched only the first page in that mode. That the token reaches all 8,290 records is **not verified**. (8,290 is below 15,000, so `PAGE_NUMBER` mode reaches them all in any case.)
- Rate limits: the "Fair usage policy on TED" names "600 visualizations or downloads in less than 6 minutes" for one IP address, "700 requests in the last minute" for HTTP requests, and "3 concurrent downloads" for the packages. Source: https://ted.europa.eu/en/simap/developers-corner-for-reusers, read 2026-12-04. Whether these limits also bind `api.ted.europa.eu` is **not verified**. The API documentation names no limit.
- Bulk files: `https://ted.europa.eu/packages/monthly/{yyyy-n}` and `https://ted.europa.eu/packages/daily/{yyyynnnnn}`, as XML in a tar.gz file. Source: same developers page. `https://ted.europa.eu/packages/monthly/2026-10` answered HTTP 200 with 425,340,683 bytes on 2026-12-04. The package holds all languages. The API is the simpler path for our 2,000 records.

**4. Id and date.** `publication-number` (for example `449445-2026`) and `publication-date` are filled on all 750 sample notices. The notice has a fixed address: `https://ted.europa.eu/en/notice/{publication-number}/xml`. Source: developers page above.

**5. Licence.** Source: https://ted.europa.eu/en/legal-notice, section "Copyright notice", read 2026-12-04.

> "Unless otherwise noted, the procurement notices published in the Supplement to the Official Journal of the European Union can be freely reused, for commercial or non-commercial purposes."

The same page says about the legal base: "The European Commission's reuse policy is implemented by the Commission Decision of 12 December 2011 on the reuse of Commission documents."

Limit on third-party content, same page:

> "You may be required to clear additional rights if specific content depicts identifiable private individuals or includes third-party works. To use or reproduce content that is not owned by the EU, you may need to seek permission directly from the rightholders."

The descriptions are written by the buyers, not by the EU. The sentence on the notices covers them as a part of the notice, "unless otherwise noted". I saw no such note on the sample records. The page asks for attribution only for the websites' editorial content, which is CC BY 4.0 ("reuse is allowed provided appropriate credit is given and any changes made are indicated"). We give attribution in any case.

**6. Personal data.** The records are about public bodies and the things they buy. The legal notice says that the contact details of buyers and winners "in some cases contain personal data". Fields to drop or never request:

- All `organisation-email-*`, `touchpoint-*` and `organisation-person-*` fields, and `buyer-person`. Notice `449439-2026` carries a named person's work e-mail address in `organisation-email-buyer`.
- All `winner-*` and `ubo-*` fields. `winner-person` is a true/false flag. In a page of 40 English award notices of October 2026, 8 filled it and 3 of those were `true`. So some winners are private persons.

Taking only `cn-standard` notices removes the winner fields, because a call for tenders has no winner yet. A description can still name a contact person in free text. A check for e-mail addresses and phone numbers in the text is needed. How often that happens is **not verified**.

---

## (b) GitHub issues

**1. Volume.** `GET https://api.github.com/search/issues?q=is:issue+created:2026-07-01..2026-11-30&per_page=1` returned `total_count: 33318232` with `incomplete_results: false`. For one repository, `repo:microsoft/vscode`, the same window gave 13,455. Read 2026-12-04.

**2. Text and fields.** One real issue from the GH Archive (https://www.gharchive.org/) file `2026-10-15-12.json.gz`: `id: 5864114521`, `number: 412`, `title`, `body`, `state: "open"`, `locked: false`, `comments: 0`, `created_at: "2026-10-15T10:05:14Z"`, `closed_at: null`, `labels: []`, `assignees: []`, `milestone: null`, `state_reason: null`, `reactions.total_count: 0`, `sub_issues_summary.total: 0`, `user.login`. The REST search result adds `author_association: "OWNER"` and `type: null`.

The kinds are present (numbers, dates, yes/no, categories), but most fields are empty or constant when the issue is opened. In that one-hour file, 213 issues were opened, 183 of them had 30 words or more, and 126 had a label. Labels differ from repository to repository, so they are not one category field. The sample issue is written in Vietnamese: the language is not fixed.

**3. Access.**

- REST search: no account needed for public data. "For unauthenticated requests, the rate limit allows you to make up to 10 requests per minute", and "the GitHub REST API provides up to 1,000 results for each search". Source: https://docs.github.com/en/rest/search/search, read 2026-12-04. So each query has to be cut into slices of at most 1,000 results.
- Other REST calls: "The primary rate limit for unauthenticated requests is 60 requests per hour." With a free personal token it is 5,000 per hour. Source: https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api, read 2026-12-04.
- GH Archive: `https://data.gharchive.org/2026-10-15-12.json.gz` and the same pattern for every hour, no account. Source: https://www.gharchive.org/, read 2026-12-04. That file was 3.9 MB and held 3,191 events. GH Archive holds only a part of the 33 million issues that the search API counts. Why is **not verified**.

**4. Id and date.** `id`, `number` with the repository name, and `created_at` are on every issue.

**5. Licence.** This is the hard problem. Issue text belongs to the user who wrote it. Source: https://docs.github.com/en/site-policy/github-terms/github-terms-of-service, section D.5, read 2026-12-04:

> "By making a repository public, you grant other Users a nonexclusive, worldwide license to use, display, perform and reproduce (by forking) Your Content through the Service as permitted by GitHub's functionality."

That licence is for use "through the Service". It does not say that anyone may copy issue text into another repository. Section D.6 says: "Whenever you add Content to a repository containing notice of a license, you license that Content under the same terms". Whether an issue counts as content added "to a repository" is **not verified**, and it would give a different licence for each repository.

The Acceptable Use Policies, section 7, allow research use only for non-personal data: "Researchers may use public, non-personal information from the Service for research purposes, only if any publications resulting from that research are open access." Source: https://docs.github.com/en/site-policy/acceptable-use-policies/github-acceptable-use-policies, read 2026-12-04.

GH Archive gives no licence for the data: "Note this repository does _not_ contain the GH Archive dataset (event archives/data). The dataset includes material that may be subject to third party rights." Source: https://github.com/igrigorik/gharchive.org (README), read 2026-12-04.

**6. Personal data.** High. Every issue is written by a named account (`user.login`, `user.id`, avatar address), and the body is free text of a private person. Fields to drop: `user`, `assignee`, `assignees`, `closed_by`, every URL that holds a login. The body can still hold names, e-mail addresses and logs.

**Verdict:** fails point 5 and point 6.

---

## (c) arXiv paper metadata

**1. Volume.** `GET https://export.arxiv.org/api/query?search_query=submittedDate:[202607010000+TO+202611302359]&start=0&max_results=1` returned `opensearch:totalResults` 184,323. Read 2026-12-04.

**2. Text and fields.** One real record, `2607.01094v1`, from that query:

| Field | Kind | Value |
|---|---|---|
| `id` | id | `http://arxiv.org/abs/2607.01094v1` |
| `title` | text | `A Model-based Testing Technique for Amazon Lex Task-based Chatbots` |
| `summary` | text | abstract of about 150 words |
| `published` | date | `2026-07-01T15:48:43Z` |
| `updated` | date | `2026-07-01T15:48:43Z` |
| `arxiv:primary_category` | category | `cs.SE` |
| `category` | category, list | `cs.SE` |
| `arxiv:comment` | free text | `16 pages, 5 figures, 19th International Conference ...` |
| `author` | list of persons | three names |

The OAI-PMH record of another paper (`2607.20587`) adds `license` (`http://arxiv.org/licenses/nonexclusive-distrib/1.0/`), `created` and `updated` as dates. `journal-ref` and `doi` as further optional fields are **not verified** (not present on the records I read).

That is two category fields and two dates. Numbers and yes/no values exist only if we derive them: the count of authors, the count of categories, the version number, or a page count parsed out of the free-text comment. This is thin for a policy that should use a mix of kinds, and the primary category is very close to what the abstract already says.

**3. Access.**

- API: the query above, no account, no key. A single query returns at most 30,000 results "in slices of at most 2000 at a time". Source: https://info.arxiv.org/help/api/user-manual.html, read 2026-12-04.
- Bulk: OAI-PMH, "the preferred way to bulk-download or keep an up-to-date copy of arXiv metadata". Source: https://info.arxiv.org/help/bulk_data.html. `https://oaipmh.arxiv.org/oai?verb=ListRecords&metadataPrefix=arXiv&from=2026-11-29&until=2026-11-30` answered HTTP 200 on 2026-12-04. Its dates are the dates of the last change, not of the first submission (the record I read was created 2026-07-22 and had datestamp 2026-11-29), so we have to filter on `created`.
- Rate limit: "make no more than one request every three seconds, and limit requests to a single connection at a time". Source: https://info.arxiv.org/help/api/tou.html, read 2026-12-04.

**4. Id and date.** The arXiv id (`2607.01094`) and `published` are on every record.

**5. Licence.** The cleanest of all five. Source: https://info.arxiv.org/help/api/tou.html, read 2026-12-04:

> "You are free to use descriptive metadata about arXiv e-prints under the terms of the Creative Commons Universal (CC0 1.0) Public Domain Declaration."

The footnote of that page: "Descriptive metadata includes information for discovery and identification purposes, and includes fields such as title, abstract, authors, identifiers, and classification terms." The licence page says the same: "A Creative Commons CC0 1.0 Universal Public Domain Dedication will apply to all metadata." Source: https://info.arxiv.org/help/license/index.html. The papers themselves (PDF and source) are not covered and we would not take them.

**6. Personal data.** Medium. The record is about a paper, but it names every author. Fields to drop: `author` (names and affiliations), and the `comment` when it names persons. Authors publish under their name on purpose, so the risk is low, but the field is of no use to us.

**Verdict:** passes all hard points, weak on point 2.

---

## (d) US Federal Register

**1. Volume.** `GET https://www.federalregister.gov/api/v1/documents.json` with `conditions[publication_date][gte]=2026-07-01` and `conditions[publication_date][lte]=2026-11-30`. For the whole window the `count` in the answer stops at 10,000. The five months counted one by one give 2,319 + 2,101 + 2,220 + 2,111 + 2,003 = **10,754**. By type: Notice 8,665; Rule 1,232; Proposed Rule 748; Presidential Document 109. Read 2026-12-04.

**2. Text and fields.** One real record, `2026-24346`, from `https://www.federalregister.gov/api/v1/documents/2026-24346.json`:

| Field | Kind | Value |
|---|---|---|
| `document_number` | id | `2026-24346` |
| `publication_date` | date | `2026-11-30` |
| `effective_on` | date | `2027-01-01` |
| `comments_close_on` | date | `null` |
| `title` | text | `Truth in Lending (Regulation Z)` |
| `abstract` | text | `The Board and the Bureau (collectively, Agencies) are publishing final rules amending the official interpretations ...` |
| `type` | category | `Rule` |
| `agencies[].name` | category, list | `Federal Reserve System`, `Consumer Financial Protection Bureau` |
| `topics` | category, list | `Advertising`, `Banks, banking`, `Consumer protection`, ... |
| `cfr_references` | category and number, list | title 12, parts 226 and 1026 |
| `page_length` | number | `6` |
| `start_page`, `end_page` | number | `76963`, `76968` |
| `significant` | yes/no | `null` |
| `docket_ids` | id, list | `Docket No. R-1907` |

Fill rates, measured on the first 1,000 documents of July and of October 2026 (2,000 in all):

- A title plus abstract of 30 words or more: 1,395 of 2,000 (70%). Of the 1,607 Notices, 1,082 have an abstract at all.
- `significant` is filled only on Rules and Proposed Rules: 157 of 369. It is `null` on all 1,607 Notices.
- `topics` and `cfr_references` are empty on all 1,607 Notices.
- `effective_on` is filled on 219 of 235 Rules. `comments_close_on` is filled on 515 of 1,607 Notices and 124 of 134 Proposed Rules.
- 121 different agencies in the July sample, 135 in the October sample.

So a Notice, which is four of five documents, has in practice: `type`, `agencies`, `page_length`, `publication_date`, and sometimes `comments_close_on`. Rules and Proposed Rules are rich, but there are only 1,980 of them in the window.

**3. Access.** The endpoint above, no account, no key. It answered with `per_page=2000`. Published rate limits are **not verified**: the documentation page `https://www.federalregister.gov/developers/documentation/api/v1` sends automated clients to a CAPTCHA page, which says: "Due to aggressive automated scraping of FederalRegister.gov and eCFR.gov, programmatic access to these sites is limited to access to our extensive developer APIs." The answers carried no rate-limit header. Bulk XML by year is at `https://www.govinfo.gov/bulkdata/FR/2026`.

**4. Id and date.** `document_number` and `publication_date` are on every record.

**5. Licence.** Source: 1 CFR § 2.6, read on 2026-12-04 through `https://www.ecfr.gov/api/renderer/v1/content/enhanced/current/title-1?part=2&section=2.6` and through `https://www.govinfo.gov/content/pkg/CFR-2025-title1-vol1/xml/CFR-2025-title1-vol1-sec2-6.xml`:

> "Any person may reproduce or republish, without restriction, any material appearing in any regular or special edition of the Federal Register."

No attribution is required. No limit on third-party text is named.

**6. Personal data.** Mostly agencies and rules, but not only. In the 2,000 sample documents, 27 titles are sanctions notices or decisions about named private persons, for example "Joan Rubinger, N.P.; Decision and Order" (`2026-15328`). Such documents must be filtered out by title and agency. No structured field in the list above holds personal data.

**Verdict:** passes all hard points, weak on point 2 for Notices.

---

## (e) openFDA recall reports

Checked because it looked like a natural fit for a sorting task. It fails on volume.

**1. Volume.** `GET https://api.fda.gov/{device|drug|food}/enforcement.json?search=report_date:[20260701+TO+20261130]&limit=1`, field `meta.results.total`: device 1,300; drug 448; food 480. Together **2,228**, below the 5,000 we need. The data was last updated on 2026-11-25. Read 2026-12-04. The device adverse event endpoint (`device/event`) has 62,206 records in the window, but those are reports about harm to patients and do not fit point 6.

**2. Text and fields.** One real record, `recall_number: "Z-2623-2026"`: `status: "Ongoing"`, `classification: "Class II"`, `product_type: "Devices"`, `voluntary_mandated: "Voluntary: Firm initiated"`, `initial_firm_notification: "Letter"`, `state: "KS"`, `country: "United States"`, `product_quantity: "1573"`, `recall_initiation_date: "20260603"`, `center_classification_date: "20260630"`, `report_date: "20260708"`, `product_description` and `reason_for_recall` as text. The texts are short: the reason of this record has 11 words.

**3. Access.** No key needed. "With no API key: 240 requests per minute, per IP address. 1,000 requests per day, per IP address." Source: https://open.fda.gov/apis/authentication/, read 2026-12-04.

**4. Id and date.** `recall_number` and `report_date`.

**5. Licence.** "unless otherwise noted, the content, data, documentation, code, and related materials on openFDA is public domain and made available with a Creative Commons CC0 1.0 Universal dedication." Source: https://open.fda.gov/license/, read 2026-12-04.

**6. Personal data.** Low: firms and products. `address_1` is a company address.

**Verdict:** fails point 1.

---

## Comparison

| Point | (a) TED, English `cn-standard` | (b) GitHub issues | (c) arXiv metadata | (d) Federal Register | (e) openFDA recalls |
|---|---|---|---|---|---|
| 1. Records in the window | 8,290 (15,661 English of all types) | 33,318,232 | 184,323 | 10,754, of which about 70% have enough text | 2,228 — **fails** |
| 2. Text of 30 words or more | 82% of the sample | 183 of 213 in one hour, language not fixed | all (abstract) | 70% of the sample | short |
| 2. Structured fields | 15 or more filled on 95% and up: categories, dates, numbers, yes/no | many, mostly empty at opening; labels differ by repository | 2 categories, 2 dates; numbers and yes/no only derived | rich on Rules (1,980); about 4 on Notices (8,665) | about 10, mostly categories and dates |
| 3. Access | API, no key; page 250; monthly bulk files | API, no key at 10 searches a minute, 1,000 results a query; GH Archive files | API and OAI-PMH, no key; 1 request per 3 seconds | API, no key; rate limit not verified | API, no key; 1,000 requests a day |
| 4. Id and date | `publication-number`, `publication-date` | `id`, `created_at` | arXiv id, `published` | `document_number`, `publication_date` | `recall_number`, `report_date` |
| 5. Licence for a public frozen copy | "can be freely reused, for commercial or non-commercial purposes" | no licence for copies outside GitHub — **fails** | CC0 1.0 | "reproduce or republish, without restriction" | CC0 1.0 |
| 6. Personal data | low after we drop contact and winner fields | high — **fails** | author names on every record | low; some notices name private persons | low |

## Ranked recommendation

1. **TED, English `cn-standard` notices.** It is the only source that is strong on point 2: many filled fields of all four kinds, on records whose text does not simply repeat the fields. Volume is 1.7 times the minimum, access is anonymous, and the reuse sentence is explicit.
2. **US Federal Register.** The freest licence and enough volume. But a policy over its fields either uses only the 1,980 Rules and Proposed Rules, or works with about four fields on Notices. If TED is rejected, take this one and accept a simpler policy.
3. **arXiv metadata.** CC0 and very large. The fields are too few for a hidden policy with a mix of kinds, and the category can be guessed from the abstract, which makes the task a topic classification, not a policy.
4. **GitHub issues.** Not usable for a public frozen copy: no licence for the text, and the records are written by private persons.
5. **openFDA recalls.** Not usable: 2,228 records in the window.

### Risks of the first choice

- **Margin.** 8,290 is above 5,000, but a filter on text length (82%) and on a filled estimated value (68%) brings it near 4,600. Adding the other English competition types (`cn-social`, `pin-*`) or dropping the value filter restores the margin.
- **Skew of origin.** About two of three English notices come from Norway and Ireland. The text style and the buyers repeat. A policy that uses `buyer-country` would mostly split Norway from Ireland.
- **List values.** Lot fields are lists, and 14% of the sampled `cn-standard` notices have more than one lot. The policy must use the procedure-level fields (`*-proc`) or state a rule for lists.
- **Gaps.** The estimated value is missing on about one third of the notices, and its currency differs (EUR, NOK, SEK, DKK). Two yes/no fields are nearly constant.
- **Personal data in free text** of a description is possible and not measured.

## Not verified

- That `paginationMode: ITERATION` of the TED API reaches all 8,290 records. I fetched one page of 250.
- That TED's fair-usage limits (700 requests a minute) also apply to `api.ted.europa.eu`. The API documentation names no limit.
- The exact meaning of TED's `official-language=ENG` filter. I took it from the field name and from the sample, where all records I looked at had English text.
- How often a TED description names a private person or holds an e-mail address.
- The fill rates and value spreads of TED and the Federal Register. They come from spot samples (750 and 2,000 records), not from the full window.
- That TED keeps the 8,290 records unchanged over time. I read no statement on removal or change of published notices.
- The Federal Register's published rate limits and page cap. Its documentation pages are behind a CAPTCHA for automated clients.
- Whether a GitHub issue counts as content added "to a repository" under section D.6 of the GitHub terms.
- Why a GH Archive hour file holds far fewer issues than the GitHub search API counts.
- `journal-ref` and `doi` as arXiv metadata fields: not present on the records I read.
- The text of Commission Decision 2011/833/EU itself. I read only the TED legal notice that refers to it.

## Working files

Raw API answers and downloaded pages are in the session scratchpad, not in the repo: `/var/home/emil/.cache/claude-tmp/claude-1000/-var-home-emil-dev-ai-platform/acf18dcf-5501-416f-93b3-09c5a8afcfc9/scratchpad/rs` (a reboot can clear it). No file of the repo was changed, nothing was committed, and no request carried a name, an e-mail address or a project name (client name `research-client/1.0`).
