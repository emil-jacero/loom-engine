# Fact check: declared-ui.md

Checked on 2026-11-26 against the primary sources. The question behind the check is whether a durable workflow, whose waits hold no process, can run services and present them to a platform, and how. The claims below are the ones that bear on lifetimes, on what a service can outlive, on how it is reached and authenticated, and on security limits.

Spec text was read from the raw files in the `ext-apps` repo. There are two files: `specification/2026-01-26/apps.mdx` (stable) and `specification/draft/apps.mdx` (draft, last changed 2026-11-04 by commit "spec: relax double sandboxed iframe architecture requirements (#717)").

## Claims

### 1. MCP Apps status, identifier, `ui://` resource and MIME type
- **Verdict:** confirmed.
- **Fact:** The header says "Status: Stable (2026-01-26)" and "Created: 2025-11-21". The MIME type is `text/html;profile=mcp-app` and the content is `text` or `blob`. The `ui://` prefix and the label `io.modelcontextprotocol/ui` are reserved. The note says no later revision was checked. A later draft exists and changes the rules that matter here (claims 2 and 5).
- **Source:** https://raw.githubusercontent.com/modelcontextprotocol/ext-apps/main/specification/2026-01-26/apps.mdx ; https://raw.githubusercontent.com/modelcontextprotocol/ext-apps/main/specification/draft/apps.mdx

### 2. The sandbox: a sandbox proxy on a different origin with `allow-scripts` and `allow-same-origin`
- **Verdict:** overstated.
- **Fact:** In the stable spec, the proxy rule applies only "If the Host is a web page". The note leaves that condition out. The draft drops the required double-iframe proxy and allows a single sandboxed iframe or a double one. It keeps the rules on a different origin, the `allow-scripts` and `allow-same-origin` flags, and no messages before `initialized`. The draft also adds a rule that the note does not have: "The document in the iframe ... MUST be served by a server the Host controls ... Relying on a third-party MCP server to serve the document in this iframe is not permitted." So a workflow service can never serve the View document itself. It can reach the View only through declared `connectDomains` (fetch, XHR, WebSocket) or as a nested frame through `frameDomains`.
- **Source:** stable spec, section "Sandbox proxy"; draft spec, section "Rendering the MCP App" (URLs as in claim 1).

### 3. Default CSP when `ui.csp` is omitted, and the rule that hosts "MUST NOT allow undeclared domains"
- **Verdict:** confirmed.
- **Fact:** The default policy is exactly as quoted, with `connect-src 'none'`. The spec also says "Host MUST block connections to undeclared domains" and "Host MAY further restrict but MUST NOT allow undeclared domains". One detail: the spec's sample CSP builder emits `connect-src 'self' <connectDomains>`, which differs from the stated default of `'none'`. The spec does not resolve this.
- **Source:** stable spec, "Host Behavior" and "Content Security Policy Enforcement".

### 4. A View cannot reach an origin that the resource did not declare
- **Verdict:** confirmed.
- **Fact:** As in claim 3. For a workflow service, the service's origin must appear in `connectDomains` or `frameDomains` of the resource metadata that the host reads. A host also "SHOULD warn users when UI requires external domain access" and "MAY implement global domain allowlists/blocklists", so a host can still refuse a declared origin.
- **Source:** stable spec, "Security Requirements".

### 5. Inference: a service URL made per run "cannot be declared in advance ... unless the host re-reads the resource"
- **Verdict:** overstated.
- **Fact:** The stable spec already puts `_meta.ui.csp` on the content item that `resources/read` returns, not only on the listing. A server can therefore return origins made per run at read time. The draft says this outright. Metadata "may be provided on either or both" of `resources/list` and `resources/read`. The read-time value "takes precedence", and hosts "MUST check both locations". The spec recommends the read-time value "when metadata is dynamic". The risk that remains is caching: "Host MAY prefetch and cache UI resource content". Hosts also review templates "during connection setup, before tool execution". A host that caches can serve stale origins. That is a test item, not a spec limit.
- **Source:** stable spec, `resources/read` response type and "Behavior"; draft spec, "Metadata Location".

