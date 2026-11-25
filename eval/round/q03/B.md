# How Hypothesis, Google Docs and GitHub anchor comments, and what happens when documents change

## Summary

- **Hypothesis** stores several descriptions of each passage: an XPath range, character offsets, and the quote with 32 characters of context each side. On each page load it tries these in turn, then falls back to fuzzy text search. If nothing matches, it is listed as "Unanchored".
- **Google Docs** ties a comment to a range in its own editor model, readable through the Docs API since September 2026. Google does not document what happens when that text changes. Third parties report it is resolved or shown as "Original content deleted".
- **GitHub** ties a review comment to a commit, file and line. When a push changes that line, the comment becomes "outdated": it leaves the inline diff but stays in the Conversation tab.

Prior art runs from Engelbart's NLS and Xanadu to the 2017 W3C Web Annotation model.

## Comparison of the three systems

| | Hypothesis | Google Docs | GitHub pull requests |
|---|---|---|---|
| What the anchor stores | XPath range, text offsets, quote with prefix and suffix | Editor-internal range or ranges, plus a quote snapshot | Commit SHA, file path, line, side, diff hunk |
| How the document is identified | URL, canonical link, DOI, PDF fingerprint | The file itself | Repository, pull request and commit |
| When text changes | Re-found on each load, exact match first, then fuzzy | Not documented by Google | Line comments on changed lines become "outdated" |
| When the anchor is lost | "Unanchored" tab, quote struck through | Reported as resolved or "Original content deleted" (third-party reports) | Shown only in Conversation, flagged Outdated |
| Re-attachment after the source moves | Fuzzy search, which can land on the wrong passage | Unknown | Not done across force-push or rebase (user reports) |

## Hypothesis

