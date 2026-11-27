# Declared UIs: tools or workflows declare a UI, a host renders it and receives results

Research date: 2026-11-26. Sources are dated where the source states a date or version. Where a page shows no date, that is noted. Vendor claims are marked as vendor claims. Secondary sources (search snippets, blogs, SDK READMEs) are flagged; where a primary source could not be fetched, that is in Gaps.

## Q1. Which designs exist, and how is each UI declared (schema, code, or URL)?

### Takeaway
Three declaration styles recur: (a) a URL or HTML resource that the host loads in a frame (MCP Apps, MCP-UI, OpenAI Apps SDK, Claude artifacts); (b) a declarative JSON document rendered natively by the host with no code from the tool (Slack Block Kit, Adaptive Cards, JSON Forms, RJSF); (c) code registered into the host's own frontend build (Backstage field extensions, Jupyter widgets). Only the first is a generic, cross-host standard as of 2026-11-26, and it is an MCP extension.

### Cited Findings
- MCP Apps (SEP-1865) is an optional MCP extension, identifier `io.modelcontextprotocol/ui`. UI is a resource with a `ui://` URI and `mimeType` `text/html;profile=mcp-app`; content is `text` or base64 `blob` and must be a valid HTML5 document. Hosts fetch it with `resources/read`. The `ui://` prefix is reserved for MCP Apps. Status in the spec header: "Stable (2026-01-26)", created 2025-11-21: [MCP Apps spec, ext-apps `specification/2026-01-26/apps.mdx`](https://raw.githubusercontent.com/modelcontextprotocol/ext-apps/main/specification/2026-01-26/apps.mdx)
- A tool links to its UI through `_meta.ui.resourceUri`; `_meta.ui.visibility` is an array of `"model"` and/or `"app"` (default both). The flat `_meta["ui/resourceUri"]` key is deprecated "and will be removed before GA": same spec.
- The original launch post (2025-11-21) called SEP-1865 "a proposal" and an "optional extension" with a "lean" spec, and showed MIME `text/html+mcp`; it said only `text/html` was supported initially and external URLs, remote DOM and native widgets were deferred: [MCP blog, 2025-11-21](https://blog.modelcontextprotocol.io/posts/2025-11-21-mcp-apps/). The spec now says `text/html;profile=mcp-app`, so the blog's MIME type is outdated. Other secondary sources disagree on the status word; the spec header is the primary statement.
- MCP-UI (community project, mcpui.dev) uses `ui://<component-name>/<instance-id>` URIs, `text/html;profile=mcp-app` in its `UIResource` type, and a legacy postMessage action `{ type: 'tool', payload: { toolName, params } }`. The page has no version or date: [MCP-UI protocol details](https://mcpui.dev/guide/protocol-details). The MCP-UI page lists `text/uri-list` and `remote-dom` nowhere; its only documented content types are text and blob.
- OpenAI Apps SDK: a ChatGPT app's tool descriptor points to a UI via `_meta.ui.resourceUri` (standard) or `_meta["openai/outputTemplate"]` (OpenAI alias). The reference says `window.openai` "predates" the MCP Apps UI spec, that new UI should use the MCP Apps bridge where an equivalent exists, and `window.openai` only for ChatGPT-specific capabilities. Page has no publication date: [Apps SDK reference](https://developers.openai.com/apps-sdk/reference.md).
- OpenAI changelog: "2026-02-22 (MCP Apps): ChatGPT is now fully compatible with the MCP Apps spec"; "2026-05-28": standardized MCP Apps host CSS variables via `hostContext.styles.variables`; "2026-07-21": `_meta["openai/visibility"]` deprecated in favour of `_meta.ui.visibility`: [Apps SDK changelog](https://developers.openai.com/apps-sdk/changelog). The changelog is vendor-authored and states compatibility; it does not state a test matrix.
- Slack: a modal is declared as a JSON view object (Block Kit) that the app sends via `views.open` (needs a `trigger_id` from an interaction) and updates via `views.update`/`views.push`: [Slack modals overview](https://docs.slack.dev/surfaces/modals) (no date).
- Backstage (Stable docs labelled v1.57.0, 2026 copyright): custom scaffolder field = React component created with `FormFieldBlueprint` and `createFormField` from `@backstage/plugin-scaffolder-react/alpha`, registered via `createFrontendModule` and passed to `createApp` `features`; referenced from a template as `ui:field: <name>`: [Backstage custom field extensions](https://backstage.io/docs/features/software-templates/writing-custom-field-extensions). The `/alpha` path suggests alpha status; the page does not say so.
- Claude Artifacts (vendor help article, no article date in fetched text but it mentions dates up to 2026-09-16): artifacts are "anything Claude makes for you that you'd put in front of someone," templates include Docs, Slides, Design, Data, Sheets (beta), Whiteboards (beta), Motion (beta). "Claude Code artifacts" are "a live interactive page at a private URL" that updates as the session continues: [Anthropic support: What are artifacts](https://support.claude.com/en/articles/9487310-what-are-artifacts-and-how-do-i-use-them).
- JSON Forms (jsonforms.io, "Copyright © 2026 EclipseSource", no version): "a declarative framework for efficiently building form-based web UIs"; two schemata, a data JSON schema and a UI schema (controls with `scope`, e.g. `#/properties/name`); ships default renderers and supports custom renderers: [JSON Forms docs](https://jsonforms.io/docs/).
- RJSF (react-jsonschema-form): "meant to automatically generate a React form based on a JSON Schema"; the docs show "Current (v7.0.0-beta.1)", and a plain npm install of `@rjsf/core` installs v6 because v7 is on the `next` tag: [RJSF docs](https://rjsf-team.github.io/react-jsonschema-form/docs/). Custom widgets/fields are not described on the fetched page.
- Jupyter widgets (ipywidgets, no version shown on the fetched page): "Widgets are eventful python objects that have a representation in the browser"; each displayed instance stays in sync; clearing cell output removes the widget: [ipywidgets Widget Basics](https://ipywidgets.readthedocs.io/en/latest/examples/Widget%20Basics.html). The page does not describe the comm protocol.

### Inferences
- Only MCP Apps (and its ChatGPT and MCP-UI variants) is a cross-host, cross-vendor declaration format for a UI that is delivered by a tool/server. The others are host-specific (Slack, Backstage, Jupyter, Claude) or are generic form renderers with no tool-to-host protocol (RJSF, JSON Forms).
- Vendor convergence is visible: OpenAI now documents the MCP Apps bridge as its default and `window.openai` as a ChatGPT-only extension. This is a vendor-stated trend, not independently verified adoption figures.

### Gaps
- Adaptive Cards: the primary docs (adaptivecards.io, then adaptivecards.microsoft.com and learn.microsoft.com) could not be fetched (404/redirect). Its design facts here are unverified; I did not cite any claim about it.
- Jupyter: the fetched page does not cover the comm protocol, state saving, or trust model.
- RJSF and JSON Forms: custom widget/renderer registration and onChange payloads were not confirmed from primary text.

## Q2. How is the UI sandboxed (iframe, CSP, postMessage)?

### Takeaway
MCP Apps mandates sandboxed iframes, a different-origin sandbox proxy with `allow-scripts` and `allow-same-origin`, and CSP derived from declared resource metadata, with a restrictive default. This is the most specified sandbox among the declared-UI designs. Slack, Backstage and Jupyter do not sandbox in this sense (Slack renders natively; Backstage runs in the host app's bundle; Jupyter runs widget JS in the notebook frontend).

### Cited Findings
- "All View content MUST be rendered in sandboxed iframes with restricted permissions.": [MCP Apps spec, security considerations](https://raw.githubusercontent.com/modelcontextprotocol/ext-apps/main/specification/2026-01-26/apps.mdx)
- "The Host and the Sandbox MUST have different origins." The sandbox "MUST have the following permissions: `allow-scripts`, `allow-same-origin`.": same spec.
- If `ui.csp` is omitted the host MUST use `default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; media-src 'self' data:; connect-src 'none';`. Hosts may restrict further but "MUST NOT allow undeclared domains.": same spec.
- Resource `_meta.ui.csp` declares `connectDomains` (connect-src), `resourceDomains` (img/script/style/font/media), `frameDomains` (frame-src), `baseUriDomains` (base-uri). `_meta.ui.permissions` (`camera`, `microphone`, `geolocation`, `clipboardWrite`): hosts MAY honor via iframe `allow`; apps SHOULD NOT assume granted. `_meta.ui.domain` is a host-dependent sandbox origin: same spec.
- Hosts "MUST enforce Content Security Policies based on resource metadata," "MUST block connections to undeclared domains," and "SHOULD warn users when a UI needs external domain access." Hosts should review HTML, hash resources, and "Malicious View can consume CPU/memory. Hosts should implement resource limits.": same spec.
- "UI can still display misleading content. Hosts should clearly indicate sandboxed UI boundaries.": same spec.
- Communication is JSON-RPC 2.0 over `postMessage`; the MCP Apps spec says "All View-to-host communication goes through auditable MCP JSON-RPC messages" and hosts should validate incoming messages: same spec.
- OpenAI: "By default, widgets can't render subframes." Embedding needs a `frameDomains` allowlist plus a justification at submission and may get extra review. The default widget origin is `https://web-sandbox.oaiusercontent.com`; `_meta.ui.domain` sets a dedicated origin that "must be unique per plugin": [Apps SDK reference](https://developers.openai.com/apps-sdk/reference.md).
- MCP-UI: iframe senders should specify `targetOrigin` and avoid `'*'`; hosts should check `event.origin`; the TypeScript SDK's external-URL fetch "blocks private IPs and localhost by default, but DNS rebinding is not mitigated at the SDK level": [MCP-UI protocol details](https://mcpui.dev/guide/protocol-details).
- Backstage: the field extension is React code in the app's frontend; the docs contain no sandbox statement: [Backstage docs](https://backstage.io/docs/features/software-templates/writing-custom-field-extensions).
- Slack Block Kit: a declared view is rendered by Slack; no code runs in the view. Slack's modal docs describe no iframe or script model: [Slack modals](https://docs.slack.dev/surfaces/modals) (inference from the absence of any script surface on that page; treat as weak).

### Inferences
- A declared-UI design that runs author code in the host page (Backstage, Jupyter) has no isolation boundary beyond the host's own; a plugin UI there is trusted code.
- MCP Apps' sandbox requirement (`allow-scripts` plus `allow-same-origin` on a different origin) means the sandbox is not isolated from its own proxy origin's storage; security rests on origin separation between proxy and host. This is an inference from the permission list, not a statement in the spec.

### Gaps
- I did not find an independent security audit of MCP Apps sandboxing or CSP enforcement across hosts.
- Adaptive Cards sandboxing: not verified (primary page not fetched).

## Q3. How does the UI return structured actions to the host?

### Takeaway
MCP Apps returns actions as JSON-RPC requests from the view to the host, including `tools/call`, which is how a UI invokes a server tool; the host routes them and enforces visibility. OpenAI's bridge is the same shape. Slack returns `view_submission` and `block_actions` payloads to the app, with a 3-second response window. Backstage returns values through form props and `onChange`. Jupyter returns values by syncing widget traits through the kernel.

### Cited Findings
- View to host: `ui/initialize`, `ui/notifications/initialized`, custom requests `ui/open-link`, `ui/message`, `ui/request-display-mode`, `ui/update-model-context`; standard `tools/call`, `resources/read`, `notifications/message`, `ping`; notification `ui/notifications/size-changed`: [MCP Apps spec](https://raw.githubusercontent.com/modelcontextprotocol/ext-apps/main/specification/2026-01-26/apps.mdx).
- Host to view: `ui/notifications/tool-input` (sent at most once and required before tool-result), `tool-input-partial`, `tool-result`, `tool-cancelled`, `host-context-changed`, and the `ui/resource-teardown` request: same spec.
- Visibility enforcement: "Hosts MUST NOT list tools without `"model"` in the agent's tool list. Hosts MUST reject `tools/call` from apps for tools that lack `"app"`. Cross-server calls to app-only tools are always blocked.": same spec.
- The MCP blog says hosts "can require user consent for UI-initiated tool calls": [MCP blog, 2025-11-21](https://blog.modelcontextprotocol.io/posts/2025-11-21-mcp-apps/).
- OpenAI `window.openai` runtime calls: `callTool(name, args)`, `sendFollowUpMessage({ prompt, scrollToBottom })`, `uploadFile`, `selectFiles`, `getFileDownloadUrl`, `requestDisplayMode`, `requestModal({ params, template })`, `requestClose()`, `notifyIntrinsicHeight`, `openExternal({ href, redirectUrl })`. State: `widgetState` and `setWidgetState(state)`: [Apps SDK reference](https://developers.openai.com/apps-sdk/reference.md).
- MCP-UI legacy: the iframe sends `{ type: 'tool', payload: { toolName, params } }` via `window.parent.postMessage`; responses are only sent when the host provides an `onUIAction` callback; the host acknowledges with `'ui-message-received'` and responds with `'ui-message-response'`; `messageId` is optional: [MCP-UI protocol details](https://mcpui.dev/guide/protocol-details).
- Slack: after `view_submission` you have "3 seconds to respond with a `response_action`"; `update` only works for the submit button; `errors` is keyed by `block_id`; an empty HTTP 200 closes only the submitted view. "Your app cannot use any other method to close views." `view_closed` is sent only if `notify_on_close` is true: [Slack modals](https://docs.slack.dev/surfaces/modals).
- Slack `views.open` requires a valid, unexpired `trigger_id`; the trigger "will expire 3 seconds after it's sent to your app"; the trigger can only be acquired from an interactive component; no scopes required; `expired_trigger_id`, `invalid_trigger_id`, `missing_argument` are listed errors; calling `views.open` on an already-open view returns 200: [Slack views.open](https://docs.slack.dev/reference/methods/views.open).
- Backstage: the component receives `onChange`, `formData`, `rawErrors`, `required`, `uiSchema`; async validators receive `(value, validation)` and a third context with `apiHolder`, and can read the catalog via `catalogApiRef`: [Backstage docs](https://backstage.io/docs/features/software-templates/writing-custom-field-extensions).

### Inferences
- In MCP Apps the server never receives a UI event unless the view calls `tools/call`; the host is the only mediator. That gives a single auditable chokepoint, but the server's tool then needs to be authorized as app-callable.
- Slack's 3-second window means any workflow-side work triggered by a modal submit must be acknowledged synchronously or deferred via a separate message; a long-running step cannot sit inside the submit response.

### Gaps
- MCP Apps: no spec statement on how long a `tools/call` from a view may take, or on timeouts.
- Adaptive Cards action return path: not verified.

## Q4. How does the UI read the data it needs?

### Takeaway
Data arrives in the MCP Apps view as tool input and tool result notifications pushed by the host; the view may pull more via `tools/call` or `resources/read`. OpenAI exposes `toolInput`/`toolOutput` globals (`toolOutput` is `structuredContent`, and the page warns "the model reads them verbatim"). Slack and Adaptive-style views carry their data inline in the payload; Backstage reads from the host app's Utility APIs; Jupyter reads from the kernel-synced trait state.

### Cited Findings
- MCP Apps: tool input and result are pushed by host notifications (see Q3). Host "MUST NOT send any request or notification to the View before it receives an `initialized` notification": [MCP Apps spec](https://raw.githubusercontent.com/modelcontextprotocol/ext-apps/main/specification/2026-01-26/apps.mdx).
- OpenAI: `toolOutput` is the `structuredContent`; "Keep fields concise; the model reads them verbatim." For approval-gated tools, `toolInput` may stay `null` until the host sends `ui/notifications/tool-input` after approval: [Apps SDK reference](https://developers.openai.com/apps-sdk/reference.md). Changelog 2026-05-27: `toolResponseMetadata` preserves hidden `_meta`; tool-input now arrives via the MCP Apps lifecycle after approval: [changelog](https://developers.openai.com/apps-sdk/changelog).
- OpenAI: tool result `_meta` "is delivered only to the component and hidden from the model": [Apps SDK reference](https://developers.openai.com/apps-sdk/reference.md).
- Backstage: other fields' data via `props.formContext.formData` (discouraged, "creates coupling"); backend data via a Utility API, e.g. `catalogApiRef`: [Backstage docs](https://backstage.io/docs/features/software-templates/writing-custom-field-extensions).
- Jupyter: "If you display the same widget twice, the displayed instances in the front-end will remain in sync with each other"; widgets synchronize "stateful and stateless information" between Python and JavaScript: [ipywidgets Widget Basics](https://ipywidgets.readthedocs.io/en/latest/examples/Widget%20Basics.html).

### Inferences
- An MCP Apps view that needs data beyond the tool result must call a server tool, so the server must be reachable at that moment.

### Gaps
- Size limits on tool results or structured content passed to a view: not found in fetched primary text.

## Q5. Which designs are static (data only, no server) and which need a running server?

### Takeaway
Form renderers (RJSF, JSON Forms) and declarative card/block formats are data-only: the document is the UI and the host renders it. MCP Apps and MCP-UI need an MCP server to serve the resource and to answer `tools/call`, but the UI HTML itself is a static resource that the host can prefetch. Slack needs a live app to receive interaction payloads and respond within 3 seconds. Jupyter needs a live kernel for updates. Backstage needs the Backstage backend for catalog reads. Claude artifacts run on Anthropic infrastructure and connect to linked apps.

### Cited Findings
- MCP Apps lifecycle: "Discovery: the server lists `ui://` resources and tools with `_meta.ui`"; hosts "can prefetch and review templates before tool execution" (MCP blog, 2025-11-21): [MCP blog](https://blog.modelcontextprotocol.io/posts/2025-11-21-mcp-apps/); [spec](https://raw.githubusercontent.com/modelcontextprotocol/ext-apps/main/specification/2026-01-26/apps.mdx).
- MCP Apps teardown: hosts "MUST" send `ui/resource-teardown` "before tearing down the UI resource, for any reason" and "SHOULD wait for the response ... to prevent data loss": [spec](https://raw.githubusercontent.com/modelcontextprotocol/ext-apps/main/specification/2026-01-26/apps.mdx).
- Jupyter: "Clearing cell output will also remove the widget": [ipywidgets](https://ipywidgets.readthedocs.io/en/latest/examples/Widget%20Basics.html).
- Artifacts: "Artifacts that use Claude ... the app runs on Anthropic's infrastructure" and "Everyone connects their own apps, even when using a shared or published artifact." Storage: current artifacts up to 100 MB and 25,000 documents by default; uploaded files up to 20 MB each (2 MB SVG), up to 5,000 files and 1 GB total; legacy artifacts capped at 20 MB, text only, storage deleted if unpublished: [Anthropic support](https://support.claude.com/en/articles/9487310-what-are-artifacts-and-how-do-i-use-them).
- Slack: the trigger and the 3-second submit window (Q3) apply to a running app; the app must receive the payload.

### Inferences
- Crucial for a workflow-hosted service: MCP Apps binds the UI's allowed network origins at resource-read time through `_meta.ui.csp.connectDomains` and `frameDomains`. A service whose URL is created per run (a fresh sandbox or a preview URL) cannot be declared in advance by a resource that was published before the run existed, unless the host re-reads the resource. This is an inference from the spec's declare-then-enforce model, not a documented limit, and should be tested.
- A pause of days (a gate) is compatible with the static-UI model (the resource is data and can be re-read later), but not with any design that holds a live socket or a server session open (Slack's 3-second window, Jupyter kernel, MCP `tools/call` in flight). Whether an MCP Apps host keeps a view alive across a multi-day wait is not specified in the spec, so it is unverified.

### Gaps
- No primary source found on how long an MCP Apps view or its backing server may stay alive. The spec has no lifetime statement.
- Adaptive Cards and RJSF/JSON Forms: no primary-text statement about server need, since the fetched pages do not describe the runtime.

## Q6. Limits, lifetimes, costs, and security properties (exact facts)

### Takeaway
The most precise numeric limits belong to Slack (3-second trigger and response windows, 3-view stack, 250 KB view) and to Claude artifacts (storage quotas). MCP Apps and OpenAI give security rules but no numeric lifetimes. Costs are not stated for any MCP Apps host.

### Cited Findings
- Slack `views.open`: view size max 250 KB (`view_too_large` error); `external_id` max 255 characters and unique across the team: [Slack views.open](https://docs.slack.dev/reference/methods/views.open).
- Slack modal view stack: "A modal can hold up to 3 views at a time in a view stack.": [Slack modals](https://docs.slack.dev/surfaces/modals).
- Slack Block Kit: "You can include up to 50 blocks in each message" and "100 blocks in modals or Home tabs": [Slack Block Kit blocks](https://docs.slack.dev/reference/block-kit/blocks). The fetched page did not give a `private_metadata` length; earlier search snippets claimed 3000 characters but this was not confirmed on a primary page.
- Slack rate limit for `views.open`: "Tier 4, 100+ per minute": [Slack views.open](https://docs.slack.dev/reference/methods/views.open).
- OpenAI: `_meta["openai/widgetSessionId"]` is "Stable ID for the currently mounted widget instance," used "until the widget unmounts"; the page defines no other resource lifetime: [Apps SDK reference](https://developers.openai.com/apps-sdk/reference.md).
- Claude artifacts storage limits as in Q5; artifacts "start private to you."
- MCP Apps security: hosts must validate messages, may hash/sign resources, and must enforce CSP; "UI can still display misleading content": [spec](https://raw.githubusercontent.com/modelcontextprotocol/ext-apps/main/specification/2026-01-26/apps.mdx).

### Inferences
- A Slack modal cannot hold a live review UI with data larger than 250 KB in one view, and cannot run for longer than the 3-second response window per submit. A review UI that needs continuous state must use another surface (a web view or MCP App): inference from the numbers above.

### Gaps
- MCP Apps: no numeric size limit for `ui://` resources, no lifetime, no cost statement found.
- OpenAI: no numeric widget-size or timeout limit found in the fetched pages.
- Adaptive Cards and Jupyter: no numeric limits verified.

## What is NOT possible (as far as the sources show)

- A Slack modal cannot be opened without an interactive trigger; `trigger_id` is only available from an interaction in Slack (Slack views.open page).
- A Slack app cannot close views except in response to `view_submission` (Slack modals page).
- In MCP Apps, a UI cannot call a tool marked app-invisible, and the host must block cross-server calls to app-only tools (spec).
- In MCP Apps, the host must not send anything to the view before `ui/notifications/initialized` (spec).
- In OpenAI, widgets cannot render subframes unless the domain is allowlisted via `frameDomains` (reference).
- In MCP Apps, a view cannot reach a network origin the resource did not declare; hosts MUST block undeclared domains (spec).
- No source found in this research shows an MCP Apps view receiving a long-lived server push channel; the spec defines notifications from host to view but no server-initiated push path that bypasses the host.

## Summary of Gaps

- Primary spec pages for Adaptive Cards could not be fetched (404 and a redirect); Adaptive Cards is unverified here.
- Jupyter primary docs covering the comm protocol and state saving were not fetched.
- RJSF and JSON Forms custom-extension APIs were not confirmed from primary text.
- MCP Apps: no lifetime, timeout, or cost statement; no list of hosts shipping MCP Apps with versions (one search snippet cited a GitHub issue about no rendering in Claude Desktop and claude.ai, [ext-apps issue 671](https://github.com/modelcontextprotocol/ext-apps/issues/671), seen only in search results, not fetched).
- The MCP Apps spec version used here is the one labelled `2026-01-26`; no later revision was checked.
- Backstage's `/alpha` status was not confirmed.