### 6. `ui/resource-teardown`: hosts MUST send it before teardown "for any reason" and SHOULD wait for the reply
- **Verdict:** confirmed.
- **Fact:** The spec says "Host MUST send this notification before tearing down the UI resource, for any reason, including user action, resource re-allocation, etc." and "Host SHOULD wait for a response before tearing down the resource (to prevent data loss)." The spec says nothing on how long a View lives. A View is torn down at the host's choice, so a View cannot be the place where state lives across a multi-day wait.
- **Source:** stable spec, `ui/resource-teardown`.

### 7. Visibility enforcement: app-only tools, and cross-server calls blocked
- **Verdict:** confirmed.
- **Fact:** "Host MUST NOT include tools in the agent's tool list when their visibility does not include "model""; "Host MUST reject tools/call requests from apps for tools that don't include "app""; "Cross-server tool calls are always blocked for app-only tools". The design notes also say the "app" scope "is per-server". So a View can only call tools of the server that delivered it. A View on a platform cannot drive a service on another server through the host.
- **Source:** stable spec, "Visibility" and "Tool Visibility via Metadata".

### 8. "Hosts can require user consent for UI-initiated tool calls" (MCP blog)
- **Verdict:** confirmed in substance. The quote is inexact.
- **Fact:** The blog's words are "Hosts can require explicit approval for UI-initiated tool calls." This is optional for hosts. The stable spec says the host "MAY decide to block some messages or subject them to further user approval".
- **Source:** https://blog.modelcontextprotocol.io/posts/2025-11-21-mcp-apps/ ; stable spec, "Sandbox proxy", item 8.

### 9. Gap: "no spec statement on how long a `tools/call` from a view may take, or on timeouts"
- **Verdict:** overstated.
- **Fact:** The spec gives no number. Its rationale does say that the View channel "Reuses existing MCP infrastructure (type definitions, error handling, timeouts)" and names "long-running tools" as a future feature. So the timeouts are the base MCP ones, and their values are left to the implementation. For long waits, base MCP has Tasks (see Missing).
- **Source:** stable spec, "Host communication via MCP Transport".

### 10. No lifetime statement, and no push path from the server that bypasses the host
- **Verdict:** confirmed.
- **Fact:** The stable spec defines host-to-View notifications only. It names "State persistence and restoration" only as future work, and it has no lifetime for a View or its server. Any data that a service pushes must go through the host as an MCP message, or over a WebSocket or fetch to a declared `connectDomains` origin.
- **Source:** stable spec, "Host to View" notifications and the future-work list.

### 11. OpenAI: no subframes by default, `frameDomains` needs extra review, default origin, `_meta.ui.domain` unique per plugin
- **Verdict:** confirmed.
- **Fact:** "By default, widgets can't render subframes." "iframe use can require additional review or lead to slower approval." The default origin is `https://web-sandbox.oaiusercontent.com`. `_meta.ui.domain` is "required when submitting a plugin with UI; must be unique per plugin" (the note leaves out "required"). `widgetSessionId` holds "until the widget unmounts". The page gives no timeout or lifetime. So framing a workflow service in ChatGPT is possible but is reviewed at submission.
- **Source:** https://developers.openai.com/apps-sdk/reference.md

### 12. MCP-UI: "its only documented content types are text and blob"
- **Verdict:** wrong.
- **Fact:** `text` and `blob` are encodings. The page also documents an `externalUrl` content type for `createUIResource`. The TypeScript SDK "Fetches the URL's HTML content server-side, injects a `<base>` tag" and sets `baseUriDomains` to that origin. The Python and Ruby SDKs "Store the URL string directly as the resource content without fetching it", and "The host client is responsible for fetching and rendering the external page." The SSRF note is confirmed: private IPs and localhost are blocked by default, and "DNS rebinding attacks are not mitigated at the SDK level". This is the closest existing pattern for a URL made per run. It is MCP-UI only, and the MCP Apps spec deferred external URLs.
- **Source:** https://mcpui.dev/guide/protocol-details

