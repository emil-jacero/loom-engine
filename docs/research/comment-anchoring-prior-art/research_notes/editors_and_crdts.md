# Comment Anchoring in Collaborative Editors and CRDT/OT Frameworks

Scope note: about 14 tool calls. Coverage is uneven. Peritext, Yjs, ProseMirror, OOXML, Confluence, Excel and Sun & Ellis OT have real sources. Google Docs, Notion, Quip, Dropbox Paper, Lexical, Slate, Tiptap and Google Wave do not have primary-source findings here (see Gaps).

## 1. How product editors anchor comments and what happens on edit or delete

### Takeaway
Product editors mostly disagree about deletion. Word deletes the comment with the text. Confluence auto-resolves it as "text was deleted," sometimes wrongly. The Google Drive API stores an anchor but treats it as unanchored in Docs. I could not confirm Google Docs' own behavior from a primary source.

### Cited Findings
- Word (OOXML) stores a comment as a body-level range: `commentRangeStart` and `commentRangeEnd` markers, linked to a `w:comment` body by a shared id. A range is valid only if start precedes end; a range with only one marker is non-conformant; with neither marker, the reference is a point location. — [docx4java ECMA-376 mirror](https://webapp.docx4java.org/OnlineDemo/ecma376/WordML/commentRangeEnd.html); [Microsoft Open XML SDK CommentRangeEnd](https://learn.microsoft.com/en-us/dotnet/api/documentformat.openxml.wordprocessing.commentrangeend). Section numbers cited by a secondary source (17.13.4.3/17.13.4.4) were not checked against the current ISO text.
- Word users report that deleting the anchored text deletes the comment, or that the comment stays but disappears from the sidebar. — [Microsoft Tech Community thread](https://techcommunity.microsoft.com/discussions/word/how-to-stop-comments-being-deleted-when-anchored-text-is-deleted/4055461). Forum evidence only, not Microsoft documentation.
- Confluence Cloud: inline comments are auto-resolved with the reason "text was deleted" even when the highlighted text is still on the page. Reported after an edit that did not touch the text and after reverting to an older version. Resolved threads reportedly cannot be reopened. — [Jira CONFCLOUD-79573](https://jira.atlassian.com/browse/CONFCLOUD-79573); [Atlassian Community thread](https://community.atlassian.com/t5/Confluence-questions/Comments-marked-resolved-due-to-text-deletion-but-not-actually/qaq-p/1499810).
- Confluence Data Center: cut-and-paste of commented text is treated as deletion, which resolves the comment. Atlassian's KB suggests the Source Editor as a workaround. — [Atlassian KB](https://support.atlassian.com/confluence/kb/keep-inline-comments-while-editing-confluence-pages/) (linked from search; the text about cut-and-paste comes from the Jira/community results).
- Google Drive API: an anchor can be supplied when creating a comment and is returned on read, but Google Workspace editor apps (Docs) treat API-created comments as unanchored. Deleted comments return `deleted: true` with no content. Anchors are tied to a document revision. — [Drive API: manage comments](https://developers.google.com/drive/web/manage-comments). I did not find Google's statement of what happens to a comment when its anchored text is deleted in the Docs UI.
- Box: a community post says comments can stop linking to the main text after the anchored text is altered or deleted, and suggests restoring a previous version. — [Box community post](https://support.box.com/hc/en-us/community/posts/39694999950867/comments/39717564091539). Single user report.
- Notion: the developer API ties an inline comment to a whole block, and updating comment text does not change the anchor. — [Notion developer guide](https://developers.notion.com/guides/data-apis/working-with-comments). Notion's behavior on deleting highlighted text is not documented in the sources I reached. A third-party guide says edited comments are marked as edited and stay on their highlight. [Thomas Frank's Notion guide](https://thomasjfrank.com/learn-notion/comments/) (not fetched; from search snippet).
- Excel cell notes: in older-style cell comments, the note is anchored to a cell, but the box can drift from its cell when rows are sorted, filtered or inserted. A WPS page describes a "Move and size with cells" property in Format Comment; convert data to an Excel Table or select all columns before sorting. Mostly forum and vendor sources. — [WPS support page](https://www.wps.com/office-quick-solution/document-file-issues/how-to-fix-excel-notes-and-comments-not-moving-with-cells/); [MrExcel thread](https://www.mrexcel.com/board/threads/comment-move-after-sorting-help.978290/). Excel's own documentation was not reached.

### Inferences
- The product behaviors fall into four families. (a) Delete the comment with its text (Word). (b) Auto-resolve it with a "deleted" reason (Confluence). (c) Keep it but detach it, possibly to the document as a whole (Google Drive API, Box). (d) Anchor to a block or a cell, which changes what "deleted" means (Notion blocks, Excel cells).
- Confluence's false "deleted" resolutions suggest its anchor is matched by text or by a revision diff, not by a stable character identity. This is an inference from the symptoms reported, not confirmed from source.
- The OOXML model stores range markers inside the content stream. Deleting the runs between the markers can remove the markers too, which would explain Word's behavior. This is an inference from the model, not tested.

### Gaps
- No primary Google Docs help article or Google Docs source on comment anchor deletion was reached. The Google Docs search returned mostly Drive API docs and Word forum threads.
- Notion help center, Quip, Dropbox Paper and Confluence's official docs were not reached.
- Excel's official documentation on note positioning was not reached.

## 2. CRDT approaches: relative positions, cursors, and span marks

### Takeaway
CRDT frameworks anchor to element identity, not index. Yjs `RelativePosition` and Automerge `Cursor` both do this. Peritext anchors marks to the gaps between characters and keeps deleted characters as tombstones, so comment spans survive deletion until a `removeMark` op supersedes them. Yjs documentation says a position returns null when it cannot be referenced or its type is deleted, but does not say whether a position anchored to a deleted character still resolves.

### Cited Findings
- Yjs relative positions: a relative position is "fixated to an element in the shared document" and is unaffected by remote changes. Creating one from `(type, index, assoc)`: default `assoc >= 0` binds to the character after the index; `assoc < 0` binds to the character before it. Converting back with `createAbsolutePositionFromRelativePosition` returns null "if the relative position cannot be referenced, or the type is deleted." — [Yjs docs: relative positions](https://docs.yjs.dev/api/relative-positions). The page does not state whether a position anchored to a deleted character still resolves; the page does not use the term "item IDs."
- Yjs forum and community pages: relative positions are the recommended way to sync ranges such as comments, and editor offsets must be converted carefully. — [Yjs forum: converting editor selection](https://discuss.yjs.dev/t/converting-editor-selection-into-absolute-position-for-yjs-doc/2762); [y-prosemirror relative position thread](https://discuss.yjs.dev/t/y-prosemirror-mapping-a-single-relative-position-when-doc-changes/851). Only search snippets were read.
- Automerge: `getCursor` returns a cursor for a text position; cursors are relative anchors that keep pointing at the same spot through edits, and a companion function returns the current index. — [Automerge JS getCursor](https://automerge.org/automerge/api-docs/js/functions/getCursor.html). The Rust crate documents a cursor as an identifier of a position in a sequence, tracked by operation ID. — [automerge Rust cursor.rs](https://docs.rs/crate/automerge/latest/source/src/cursor.rs). Automerge Repo's React `cursor` helper is marked experimental. — [automerge-repo React](https://automerge.org/automerge-repo/modules/_automerge_react.slim.html)
- Peritext (Ink & Switch, CSCW 2022, Litt, Lim, Kleppmann, van Hardenberg): formatting is a set of `addMark`/`removeMark` ops with a mark type (bold, italic, link, comment) and start and end anchors. Each character has an anchor before and after it; span boundaries attach to these gaps, not to indexes. Multiple comments can cover one character; all are kept, and a comment is removed only when a matching `removeMark` supersedes it. — [Peritext essay](https://inkandswitch.com/peritext/); [Kleppmann's summary](https://martin.kleppmann.com/2022/11/08/peritext-rich-text-crdt.html). Comments and links do not grow when text is typed at their boundary; bold and italic do. Deleted characters remain as tombstones, so marks survive deletion. The essay does not say explicitly what happens to a comment whose entire covered text is deleted; tombstoned spans are excluded from display, but the ops remain in history.
- Ink & Switch on comments: Litt noted he had not found a good way to leave inline comments on a shared document that live in the shared repository, which motivated treating comments as marks. — [Litt, "Contemplation and Collaboration with CRDTs"](https://buttondown.com/geoffreylitt/archive/contemplation-and-collaboration-with-crdts). Quote from search snippet only.
- Automerge's rich text work added a portable inline-marks and blocks representation, with a reference ProseMirror binding. — [Ink & Switch Dispatch 004](https://inkandswitch.com/newsletter/dispatch-004).
- Peritext implementations: a TypeScript prototype with a ProseMirror integration, and a Rust crate `abyo-crdt` implementing Peritext-style spans with valued marks such as `href` and `color`. Not reviewed beyond search results. — [mintterteam/peritext](https://gh.hhj520.top/mintterteam/peritext); [abyo-crdt text.rs](https://docs.rs/crate/abyo-crdt/latest/src/abyo_crdt/text.rs.html)

### Inferences
- Yjs and Automerge cursors are the same design in different libraries: identify the anchor by the operation or item that created the character. Insertions elsewhere do not move the anchor. The open question for comments is whether a cursor whose character was deleted still resolves to a stable index. The Yjs docs do not say, but CRDT tombstones make it plausible; this should be tested, not assumed.
- Peritext's two-anchor-per-character design is the closest published model for comment ranges. Its tombstones mean a comment range can survive deletion of its text, and the comment then renders as empty. Whether an application treats this as "deleted" or "detached" is a product choice, not a CRDT property.
- ProseMirror does position mapping through step maps; a decoration set maps with `set.map(tr.mapping, tr.doc)`. The bias argument picks which side a position sticks to on insertion at the boundary. Mapping does not invent new anchor identity; a document-local comment mark therefore moves only as the editor's own transforms move it. — [ProseMirror guide](https://prosemirror.net/docs/guide/#transform). The guide does not say what a position inside a deleted range maps to.

### Gaps
- Yjs, Automerge and Peritext behavior when the anchored text is fully deleted was not confirmed from source or from tests. The Yjs API doc on this is silent.
- Automerge marks docs and the Automerge Repo cursor docs were not read beyond search snippets.
- Lexical, Slate, Tiptap comment marks: not found. The Tiptap comments package page returned 403 to WebFetch. Tiptap's comment extension is believed to be a paid cloud feature; this is unverified.
- The Peritext CSCW paper PDF was not read directly.

## 3. Operational transformation

### Takeaway
OT tracks anchors by transforming their index against concurrent operations, not by identity. The Sun & Ellis 1998 CSCW paper is the standard survey and introduced intention preservation as a correctness condition alongside convergence and causality preservation. I did not reach its full text, so statements about what it says about anchors are not verified.

### Cited Findings
- Sun & Ellis, "Operational Transformation in Real-Time Group Editors: Issues, Algorithms, and Achievements," CSCW 1998, pp. 59–68, DOI 10.1145/289444.289469. — [BibTeX record](https://bibtex.github.io/CSCW-1998-SunE.html). Full text not read.
- A later paper describes Sun & Ellis as adding intention preservation to convergence and causality preservation. — same BibTeX index page, cited by search snippet.
- Real Differences between OT and CRDT for Co-Editors (arXiv 1810.02137) compares the two approaches for co-editing. Not read beyond the title in search results. — [arXiv](https://arxiv.org/pdf/1810.02137)

### Inferences
- In OT, a comment anchor is a pair of indices transformed by each concurrent insert and delete. A deletion that spans an anchor endpoint has to pick a convention (clamp to the deletion boundary, or collapse the range). This is the same question CRDTs answer with tombstones, and it is not resolved here.

### Gaps
- Google Wave (Wave Protocol, OT on structured documents, annotations) was not searched. This is a clear gap, since Wave had annotation ranges.
- OT-specific comment or annotation anchoring in ShareDB, Jupiter, or Google Docs' own engine was not searched.

## 4. Comments on structured data and stable IDs

### Takeaway
Spreadsheets anchor comments to cell addresses, which break under row moves. Structured stores that want stable comment anchors use record IDs, not positions. I did not gather primary-source material on JSON or record-level comment anchoring.

### Cited Findings
- Excel and WPS: comment boxes drift from their cells after sort, filter or row insert; users report the problem has existed for many versions. — [MrExcel thread](https://www.mrexcel.com/board/threads/comment-move-after-sorting-help.978290/); [WPS support page](https://www.wps.com/office-quick-solution/document-file-issues/how-to-fix-excel-notes-and-comments-not-moving-with-cells/). Forum sources.
- Notion's developer API attaches comments to a block by ID, not to a character range. — [Notion developer guide](https://developers.notion.com/guides/data-apis/working-with-comments).
- Automerge cursors identify text positions by operation ID, which is the same principle applied to a sequence. — [automerge cursor.rs](https://docs.rs/crate/automerge/latest/source/src/cursor.rs).

### Inferences
- Record-level comments (a comment on a JSON object or spreadsheet row) avoid the range problem by anchoring to a stable ID. The cost is granularity: a comment on a whole record cannot point at a phrase inside it. Richer anchors (a path plus an offset inside a string field) need a CRDT-style position for the offset part.

### Gaps
- Google Sheets cell-comment behavior, Excel threaded comments, Airtable/Notion database comments, and JSON-with-comments anchoring (such as JSON Pointer plus range) were not searched.

## Historical and related prior art (not yet covered)
- Sun & Ellis 1998 OT (above). Earlier group-editor work (for example the GROVE system, Ellis & Gibbs 1989) is referenced in the literature but was not verified here.
- Google Wave annotations, Xerox PARC and ellipsis-era shared editors, and Quip/Dropbox Paper comment behavior were not searched.

## Sources
- [Peritext essay](https://inkandswitch.com/peritext/)
- [Peritext summary, Kleppmann](https://martin.kleppmann.com/2022/11/08/peritext-rich-text-crdt.html)
- [Ink & Switch Dispatch 004](https://inkandswitch.com/newsletter/dispatch-004)
- [Litt, Contemplation and Collaboration with CRDTs](https://buttondown.com/geoffreylitt/archive/contemplation-and-collaboration-with-crdts)
- [Yjs relative positions](https://docs.yjs.dev/api/relative-positions)
- [Automerge getCursor](https://automerge.org/automerge/api-docs/js/functions/getCursor.html)
- [automerge cursor.rs](https://docs.rs/crate/automerge/latest/source/src/cursor.rs)
- [ProseMirror guide](https://prosemirror.net/docs/guide/#transform)
- [OOXML commentRangeEnd (docx4java mirror)](https://webapp.docx4java.org/OnlineDemo/ecma376/WordML/commentRangeEnd.html)
- [Microsoft CommentRangeEnd class](https://learn.microsoft.com/en-us/dotnet/api/documentformat.openxml.wordprocessing.commentrangeend)
- [Word deletion forum thread](https://techcommunity.microsoft.com/discussions/word/how-to-stop-comments-being-deleted-when-anchored-text-is-deleted/4055461)
- [Drive API manage comments](https://developers.google.com/drive/web/manage-comments)
- [Box community post](https://support.box.com/hc/en-us/community/posts/39694999950867/comments/39717564091539)
- [Confluence CONFCLOUD-79573](https://jira.atlassian.com/browse/CONFCLOUD-79573)
- [Atlassian Community thread](https://community.atlassian.com/t5/Confluence-questions/Comments-marked-resolved-due-to-text-deletion-but-not-actually/qaq-p/1499810)
- [Atlassian KB, keep inline comments](https://support.atlassian.com/confluence/kb/keep-inline-comments-while-editing-confluence-pages/)
- [Notion developer guide](https://developers.notion.com/guides/data-apis/working-with-comments)
- [WPS Excel notes page](https://www.wps.com/office-quick-solution/document-file-issues/how-to-fix-excel-notes-and-comments-not-moving-with-cells/)
- [MrExcel thread](https://www.mrexcel.com/board/threads/comment-move-after-sorting-help.978290/)
- [Sun & Ellis 1998 BibTeX record](https://bibtex.github.io/CSCW-1998-SunE.html)
- [arXiv 1810.02137, OT vs CRDT](https://arxiv.org/pdf/1810.02137)
- [mintterteam/peritext](https://gh.hhj520.top/mintterteam/peritext)
