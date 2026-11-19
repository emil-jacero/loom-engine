# Code Review Tools: How Comments Are Anchored and Carried Across Revisions

## Key Question 1: GitHub pull request review comments (line, start_line, side, position, outdated)

### Takeaway
GitHub anchors a review comment to a (side, line) pair in a specific commit's diff, with an optional start_line/start_side for ranges. The legacy `position` integer (an offset into the unified diff) is being phased out in favor of `line`. GitHub marks a conversation "outdated" when the exact anchored line changes, not whenever the surrounding hunk changes.

### Cited Findings
- REST fields: `line` is "the line of the blob in the pull request diff that the comment applies to" and is the last line of a multi-line range; `start_line` is the first line of the range; `side` (LEFT/RIGHT, default RIGHT) is the diff side; `start_side` is the side of the first line; `commit_id` is the commit the comment is attached to. Source: [GitHub REST API, PR review comments](https://docs.github.com/en/rest/pulls/comments)
- `position` is "the position in the unified diff, counted from the first @@ hunk header"; the doc says "This parameter is closing down. Use line instead." and that it is "not the same as the line number in the file." Source: [GitHub REST API, PR review comments](https://docs.github.com/en/rest/pulls/comments)
- `commit_id` note in the API docs: "Not using the latest commit SHA may render your comment outdated." Source: [GitHub REST API, PR review comments](https://docs.github.com/en/rest/pulls/comments)
- The REST doc does not describe how `line`, `position`, or `original_*` fields update when the diff changes. The `original_line`, `original_start_line`, `original_position`, and `original_commit_id` fields appear in the schema with no description. Source: [GitHub REST API, PR review comments](https://docs.github.com/en/rest/pulls/comments)
- October 2018 change: GitHub previously auto-collapsed review comments whose code changed; it switched to flagging them as outdated and no longer auto-collapses them. Source: [GitHub changelog, 2018-10-30](https://github.blog/changelog/2018-10-30-outdated-comments)
- September 2018 change: outdating was made more precise. "The exact line of code that anchors the comment must change to outdate the conversation," and users "should now only see their conversations as outdated when the line of code that started the conversation is changed." Source: [GitHub changelog, 2018-09-25](https://github.blog/changelog/2018-09-25-precision-review-comment-outdating/) (a companion entry is dated 2018-09-24: [GitHub changelog, 2018-09-24](https://github.blog/changelog/2018-09-24-precision-review-comment-outdating/), not fetched)
- Reported issue: a review comment tied to a line modified by a later commit may not appear in that commit's "Files changed" view. Source: [GitHub Community discussion #1867](https://github.community/t/review-comments-not-shown-in-files-changed-if-a-commit-affects-the-comments-associated-line/1867) (search snippet only, not fetched)
- Reported issue: some users see comments marked outdated when nothing changed on their line. Source: [GitHub Community discussion #30638](https://Www.github.com/orgs/community/discussions/30638) (search snippet only, not fetched)
- Reported issue: a Bitbucket user notes that an "outdated" comment can still point at a line that is still present. Source: [Atlassian community thread](https://community.atlassian.com/t5/Bitbucket-discussions/Outdated-comments-on-pull-requests-problem/td-p/1295812) (search snippet only, not fetched)

### Inferences
- The 2018 changes moved GitHub from "hunk/diff changed, hide" to "anchor line changed, label outdated." That is a per-anchor identity check, not a whole-diff check. The public docs do not say how the anchor is re-computed on each push; the mechanism is inferred from the changelog wording.
- Because `commit_id` is required and the doc warns about stale SHAs, the stored anchor is effectively (commit, side, line), and the displayed position is recomputed against the newer diff. This is an inference, not documented.

### Gaps
- No official GitHub doc found that specifies the re-anchoring algorithm (how a comment moves when lines above it are inserted or deleted, as opposed to when the anchor line itself changes). Would need to test empirically or find GitHub engineering posts.
- Whether GitHub uses diff-based mapping, blame, or content matching for re-anchoring was not established.

## Key Question 2: GitLab diff notes (position object with base/head/start SHA)

### Takeaway
GitLab stores a diff-note position as a self-contained object: three commit SHAs (base, start, head), the old and new file paths, and old/new line numbers (or a line_range for multi-line). Line placement is encoded by which of old_line/new_line is set. Resolution state is stored on the note/discussion, but the public API doc does not describe automatic re-anchoring rules.

### Cited Findings
- The `position` hash for diff discussions contains `base_sha`, `head_sha`, `start_sha`, `position_type` (text, image, file), `old_path`/`new_path`, `old_line`/`new_line`, and `line_range` (with `start` and `end`, each having `line_code`, `type`, `old_line`, `new_line`). Source: [GitLab API, discussions](https://docs.gitlab.com/ee/api/discussions.html)
- Line placement: added line sets `new_line` only; removed line sets `old_line` only; unchanged line sets both. A line code has the form `<SHA>_<old>_<new>`. Source: [GitLab API, discussions](https://docs.gitlab.com/ee/api/discussions.html)
- Get the SHAs from the merge request's `/versions` endpoint; the latest version is listed first. The page warns that incorrect SHAs can trigger a known bug. Source: [GitLab API, discussions](https://docs.gitlab.com/ee/api/discussions.html)
- Notes carry `resolved`, `resolvable`, `resolved_by`, `resolved_at`; resolving or reopening is a discussion-level action. Source: [GitLab API, discussions](https://docs.gitlab.com/ee/api/discussions.html)
- The doc does not describe an "outdated" flag or how discussions map to diff versions beyond the SHA guidance. Source: [GitLab API, discussions](https://docs.gitlab.com/ee/api/discussions.html)

### Inferences
- GitLab's model pins a discussion to a (base, start, head) triple, so the comment's original context is recoverable even after new pushes. Showing it on a newer version is a rendering concern. This is inferred from the field set, not stated in the doc.
- The old_line/new_line pair plus line_code gives a stable textual key per line within a given version pair.

### Gaps
- GitLab's UI behavior for "outdated" diff discussions (which the product does show) is not documented on the API page fetched. Not verified against GitLab source in this pass.
- No GitLab source code was inspected.

## Key Question 3: Gerrit (comments per patch set, ported comments)

### Takeaway
Gerrit attaches inline comments to a patch set. On upload of a new patch set, unresolved comments and drafts are "ported" to the new patch set by mapping their position in the file, with a link back to the original. If no position can be mapped, the comment falls back to a file-level comment. Resolved published comments are not ported.

### Cited Findings
- Which comments port: "Unresolved comments, unresolved drafts, and resolved drafts are carried forward. Resolved published comments are not." Source: [Gerrit docs, user-porting-comments.txt (master)](https://gerrit.googlesource.com/gerrit/+/refs/heads/master/Documentation/user-porting-comments.txt)
- Ported comments are not copies: each is the original comment displayed on later patch sets, with a link at the top to the patch set where it was originally made. Source: [Gerrit docs, user-porting-comments.txt (master)](https://gerrit.googlesource.com/gerrit/+/refs/heads/master/Documentation/user-porting-comments.txt)
- Placement: Gerrit "tries to find the matching location of the comment in the new version of the file." If none can be mapped, the comment is attached to the file as a File Level Comment. In rare cases (e.g. the entire file is reverted), the comment is not ported and stays at its original location, visible in the Comments tab and Change Log. Source: [Gerrit docs, user-porting-comments.txt (master)](https://gerrit.googlesource.com/gerrit/+/refs/heads/master/Documentation/user-porting-comments.txt)
- Replies and resolve state: interacting with a ported comment acts on the original; marking it resolved or unresolved also updates the original. The doc implies replies sync back, but does not state it directly. Source: [Gerrit docs, user-porting-comments.txt (master)](https://gerrit.googlesource.com/gerrit/+/refs/heads/master/Documentation/user-porting-comments.txt)
- A commit titled "Also port comments added on base/parent(s) ('left-side' comments)" extends porting to comments on the base side. Source: [Gerrit commit 9c38d22](https://gerrit.googlesource.com/gerrit/+/9c38d22cc23836605a8ffb1d3abc34b9e2d9fe57) (commit title only, not read)
- A commit titled "Make porting comments resilient to diff failures" exists. Source: [Gerrit commit ddf6fe5](https://gerrit.googlesource.com/gerrit/+/ddf6fe57d19e821576da501aac94003b6cde353f) (title only, not read)
- A 2020-era backend commit describes ported comments as the mechanism for showing comments from an earlier patch set on a later one, with position mapping between patch sets as "a major part of the implementation." Source: search snippet from [Gerrit commit fda8c4f](https://opendev.org/opendev/gerrit/commit/fda8c4fc92d0ba7418abaad6ad0a94082f2a0e0a.patch) (not read in full; attribution uncertain)

### Inferences
- Gerrit's porting is a per-upload batch operation over unresolved threads, mapping by file position. Resolved threads are left behind, so the reviewer must read history to see them. This is a deliberate trade-off visible in the doc.
- The file-level fallback means "lost anchor" degrades to "file-scoped" rather than "dropped," which is a different failure mode from GitHub's outdated label.

### Gaps
- The exact mapping algorithm (diff-based? line-content match?) was not read from the Java source. Source files under `java/` in the Gerrit repo were not inspected in this pass.
- Known bugs in porting beyond the commit titles above were not enumerated.

## Key Question 4: Phabricator / Differential (inline comment porting)

### Takeaway
Differential ports inline comments forward to a new diff when a revision is updated and shows them faded with a jump-back link. The porting is heuristic and documented as sometimes misplacing comments; users can opt out to keep comments on their original diff. Complaints about misplaced inlines date back years and remained open in at least one tracker thread.

### Cited Findings
- "When a revision is updated, we attempt to port inline comments forward and display them on the new diff. Ported comments have a pale, ghostly appearance" and include a button to jump to the original location. Source: [Phorge Differential User Guide: Inline Comments](https://secure.phorge.it/book/phorge/article/differential_inlines/)
- The guide says ported inlines are sometimes placed in places that do not make sense when code has changed completely, but important inlines are not dropped. Source: [Phorge Differential User Guide: Inline Comments](https://secure.phorge.it/book/phorge/article/differential_inlines/) (via search snippet; full text not fetched)
- Opt-out: Settings → Diff Preferences → "Show Older Inlines" keeps comments tied to their original diff. Source: [Phorge Differential User Guide: Inline Comments](https://secure.phorge.it/book/phorge/article/differential_inlines/) (via search snippet)
- Unsubmitted inline comments are drafts, published together on submit. Source: [Phorge Differential User Guide: Inline Comments](https://secure.phorge.it/book/phorge/article/differential_inlines/) (via search snippet)
- Complaint: a Phabricator ticket asks why comments stay after a new diff is pushed even when they no longer sit on the right lines. Source: [Phabricator T7447](https://secure.phabricator.com/T7447) (search result title/context only; not fetched; the exact ticket content is unverified)
- Complaint: "Inline comments at wrong places after diff updates," reported as open. Source: [KDE Phabricator T7938](https://phabricator.kde.org/T7938) (search snippet only, not fetched)
- Feature request (2013-era): threaded comments should follow the lines they moved to during an update. Source: search snippet pointing at Phabricator tracker entries; specific ticket not verified.
- A Wikimedia Phabricator task proposes attaching discussions to a revision ID plus a byte offset, carried forward via a wikitext diff. Source: [Wikimedia Phabricator T52600](https://phabricator.wikimedia.org/T52600) (search snippet; the ticket title and content were not fetched)

### Inferences
- Phabricator's model is diff-scoped: an inline belongs to a specific diff and only appears there, with porting as a separate step on update. This is the same "anchor to version, port on update" pattern as Gerrit, with a user-facing toggle to disable porting.
- The documented misplacement and the opt-out together suggest the porting heuristic is not expected to be exact, and humans are expected to check.

### Gaps
- The porting algorithm itself (what similarity or diff function is used) was not found in this pass. The Phorge source under `src/applications/differential` was not inspected.

## Key Question 5: Other tools (Reviewable, Critique, CodeStream, Bitbucket, and related)

### Takeaway
Reviewable, Google's Critique, and CodeStream produced no usable primary documentation in this pass. Bitbucket's behavior is known mainly through user reports and support articles. Two related systems that do document anchoring are Sanity (text-diff re-anchoring) and Velt (CodeMirror thread pinning), but they are not code-review tools.

### Cited Findings
- Critique: the Sadowski et al. ICSE-SEIP 2018 paper "Modern Code Review: A Case Study at Google" covers Google's review practice using review logs for about 9 million changes, 12 interviews, and a 44-respondent survey. Source: [Google Research, Modern Code Review: A Case Study at Google](https://research.google/pubs/modern-code-review-a-case-study-at-google/) (metadata only, not read). The search did not surface anything on Critique's comment anchoring specifically; the paper itself was not fetched.
- Bitbucket commit comments: support KB reports that comments in the PR diff view "vanish" after a rebase from master in Bitbucket Data Center, showing as orphaned on a commit that no longer exists. Source: [Atlassian KB, commit comments lost after rebase](https://support.atlassian.com/bitbucket-data-center/kb/commit-comments-are-lost-in-pull-request-after-rebase-from-master-in-bitbucket-datacenter/) (search snippet only, not fetched)
- Bitbucket PR-level comments survive updates but are shown as made on "an outdated diff." Source: [Bitbucket issue tracker (feature request, 11812)](https://bitbucket.org/site/master/issues/11812/feature-request-option-to-view-pull) (quoted by search snippet; the quoted text was attributed to a GitHub-hosted discussion, so treat as secondhand)
- Bitbucket user complaint: after amend and force-push, comments on the amended commit disappeared. Source: [Atlassian community thread, "Amended commits trashes pull request's comments"](https://community.atlassian.com/forums/Bitbucket-questions/Amended-commits-trashes-pull-request-s-comments/qaq-p/436423) (search snippet only)
- Pagure issue 1350: "commits and original versions of a rebased pull request get lost," with a maintainer countering that rebasing creates new commits and the discussion remains in the PR context. Source: [Pagure issue #1350](https://pagure.io/pagure/issue/1350) (search snippet only)
- CodeStream: no search results described its anchoring. From memory, it was an IDE collaboration plugin later discontinued; this is unverified and should not be relied on. Source: none found.
- Reviewable: no documentation fetched. Source: none found.
- Sanity inline comments: markers are re-found by diffing the marked text against the block's current text. Source: [Sanity docs, inline comments](https://www.sanity.io/docs/collaboration/inline-comments)
- Velt (CodeMirror): threads stay pinned to a line as the buffer changes, so edits above a comment shift the line number without detaching it. Source: [Velt, CodeMirror library](https://velt.dev/libraries/codemirror) (vendor marketing page; treat as product claim)

### Inferences
- Across Bitbucket, Phabricator, and GitHub, the recurring failure is commit-scoped comments (or comments tied to a specific diff) losing visibility after rewrite. Attaching review to the PR/review-unit rather than a commit is the common workaround users report.

### Gaps
- Reviewable documentation was not located. Need to check reviewable.io directly.
- Critique's comment anchoring is not documented in any source read. The Sadowski paper's body was not read and may contain relevant details.
- CodeStream's behavior is not sourced. Its archive or release notes would be needed.
- No Bitbucket Cloud official documentation on outdated-comment behavior was found.

## Key Question 6: Algorithms for mapping lines across revisions

### Takeaway
The main line-tracking approaches are: (a) diff-based mapping using a line diff such as git's Myers/histogram output; (b) hybrid methods that combine diff output with content similarity and context, such as LHDiff; (c) history-aware tracking of code elements across refactorings, such as CodeTracker, which uses refactoring-detection tools. Git blame and `git log -L` are line/region-based and are weaker under moves and refactorings.

### Cited Findings
- CodeTracker (refactoring-aware block tracking, Hasan, Tsantalis, Alikhanifard, arXiv 2024): uses RefactoringMiner statement mappings plus an identity signature built from block type, parent-statement signature, and body hash. Evaluated on 1,280 blocks from 200 methods across 20 projects. At commit level, reports 99.79% precision and 99.77% recall; GumTree 94.59% / 83.60%; `git log -L` 73.69% / 83.51%. Median 2s per block vs GumTree median 10s. Source: [arXiv:2409.16185](https://arxiv.org/html/2409.16185v1). This is a block-tracking paper, not a comment-anchoring paper, and its evaluation is on Java.
- Kim & Notkin, "Program Element Matching for Multi-Version Program Analyses": argues that matching elements across versions must handle merges, splits, renames, and copies, which break one-to-one mappings. Source: search snippet on [scispace](https://scispace.com/pdf/program-element-matching-for-multi-version-program-analyses-f9rqir3fvs.pdf) (venue and year not confirmed in the snippet).
- Kim, Notkin, Grossman, "Automatic Inference of Structural Changes for Matching across Program Versions," ICSE 2007, DOI 10.1109/ICSE.2007.20. Source: search snippet; tool at [UCLA-SEAL/APIMatching](https://github.com/UCLA-SEAL/APIMatching). Not fetched.
- LHDiff: "A Language-Independent Hybrid Approach for Tracking Source Code Lines." Source: [LHDiff full paper preprint (usask)](https://www.cs.usask.ca/~croy/papers/2013/LHDiffFullPaper-preprint.pdf). The fetched PDF was compressed and unreadable in this pass; the title is from the search result only. Its method and evaluation are not verified here.
- CodeMapper: language-agnostic mapping of code regions across commits, ICSE 2026 research track. Source: [ICSE 2026 page](https://conf.researchr.org/details/icse-2026/icse-2026-research-track/225/CodeMapper-A-Language-Agnostic-Approach-to-Mapping-Code-Regions-Across-Commits). Only the title was seen.
- Kim, Sazawal, Notkin, Murphy, "An empirical study of code clone genealogies": cited in a 2009 clone-mapping paper as relating clone fragments across versions by location overlap and textual similarity. Source: [Teamscale 2009 clone mapping PDF](https://teamscale.com/hubfs/26978363/Publications/2009-mapping-code-clones-using-incremental-clone-detection.pdf?hsLang=en) (secondhand citation).
- Text-diff re-anchoring as a product pattern: Sanity (see Key Question 5). Velt (see Key Question 5).

### Inferences
- The common building blocks are: a line diff for the first pass; content or context similarity for lines the diff cannot pair; and, for code elements, refactoring-aware matching. Review tools (GitHub, GitLab, Gerrit, Phabricator) use some form of diff-based mapping; none of the primary docs read so far claim fuzzy/semantic matching.
- For prose comments, Sanity-style diff of anchored text is the closest analogue to diff-based anchoring.

### Gaps
- Classic diff algorithms (Hunt & McIlroy 1976, Myers 1986, patience/histogram diff) were not searched in this pass. From general knowledge: Hunt & McIlroy (1976) and Myers (1986) are the standard references for LCS-based and O(ND) diffs; these are unverified here and should be sourced.
- Git blame move detection (`-M`, `-C`) behavior was not researched.
- No empirical study of comment survival across revisions was found.

## Key Question 7: Comments on items in structured outputs (SARIF fingerprints)

### Takeaway
SARIF handles "same finding across runs" with `partialFingerprints` (and `fingerprints`), which are stable hashes that a result management system uses to match results. GitHub code scanning uses `partialFingerprints` to decide whether two results are the same alert; without them, duplicates appear. The SARIF spec's detailed text on fingerprints was not read in full in this pass.

### Cited Findings
- SARIF spec defines "fingerprint" as "a stable value that can be used by a result management system to uniquely identify a result over time," and the property names in `result.fingerprints` and `result.partialFingerprints` are "versioned." Source: [OASIS SARIF v2.1.0 (os)](https://docs.oasis-open.org/sarif/sarif/v2.1.0/os/sarif-v2.1.0-os.html) (fetched; only the first ~100k characters, so §3.27.16–3.27.17 and Appendix B were not reached)
- Appendix B (per a secondhand quote on the OASIS mailing list): an analysis tool "SHALL NOT include in partialFingerprints information that a result management system could deduce from other information in the SARIF file." Source: [OASIS SARIF list, 2018-05 thread](https://lists.oasis-open.org/archives/sarif/201805/msg00031.html) (search snippet; the quoted sentence was attributed by the search summary and not verified against the spec text)
- Matching algorithm (per a 2018 OASIS thread): exact matches are found first on file diff and precise locators; fallback to partialFingerprints; the matched baseline identity carries over. Source: [OASIS SARIF list, 2018-05 thread](https://lists.oasis-open.org/archives/sarif/201805/msg00024.html) (search snippet only)
- GitHub code scanning: `partialFingerprints` lets GitHub "detect when two results are logically identical." Uploading without fingerprints still displays alerts but "users may see duplicate alerts." When the upload-sarif action omits them, GitHub tries to populate them from source files. Source: [GitHub docs, SARIF support for code scanning](https://docs.github.com/en/code-security/reference/code-scanning/sarif-files/sarif-support) (search snippet from the current docs; the enterprise-server variants have similar text)
- Whether GitHub uses only `partialFingerprints.primaryLocationLineHash` is claimed by a third-party glossary ([Socket.dev SARIF glossary](https://socket.dev/glossary/static-analysis-results-interchange-format-sarif.md)) and an awesome-copilot CodeQL reference. Not verified against GitHub's own page. Treat as unconfirmed.
- Trail of Bits: path-based matching fails across environments; hashing content plus rule ID and relative location is more stable. Source: [Trail of Bits, SARIF parsing](https://new.trailofbits.com/skills/sarif-parsing/) (search snippet only)

### Inferences
- SARIF's approach is content-hash identity, not line identity. That makes it robust to line shifts but sensitive to edits inside the flagged snippet, which is the same trade-off as comment anchors that key on anchor-line content.
- The versioned fingerprint key scheme (e.g. `hash/v2`) is a built-in way to change the hashing scheme without invalidating old matches.

### Gaps
- The normative text of SARIF §3.27.16, §3.27.17 and Appendix B was not read. A follow-up fetch with offset 100000 on the OASIS page is needed.
- No GitHub-specific statement on which partialFingerprints keys it requires was verified against the current docs page.

## Key Question 8: Complaints and lessons about lost or misplaced comments

### Takeaway
The recurring complaints are: (1) comments on a specific commit or diff disappear or become unreachable when history is rewritten; (2) porting or outdating heuristics place comments on wrong lines or mark live comments as outdated; (3) "outdated" labels appear without a relevant change. Vendors have responded mainly with labeling (GitHub) or opt-out settings (Phabricator), not with stronger anchors.

### Cited Findings
- GitHub moved from auto-collapsing to labeling outdated comments (Oct 2018). Source: [GitHub changelog, 2018-10-30](https://github.blog/changelog/2018-10-30-outdated-comments)
- Phabricator: misplaced ported inlines are documented as expected; opt-out exists. Source: [Phorge Differential User Guide](https://secure.phorge.it/book/phorge/article/differential_inlines/)
- Phabricator/KDE: "Inline comments at wrong places after diff updates" remains open. Source: [KDE Phabricator T7938](https://phabricator.kde.org/T7938) (snippet)
- Bitbucket: commit-level comments lost on rebase; users recommend keeping review on the PR diff. Source: [Atlassian KB](https://support.atlassian.com/bitbucket-data-center/kb/commit-comments-are-lost-in-pull-request-after-rebase-from-master-in-bitbucket-datacenter/) (snippet)
- Bitbucket Cloud: a feature request asked for commit-by-commit review where comments attach to the PR rather than a commit. Source: [Bitbucket issue 11991](https://bitbucket.org/site/master/issues/11991/pull-request-support-for-reviewing-commit) (title in snippet)
- GitHub: comments on unchanged lines can be made in the mobile app as of 2026. Source: [GitHub changelog, 2026-02-03](https://github.blog/changelog/2026-02-03-github-mobile-comment-on-unchanged-lines-in-pull-request-files) (title only; relevant only as a note that anchors can be on unchanged lines)

### Inferences
- Anchoring to a rewritable unit (a commit SHA) is a repeated source of loss. Anchoring to a logical unit (the PR, the review, the file, or the content hash) survives better, at the cost of less precise placement.
- The "outdated" label is a UX compromise: it preserves the comment but does not re-anchor it.

### Gaps
- No quantitative study of comment loss rates across these tools was found.
- Complaint sources are mostly forum and tracker snippets; they were not individually fetched and read in full.

## Coverage and Source Quality Notes
- Primary docs read in full or in part: GitHub REST PR comments, GitHub changelogs (2018-09-25, 2018-10-30), GitLab discussions API, Gerrit user-porting-comments.txt, Phorge Differential inline guide (via search), SARIF v2.1.0 (partial), CodeTracker arXiv paper (partial).
- Search-snippet-only sources are marked above. Several claims rest on snippets and should be verified before publication.
- Not yet covered: Reviewable docs, Critique paper body, CodeStream, GitLab UI behavior for outdated diffs, Gerrit Java source, Phabricator porting source, SARIF Appendix B full text, classic diff algorithms (Hunt-McIlroy, Myers), git blame move detection, and the LHDiff paper contents.