### 13. Slack: 3 seconds to respond to `view_submission`, `trigger_id` expires in 3 seconds, 3-view stack, no other way to close views
- **Verdict:** confirmed.
- **Fact:** All four quotes match. A paused workflow cannot answer inside these windows. A front end that is always on must acknowledge the event and hand it to the workflow.
- **Source:** https://docs.slack.dev/surfaces/modals

### 14. Claude artifacts: "run on Anthropic infrastructure and connect to linked apps", plus the storage quotas
- **Verdict:** overstated in Q5. The quotas are confirmed.
- **Fact:** "runs on Anthropic's infrastructure" is said only of artifacts that call Claude, and it explains why no API key is needed. "Everyone connects their own apps" has an exception: live sharing shows results from the sharer's connection. The quotas (100 MB and 25,000 documents; files of 20 MB each, 2 MB for SVG, 5,000 files and 1 GB; legacy 20 MB, text only) and "Artifacts start private to you" are confirmed. The claim "storage deleted if unpublished" for legacy artifacts was not found in the fetched text.
- **Source:** https://support.claude.com/en/articles/9487310-what-are-artifacts-and-how-do-i-use-them

### 15. ext-apps issue 671 (seen only in search results)
- **Verdict:** confirmed. It is one user report.
- **Fact:** The issue is open and was filed on 2026-05-27. The reporter says Claude Desktop and claude.ai negotiate `io.modelcontextprotocol/ui` and fetch the resource with `resources/read`, but show the text fallback in place of the iframe. It is a single report and not a statement from the vendor.
- **Source:** https://github.com/modelcontextprotocol/ext-apps/issues/671

## Missing

- **Hosts serve the View document themselves (draft).** A third-party MCP server may not serve the iframe document. A workflow service therefore appears in MCP Apps only as a declared network peer or as a nested frame, never as the top View document. Source: draft spec, "Rendering the MCP App", https://raw.githubusercontent.com/modelcontextprotocol/ext-apps/main/specification/draft/apps.mdx
- **Metadata set at read time takes precedence (draft).** This is the mechanism for declaring origins made per run. Source: draft spec, "Metadata Location".
- **`_meta.ui.domain` gives a stable, dedicated origin to the View.** The spec says it is "Useful when views need stable, dedicated origins for OAuth callbacks, CORS policies, or API key allowlists". The default origin is "typically per-conversation". A workflow service can allowlist that origin in CORS or OAuth. Without it, the View origin can change with each conversation. The format is host-specific (for example `{hash}.claudemcpcontent.com`). Source: stable spec, `UIResourceMeta.domain`.
- **MCP Tasks (base protocol 2025-11-25, experimental) fit a durable wait.** A task-augmented `tools/call` returns a `taskId` at once. Its states are `working`, `input_required`, `completed`, `failed` and `cancelled`, and the requestor polls with `tasks/get` and `tasks/result`. The client may disconnect from the SSE stream at any time. Receivers "MAY override the requested ttl", must report the actual `ttl` (or `null` for no limit), and "MAY delete the task and its results" after the ttl. On security: "When an authorization context is provided, receivers MUST bind tasks to said context". Without one, task IDs must be cryptographically random, and receivers that cannot identify requestors "SHOULD NOT declare the tasks.list capability". This is the base MCP shape for a long workflow run that holds no connection. MCP Apps does not yet say whether a View may use it. Source: https://modelcontextprotocol.io/specification/2025-11-25/basic/utilities/tasks
- **OpenAI auth hook.** `_meta["mcp/www_authenticate"]` carries "RFC 7235 WWW-Authenticate challenges to trigger OAuth". This is how a tool in ChatGPT asks the user to sign in to the backing service. Source: https://developers.openai.com/apps-sdk/reference.md
- **No source covers how a host authenticates a View to a third-party origin.** The View has no host-issued token. A service that a View reaches through `connectDomains` must do its own auth: an OAuth callback on a fixed `domain`, a short-lived token passed in the tool result, or a token in `_meta` that "is delivered only to the component and hidden from the model" (OpenAI). This is an inference from the absence of any such rule in the spec. Test it.