**Identifying the document.** For HTML, Hypothesis treats pages that share a `rel=canonical` link as one document. It does not do this for pages that share a `rel=alternate` link. It also aliases URLs to DOIs, the persistent identifiers used for scholarly papers ([help page](https://web.hypothes.is/help/how-hypothesis-interacts-with-document-metadata/)). For PDFs, the client uses the file's embedded "File Identifier", or a content hash if the file has none. It stores this as a `urn:x-pdf:` identifier alongside the URL, and leaves out the URL for local `file://` PDFs ([pdf-metadata.ts](https://github.com/hypothesis/client/blob/main/src/annotator/integrations/pdf-metadata.ts)). Hypothesis says this lets annotations sync across copies of one PDF served from different places ([help page](https://web.hypothes.is/help/how-hypothesis-interacts-with-document-metadata/)).

**Selectors stored.** A selector is one description of where the passage sits. Hypothesis stores three for HTML ([api.ts](https://github.com/hypothesis/client/blob/main/src/types/api.ts)):

- **RangeSelector**: XPaths to the start and end elements, plus character offsets inside them.
- **TextPositionSelector**: UTF-16 offsets into the page body's text.
- **TextQuoteSelector**: the exact text, with an optional prefix and suffix.

The client still captures 32 characters of context on each side. Commits dated May 2026 turn each `<br>` into a space in the quote and its context ([types.ts](https://github.com/hypothesis/client/blob/main/src/annotator/anchoring/types.ts)).

**Re-attachment order for HTML.** The client tries the selectors in this order: Range, then Position, then Quote, then MediaTime. The Position start is passed on as a hint about where to look. A Range or Position result is rejected unless its text equals the stored quote ([html.ts](https://github.com/hypothesis/client/blob/main/src/annotator/anchoring/html.ts)).

Quote matching runs in two steps ([match-quote.ts](https://github.com/hypothesis/client/blob/main/src/annotator/anchoring/match-quote.ts)):

1. It looks for exact matches.
2. If there are none, it runs an approximate search with the `approx-string-match` library. The search allows up to min(256, quote length ÷ 2) errors.

Each candidate gets a weighted score: quote similarity 50, prefix 20, suffix 20, and closeness to the hint 2. The best-scoring candidate wins. There is no minimum score.

**PDF and EPUB.**

- For PDFs, the client stores Position, Quote and Page selectors. It tries the position first and checks it against the quote. It then uses a cached match. Last, it searches page by page, starting near the hinted position ([pdf.ts](https://github.com/hypothesis/client/blob/main/src/annotator/anchoring/pdf.ts)).
- PDF matching ignores whitespace, because different PDF viewers extract spacing differently. The page search stops early only on an exact quote plus an exact prefix or suffix ([pdf.ts](https://github.com/hypothesis/client/blob/main/src/annotator/anchoring/pdf.ts)).
- For EPUBs in VitalSource, the client anchors as HTML within each chapter. It adds an EPUBContentSelector, which holds the chapter URL and a CFI (a standard EPUB location reference), plus page numbers where available ([vitalsource.ts](https://github.com/hypothesis/client/blob/main/src/annotator/integrations/vitalsource.ts)).

**History.** Hypothesis first used the anchoring from the OKFN Annotator project, which saved only XPaths and string offsets and broke when page structure changed ([2013 blog](https://web.hypothes.is/blog/fuzzy-anchoring/)). The April 2013 "fuzzy anchoring" design added the three selectors and four strategies. Its fuzzy step was "context-first": find the prefix and suffix, then compare the text between them against an acceptance threshold. That version used a fork of Google's diff-match-patch library ([2013 blog](https://web.hypothes.is/blog/fuzzy-anchoring/)). The current code uses `approx-string-match` instead.

**Orphans.** An annotation is flagged as an orphan when every target has selectors but none resolves to a place in the document. Page notes, which have no selectors, are never orphans ([guest.ts](https://raw.githubusercontent.com/hypothesis/client/refs/heads/main/src/annotator/guest.ts)). Before client 1.2.0 (March 2017), orphans were hidden. That release added an Orphans tab ([blog](https://web.hypothes.is/blog/showing-orphaned-annotations/)). The tab is now called "Unanchored". Annotations there are not deleted, and the original quote is shown struck through ([help](https://web.hypothes.is/help/what-are-unanchored-annotations/)).

**How well it works.**

- Aturban, Nelson and Weigle studied 20,953 annotations (arXiv, December 2015). About 22% could no longer attach to their live pages. Only about 12% of those could be reattached from web archives, and 53% of attached annotations were at risk if their pages changed ([arXiv](https://arxiv.org/abs/1512.06195)).
- Their TPDL 2015 version used 6,281 annotations and reported 27%, 3.5% and 61% ([Springer](https://link.springer.com/chapter/10.1007/978-3-319-24592-8_2)).
- Fuzzy matching can also succeed wrongly. A July 2026 issue showed an annotation re-attached to a lookalike sentence in another paragraph. A former developer called this a precision/recall trade-off, and the issue was closed in November 2026 with no code change ([issue 7571](https://github.com/hypothesis/client/issues/7571)).
- A 2019 test found annotations that failed to anchor yet were not shown as orphans, because inserting highlights changed the page. A November 2020 pull request fixed this ([backlog 954](https://github.com/hypothesis/product-backlog/issues/954)).

## Google Docs

**Official model, Docs API.** The Docs API added comment support in preview on 7 July 2026, and it became generally available on 30 September 2026 ([release notes](https://developers.google.com/workspace/docs/release-notes)).

- To create a comment, you send `InsertCommentRequest` with the comment text and an anchor location such as a start and end index range ([guide](https://developers.google.com/workspace/docs/api/how-tos/suggestions)).
- Each document tab exposes `commentAnchors` keyed by anchor ID. One anchor can cover several ranges and be shared by several threads ([reference](https://developers.google.com/workspace/docs/api/reference/rest/v1/documents)).
- Each thread keeps `plainTextQuote`, a snapshot of the quoted text taken when the comment was created, separate from the live anchor ([reference](https://developers.google.com/workspace/docs/api/reference/rest/v1/documents)).
- Comment saves are separate from text edits. A batch can commit text changes while its comments fail to save ([guide](https://developers.google.com/workspace/docs/api/how-tos/suggestions)).

**Drive API.** The Drive comment resource has `anchor`, a JSON string describing a region, and `quotedFileContent`, the text being commented on ([reference](https://developers.google.com/workspace/drive/api/reference/rest/v3/comments)).

- For comments made in the Docs editor, `anchor` holds opaque editor-internal data that the Drive API cannot resolve ([guide, Sept 2026](https://developers.google.com/workspace/drive/api/guides/manage-comments)).
- Anchored comments created through the Drive API are saved, but the editors treat them as unanchored ([same guide](https://developers.google.com/workspace/drive/api/guides/manage-comments)).
- The October 2025 version of the guide contradicted itself. It said editors ignore API anchors, but its own code sample suggested anchoring Docs comments by "line" and "revision" ([archive](https://web.archive.org/web/20251114191557/https://developers.google.com/workspace/drive/api/guides/manage-comments)).
- In 2020 the anchor format held a revision ID and an array of regions ([archive](https://web.archive.org/web/20210219043150/https://developers.google.com/drive/api/v3/manage-comments)).
- For non-Docs files, regions can be `rect` (images and PDFs), `page`, `time`, `txt`, `line` or `matrix` ([classifiers](https://developers.google.com/workspace/drive/api/guides/ref-region-classifiers)). Unanchored comments are not shown on PDFs in the Drive previewer ([guide](https://developers.google.com/workspace/drive/api/guides/manage-comments)).

**Editor behaviour when text changes.** Google's help page covers only how to create a comment ([help](https://support.google.com/docs/answer/65129?hl=en)). Everything else comes from outside Google:

- Ink & Switch tested Word, Google Docs and Pages. In all three, text typed at the start or end of a comment goes outside the comment span ([Peritext](https://www.inkandswitch.com/peritext/)).
- A how-to site says deleting the anchored text auto-resolves the comment, which can be reopened from comment history ([Digitash, Sept 2026](https://digitash.com/google/docs/google-docs-stop-automatically-deleting-comments-resolved-history/)).
- Developers report that comments created through the Drive API show "Original content deleted" in the editor ([cli #169](https://github.com/googleworkspace/cli/issues/169)). They also report that only internal `kix.` anchors highlight text inline ([gogcli #1160](https://github.com/openclaw/gogcli/issues/1160)).

**Collaboration model.** Google Docs uses operational transformation (OT), in which each edit is adjusted against concurrent edits by others. No Google source explains how comment anchors take part in this. ProseMirror's author argues that in OT systems built on plain offsets, mapped ranges such as annotations cannot be guaranteed to converge for all users ([Haverbeke, 2020](https://marijnhaverbeke.nl/blog/collaborative-editing-cm.html)).

## GitHub

**Stored fields.** A review comment sits on part of the unified diff. It is distinct from commit comments and from ordinary pull request comments ([REST](https://docs.github.com/en/rest/pulls/comments)).

- It stores `commit_id` and `original_commit_id`.
- It stores `line`, `start_line`, `side` and `start_side`, each with an `original_*` copy, plus `position`, `original_position` and `diff_hunk`.
- `line` is the file line, or the last line of a range. It is required unless `subject_type` is `file`. `side` is LEFT for deleted lines and RIGHT for added or context lines ([REST](https://docs.github.com/en/rest/pulls/comments)).
- `position`, an offset into the diff, is "closing down" in REST. GraphQL lists it for removal on 2023-10-01, yet still documents it ([GraphQL](https://docs.github.com/en/graphql/reference/pulls)).
- Multi-line comments reached the API in October 2019 ([changes](https://developer.github.com/changes/2019-10-03-multi-line-comments/)). File-level comments became generally available on 11 April 2023 ([changelog](https://github.blog/changelog/2023-04-11-commenting-on-files-in-a-pull-request-is-now-generally-available/)).

**Outdated comments.** GitHub warns that a comment made against an older commit "may" become outdated if a later commit modifies that line ([REST](https://docs.github.com/en/rest/pulls/comments)). GraphQL exposes `isOutdated` on threads but does not give the rule that sets it ([GraphQL](https://docs.github.com/en/graphql/reference/pulls)). Other sources fill in the behaviour:

- A GitHub staff member said in 2019 that a comment whose line changed is deliberately hidden from "Files changed", because tools cannot tell if it still applies. It remains in Conversation, flagged Outdated ([discussion 23138](https://github.com/orgs/community/discussions/23138)).
- An October 2026 observation found that REST `position` becomes null when the line leaves the current diff. `original_position` and `diff_hunk` keep the original anchor ([gh-lazy](https://github.com/gizmo385/gh-lazy/issues/390)).
- Users report that comments on unchanged lines stay current. File-level comments, however, all go outdated after any push ([discussion 86527](https://github.com/orgs/community/discussions/86527)).

**Force-push and rebase.** Users report that rebasing hides comments on the old commits ([isaacs/github #443](https://github.com/isaacs/github/issues/443)). A 2021 feature request asks GitHub to carry comments forward to force-pushed versions, which implies GitHub did not do this then ([discussion 3478](https://github.com/orgs/community/discussions/3478)).

**Tabs.** You can reply from either tab. The Conversations menu in "Files changed" lists unresolved, resolved and outdated threads ([Docs](https://docs.github.com/en/pull-requests/how-tos/review-pull-requests/commenting-on-a-pull-request)). The new "Files changed" page, previewed in September 2025, allows comments on any line. GitHub said this "changes the positioning logic for comments in general" ([changelog](https://github.blog/changelog/2025-09-25-pull-request-files-changed-public-preview-now-supports-commenting-on-unchanged-lines/)).

**Commit comments and issues.** Commit comments belong to a commit, cannot be resolved, and left pull request timelines in August 2022 ([changelog](https://github.blog/changelog/2022-08-04-commit-comments-no-longer-appear-in-the-pull-request-timeline/)). They anchor by path and diff `position`, and their `line` parameter is the one being retired, the reverse of review comments ([REST](https://docs.github.com/en/rest/commits/comments)). No source shows line anchoring on Issues or Discussions.

## Prior art

| Date | System or work | Anchor technique | Handling of edits |
|---|---|---|---|
| 1960s–70s (described 2001) | Engelbart NLS/Augment | Hierarchical addresses plus statement IDs (NIDs) | Addresses point to the wrong item when content moves; NIDs follow the item ([Kim](https://eekim.com/software/purple/purple.html)) |
| c. 1999 account | Nelson, Xanadu | Permanent IDs for content; links kept outside the text | A link stays on the surviving characters after edits ([Nelson](https://xanadu.com.au/ted/XUsurvey/xuDation.html)) |
| 1993 | NCSA Mosaic group annotations | Server-held notes with links inserted into the page | Protocol deprecated in Sept 1993 ([NCSA](http://www.softlab.ntua.gr/facilities/documentation/www/Mosaic-Docs-2.4/group-annotations.html)) |
| c. 1995 | ComMentor (Stanford) | Shortest unique substring plus context | Unique strings can stop being unique as a document grows ([Phelps & Wilensky](http://web.archive.org/web/20020119235303/http://www9.org/w9cdrom/312/312.html); [paper](https://www.w3.org/Collaboration/Workshop/Proceedings/P11.html)) |
| 1998 | CritLink (Yee) | URL fragment that searches for a run of words | Unaffected by edits elsewhere in the page ([Yee](http://web.archive.org/web/20011202065214/http://crit.org/~ping/ht98.html)) |
| 1999–2001 | Third Voice | Not documented | Discontinued in 2001 ([Wired](https://www.wired.com/2001/04/third-voice-trails-off/)) |
| 2000 | Phelps & Wilensky, "Robust Intra-document Locations" | Unique ID, then structural tree walk, then context text | 742 of 754 annotations re-attached in an informal self-test ([paper](http://web.archive.org/web/20020119235303/http://www9.org/w9cdrom/312/312.html)) |
| 2000/2001 | Brush, Bargeron, Gupta, Cadiz (CHI 2001) | User study of expectations | Studied reactions to lost annotations ([MSR](https://www.microsoft.com/en-us/research/publication/robust-annotation-positioning-in-digital-documents/)) |
| 2001 | Brush & Bargeron, Keyword Anchoring | Unique nearby words | Tracks those words across versions ([MSR](https://www.microsoft.com/en-us/research/publication/robustly-anchoring-annotations-using-keywords/)) |
| 2001 | W3C Annotea | XPointer (a W3C syntax for addressing parts of XML) | Orphans detected and the user is warned; pointers can silently mislocate ([paper](https://www.w3.org/2001/Annotea/Papers/www10/annotea-www10.html)) |
| Filed 2008 | Adobe patent US9418054 | Position plus context text | Searches the paragraph, then the page, then the whole document ([patent](https://patents.google.com/patent/US9418054)) |
| 2017 | W3C Web Annotation Data Model | TextQuote, TextPosition, XPath, Range and other selectors | Recommends several selectors; warns offsets are brittle ([W3C](https://www.w3.org/TR/annotation-model/)) |
| 2023 draft | Text fragments `#:~:text=` | Quote with prefix and suffix in the URL | Links "rot" when the text changes ([WICG](https://wicg.github.io/scroll-to-text-fragment/)) |

Text fragments were modelled on TextQuoteSelector and first shipped in Chrome M80 ([explainer](https://github.com/wicg/scroll-to-text-fragment)). Caniuse lists support in Chrome 81+, Edge 83+, Safari 16.1+ and Firefox 131+, noting open Firefox bugs ([caniuse](https://caniuse.com/url-scroll-to-text-fragment)).

## Parallels in other tools

**Code review.**

- **Gerrit** 3.4 ports unresolved comments to newer patch sets. If it cannot compute a new position, it falls back to a file-level comment ([docs](https://gerrit-review.googlesource.com/Documentation/user-porting-comments.html); [3.4 notes](https://www.gerritcodereview.com/3.4.html)).
- **Phabricator** ports inline comments forward "aggressively" as pale "ghost" comments, and admits some land in unexpected places ([docs](https://secure.phabricator.com/book/phabricator/article/differential_inlines/)).
- **GitLab** pins diff notes to base, start and head commit SHAs plus old and new lines ([API](https://docs.gitlab.com/api/discussions/)). It can auto-resolve threads whose lines a push changes ([docs](https://docs.gitlab.com/user/project/merge_requests/)).

**Word processors.**

- **Word** anchors comments with `commentRangeStart` and `commentRangeEnd` elements in the file ([Open XML](https://learn.microsoft.com/en-us/dotnet/api/documentformat.openxml.wordprocessing.commentrangestart)). Community answers say deleting the anchored text deletes the comment unless Track Changes is on ([Q&A](https://learn.microsoft.com/en-us/answers/questions/5298432/how-to-stop-comments-being-deleted-when-anchored-t)).
- **Quip**: a user report says replacing a section through the API detaches its comments ([issue](https://github.com/quip/quip-api/issues/91)).
- **Etherpad**: a comments plugin shows each comment only in revisions where its text exists ([plugin](https://github.com/ether/ep_comments_page)).

**Collaborative-editing libraries.** These attach positions to characters, not to numeric offsets:

- **Yjs** relative positions ([docs](https://docs.yjs.dev/api/relative-positions)).
- **Automerge** cursors and marks, where each mark has a set "expand" behaviour at its edges ([cursor](https://automerge.org/automerge/api-docs/js/functions/getCursor.html); [marks](https://automerge.org/docs/reference/documents/rich-text/)).
- **Fluid Framework** interval collections, recommended for comment threads ([Fluid](https://fluidframework.com/docs/data-structures/sequences)).
- **Peritext**, which keeps anchors on deleted characters ([Peritext](https://www.inkandswitch.com/peritext/)).
- **ProseMirror** `inclusive` marks, which control whether a mark grows when you type at its edge ([ProseMirror](https://prosemirror.net/docs/ref/)).

## What is uncertain

- **Google Docs editor behaviour.** Google has not documented how comment ranges grow, shrink or move with edits. Third-party sources disagree on what deletion does, and on what causes "Original content deleted" ([cli #169](https://github.com/googleworkspace/cli/issues/169)). No source links anchors to OT.
- **GitHub's "outdated" rule.** The exact rule is undocumented. So is whether GitHub ever re-anchors after a force-push, and how the new "Files changed" page changed positioning. The removal status of `position` is unclear.
- **Hypothesis.** It is not known when diff-match-patch was replaced, or whether the client re-anchors when a live page changes after loading. No independent re-anchoring benchmark newer than 2015 exists, and the two versions of that study disagree.
- **Early systems.** How Third Voice and Mosaic located notes inside a page is not documented. NLS details rest on a 2001 secondary source. Only the abstract of the CHI 2001 study was available.
- **Text-fragment support.** Some reports place full Safari support later than 16.1, and Firefox support as partial.
- **Other tools.** The porting algorithms of Gerrit, Phabricator and GitLab are not published. Microsoft has not documented how Word keeps comment anchors during co-authoring.
