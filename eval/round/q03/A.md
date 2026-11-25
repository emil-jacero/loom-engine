# How Hypothesis, Google Docs and GitHub keep comments attached when a document changes

Each product anchors comments in a different way. **Hypothesis** stores several descriptions of the selected passage: a DOM path, character offsets, and the quoted text with about 32 characters of context on each side. It does not control the page, so each time the page loads it tries those descriptions in order and falls back to fuzzy text search. If nothing matches, the annotation becomes an "orphan." **Google Docs** owns its document model. Comment ranges are positions that the editor updates as edits arrive, so a comment follows its text when the text moves. Anchors set from outside through the Drive API are fixed and never move. **GitHub** ties a review comment to a line on one side of a diff at a specific commit. It never moves the comment. Once a later commit changes that line, the comment is marked "outdated." Earlier systems from 1989 to 2022 explored all three approaches.

## The three approaches compared

| | Hypothesis | Google Docs | GitHub pull requests |
|---|---|---|---|
| Who controls the document | A third party (any web page or PDF) | The platform | The platform, through Git commits |
| What is stored | Several selectors: Range (XPath), TextPosition, TextQuote (exact text plus prefix and suffix) ([Hypothesis, 2013](https://web.hypothes.is/blog/fuzzy-anchoring/)) | A `CommentAnchor` with an `anchorId` and one or more `ranges` ([Docs API reference](https://developers.google.com/workspace/docs/api/reference/rest/v1/documents)) | `commit_id`, `line`, `side`, `start_line`, `start_side`; the older `position` is a diff offset ([GitHub REST](https://docs.github.com/en/rest/pulls/comments)) |
| How it re-attaches | Re-resolves the selectors on every load, with fuzzy matching as a fallback | Ranges are shifted as edits are applied, much like cursors | It doesn't; the comment stays on its original diff |
| When the anchor can't be kept | Orphan, now listed as "Unanchored Annotations" ([Hypothesis, 2025](https://web.hypothes.is/blog/stay-connected-to-every-annotation-with-unanchored-annotations/)) | Not documented (see the last section) | Marked "outdated" when the anchored line changes ([GitHub changelog, 2018](https://github.blog/changelog/2018-09-25-precision-review-comment-outdating/)) |
| Main risk | Attaching to the wrong text, or losing the anchor after heavy edits | Anchors created outside the editor (Drive API) don't follow edits | Discussion becomes separated from the current code |

## Hypothesis: describe the passage several ways, find it again later

Hypothesis cannot see edits as they happen. A web page can change on the server between visits, so the anchor has to describe the passage well enough to find it again.

**What is stored.** The April 2013 "Fuzzy Anchoring" post describes three selectors ([Hypothesis](https://web.hypothes.is/blog/fuzzy-anchoring/)):

- a RangeSelector: start and end XPaths plus offsets, inherited from the Open Knowledge Foundation's Annotator project;
- a TextPositionSelector: start and end character offsets in the page's full text;
- a TextQuoteSelector: the exact selected text plus a 32-character prefix and suffix.

These match the selector types later standardized in the W3C Web Annotation Data Model. That became a W3C Recommendation on 23 February 2017. It also defines CSS, XPath, Fragment, DataPosition and SVG selectors, a `refinedBy` chain, and "State" objects such as TimeState that pin the version of the resource being annotated ([W3C](https://www.w3.org/TR/annotation-model/)). The spec says publishers may give several selectors for the same target to improve the chance it can be found later. It calls TextPositionSelector "very brittle" and recommends pairing it with a State ([W3C](https://www.w3.org/TR/annotation-model/)).

**How it re-attaches.** The 2013 design tries four strategies in order ([Hypothesis](https://web.hypothes.is/blog/fuzzy-anchoring/)):

1. Resolve the XPath range and check that the text there matches the stored quote.
2. Use the global character offsets and check the quote again.
3. Fuzzy-search near the expected position for the prefix, then the suffix, and accept the text between them if it is close enough to the stored quote (the post gives no numeric threshold).
4. Fuzzy-search the whole document for the quote.

Strategies 1 and 2 fail on structural or text edits. Strategies 3 and 4 tolerate small edits. The matching used a modified version of Google's diff-match-patch library, which applies Bitap search and Myers diff ([Hypothesis](https://web.hypothes.is/blog/fuzzy-anchoring/)).

Later, Hypothesis used the `dom-anchor-text-quote` library. That library uses the prefix and suffix to choose between multiple matches and prefers matches near a position hint ([npm](https://npmjs.com/package/dom-anchor-text-quote)). Hypothesis then switched to an `approx-string-match` implementation, which was "a lot faster in the worst case" when many selectors match only after significant edits ([Apache Annotator issue](https://www.github.com/apache/incubator-annotator/issues/83); [mailing list](https://mail-archive.com/dev@annotator.incubator.apache.org/msg00593.html)).

**Which document an annotation belongs to.** Before anchoring, Hypothesis has to decide that two copies are the same document. For PDFs it uses a fingerprint taken from the file's trailer ID, or an MD5 hash when there is none, and records it as `urn:x-pdf:<hash>`. Annotations therefore follow copies of a PDF but not edited variants ([Hypothesis help](https://web.hypothes.is/help/how-to-establish-or-avoid-document-equivalence-in-the-hypothesis-system/); [PDF fingerprinting](https://seanh.github.io/2017/11/22/pdf-fingerprinting/)). DOIs and `citation_pdf_url` metadata link the HTML and PDF versions of an article ([Hypothesis](https://web.hypothes.is/?p=8642)).

**When the document changes too much.** An orphan is an annotation that has "lost the text it was originally anchored to," usually after substantial page changes. In November 2025 Hypothesis grouped orphans, together with threads whose top annotation is missing, into one "Unanchored Annotations" category ([Hypothesis](https://web.hypothes.is/blog/stay-connected-to-every-annotation-with-unanchored-annotations/)). The annotation is kept and shown separately. It is not deleted or forced onto other text.

## Google Docs: the editor moves the anchors

Google Docs controls every edit, so it doesn't need to search for text again. Its collaborative editor, rebuilt in 2010, uses operational transformation (OT), "the algorithm that handles these position shifts" when people edit at the same time. One example in Google's write-up moves a pending insertion "by 5 characters to make room for the other person's text" ([Google, 2010](https://cloud.googleblog.com/2010/09/whats-different-about-new-google-docs.html?version=v1)). Comment ranges appear to follow the same rule. Google's 2010 tips said that when you move highlighted text, "the comments will follow the text" ([Google Drive Blog, 2010](https://drive.googleblog.com/2010/05/tips-tricks-comments-in-google-documents.html)). The editor's internal anchor format is not published.

**Two APIs, two kinds of anchor.**

- **Drive API (older and generic).** An anchor is an application-defined JSON string with a revision ID and a region, for example a `line` or `txt` classifier, or `rev: head`. Google warns that "anchors are immutable, and their position relative to the content of a document cannot be guaranteed between revisions." It recommends anchors only for content that doesn't change, such as images or read-only files. Docs, Sheets and Slides show these comments as unanchored ([Drive API guide](https://developers.google.com/workspace/drive/api/guides/manage-comments)). Developers complained about this for years ([Apps Script community](https://groups.google.com/g/google-apps-script-community/c/OziLHQJz_K8)).
- **Docs API (2026).** `InsertCommentRequest` takes a `range` with `startIndex` and `endIndex` inside `documents.batchUpdate`. Indexes are reliable only when the document is read in `SUGGESTIONS_INLINE` mode ([Docs API guide](https://developers.google.com/workspace/docs/api/how-tos/suggestions)). The document resource exposes `CommentAnchor` objects (an `anchorId` plus `ranges`), filled in when `commentsViewMode` includes comments ([reference](https://developers.google.com/workspace/docs/api/reference/rest/v1/documents)). The feature was a Developer Preview on 7 July 2026 and became Generally Available on 30 September 2026 ([release notes](https://developers.google.com/workspace/docs/release-notes?hl=en); [Workspace Updates](https://workspaceupdates.googleblog.com/2026/09/programmatic-comment-and-suggestion.html)). Unlike Drive API anchors, comments created this way live inside the editor's model, so they presumably move with edits.

Resolved comments "remain accessible in your original document" and can be reopened ([Docs Help](https://support.google.com/docs/answer/65129?hl=en)).

## GitHub: a line in a diff at one commit

A pull request review comment names a commit and a location in that commit's diff. Originally that location was `position`, an offset counted down from the first `@@` hunk header, which "continues to increase through lines of whitespace and additional hunks" ([GitHub REST](https://docs.github.com/en/rest/pulls/reviews)). That parameter "is closing down." Clients should now send:

- `line` (the line in the file);
- `side` (`LEFT` or `RIGHT`, meaning the old or new version);
- `start_line` and `start_side` for multi-line ranges;
- `subject_type: file` for comments on a whole file ([GitHub REST](https://docs.github.com/en/rest/pulls/comments)).

Responses also include `original_line`, `original_position` and `original_start_line`, which keep the comment's first location.

**When the code changes.** GitHub doesn't move a comment to the line's new location. The API warns that commenting on anything but the latest commit "may render your comment outdated if a subsequent commit modifies the line" ([GitHub REST](https://docs.github.com/en/rest/pulls/comments)). A September 2018 change narrowed the rule so that "the exact line of code that anchors the comment must change to outdate the conversation." Before that, nearby edits were enough ([changelog](https://github.blog/changelog/2018-09-25-precision-review-comment-outdating/)). In October 2018 GitHub also stopped auto-collapsing comments when surrounding code changed ([changelog](https://github.blog/changelog/2018-10-30-outdated-comments)). Outdated threads stay in the Conversation tab next to the old code snippet, behind "Show outdated." Users report that they sometimes disappear from "Files changed" ([community](https://github.community/t/review-comments-not-shown-in-files-changed-if-a-commit-affects-the-comments-associated-line/1867); [discussion](https://Www.github.com/orgs/community/discussions/30638)). Bitbucket uses a similar "outdated" model ([Atlassian Jira](https://jira.atlassian.com/browse/BSERV-4186)).

Gerrit is a useful comparison because it tries to move comments. Its "ported comments" recompute a comment's line on each new patchset. Ported comments "are not copies of the comment but the comment simply shown in another place." If the line can't be mapped, the comment becomes a file-level comment. If no matching file exists, the comment stays at its original location. Resolved comments are not ported ([Gerrit docs](https://gerrit.googlesource.com/gerrit/+/HEAD/Documentation/user-porting-comments.txt)). The mapping is built from diff hunks and drops positions that run into conflicts ([Gerrit commit](https://gerrit.googlesource.com/gerrit/+/9c38d22cc23836605a8ffb1d3abc34b9e2d9fe57)).

## Prior art

| Year | Work | Contribution |
|---|---|---|
| 1989 | Ellis & Gibbs, GROVE / dOPT ([BibSLEIGH](https://bibtex.github.io/SIGMOD-1989-EllisG.html)) | Operational transformation: lock-free concurrent editing that shifts positions, which Google Docs builds on ([Wikipedia](https://www.wikipedia.org/wiki/Operation_Transformation)). Cormack later showed dOPT was incorrect ([Waterloo TR](https://cs.uwaterloo.ca/research/tr/1995/08/dopt.pdf)) |
| 1995–97 | ComMentor (Stanford: Röscheisen, Mogensen, Winograd) | Shared, server-backed annotations placed at specific locations on arbitrary web pages, shown with markers inside the page ([CHI '95](https://chi1995.chistatic.hosting.acm.org/proceedings/shortppr/cmn_bdy2.htm); [WWW95](https://archives.iw3c2.org/www3/proceedings/papers/88/TR/WWW95.html)) |
| 1998–2000 | Phelps & Wilensky, Multivalent Documents and "Robust intra-document locations" | Locations built to survive document edits ([dissertation TOC](https://digicoll.lib.berkeley.edu/record/137502/files/CSD-98-1026.pdf); [Crossref](https://api.crossref.org/works/10.1016%2FS1389-1286%2800%2900043-8)). The companion "robust hyperlinks" add a five-word content signature to a URL ([Berkeley TR](https://www2.eecs.berkeley.edu/Pubs/TechRpts/2000/5442.html)) |
| 1999 | Third Voice | Consumer browser plug-in for public notes on selected page text. Website owners objected ([Wikipedia](https://en.wikipedia.org/wiki/Third_Voice); [MIT Tech Review](https://www.technologyreview.com/1999/09/01/102176/taking-back-the-web/)) |
| 2000–01 | Brush, Bargeron, Gupta, Cadiz (Microsoft Research) | User studies on what people expect when annotated documents change ([CHI 2001](https://bibtex.github.io/CHI-2001-BrushBGC.html); [MSR](https://www.microsoft.com/en-us/research/publication/robust-annotation-positioning-in-digital-documents/)) |
| 2001 | Brush & Bargeron, Keyword Anchoring | Anchors on unique nearby words rather than document structure, so it works across formats ([MSR-TR-2001-107](https://www.microsoft.com/en-us/research/?p=152574)) |
| 2001–02 | W3C Annotea / Amaya | XPointer anchors. Concluded that "orphan annotations" are better than "misleading annotations" ([W3C slide](https://www.w3.org/2001/Talks/www10-Annotea-kahan/slide5-3.html); [list](https://lists.w3.org/Archives/Public/www-annotation/2002JulDec/0097.html)) |
| 2013–17 | Open Annotation → W3C Web Annotation | Standard selectors and states ([W3C](https://www.w3.org/TR/annotation-model/)); Hypothesis discussed fuzzy anchoring on the Open Annotation list ([list](https://lists.w3.org/Archives/Public/public-openannotation/2013Feb/0163.html)) |
| 2020 | Text Fragments (`#:~:text=prefix-,start,end,-suffix`) | A quote-plus-context anchor carried in a URL, shipped in Chrome 80 ([WICG](https://github.com/WICG/scroll-to-text-fragment); [MDN](https://developer.mozilla.org/en-US/docs/Web/URI/Reference/Fragment/Text_fragments)) |
| 2022 | Peritext (Ink & Switch) | CRDT for rich text that treats comments as inline marks tied to stable character IDs ([Ink & Switch](https://inkandswitch.com/peritext/); [Kleppmann](https://martin.kleppmann.com/2022/11/08/peritext-rich-text-crdt.html)) |
| ongoing | Yjs relative positions | A position "fixated to an element," with `assoc` choosing which neighbouring character it sticks to. It resolves to `null` if it can't be found. The recommended way to build comments in Yjs ([Yjs docs](https://docs.yjs.dev/api/relative-positions); [ProseMirror binding](https://docs.yjs.dev/ecosystem/editor-bindings/prosemirror)) |

Three lessons recur. First, structural paths such as XPath and XPointer break when the document is edited ([Annotea](https://www.w3.org/2001/Talks/www10-Annotea-kahan/slide5-3.html)). Second, anchors based on content (quotes, context, keywords) survive edits better across formats ([MSR](https://www.microsoft.com/en-us/research/?p=152574)). Third, when an anchor can't be resolved, the systems prefer showing it as lost over attaching it to the wrong text. Hypothesis has orphans, GitHub has outdated comments, and Gerrit falls back to file-level comments. Collaborative editors such as Google Docs, Peritext and Yjs avoid re-finding text altogether: the anchor is part of the shared document and moves with each edit.

## What is uncertain

- **Deleted text in Google Docs.** No Google source says what happens when all of a comment's anchored text is deleted, whether the comment detaches, shrinks to nothing, or moves into "All comments." A claimed "original content deleted" label could not be confirmed. Google also doesn't document whether Docs API `ranges` are adjusted by OT in the same way as comments made in the editor.
- **Google Docs internals.** The editor's comment-anchor model is not published. The link between comments and OT is inferred from Google's 2010 OT posts and the "comments follow the text" tip.
- **Docs API status.** The Developer Preview (July 2026) and GA (September 2026) entries are clear, but third-party reports disagree on when `insertComment` actually stopped being gated ([CSA issue](https://github.com/CloudSecurityAlliance/csa-google-workspace/issues/364)).
- **Current Hypothesis algorithm.** The 2013 four-step process is documented. How the current client orders and weights selectors, and its acceptance threshold, comes only from code and issue threads. The 2025 post doesn't say whether orphans are retried on later visits.
- **GitHub details.** GitHub doesn't document how it decides that "the line changed" (for example, how it handles whitespace-only edits or moved lines) or when `line` becomes null in API responses. Reports of comments vanishing without being marked outdated are unexplained.
- **Gerrit porting.** The docs and commit history disagree on whether resolved drafts are ported.
- **Older papers.** The full methods of Phelps & Wilensky's "Robust intra-document locations" and ComMentor's anchoring scheme could not be read. Only metadata and summaries were available.
- **Completeness.** "All prior art" can't be fully settled. Microsoft Word comments, Xanadu-style transclusion, Medium and Genius highlights, Phabricator, and internal code-review tools such as Google's Critique were not checked against sources.
