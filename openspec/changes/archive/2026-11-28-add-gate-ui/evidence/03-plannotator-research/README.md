# Evidence 03: what Plannotator returns, read from its source

Two research notes of 2026-11-27, read from the source of Plannotator at the tag `v0.28.32`. A small model wrote them. Each answer says whether it was read in the source or inferred.

**Findings that the design rests on.**

- The quote of a comment is the browser's selection string, so it is the text as the page shows it. The main session checked this in `packages/ui/hooks/useAnnotationHighlighter.ts`, line 601.
- The line that a comment names is the first source line of its paragraph.
- The results are `approved`, `annotated` and `dismissed`. An approve keeps its comments in the feedback text.
- The comment types are a general comment, a comment on a selection and a deletion. A direct edit arrives as a diff.
- The server takes comments from outside at `POST /api/external-annotations`. The main session checked the route in `packages/server/external-annotations.ts`, line 155. The data shape was not run.
- The release has the binary `plannotator-linux-x64` with a `.sha256` file.

**Files.** `note.md` answers the five questions on the result. `preload.md` answers how a page can start with a comment in it.

**Left out.** Nothing. The copies of the source files that the research fetched were not kept.
