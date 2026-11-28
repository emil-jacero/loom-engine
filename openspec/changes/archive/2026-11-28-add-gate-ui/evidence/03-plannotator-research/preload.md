# Plannotator v0.28.32: pre-loading comments into `annotate`

Source: github.com/backnotprop/plannotator, tag `v0.28.32` (commit `86538b35d3ac79d01a98235b9133ff2ce04dabcc`), Apache-2.0. All files read via `gh api repos/backnotprop/plannotator/contents/<path>?ref=v0.28.32`. Nothing was run. GitHub code search was rate-limited, so the "not found" results come from reading the named files and the CLI help, not from a repo-wide grep.

"read in source" = seen in the file at the tag. "inferred" = my reasoning from the code, not verified at runtime.

## Q1. Pre-loading comments into `annotate`

### Mechanism A (exists): HTTP endpoint on the running local server, used before or during the page being open

Read in source. The `annotate` server exposes `/api/external-annotations`. The store is in memory, one per server process.

- Mount: `packages/server/annotate.ts` L51 (import), L582 `const externalAnnotations = createExternalAnnotationHandler("plan");`, L1442-1446 (`externalAnnotations.handle(req, url, ...)` on every request that reaches it). The annotate server is `mode = "annotate"` by default (L291).
- Routes: `packages/server/external-annotations.ts` L48-49 (`BASE = "/api/external-annotations"`, `STREAM = ${BASE}/stream`); L94 SSE stream; L140-152 GET snapshot (`{annotations, version}`); L155-172 POST (`201 { ids }`, `400 { error }`); L175-207 PATCH `?id=`; L210-226 DELETE `?id=` / `?source=` / all.
- The SSE stream sends a `snapshot` of all stored annotations on connect (L104-109). A comment POSTed before the browser opens is therefore delivered when the page connects. Client: `packages/ui/hooks/useExternalAnnotations.ts` L18-20 (`/api/external-annotations/stream`), L49-100 (EventSource, polling fallback). The annotate editor uses it at `packages/editor/App.tsx` L164 and L2366.
- Shape of one comment in `annotate` (the server applies `transformPlanInput`, `packages/core/external-annotation.ts` L148-229):
  - Required: `source` (string; `requireString`, L113-119, and `unwrapBody` L105-110 needs a `source` field or an `annotations` array).
  - `text` (string, non-empty) required, L162-164.
  - `type`: `"DELETION" | "COMMENT" | "GLOBAL_COMMENT"`, default `GLOBAL_COMMENT` (L146, L166-167).
  - `originalText` required for `DELETION` (L175-177) and for `COMMENT` (L183-187). The error text says: "Use GLOBAL_COMMENT for sidebar-only feedback."
  - Optional: `author` (string), `diagramAnchor`, `imageRegion` (validated, L192-210).
  - Stored object, L212-225: `id` (uuid), `blockId: "external"`, `startOffset: 0`, `endOffset: 0`, `type`, `text`, `originalText` (or `""`), `createdA`, `author`, `source`.
  - Batch: `{ "annotations": [ {...}, {...} ] }` (L89-103). Single: `{ "source": ..., ... }`.
- Anchor or free text: a `GLOBAL_COMMENT` needs only `source` and `text`. No text selection is needed. A `COMMENT` needs an exact `originalText` to pin to, and an anchor that does not match leaves it unplaced. Read in source for the requirement; the "unplaced" behaviour is inferred.
- Example (plan-shape request, from `apps/marketing/src/content/docs/integrations/external-annotations-api.md` L31-40 and L57; this is the documented example, not a file this agent ran):
  ```
  curl -X POST http://localhost:PORT/api/external-annotations -H 'Content-Type: application/json' \
    -d '{"source":"my-tool","type":"GLOBAL_COMMENT","text":"..."}'
  ```
  The `annotate` port is printed at start, or set with `PLANNOTATOR_PORT` (`packages/server/annotate.ts` L11).
