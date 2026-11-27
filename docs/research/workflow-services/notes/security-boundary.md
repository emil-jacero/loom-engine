# Security of exposing services from sandboxed runs

Research date: 2026-11-26. Scope: what sandbox and microVM platforms guarantee when a run's service is reachable from outside, and what a workflow kernel must add itself. Vendor claims are marked as such. Sources were read through WebFetch or WebSearch snippets; each finding says which.

Source versions: Firecracker `design.md` read from the `main` branch (no date shown). E2B docs read at docs.e2b.dev (no date shown). Cloudflare preview-URL page `dateModified` 2026-10-23, documents Sandbox SDK 0.x. Vercel Sandbox pricing and quotas `last_updated` 2026-09-10. MDN iframe page modified 2026-10-01. OWASP Clickjacking cheat sheet (no version shown; cites Nov 2020 and Dec 2024 material). GitHub Codespaces port-visibility docs (no date shown).

Not verified in this pass: gVisor, Kata Containers, Modal, Cloudflare Tunnel docs, GitHub Codespaces plan gating, the E2B public-URL page itself. See Gaps.

## Q1. What isolation boundary does each platform provide for a sandboxed run?

### Takeaway
Firecracker's documented boundary is one microVM per process with a seccomp and jailer host sandbox, and it treats guest code as hostile. Firecracker itself does no network filtering, so the egress and ingress policy belongs to the host or the platform wrapping it. Vendor sandboxes add their own network layer on top of this.

