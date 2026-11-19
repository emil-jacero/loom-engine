# Web Annotation Anchoring: Standards, Tools, and Research

Scope: how comments and annotations are anchored to part of a text or web document, and how they survive document change. Coverage is standards (W3C), the Hypothesis/Annotator lineage, academic work (2000 to 2010), other annotation products, browser text fragments, and the immutable-version versus migrate-forward question. Several primary sources could not be read in this pass. Those are flagged in Gaps, and the strength of each claim is marked where it matters.

## Key Question 1: W3C Web Annotation Data Model selectors and refinement

### Takeaway
The W3C Web Annotation Data Model (Recommendation, 23 February 2017) defines eight selector classes. TextQuoteSelector (exact, prefix, suffix) and TextPositionSelector (start, end offsets) are the two that matter for text. Selectors can be chained with `refinedBy`, and the spec says a TextQuoteSelector match that yields several results should be treated as matching all of them.

### Cited Findings
- Status: W3C Recommendation, 23 February 2017; the previous stage was the Proposed Recommendation of 17 January 2017 — [W3C Web Annotation Data Model](https://www.w3.org/TR/annotation-model/) (fetched; section 4.2 and related).
- Selector classes and their required properties: FragmentSelector (`value`, `conformsTo`), CssSelector, XPathSelector, TextQuoteSelector (`exact` required; `prefix` and `suffix` each SHOULD be present, max one), TextPositionSelector (`start`, `end`, non-negative integers), DataPositionSelector (byte-stream offsets), SvgSelector, RangeSelector (`startSelector`, `endSelector`) — [W3C Web Annotation Data Model](https://www.w3.org/TR/annotation-model/)
- `refinedBy`: a selector can be refined by other selectors, each applied to the previous result. If more than one is given in the refinement, "they are considered to be alternatives that will result in the same selection" — [W3C Web Annotation Data Model](https://www.w3.org/TR/annotation-model/)
- Multiple text matches: "If, after processing the prefix, exact, and suffix, the user agent discovers multiple matching text sequences, then the selection SHOULD be treated as matching all of the matches." — [W3C Web Annotation Data Model](https://www.w3.org/TR/annotation-model/)
- `exact` is "a copy of the text which is being selected, after normalization." Text is normalized by removing markup and replacing character entities before offsets and quotes are recorded. Offsets count Unicode code points in logical order — [W3C Web Annotation Data Model](https://www.w3.org/TR/annotation-model/)
- The spec calls TextPositionSelector "very brittle" to changes in the resource and recommends pairing it with a State. It also notes that copying `exact` text can be a problem for copyrighted material, and that TextPositionSelector may suit restricted texts better — [W3C Web Annotation Data Model](https://www.w3.org/TR/annotation-model/)
- Consumers MUST pick one of the described segments if multiple selectors on one annotation identify different segments. Multiple selectors SHOULD select the same content, but precision can differ — [W3C Web Annotation Data Model](https://www.w3.org/TR/annotation-model/)
- The Apache Annotator docs describe TextPositionSelector as offsets over the whole text stream, including `<head>` content and whitespace, so a small edit anywhere can shift the target. Its TextQuoteSelector matching is an exact, character-by-character search, sensitive to whitespace and capitalisation (search snippet, not the full page) — [Apache Annotator API reference (dom)](https://annotator.apache.org/docs/api/modules/dom.html) (snippet only)
- The Web Annotation Extensions for Web Publications note gives a worked example of a FragmentSelector refined by a TextQuoteSelector (search snippet only) — [Web Annotation Extensions for Web Publications](https://www.w3.org/TR/wpub-ann/) (snippet only)

### Inferences
- The standard defines the vocabulary well but says nothing about how to find a quote after the document has changed. TextQuoteSelector gives the content anchor, and TextPositionSelector gives the cheap positional anchor. Neither is a re-anchoring algorithm. Every serious implementation builds its own fuzzy matcher on top.
- The spec's stated fragility of TextPositionSelector is the reason systems layer several selectors. Hypothesis (below) uses that layering explicitly.
- The multiple-match rule ("match all") is a choice that avoids guessing. A product that must show one highlight needs its own disambiguation step, such as the stored prefix/suffix or a position hint.

### Gaps
- The spec's own text on the TextPositionSelector example and on the exact normalization algorithm was only partly read (the fetch covered about 100,000 of about 138,000 characters). The "match all" rule and the selector definitions were read directly.
- The Web Annotation Extensions snippet was not fetched in full.

## Key Question 2: Hypothesis anchoring, fuzzy matching, and orphaned annotations

### Takeaway
Hypothesis stores three selectors per annotation (RangeSelector, TextPositionSelector, TextQuoteSelector) and tries them in order, falling back to fuzzy text matching on the quote and its 32-character context. Its 2013 blog post is the primary description. Annotations that cannot be re-attached are called "orphans," later renamed "unanchored annotations," and surfaced in a sidebar tab from client 1.2.0.

### Cited Findings
- The pre-2013 Annotator-derived approach stored XPath range descriptions plus string offsets. The Hypothesis team wrote: "This method works if the content is stable, but is vulnerable to changes to the structure of the page that render stored XPaths invalid." It also did not support annotating across formats of the same document — [Hypothesis, "Fuzzy Anchoring" (csillag, 22 April 2013)](https://web.hypothes.is/blog/fuzzy-anchoring/) (fetched)
- Stored selectors: RangeSelector (XPath start/end plus in-element string offsets); TextPositionSelector (character offsets into the full document text); TextQuoteSelector (`exact` plus 32 characters of `prefix` and `suffix`) — [Fuzzy Anchoring](https://web.hypothes.is/blog/fuzzy-anchoring/) (fetched)
- Re-attachment order: (1) RangeSelector, apply XPaths and verify the quote; (2) TextPositionSelector, verify the quote at the global offset; (3) context-first fuzzy match, searching for prefix near the expected start and suffix near the expected end, then comparing the text between them to `exact` against a threshold; (4) selector-only fuzzy match on `exact` as a last resort — [Fuzzy Anchoring](https://web.hypothes.is/blog/fuzzy-anchoring/) (fetched)
- Matching technology: a modified google-diff-match-patch library, using the Bitap algorithm for matching and Myers' diff for comparison. The work is split across dom-text-mapper, dom-text-matcher, and text-match-engines libraries, with selector creation and strategies in Hypothesis's Annotator fork — [Fuzzy Anchoring](https://web.hypothes.is/blog/fuzzy-anchoring/) (fetched)
- Orphans: an annotation whose anchor fails. The orphan term was "chosen by popular vote." Orphans appear when a document changes substantially, such as deletion of the paragraph containing the annotated sentence. Before client 1.2.0 they were hidden, so annotations seemed to vanish; the orphans tab (in the sidebar, shown only when orphans exist) changed that. The post is dated 1 March 2017 — [Hypothesis, "Showing Orphaned Annotations"](https://web.hypothes.is/blog/showing-orphaned-annotations) (fetched)
- The orphans post says Hypothesis "has been experimenting with archiving pages when they are annotated, so orphans could be matched with earlier versions of a text." It does not describe a reattachment method — [Showing Orphaned Annotations](https://web.hypothes.is/blog/showing-orphaned-annotations) (fetched)
- Current terminology: orphans are now called "Unanchored Annotations," and the category also covers top-level annotations that are deleted or hidden while their replies remain — [Hypothesis help, "What are Unanchored Annotations?"](https://web.hypothes.is/help/what-are-unanchored-annotations/) and [Stay Connected to Every Annotation with Unanchored Annotations](https://web.hypothes.is/blog/stay-connected-to-every-annotation-with-unanchored-annotations/) (search snippets only)
- Client source (hypothesis/client, `src/annotator/anchoring`) includes modules named `html.ts`, `match-quote.ts`, `text-range.ts`, `text-in-rect.ts`, `xpath.ts`, `pdf.ts`, `placeholder.ts`, `trim-range.ts`. The `placeholder.ts` name suggests a handler for unanchored targets, but this is inferred from filenames only (the GitHub page listing was read, not the file contents) — [hypothesis/client anchoring directory](https://github.com/hypothesis/client/tree/main/src/annotator/anchoring) (listing only)
- Quantified orphan rate: a 2015 study reported in search snippets that about 22% of 20,953 highlight annotations could no longer be attached to their live web pages, and concluded that the target should be archived at annotation time — [Quantifying Orphaned Annotations in Hypothes.is, arXiv:1512.06195](https://arxiv.org/pdf/1512.06195) (PDF was not readable; figures are from a search snippet, so treat as unverified until the paper is read)
- The dom-anchor-text-quote library and a move away from it are mentioned in mail-archive and GitHub snippets. One snippet says Hypothesis switched to a newer implementation around 2019; another says the module is no longer used by the client. These conflict with each other and were not verified against the current client source — [Apache Annotator mailing list](https://mail-archive.com/dev@annotator.incubator.apache.org/msg00593.html) (snippet only)

### Inferences
- The layering (range, then position, then quote, then fuzzy) means the cheap, exact paths handle most documents, and fuzzy matching is only needed after structural change. This is the reason Hypothesis can survive restyling but not paragraph deletion.
- The orphan design makes failure visible rather than silently dropping the annotation. That is a product decision as much as a technical one.
- Because the anchor is only the text, the 22% figure (if confirmed) mainly reflects page change over time, not matcher quality. Archiving at creation is the only remedy the authors propose, and it changes the problem from matching to version selection.

### Gaps
- The source code of the fuzzy matcher and the current library choice in hypothesis/client were not read. The claim that dom-anchor-text-quote is still used is unresolved.
- The exact threshold and how the fallback handles "similar enough" was not documented in the blog post.
- The 22% orphan rate and its methodology were not read from the paper.
- No primary source on the current unanchored-annotation algorithm was read.

## Key Question 3: Academic work on robust anchoring (2000 to 2010)

### Takeaway
The foundational academic line is Brush, Bargeron, Gupta and Cadiz at Microsoft Research (MSR-TR-2000-95; CHI 2001). It is mainly a user study of what people expect when annotations are lost or moved, with the keyword-anchoring algorithm in MSR-TR-2001-107. Phelps and Wilensky's "robust intra-document locations" (WWW9, 2000; published in Computer Networks vol. 33) is a separate line and the paper I could not read.

### Cited Findings
- Brush, Bargeron, Gupta, Cadiz, "Robust Annotation Positioning in Digital Documents," MSR Technical Report MSR-TR-2000-95 (September 2000). Abstract: "digital documents are frequently modified, making it challenging to correctly reposition annotations in modified versions." The studies cover "how users react to lost annotations," the relation between modification types and user expectations, and "whether users pay attention to text surrounding their annotations" — [Microsoft Research publication page](https://www.microsoft.com/en-us/research/publication/robust-annotation-positioning-in-digital-documents/) (fetched; the page has only the abstract and metadata)
- Same paper published at CHI 2001, Proceedings of the 19th ACM SIGCHI Conference on Human Factors in Computing Systems, pp. 285–292. DOI reported as 10.1145/365024.365117 — [BibTeX record at bibtex.github.io](https://bibtex.github.io/CHI-2001-BrushBGC.html) (search snippet; DOI not resolved; confirm before citing)
- Keyword anchoring: "Robustly Anchoring Annotations Using Keywords," MSR-TR-2001-107. Search snippets say the design rests on user studies that found unique words near an annotation can be tracked across versions, and that the approach works on content rather than structure, so it needs no cooperation from the document — [Microsoft Research publication page](https://www.microsoft.com/en-us/research/publication/robustly-anchoring-annotations-using-keywords/) and [tech report PDF](https://www.microsoft.com/en-us/research/wp-content/uploads/2016/02/tr-2001-107.pdf) (snippet only; the PDF was binary and not readable)
- Phelps and Wilensky, "Robust intra-document locations," Computer Networks vol. 33 (1–6), pp. 105–118, 2000; Springer lists it as in the Proceedings of the Ninth World Wide Web Conference (Amsterdam, May 2000). Crossref DOI 10.1016/S1389-1286(00)00043-8 — [Crossref record](https://api.crossref.org/works/10.1016%2FS1389-1286%2800%2900043-8), [DBLP](https://dblp.org/rec/journals/dlib/PhelpsW00) (metadata only)
- Phelps and Wilensky's "Robust Hyperlinks Cost Just Five Words Each" (UCB/CSD-00-1091, 2000) is a different paper. It is about robust URLs using document signatures as search queries, and does not cover intra-document locations — [UC Berkeley tech report record](https://www2.eecs.berkeley.edu/Pubs/TechRpts/2000/5442.html) (fetched)
- Related Phelps and Wilensky work: D-Lib Magazine, "Robust Hyperlinks and Locations" (July 2000), whose abstract says robust locations refer to changing sub-document resources — [D-Lib Magazine](https://dlib.org/dlib/july00/wilensky/07wilensky.html) (snippet only)
- Sanderson and Van de Sompel, "Making Web Annotations Persistent over Time" (JCDL 2010; arXiv:1003.2643). Assumes archived versions exist, combines the Open Annotation temporal features with Memento, and addresses reconstructing an annotation so that the correct archived version is shown — [arXiv:1003.2643](https://arxiv.org/abs/1003.2643) (fetched; no evaluation numbers in the abstract view)
- A 2018 Springer paper on carrying learning footprints (bookmarks, memos) across e-book revisions; a search snippet says comparing page similarity at both image and text levels worked best — [Springer, s41039-018-0093-9](https://link.springer.com/article/10.1186/s41039-018-0093-9) (not read; redirected to a login page; snippet only)
- A search snippet says the Brush-line work and a related survey observe that robustness research has mostly focused on deciding whether to relocate or discard an annotation, and cites Corubolo et al. (cross-format reattachment) and Golovchinsky (reattachment in modified documents). These two citations were not verified — [arXiv:1003.2643](https://arxiv.org/abs/1003.2643) (snippet only)
- Patent literature exists (for example "Robust anchoring of annotations to content," US 7,747,943 and related Microsoft patents). The snippets describe anchors embedded in text and document signatures. Patents were not read — [uspto.report, US 7,747,943](https://uspto.report/patent/grant/7747943) (snippet only)

### Inferences
- The Brush line is the oldest and most directly on-topic. Its central contribution is evidence about user expectations, which bears on design more than on algorithm. The keyword method is content-based and format-independent, which contrasts with the XPath and offset designs that dominated later.
- Phelps and Wilensky are the basis for "robust" identifiers in general (signature-based), and their intra-document paper is the older precedent for locating a sub-document position after change. Their method is not verified here, so the link to annotation anchoring is a hypothesis, not a finding.
- The 2010 Sanderson and Van de Sompel work frames the choice of version as part of the anchor, which is the bridge to the immutable-versus-migrate question below.

### Gaps
- The Brush CHI paper's findings (what users expected, which modifications mattered) were not read. Only the abstract is confirmed.
- The keyword-anchoring algorithm details and its evaluation were not read. The PDF was binary and not decodable with the fetch tool.
- The Phelps and Wilensky WWW9 method and evaluation were not read. Only bibliographic records were found.
- Golovchinsky and Corubolo et al. were cited in snippets but I found no primary paper for either.
- The 2018 e-book study is unverified beyond a snippet.
- Patent text was not read.

## Key Question 4: Other annotation systems and browser text fragments

### Takeaway
Only Hypothesis and the Annotator family have documented anchoring mechanics in this pass. Recogito, Genius, Medium, Kindle, Readwise, and Diigo have no primary documentation found, and nothing here should be treated as established for them. Browser text fragments (`#:~:text=`) are a live but intentionally weak standard: they are a navigation feature, not a persistent annotation anchor.

### Cited Findings
- Text fragment syntax: `#:~:text=[prefix-,]start[,end][,-suffix]`. Only `start` is required. Prefix and suffix are context terms marked with a dash and are not highlighted. Parameters are percent-decoded, and dashes, ampersands and commas in page text must be percent-encoded — [WICG scroll-to-text-fragment (Draft Community Group Report, dated 13 December 2023)](https://wicg.github.io/scroll-to-text-fragment/) (fetched)
- Matching: each directive is searched independently and the first match is used; if a prefix or suffix fails at a candidate, the search continues. The spec's own text on block boundaries is internally inconsistent: one section says start, end, prefix and suffix must each match within a single block, while section 3.2.1 says context terms can cross element boundaries — [WICG spec](https://wicg.github.io/scroll-to-text-fragment/) (fetched)
- Security and privacy limits: directives apply only to top-level navigables, scrolling requires user activation or browser UI, a "text directive user activation" flag permits one scroll per gesture, only `text/html` and `text/plain` are allowed, and the search must not reveal whether a match was found — [WICG spec](https://wicg.github.io/scroll-to-text-fragment/) (fetched)
- Status: the document says "It is not a W3C Standard nor is it on the W3C Standards Track." A search snippet also said it is marked "Not Ready For Implementation," but the fetched page did not show that notice, so I treat that snippet as unreliable — [WICG spec](https://wicg.github.io/scroll-to-text-fragment/) (fetched); [WICG repo](https://github.com/WICG/scroll-to-text-fragment) (snippet)
- Shipping: Chrome shipped in M80 (2019–2020). A search snippet says Safari added support in 2022 and that Firefox tracks it in Bugzilla bug 1753933. Not verified against release notes — [Mozilla bug 1753933](https://bugzilla.mozilla.org/show_bug.cgi?id=1753933) and [WHATWG Intent to Ship thread](https://lists.whatwg.org/pipermail/whatwg-whatwg.org/2019-October/000143.html) (snippet only)
- Hypothesis is the only system here whose anchoring design is documented in primary sources. Its selectors align with the W3C model (Key Question 2).
- Apache Annotator: a set of browser modules that map Web Annotation selectors to DOM ranges and back. It stores no annotations itself — [Apache Annotator docs](https://annotator.apache.org/docs) (snippet only; the status is still incubating).
- Recogito: an open-source semi-automatic tagging tool from the Pelagios 3 project. It focuses on place references, uses the W3C Web Annotation Data Model for linked-data publication, is Apache-2.0 licensed, and had its last commit in January 2023 per the COPIM compendium. No text-anchoring mechanics were found — [COPIM Compendium, Recogito](https://compendium.copim.ac.uk/tools/28) and [Recogito 2 paper](https://oro.open.ac.uk/49745) (snippets only)
- Genius: no official documentation of re-anchoring after lyric edits was found. A third-party project noted that index-based annotations make lyric editing harder and suggested linking annotations directly in the text — [ISMIR 2016 paper](https://archives.ismir.net/ismir2016/paper/000173.pdf) (snippet only; it is not about Genius's implementation)
- Medium: no primary source. A developer forum comment guesses it stores start and end character positions of a highlight. This is speculation and should not be cited as fact — [DEV Community thread](https://dev.to/ben/how-would-you-build-a-medium-esque-highlighting-feature-7oj) (snippet only)
- Google Drive API: anchored comments are tied to a location within a specific document revision, and the API can address a non-latest revision. Deleted comments are kept with `deleted: true`, and resolved ones with `resolved: true` — [Google Drive API, Manage comments and replies](https://developers.google.com/workspace/drive/api/guides/manage-comments) (snippet only)
- Microsoft Word and LibreOffice: user reports describe comments being removed or left as orphan shading when anchored text is deleted, and a LibreOffice bug (136872) reports that comment anchors are deleted rather than moved when text is backspaced — [LibreOffice bug 136872](https://www.libreoffice.org/bugzilla/show_bug.cgi?id=136872) (snippet only)
- Kindle and Readwise: a MobileRead forum thread reports that highlights made in an EPUB become invisible or undeletable after the file is edited and resent to the device. No Readwise re-anchoring method was found — [MobileRead forum](https://www.mobileread.com/forums/showthread.php?p=4563510) (snippet only)

### Inferences
- The best-known products (Medium, Kindle, Readwise, Genius, Diigo) have no documentation found here, so the report should not compare them on anchoring mechanics without further reading. The Kindle forum evidence suggests device highlights are keyed to the file version, which is consistent with the immutable-version model below, but that is a single user report.
- Word and Google Drive handle deletion differently from Hypothesis. Drive's revision-scoped anchors suggest the platform keeps the anchor and the version together. Word's behaviour, as reported, drops the anchor's visibility while keeping the comment.
- Text fragments are safe to use for linking to a passage, but a persistent annotation anchor must not rely on them because the matching rules are fuzzy and the feature is limited to navigation and user-facing scroll.

### Gaps
- No primary documentation found for Medium, Kindle, Readwise, Genius, Diigo, or Recogito text anchoring.
- The Hypothesis client's current anchoring code and the fate of dom-anchor-text-quote are not verified.
- The text-fragment block-boundary inconsistency is noted as found in the spec but not checked against browser behaviour.
- Google Docs' own help article on deleted anchored text was not found.

## Key Question 5: Annotations on immutable versions versus migrating to new versions

### Takeaway
Two broad models exist: (a) pin each annotation to a specific immutable version and optionally archive that version (Google Drive revisions, Sanderson and Van de Sompel, Hypothesis's stated experiment), or (b) re-anchor forward to a new version by fuzzy matching (Hypothesis, Brush et al., keyword anchoring). The evidence here suggests they are complementary: versioned targets make anchors exact, and forward migration handles versions that were never archived. The immutable model is the only one that guarantees the annotation still points at the text it was written about.

### Cited Findings
- Sanderson and Van de Sompel (2010) argue that annotations should carry a temporal dimension and use archived versions (Memento) so that the correct version of each resource is shown — [arXiv:1003.2643](https://arxiv.org/abs/1003.2643) (fetched; the abstract claims "guarantees regarding the persistence of web annotations over time" on the stated assumption that archives exist)
- Hypothesis, in 2017, said it was experimenting with archiving pages when they are annotated so that orphans could be matched to earlier text — [Showing Orphaned Annotations](https://web.hypothes.is/blog/showing-orphaned-annotations) (fetched)
- The 2015 orphan study concluded that the target should be archived at annotation time, based on a reported 22% loss — [arXiv:1512.06195](https://arxiv.org/pdf/1512.06195) (figure from snippet; unverified)
- Google Drive anchors are per-revision, and the API allows reading comments against a non-latest revision — [Google Drive API](https://developers.google.com/workspace/drive/api/guides/manage-comments) (snippet only)
- Brush et al. framed the problem as "repositioning annotations in modified versions," implying forward migration is the default assumption in that research — [Microsoft Research abstract](https://www.microsoft.com/en-us/research/publication/robust-annotation-positioning-in-digital-documents/) (fetched)
- A 2018 e-book study compared page-level similarity to move footprints to new editions, reporting image-level and text-level comparison as best (snippet only, unverified) — [Springer, s41039-018-0093-9](https://link.springer.com/article/10.1186/s41039-018-0093-9)

### Inferences
- Immutable versioning removes the matching problem for the target, but it adds a version-selection problem for the reader: when a newer version is shown, the annotation must either be shown on the old version or be migrated. Hypothesis's orphans design is what happens when migration fails. Archiving is the only route that makes orphaning recoverable.
- The W3C model already supports this. A selector can carry a `source` on the annotation's target, and the Sanderson and Van de Sompel work uses that to pin the version. This is an inference from the model's structure, not a claim the spec makes about versions.
- For a platform that owns both the documents and their versions (the situation for any system that stores versions itself), the cleanest design is likely: anchor to an immutable version hash, and only do forward re-anchoring when a user explicitly moves the annotation. This is a reasoned inference, not something a cited source establishes.

### Gaps
- No source found that directly compares immutable-version pinning with forward migration on user outcomes. Brush et al. is the nearest study, and its abstract does not report on this.
- The 2010 Sanderson and Van de Sompel evaluation numbers were not read.
- Real-world cost data (storage of archived versions, user confusion when old versions are shown) was not found.

## Source Quality Notes for the Report Writer
- Primary and verified: W3C Web Annotation Data Model (read), Hypothesis "Fuzzy Anchoring" (read), Hypothesis "Showing Orphaned Annotations" (read), WICG scroll-to-text-fragment (read), Brush et al. MSR abstract (read), Phelps and Wilensky Berkeley TR (read; different paper), Sanderson and Van de Sompel arXiv abstract (read).
- Metadata only: Brush et al. CHI 2001 (DOI from a BibTeX site, not resolved), Phelps and Wilensky WWW9 / Computer Networks (Crossref and DBLP records).
- Snippet only, not verified: Keyword anchoring PDF, 2015 orphan study (22%), Hypothesis dom-anchor-text-quote status, Google Drive revision behaviour, Word and LibreOffice reports, Kindle forum report, Recogito, Genius, Medium, Apache Annotator.
- Speculation to avoid citing as fact: the Medium character-offset guess.
- Conflicts noted: the WICG status (search snippet said "Not Ready For Implementation," fetched page did not); dom-anchor-text-quote's replacement date (snippets disagree).

## Overall Gaps and Recommended Next Reads
- Read the full Brush et al. CHI 2001 paper (ACM DL, DOI 10.1145/365024.365117) for user-study results.
- Read MSR-TR-2001-107 (keyword anchoring) through a text-extracting route (the fetch tool could not decode it).
- Read the Phelps and Wilensky WWW9 paper (DOI 10.1016/S1389-1286(00)00043-8 or the WWW9 proceedings) for the intra-document method.
- Read arXiv:1512.06195 for the orphan rate and its method.
- Read the hypothesis/client anchoring source directly on GitHub to confirm the matcher and the current unanchored-annotation logic.
- Read the W3C Web Annotation Protocol and the Hypothesis API docs for how annotations are stored against a target source version.