- Caveats:
  - The store is in memory in the server process (`external-annotations.ts` L58). A new `annotate` run starts with an empty store, so the POST must go to the new run's port after it starts.
  - The POST handler has no origin or session check of its own (`external-annotations.ts` L155-172). The server-level checks (`isSameOriginOrNoOrigin`, `checkServerSession`) sit on other routes (`annotate.ts` L1163, L1240, L1254). Inferred: any local client can POST.
  - The docs (`external-annotations-api.md` L100) say annotate uses the same endpoint as plan review; the code confirms this, with the plan transformer.
  - The handler does not check `PLANNOTATOR_REMOTE`. Whether a remote/container run serves it the same way is inferred, not verified.

### Mechanism B (exists): restore from the draft store (file path or content key)

Read in source, with the write path inferred.

- Storage: `packages/shared/data-dir.ts` L45-52: the directory is `PLANNOTATOR_DATA_DIR` if set, otherwise the default data dir. `packages/shared/draft.ts` L19-23: drafts live in `<data dir>/drafts/`. L29-31: `contentHash` = first 16 hex chars of SHA-256. L33-35: `<key>.json`.
- Keys: `packages/shared/annotate-draft.ts` L46-48, `annotateFileDraftKey(abs) = "file-" + contentHash("v1|file|" + abs)`. L116-120: the session loads by content key and by path key.
- Restore: `annotate-draft.ts` L150-157 `load()`; `/api/draft` GET in `packages/server/annotate.ts` L1362-1385; the editor restores externals too (`App.tsx` L2387-2390 "draft-restored externals").
- A caller could write `<data dir>/drafts/file-<hash>.json` before start. The body would be the client's own draft shape, including `draftGeneration` and `ts`, and `annotations` in the editor's `Annotation` format (`annotate-draft.ts` L86, the `DOCUMENT_OWNED_FIELDS` set). I did not confirm the exact required fields, and the shape is an internal client format. **Inferred and fragile; not recommended.**

### Mechanism C (exists, but not a pre-load for a file): share-link URL hash

Read in source.

- A URL hash is the deflate-raw, base64url compression of `SharePayload`: `{ p: markdown, a: [ShareableAnnotation...], g?, d?, s? }`. `packages/ui/utils/sharing.ts` L19-30 (types), L186-210 (generate). `packages/core/compress.ts` L9-13 (`CompressionStream('deflate-raw')`).
- Annotations: `['G', text, author, images?]` for a global comment, `['C', originalText, text, author, ...]` for a comment, `['D', originalText, author, ...]` for a deletion (`sharing.ts` L20-23). `fromShareable` at L117-135.
- Load: `packages/ui/hooks/useSharing.ts` L212-245: on page load with a hash, `setMarkdown(payload.p)` (L228) replaces the document, `setAnnotations(fromShareable(payload.a, ...))` (L235-236), and `isSharedSession` becomes true (L245). The editor also suppresses some features when `openedWithHash` or `isSharedSession` is set (`App.tsx` L640, L6968).
- Result: a hash could carry comments, but it also replaces the document text with `p`, so it cannot re-open the reviewed file as-is. It is not a clean pre-load for this use. The annotate server itself does not decode a hash (`packages/server/share-url.ts` L42 only creates `{ p, a: [] }`).

### Mechanisms checked and not found

- CLI flags: the `annotate` usage (`apps/hook/server/cli.ts` L157, L380-400) lists `--markdown --no-jina --tailscale --gate --json --hook --require-approval --result-file`. None takes annotations. Read in source.
- Stdin: stdin is read only by `annotate-last --stdin` (`cli.ts` L158, L409), for message content, not annotations. For `annotate`, no stdin input found (`cli.ts`; `apps/hook/server/annotate-command.ts` has no stdin read). Read in source.
- Environment variables: the `PLANNOTATOR_*` names read on the annotate paths are `PORT`, `REMOTE`, `DATA_DIR` (draft location), `ANNOTATE_HISTORY`, `AGENT_TERMINAL_REMOTE`, `GIT_REMOTE_CHECK`, `INBOX_*`, `TELEMETRY`, `UPDATE_CHECK`, `URL_HOST`. None loads annotations. Read in source (`annotate.ts`, `cli.ts`, `draft.ts`, `annotate-draft.ts`, `annotate-command.ts`, `data-dir.ts`).
- A file beside the document (sidecar `.json` or annotation file): none found in the annotate path (`annotate.ts`, `annotate-draft.ts`, `draft.ts`).
- A PATCH or DELETE is not a way to add (PATCH updates an existing id only, `external-annotations.ts` L202-206).