### Cited Findings
- Firecracker design: "all vCPU threads are considered to be running malicious code as soon as they have been started; these malicious threads need to be contained." - [Firecracker design.md, main branch](https://raw.githubusercontent.com/firecracker-microvm/firecracker/main/docs/design.md) (WebFetch, undated)
- "Each Firecracker process encapsulates one and only one microVM." - same source
- "In production environments, Firecracker should be started only via the `jailer` binary." - same source
- "Seccomp filters are used by default to limit the host system calls Firecracker can use." - same source
- "Firecracker does not perform any network traffic filtering." - same source. Guest egress filtering is left to the host.
- The design doc does not list excluded threats, and does not discuss side channels or host configuration in the fetched text. The seccomp and jailer details also appear in search-result mirrors of Firecracker docs, which are secondary: [combust-labs fork design doc](https://github.com/combust-labs/firecracker/blob/master/docs/design.md) (WebSearch snippet).
- E2B: "Every sandbox has outbound access to the internet by default." - [E2B Internet access, docs.e2b.dev](https://docs.e2b.dev/sandbox/internet-access) (WebFetch, undated)
- E2B pages describe its sandboxes as isolated but the fetched pages do not name the VMM. Isolation technology is not confirmed from primary sources in this pass.
- Vercel Sandbox caps: default session timeout 5 minutes; Hobby max session 45 minutes; Pro and Enterprise max session 24 hours. Per-plan maximum vCPUs 4, 8, 32; max memory 8, 16, 64 GB; max open ports 15 on all plans; 64 GB ephemeral disk. - [Vercel Sandbox pricing and quotas](https://vercel.com/docs/sandbox/pricing) (WebFetch, last_updated 2026-09-10, vendor claim)
- Vercel: "The maximum duration applies to a single session, not to the sandbox itself. The limit resets every time a sandbox stops and resumes." - same source (vendor claim)
- Vercel: snapshots "expire 30 days after their last use by default", configurable, including no expiry. - same source (vendor claim)
- Vercel Pro concurrency: 10,000 concurrent sandboxes; Hobby 10. - same source (vendor claim)

### Inferences
- Firecracker's documented guarantees are host-side containment of the VMM. They say nothing about what the guest can reach over the network, so a generic "service from a run" design must enforce egress and ingress outside Firecracker.
- Vendor sandbox lifetimes are session-bounded. A review UI that must survive days of human wait cannot depend on the sandbox process staying up. The service has to be restarted from a snapshot or persistence layer, or the workflow has to hold the artifact and re-serve it. This matches the kernel constraint that waits hold no session.

### Gaps
- gVisor and Kata Containers: not fetched. No primary-source statements on their guarantees are included here. Needed to compare isolation strength.
- Modal sandbox isolation model: not fetched.
- E2B's isolation technology (VMM, host kernel exposure): not confirmed.

## Q2. How do ports and services leave a sandbox?

### Takeaway
Each platform maps a guest port to a public HTTPS hostname through its own proxy. The mapping is the exposure point. Access control on that hostname is the vendor's responsibility, and the defaults differ.

### Cited Findings
- E2B: a sandbox gets a public URL per port via `getHostname()` / `get_hostname()` on a port number. - [E2B Sandbox public URL, via search snippet](https://docs.e2b.dev/network/public-url) (WebSearch snippet; page not fetched)
- E2B: "By default, a sandbox's public URLs are reachable by anyone who knows them. E2B's guidance is to treat the URL like a credential." - same snippet source (vendor claim, not fetched)
- E2B: `allowPublicTraffic: false` requires callers to send the `e2b-traffic-access-token` header. - same snippet source (vendor claim, not fetched)
- E2B: `allowPublicTraffic` is create-only and cannot be changed after creation. - [E2B Internet access, docs.e2b.dev](https://docs.e2b.dev/sandbox/internet-access) (WebFetch; this page only mentions the option, the header and the create-only rule are from the snippet)
- E2B `httpsPorts` tells the proxy to connect to a port over HTTPS. - same snippet source (vendor claim)
- Cloudflare Sandbox: `exposePort()` gives a preview URL of the form `https://{port}-{sandbox-id}-{token}.yourdomain.com` in production. - [Cloudflare Sandbox preview URLs](https://developers.cloudflare.com/sandbox/concepts/preview-urls) (WebFetch, dateModified 2026-10-23, documents SDK 0.x; vendor claim)
- Cloudflare: "Preview URLs are public by default but require a valid token in the URL." Tokens are auto-generated (16 random characters) or custom (1-16 chars, lowercase, digits, underscore). - same source
- Cloudflare: "URLs with auto-generated tokens change when you unexpose and re-expose a port." Custom tokens keep the URL stable across restarts. - same source
- Cloudflare: production needs a custom domain with wildcard DNS; `.workers.dev` does not support wildcard subdomains. - same source; also [Cloudflare expose-services guide snippet](https://developers.cloudflare.com/sandbox/guides/expose-services/) (WebSearch snippet)
- Cloudflare: supported ports 1024-65535; port 3000 reserved for SDK internal use. Supported traffic: HTTP/HTTPS, WebSockets, SSE. Raw TCP/UDP not supported unless wrapped in HTTP. - same source
- Cloudflare: recommends `proxyToSandbox()` in the Worker fetch handler before routing; calls Cloudflare Tunnel "for quick previews, not production", listing no control over the URL, no auth beyond the random URL, and one `cloudflared` process per URL. - same source
- Cloudflare docs conflict in the search results: some pages recommend `sandbox.tunnels` for public URLs, others recommend `exposePort()` for production. - [Cloudflare preview URLs, search results](https://developers.cloudflare.com/sandbox/sdk/concepts/preview-urls/) (WebSearch snippet; the fetched page is the authority for this note)
- Vercel: each exposed port is billable traffic in both directions; max 15 open ports per sandbox. - [Vercel pricing](https://vercel.com/docs/sandbox/pricing) (WebFetch, vendor claim)
- GitHub Codespaces: three port visibility levels: private (owner only), organization, public (anyone with the URL). Private forwarding cannot be disabled. - [GitHub Codespaces port visibility restriction](https://docs.github.com/en/codespaces/managing-codespaces-for-your-organization/restricting-the-visibility-of-forwarded-ports) (WebFetch, undated; GitHub docs)
- Codespaces org policy: owners can disallow public forwarding; org policy is the outer limit; repo policies can only add restrictions. Policy applies to codespaces the org pays for. - same source
- Codespaces: a public port reverts to private when removed and re-added or when the codespace restarts. - [GitHub docs, search snippet](https://docs.github.com/en/codespaces/managing-codespaces-for-your-organization/restricting-the-visibility-of-forwarded-ports) (WebSearch snippet; the fetched page did not confirm this)

### Inferences
- Public-by-default preview URLs (Cloudflare, E2B default) mean the URL is the credential. A workflow must not place a long-lived review UI behind an unauthenticated preview URL.
- Cloudflare token rotation on re-expose means a generic service-exposure layer must store the URL as state and expect it to change, unless it sets custom tokens.
- Port exposure is a billable and quota-bound resource (Vercel 15 ports). A run that exposes many services is limited by the platform, not by the workflow.

### Gaps
- E2B public-URL page not fetched; the auth and header statements are from a search snippet.
- Cloudflare Tunnel and `sandbox.tunnels` current docs not fetched; the conflict between tunnel and `exposePort()` guidance is unresolved.
- Whether Codespaces public-port reversion is documented on the fetched page is unconfirmed.

## Q3. How are viewers authenticated?

### Takeaway
Among the sandbox vendors reviewed, the only authentication primitive found is a bearer token in the URL (Cloudflare) or a header token (E2B). Identity-aware proxies with user identity are not documented in the sources read. Codespaces uses GitHub identity through org visibility. A generic design needs an identity layer in front of every exposed service.

### Cited Findings
- Cloudflare: application-level auth recommended as a second layer, for example an Authorization header check. - [Cloudflare preview URLs](https://developers.cloudflare.com/sandbox/concepts/preview-urls) (WebFetch; vendor recommendation)
- E2B: traffic access token in `e2b-traffic-access-token` header when `allowPublicTraffic` is false. - E2B public-URL snippet (vendor claim, not fetched)
- Codespaces: "organization" visibility limits access to members of the organization. Making a port org-visible is available only on GitHub Team or Enterprise Cloud (search snippet). - [GitHub docs](https://docs.github.com/en/codespaces/managing-codespaces-for-your-organization/restricting-the-visibility-of-forwarded-ports) (WebFetch confirmed levels; plan gating from snippet, not confirmed on fetched page)

### Inferences
- Signed short-lived URLs and identity-aware proxies are not documented by any of the sandbox vendors read. A generic service layer must supply them. The workflow kernel, which already holds run identity, is a natural place for this, but no primary source here supports a specific design.

### Gaps
- No primary source fetched on identity-aware proxies (for example Cloudflare Access, Google IAP) or on signed-URL schemes. These are the missing piece for Q3.
- Token expiry and rotation semantics for E2B traffic tokens: not found.

## Q4. How is a service kept from reaching other runs or the network?

### Takeaway
Egress control exists in the vendor layer, not in Firecracker. E2B and Vercel both offer domain and CIDR allow and deny lists. Lists are first-class per-sandbox settings. Cross-run isolation depends on the VMM boundary and the platform network, and the sources read do not document cross-sandbox network isolation in detail.

### Cited Findings
- E2B: `allowInternetAccess: false` blocks outbound; equivalent to `network.denyOut` of `0.0.0.0/0`. Toggle at runtime with `updateNetwork`. - [E2B Internet access, docs.e2b.dev](https://docs.e2b.dev/sandbox/internet-access) (WebFetch, undated)
- E2B: "allow rules always take precedence over deny rules." Domains are not supported in deny lists. Domain filtering applies only to HTTP port 80 (Host header) and TLS port 443 (SNI); other ports are CIDR only. - same source
- E2B: with any domain in `allowOut`, all other traffic must be denied in `denyOut`; `8.8.8.8` is auto-allowed for DNS unless `dnsServers` is set. - same source
- E2B: `updateNetwork` replaces the egress configuration rather than merging; `{}` clears rules set at creation. - same source
- E2B limits: up to 1,500 outbound TCP connections per sandbox; sandbox logs kept 7 days. - same source
- Vercel: outbound downloads are free; exposed-port traffic is billable. - [Vercel pricing](https://vercel.com/docs/sandbox/pricing) (WebFetch, vendor claim)
- Firecracker: no network traffic filtering in the VMM. - [Firecracker design.md](https://raw.githubusercontent.com/firecracker-microvm/firecracker/main/docs/design.md) (WebFetch)

### Inferences
- The domain filter in E2B works on HTTP Host and TLS SNI only. Non-HTTP egress, and any allowed domain reached by IP, bypass it. A generic policy should therefore use CIDR or deny-by-default, not domain names alone.
- Because `updateNetwork` replaces rules, a kernel that tightens egress mid-run must send the full policy each time.

### Gaps
- Cross-sandbox network isolation (can sandbox A reach sandbox B's exposed port or private IP) is not documented in any source read. Needed before claiming run-to-run isolation.
- Metadata-service and host-network blocking: not verified in any fetched source.
- gVisor and Kata network models: not fetched.

## Q5. Origin isolation for untrusted UIs

### Takeaway
A run's UI is untrusted content. Separate origins per run, a sandboxed iframe without `allow-same-origin` combined with `allow-scripts`, and `frame-ancestors` in CSP are the browser-side controls. The MDN text states that combining `allow-scripts` and `allow-same-origin` on a same-origin embed defeats the sandbox.

### Cited Findings
- iframe `sandbox` attribute: "If this token is not used, the resource is treated as being from a special origin that always fails the same-origin policy." - [MDN iframe element](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/iframe) (WebFetch, modified 2026-10-01)
- MDN: "When the embedded document has the same origin as the embedding page, it is strongly discouraged to use both allow-scripts and allow-same-origin, as that lets the embedded document remove the sandbox attribute." - same source
- MDN: an empty `sandbox` value applies all restrictions; the page does not list the restrictions in one place in the fetched text. - same source
- OWASP Clickjacking Defense: `frame-ancestors 'none'` and `X-Frame-Options: DENY` recommended "unless a specific need has been identified for framing." When a `frame-ancestors` directive is present, the CSP spec says browsers ignore X-Frame-Options; older browsers (Chrome 40, Firefox 35 per the page) ignored this rule. - [OWASP Clickjacking Defense Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Clickjacking_Defense_Cheat_Sheet.html) (WebFetch, undated; cites Nov 2020 and Dec 2024 material)

### Inferences
- The platform UI should embed run UIs only from a distinct origin (a per-run or per-service subdomain), with `sandbox="allow-scripts"` and no `allow-same-origin`. Then the run UI cannot read the platform's cookies or DOM. The cost is that the run UI cannot use same-origin storage or cookies, so its auth must go through a message channel or a token.
- The platform page must send `frame-ancestors` only where it intends to frame the UI, and must not frame arbitrary run UIs from the platform origin.

### Gaps
- No source fetched on CSP in general or on the `csp` iframe attribute beyond the name.
- Separate-origin-per-run wildcard DNS and cookie scoping: not fetched. Cloudflare wildcard requirement (Q2) is one data point.

## Q6. Can agent-written content reach a person's UI or act on their behalf?

### Takeaway
Content an agent wrote after reading untrusted web pages can carry prompt injection into anything the agent later produces, including a UI shown to a person. The OWASP LLM sources describe this as the injection and output-handling pair. Treating model output as untrusted input and encoding it for its context is the mitigation the sources recommend. No vendor source read describes a complete defense.

### Cited Findings
- OWASP LLM01 describes indirect prompt injection: "attacker controls retrieved content that gets fed into the model's context." Reach depends on which actions the model can trigger through tool integrations. - [OWASP GenAI, via search snippets](https://genai.owasp.org/llm02-insecure-output-handling/) (WebSearch snippet; the LLM01 page itself was not fetched)
- OWASP output-handling risk (2023 numbering LLM02, 2025 numbering LLM05): model output passed to browsers, databases, shells or APIs without validation or encoding can cause XSS, CSRF, SSRF, privilege escalation or RCE. - [OWASP LLM02 page](https://genai.owasp.org/llm02-insecure-output-handling/) and [LLM05:2025](https://genai.owasp.org/llmrisk/llm052025) (WebSearch snippets)
- Mitigation sources recommend: treat model output as untrusted, encode for the destination context. - same snippets (secondary sources; OWASP primary page not fetched)
- Static scanning does not catch prompt injection, which is in prompt construction logic. - [Auth0 OWASP LLM05 explainer](https://auth0.com/blog/owasp-llm05-improper-output-handling/) (WebSearch snippet; secondary)

### Inferences
- An agent-generated review UI rendered in a person's session is an injection-to-XSS path unless it is origin-isolated (Q5) and its outbound actions require the person's own confirmation. Origin isolation stops the UI from reading the platform session. It does not stop the UI from displaying a misleading approval prompt. Clickjacking defenses (Q5) address overlay attacks on the platform page, not content the run wrote.
- Any UI action that calls back into the platform should carry the viewer's own credential and be checked by the kernel, not trusted because it came from the run UI.

### Gaps
- No fetched OWASP LLM01 primary text. Search snippets only.
- No source on confused-deputy or credential-theft risks specific to sandboxed UIs.
- Not verified whether the vendors (E2B, Cloudflare, Vercel) document any injection-specific mitigations for exposed UIs.

## Summary of what is NOT established

- Not established: that any sandbox vendor reviewed gives cross-run network isolation in its docs. Only per-sandbox egress lists are documented.
- Not established: identity-aware proxy or signed short-lived URL support on any of these platforms (Cloudflare's own docs describe tokens in the URL and an option to add app-level auth).
- Not established: gVisor, Kata, or Modal isolation guarantees.
- Not established: that a sandbox can survive days of waiting. Vercel's own limits say sessions are capped at 24 hours on Pro and 45 minutes on Hobby; persistence and snapshots (30-day default expiry) are the documented route for longer lifetimes.
- Established: session caps, port caps, egress rule semantics, and the default public-by-URL exposure on Cloudflare and E2B (vendor docs, one fetched and one from snippet).
