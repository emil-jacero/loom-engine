# Plannotator 0.28.32: what the annotate result contains

Source: [backnotprop/plannotator](https://github.com/backnotprop/plannotator), tag `v0.28.32` (Apache-2.0, confirmed via `gh repo view`). Release published 2026-10-27. All paths below are repo paths at that tag. Line numbers are from the files as fetched at the tag (`gh api .../contents/<path>?ref=v0.28.32`).

Labels: **[read]** = read in the source at the tag. **[inferred]** = my reasoning from read code, or from general knowledge of a tool, not stated in the repo.

---

## 1. Source of the quoted text

**Answer: the quote is the browser's selection string of the RENDERED page, not the Markdown source. [read]**

- The annotation's `originalText` is set from `source.text` in the highlighter (`packages/ui/hooks/useAnnotationHighlighter.ts`, lines ~1069, ~1138, ~2158). The text is the selection string, with `.annotation-exclude` chrome removed (`quoteWithoutExcludedText`, line ~616; comment at lines ~598-606: "That string becomes `originalText`: the quote in the panel, the quote handed to the agent...").
- The block that owns an annotation is found by walking up from the DOM node to the nearest `[data-block-id]` and reading `parent.textContent` (lines ~1043-1054). Offsets are computed against rendered text, not source text.
- Chrome such as list markers is excluded from the quote only when it has `.annotation-exclude`, per the comment at lines ~296-304 (`paintedTextOf`: "Not `textContent`...").
- Link, bold, and inline code: the renderer turns `[label](url)`, `**x**` and `` `x` `` into DOM nodes (`packages/ui/components/InlineMarkdown.tsx`, header comment lines 572-578: "emphasis (**bold**...), `code`, ... [label](url)..."; a link renders as an `<a>` at lines ~436-450). So a selection that spans them yields the label/text, **without** the `[`, `](url)`, `**` or backticks. **[inferred]** from this DOM path. I did not trace every emphasis branch line by line.
- List markers: the selection may or may not include them, depending on whether they carry `.annotation-exclude`. Not settled from the code I read.

**Consequence for the Loom check:** a quoted passage that crosses syntax will NOT be an exact substring of the Markdown source. Quotes of plain prose will usually match, but the match is not guaranteed (HTML entities, smart punctuation via `transformPlainText`, and whitespace all change the string; `paintedTextOf` compares with whitespace removed for this reason).

## 2. Meaning of `(line N)`

**Answer: a 1-based line number of the SOURCE file, taken from the block's first line. [read]**

- `packages/ui/utils/parser.ts` `parseMarkdownToBlocks` (lines ~340-400): `const lines = cleanMarkdown.split('\n')` and `const currentLineNum = i + contentStartLine;`. With no frontmatter `contentStartLine` is 1, so `startLine` = index + 1 = the source line number.
- With frontmatter, `contentStartLine` comes from `splitFrontmatter` (lines ~156-287), so numbering still counts the frontmatter lines.
- The label is built in `lineLabelForAnnotation` (lines ~1065-1076): `line ${block.startLine}` for a one-line block, else `lines ${startLine}–${end}` (end from `blockEndLine`, lines ~752-759). So `(line N)` names the **block** containing the selection, not the exact selected line.
- Exceptions: a diff block gives no label; a diagram region gives `line` from the region (lines ~1069-1070).
- `(line N)` is a block span, not a character position. A selection inside a long paragraph reports the paragraph's first line.

## 3. Decision values and when each one is emitted

**Answer: `approved`, `annotated`, `dismissed`. The JSON from `--result-file` drops the `annotations` array. Annotations reach the output only as Markdown inside `feedback`, and only if the UI sends them. [read]**

The `--gate --json --result-file` invocation is strict. `apps/hook/server/cli.ts` lines 61-100 (`parseStrictAnnotateOptions`): `--result-file` requires `annotate` with `--gate --json`, and rejects `--hook`. The serializer is `serializeStrictAnnotateResult` in `apps/hook/server/strict-annotate-result.ts` lines 68-82:

```ts
if (result.approved) {
  return JSON.stringify({ decision: "approved",
    ...(result.feedback ? { feedback: result.feedback } : {}) });
}
if (result.exit) return JSON.stringify({ decision: "dismissed" });
return JSON.stringify({ decision: "annotated", feedback: result.feedback || "" });
```

- `approved`: from `POST /api/approve` (`packages/server/annotate.ts` lines ~1486-1521). `feedback` appears only when non-empty.
- `annotated`: from `POST /api/feedback` (`annotate.ts` lines ~1544-1575, the Done/Send path). `feedback` may be the zero-state sentence (`ANNOTATE_NO_FEEDBACK_SENTENCE`, `packages/editor/annotateSubmission.ts` line 40).
- `dismissed`: from `POST /api/exit` (`annotate.ts` lines ~1469-1477) and from the agent-close path (`closedBy: "agent"`, lines ~827 and ~855). **[read]** for the code paths; the exact UI trigger for each is not traced further.
- Exit codes (`strict-annotate-result.ts` lines 84-89): `annotateOutcomeExitCode` returns 1 only when `requireApproval` is set and the result is not approved. With `--result-file` alone (no `--require-approval`) the process exits 0 for every reviewer outcome. Startup or publication errors exit 2 (`STRICT_GATE_ERROR_EXIT_CODE`, line 30). Startup errors are 2 under a strict flag (`annotateStartupFailureExitCode`, lines 62-66).
- Result file: written to a temp file in the same directory, then hard-linked into place (`writeAnnotateResultFile`, lines 139-161). `assertResultPathAvailable` (lines 98-123) **refuses an existing result path** with `Result file already exists`. The Loom wrapper must give a fresh path per run.

**Approve with annotations present:** the UI's approve body always carries `annotations` (`packages/editor/App.tsx` ~4659-4672: `annotations: discard ? [] : getSubmittedAnnotations()`). `feedback` is set only when `hasFeedbackToSend` is true, which requires `hasFeedbackContent` (line ~3402: `hasAnyAnnotations || hasDirectEdits || hasSavedFileChanges`) and no delivery to an agent terminal (line ~4332). When it is set, `feedback` = `buildCompleteAnnotateFeedback(...)` (`App.tsx` ~3516), the full Markdown export. The server stores `annotations` in the decision (`annotate.ts` ~1513-1516), but the strict serializer prints only `decision` and `feedback`. **Result:** an Approve with annotations gives `{"decision":"approved","feedback":"<the same Markdown as Done>"}`. The annotations are present as text in `feedback`, not as JSON objects, and there is no `annotationCount`. **[read]** for the code path. **[inferred]** that the agent-terminal branch is not taken in a plain gate session, since no terminal was set up.

The non-strict `--json` formatter (`apps/hook/server/annotate-output.ts` lines 89-115) differs: it adds `annotationCount` and `target`. Not used by `--result-file`.

## 4. Annotation types and their Markdown shape

**Answer: `AnnotationType` has only three values. Replacement and insertion do not exist as types. [read]**

`packages/ui/types.ts` lines 19-23:

```ts
export enum AnnotationType {
  DELETION = 'DELETION',
  COMMENT = 'COMMENT',
  GLOBAL_COMMENT = 'GLOBAL_COMMENT',
}
```

Shapes come from `renderAnnotationEntries` in `packages/ui/utils/parser.ts` (lines 1194-1340). Each entry is `## N. ` (level 2 for a single file; `### ` for a grouped page or linked document) followed by its `(line ...)` label:

- **DELETION** (line ~1309): `Remove this` + fenced `originalText` + `> I don't want this in the {subject}.`
  ```
  ## 3. (line 6) Remove this
  ```
  w OpenAI automatic caching works, and its minimum p
  ```
  > I don't want this in the file.
  ```
- **COMMENT** (default branch, lines ~1313-1319 and the `commentHeadingLine` helper at lines ~782-789): heading `Feedback on: "{originalText}"`, then `> {text}`. Variants: a quick label `[{label}] {heading}` with an optional `> {tip}`; a diagram location line; an element heading `Feedback on the <tag> element ...` for a text-less element; an image-region heading `Feedback on a region of the image {src}`.
- **GLOBAL_COMMENT** (line ~1329): `General feedback about the {subject}` + `> {text}`. The `subject` is `file`, `plan`, `document`, etc.
- **Diff-context comment**: the line label is replaced by `[In diff content]` (line ~1302).
- **Replies** (threaded): `**Replies:**` then `- **Reply (author):** text`, nested (lines ~1262-1278).
- **Document wrapper** (`exportAnnotations`, lines 1368-1452): `# {title}` (`File Feedback` for a file; line ~2527 in App.tsx), then `I've reviewed this {subject} and have N piece(s) of feedback:`, then the entries, then `---`.
- **Edit mode, plan or document**: `# Direct Edits` + a fenced `diff` unified patch of `plan.md` (`packages/editor/directEdits.ts` lines 57-78). Saved file changes: `## {path}` + fenced `diff` (lines 88-102). These are **appended** to the feedback Markdown (`composeFeedbackWithDirectEdits`, line ~81). They are the closest thing to replacement or insertion, and they are diffs, not annotation objects.
- **Code file references**: a `# Code File Feedback` section (`parser.ts` line ~1527).
- **Question answers**: `Answer to the question "..."` (`exportAnnotationEntry`, line ~990).
- **Attached images**: `**Attached images:**` + `` - [name] `path` ``.

## 5. Binary publication, install, runtime

**Answer: GitHub release assets with a `.sha256` sidecar per binary, no signature file. The install script verifies SHA-256 and makes attestation opt-in. [read]**

- Build: `.github/workflows/release.yml` lines 111-163. `bun build apps/hook/server/index.ts --compile --target=bun-linux-x64-baseline --define "__CLI_VERSION__=..." --outfile plannotator-linux-x64`, then `sha256sum plannotator-linux-x64 > plannotator-linux-x64.sha256`.
- Release v0.28.32 assets (from `gh release view v0.28.32 -R backnotprop/plannotator`): `plannotator-linux-x64`, `plannotator-linux-x64.sha256`, `plannotator-linux-arm64(.sha256)`, `plannotator-darwin-*`, `plannotator-win32-*`, `plannotator-paste-*`, `plannotator-0.28.32-release-sbom.cdx.json(.sha256)`. **No `.sig`, `.asc` or cosign file.** Provenance is a SLSA attestation produced in a separate `attest` job (`release.yml` lines 1083-1105), not a detached signature.
- Install script (`scripts/install.sh`): `binary_url=".../releases/download/${latest_tag}/${binary_name}"`, `checksum_url="${binary_url}.sha256"` (lines 797-798); `expected_checksum=$(curl ... "$checksum_url" | cut -d' ' -f1)` (line 805); comparison with `sha256sum` (lines 808-816), exit 1 on mismatch. Destination `$HOME/.local/bin/plannotator` (line 7, line ~1021). Default `verify_attestation=0` (line 527); `--verify-attestation` or `PLANNOTATOR_VERIFY_ATTESTATION=1` requires `gh attestation verify` (lines 521-570, 820-860).
- **[inferred]** The `.sha256` file comes from the same release as the binary, so it does not defend against a tampered release. Only the attestation (opt-in) does.
- Runtime dependencies: the binary is a Bun-compiled single file. The HTML pages are imported with `import planHtmlPath from "../dist/index.html" with { type: "file" }` (`apps/hook/server/index.ts` lines 258-262). **[inferred]** Bun embeds these in `--compile` output. The repo does not state it. Bun-compiled Linux binaries are dynamically linked against glibc; bookworm ships glibc 2.36. **[inferred]** No other runtime package should be needed. I did not run the binary, per instructions.
- `PLANNOTATOR_REMOTE`: `packages/server/remote.ts` lines 5-6 and 59-89. `1`/`true` forces remote; `0`/`false` forces local; unset falls back to SSH env vars.
- `PLANNOTATOR_PORT`: fixed port or inclusive range (lines 97-117, via `parsePortSelection`, `packages/shared/port-range.ts`). Invalid value: a warning, then the default.
- Default port: remote mode uses `DEFAULT_REMOTE_PORT = 19432` (`remote.ts` line 15) when `PLANNOTATOR_PORT` is unset. Local mode uses port 0 (random).
- **Bind address**: `getServerHostname()` returns `"0.0.0.0"` in remote mode and `"127.0.0.1"` otherwise (`remote.ts` lines 191-193, comment at 186-190: "keep remote sessions reachable via the container or host network interface"). So in a container with `PLANNOTATOR_REMOTE=1` the server binds all interfaces on 19432 (or the configured `PLANNOTATOR_PORT`).
- Port in use: the server errors with a message naming `PLANNOTATOR_PORT` (`remote.ts` ~48-54, 160, 173). For a strict gate this exits 2 (`index.ts` lines 367-371).

---

## Not found / gaps

- Whether `preflight` or the UI forces `--gate` to use `feedback` vs `annotations` in every path: only the approve and feedback paths were read. The agent-terminal branch was not traced.
- Emphasis and list-marker handling inside the selection was not traced to the line level (see answer 1).
- No run of Plannotator, Dagger, or any model was made, per instructions.
- GitHub code search was rate-limited partway through, so the repo was searched through the git tree listing and direct file fetches.