**Recommended mechanism for Loom: A.** POST a `GLOBAL_COMMENT` (or a `COMMENT` with an exact `originalText`) to `/api/external-annotations` on the running server, before the reviewer opens the page or while it is open. The SSE snapshot carries it on connect.

## Q2. Several files in one `annotate` review: how the feedback names each file

Read in source, except where marked.

- The CLI opens several existing paths as one review, in the given order, with one decision: `cli.ts` L382-386; `docs/agent-guides/annotate.md` L133.
- Bundle parsing, `packages/shared/annotate-bundle.ts` L84-97 (at least 2 files, distinct paths). Files joined for the header, L103-105:
  ```
  export function annotateBundleTargetText(paths: readonly string[]): string {
    return paths.join(", ");
  }
  ```
- Header word and target, `apps/hook/server/host-result.ts` L214-221:
  ```
  return kind === "folder" ? "Folder" : kind === "url" ? "URL" : kind === "bundle" ? "Files" : "File";
  ...
  return context.kind === "bundle" ? annotateBundleTargetText(context.bundlePaths ?? []) : context.target ?? "";
  ```
  The prompt call, L282: `getAnnotateFileFeedbackPrompt(runtime, context.config, { fileHeader: header, filePath: annotateTargetText(context), feedback })`. The editor does the same at `packages/editor/App.tsx` L4240-4241: `return { fileHeader: 'Files', filePath: annotateBundleTargetText(bundlePaths) };`.
- The template, `packages/shared/prompts.ts` L72-73 (default):
  ```
  "# Markdown Annotations\n\n{{fileHeader}}: {{filePath}}\n\n{{feedback}}\n\nPlease address the annotation feedback above."
  ```
  The same string in code: `packages/core/feedback-templates.ts` L42 (`${fileHeader}: ${options.filePath}`). So the agent message reads `Files: <path a>, <path b>` on one line (inferred from the template plus the join).
- The Markdown export, per file. Heading for the per-file sections, `packages/ui/utils/parser.ts` L1449-1452:
  ```
  export const BUNDLE_DOC_EXPORT_HEADING: LinkedDocExportHeading = {
    title: 'File Feedback',
    intro: 'The following feedback is on the files under review, one section per file, in the order they were given for review.',
  };
  ```
  Each file's section is written in `exportLinkedDocAnnotations`, L1458 and L1467: `output += \`## ${filepath}${isConverted ? ...}\n\n\`;`. So a second-or-later file's items sit under `## <path as the server keys the document>`. The order follows the bundle order (`packages/editor/feedbackDocuments.ts` L104-112, L127-128).
- Primary section, `parser.ts` L1392 (`` `# ${title}\n\n` ``). For a bundle the title is `Review Feedback` (`App.tsx` L2527). That primary section prints items under the title with **no file path heading** (`exportAnnotations`, L1368-1414). Inferred: the file of an item in the primary section is named only when its document is in the linked/document map (`packages/ui/hooks/useLinkedDoc.ts` L830-859). I did not confirm which document is primary for a bundle, so for two files it is not verified which one (if either) is unnamed in the export.
- Per-item file name in a bundle: the archive record includes `documents: [{ path, annotationCount }]` in bundle order (`host-result.ts` L248; `annotate-bundle.ts` L108-121). Read in source.

Open point to check before relying on Q2: whether the first (primary) file's items carry a file name in the Markdown export. The code path I read says the primary section has no per-item path heading.
