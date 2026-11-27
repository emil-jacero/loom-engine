# Fact check: security-boundary.md

Checked on 2026-11-26 against the cited pages, fetched again with WebFetch. The question is whether a durable workflow, whose waits hold no process, can run services and present them to a platform, and how.

## Claims

### 1. Firecracker treats guest code as hostile and does no network filtering
Verdict: confirmed.
The design doc says "all vCPU threads are considered to be running malicious code as soon as they have been started", "Each Firecracker process encapsulates one and only one microVM", production starts go through `jailer`, and seccomp filters are on by default. It says "Firecracker does not perform any network traffic filtering." The note leaves out the next sentence, which matters for the design: "All egress traffic from a guest is therefore considered untrusted, and should be filtered at the host-level."
Source: https://raw.githubusercontent.com/firecracker-microvm/firecracker/main/docs/design.md

### 2. Vercel session caps: 5 minute default, 45 minutes on Hobby, 24 hours on Pro and Enterprise
Verdict: confirmed.
The default timeout is 5 minutes, and `sandbox.extendTimeout()` extends it. The plan maximums are 45 minutes, 24 hours and 24 hours. Open ports are capped at 15 on every plan. The vCPU limits are 4, 8 and 32, and the memory limits are 8, 16 and 64 GB. Each sandbox gets 64 GB of ephemeral disk (SDK 3.0.0 or newer). Concurrency is 10 on Hobby and 10,000 on Pro. Exposed-port traffic is billable in both directions.
Source: https://vercel.com/docs/sandbox/pricing

### 3. The Vercel cap applies to a session and resets on stop and resume
Verdict: confirmed but incomplete. The note's conclusion leans the wrong way.
The page goes on: "so the total lifetime of a persistent sandbox is effectively unbounded." The note's summary says "Not established: that a sandbox can survive days of waiting", and that understates what Vercel documents. A persistent sandbox can outlive any wait. Its processes and its exposed service do not stay up through the wait: each session is capped, and a stop ends it. So the vendor docs settle only the sandbox's identity and disk, and not a running service. That fits the kernel's model, where waits hold no process.
Source: https://vercel.com/docs/sandbox/pricing

### 4. Vercel snapshots expire 30 days after their last use by default
Verdict: confirmed.
The expiry can be configured or removed, so snapshots can be kept for good.
Source: https://vercel.com/docs/sandbox/pricing

### 5. E2B gives one public URL per port, through `getHostname()` / `get_hostname()`
Verdict: wrong on the method name.
The method is `sandbox.getHost(port)` in JavaScript and `sandbox.get_host(port)` in Python. The result is a hostname that the caller prefixes with `https://`. The page does not mention `getHostname`. The rest is confirmed: "By default, a sandbox's public URLs are reachable by anyone who knows them." `httpsPorts` / `https_ports` tells the proxy to connect over TLS, and it is fixed at creation.
Source: https://docs.e2b.dev/network/public-url

### 6. E2B `allowPublicTraffic: false` requires the `e2b-traffic-access-token` header, and the option is create-only
Verdict: confirmed. The note marked it as a search snippet, and it is now confirmed from the primary page.
"Requests without the `e2b-traffic-access-token` header get `403`." The value is `sandbox.trafficAccessToken` / `sandbox.traffic_access_token`. "Running, resumed, and forked sandboxes keep the setting they were created with." The internet-access page lists `allowPublicTraffic` among the create-only options. A project-level default exists, and an explicit true or false overrides it. No expiry or rotation of the token is documented, which is an open gap.
Sources: https://docs.e2b.dev/network/restrict-public-access.md and https://docs.e2b.dev/sandbox/internet-access

### 7. E2B egress rules
Verdict: confirmed.
Outbound access is on by default. `allowInternetAccess: false` blocks outbound traffic. Allow rules take precedence over deny rules. Domain filtering works only for HTTP on port 80 and TLS on port 443. `8.8.8.8` is allowed automatically when `allowOut` holds a domain. `updateNetwork` replaces the egress config and does not merge it. A sandbox can hold up to 1,500 outbound TCP connections at once, and logs are kept for 7 days.
Source: https://docs.e2b.dev/sandbox/internet-access

### 8. Cloudflare preview URLs are public by default, but each needs a token in the URL
Verdict: confirmed, with one detail unsupported.
The format is `https://{port}-{sandbox-id}-{token}.yourdomain.com`. Tokens are 1 to 16 characters: lowercase letters, digits and underscores, unique within each sandbox. "URLs with auto-generated tokens change when you unexpose and re-expose a port." Custom tokens are recommended "to maintain consistency across container restarts." Production needs a custom domain with wildcard DNS. The allowed ports are 1024 to 65535, and port 3000 is reserved. HTTP, WebSocket and SSE work, and raw TCP and UDP do not. `proxyToSandbox()` must run first in the Worker's fetch handler. The page recommends authentication inside the application as a second layer. Unsupported: that an auto-generated token is "16 random characters". The page gives the length rules, not the length of the generated token.
Source: https://developers.cloudflare.com/sandbox/concepts/preview-urls

### 9. Cloudflare Tunnel is for quick previews and has listed drawbacks
Verdict: overstated.
The fetched page recommends Tunnel for quick preview deployments, and `exposePort()` with `proxyToSandbox()` for production, because production needs a custom domain. It did not list "no auth beyond the random URL" or "one `cloudflared` process per URL" in the fetched text.
Source: https://developers.cloudflare.com/sandbox/concepts/preview-urls

### 10. Codespaces port visibility levels and org policy
Verdict: confirmed, with two corrections.
The three levels are private ("only to yourself"), organization and public ("anyone with the URL"). Private forwarding cannot be disabled. Repository policies must fall within the org restriction. The policies apply only to codespaces that the org pays for. Correction 1: the plan gating is confirmed on the port-forwarding page, which the note did not fetch: "You can only make a port private to an organization if your organization uses GitHub Team or GitHub Enterprise Cloud." Correction 2: the claim that "a public port reverts to private when the codespace restarts" is unsupported. Neither page says so. One related fact is documented: a private port is reached with the codespace's `GITHUB_TOKEN` (header `X-Github-Token`), and "If you stop and then restart a codespace a new `GITHUB_TOKEN` is generated."
Sources: https://docs.github.com/en/codespaces/managing-codespaces-for-your-organization/restricting-the-visibility-of-forwarded-ports and https://docs.github.com/en/codespaces/developing-in-a-codespace/forwarding-ports-in-your-codespace

### 11. "Identity-aware proxies are not documented in the sources read" and a generic design must supply one
Verdict: overstated as a gap.
Taken literally, the claim is true for the sandbox vendor pages. But Codespaces private ports are an identity-bound access check (GitHub token). Cloudflare also sells an identity-aware proxy for hostnames it fronts: "Access sits in front of your application and checks each request against your Access policies." The Cloudflare Sandbox preview URLs already require a custom domain on Cloudflare. So the identity layer exists as an off-the-shelf product, and the platform need not build it. The note did not test whether Access works on the sandbox's wildcard preview hostnames.
Source: https://developers.cloudflare.com/cloudflare-one/access-controls/applications/http-apps/

### 12. MDN: `allow-scripts` with `allow-same-origin` defeats the sandbox
Verdict: confirmed.
Without `allow-same-origin`, "the resource is treated as being from a special origin that always fails the same-origin policy". The combination "lets the embedded document remove the sandbox attribute", but only when the embedded document has the same origin as the embedding page. That is what the note says. The note's inference, a distinct origin for each run plus `sandbox="allow-scripts"`, follows from this.
Source: https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/iframe

### 13. OWASP: `frame-ancestors 'none'` and X-Frame-Options DENY
Verdict: confirmed.
Both are recommended "unless a specific need has been identified for framing". X-Frame-Options "MUST be ignored" when frame-ancestors is enforced, but Chrome 40 and Firefox 35 followed X-Frame-Options instead.
Source: https://cheatsheetseries.owasp.org/cheatsheets/Clickjacking_Defense_Cheat_Sheet.html

## Missing

These facts bear most directly on services that must outlive a wait that holds no process.

- **E2B runtime caps and pause.** Continuous runtime is capped at 1 hour on Hobby, 24 hours on Pro and a custom value on Enterprise. "Pausing and resuming resets it." "A paused sandbox is kept indefinitely with no time-to-live." Source: https://docs.e2b.dev/faq/sandbox-lifetime.md
- **E2B pause keeps memory, but clients drop.** Pause saves "the sandbox's memory" as well as its filesystem, so running processes survive. While a sandbox is paused, its service is unreachable and "all the clients will be disconnected". Clients must reconnect after a resume. "When connecting to a sandbox, the timeout is not reset." A sandbox that was paused while unresponsive refuses to resume with HTTP 409. Source: https://docs.e2b.dev/sandbox/persistence
- **E2B auto-resume on traffic.** "Auto-resume is triggered by sandbox activity — both HTTP traffic and SDK operations", and opening the app URL counts. A resumed sandbox restarts with a 5-minute minimum timeout. It is off by default (`autoResume: false`). The example implies that the URL stays the same, but the page does not say so outright. This is the closest documented match to a service that holds no process during a wait and wakes when a person opens it. Source: https://docs.e2b.dev/sandbox/auto-resume.md
- **Cloudflare sandboxes sleep and lose all state.** `sleepAfter` defaults to 10 minutes. On sleep, "All processes terminate" and "All files are deleted". "The next request creates a fresh container with a clean environment." `keepAlive: true` prevents sleep and needs an explicit `destroy()`. A Cloudflare service therefore does not outlive idleness unless it holds a container the whole time. That runs against waits holding no process. The docs do not say what happens to an exposed port or preview URL after a sleep. Sources: https://developers.cloudflare.com/sandbox/concepts/sandboxes/ and https://developers.cloudflare.com/sandbox/configuration/sandbox-options/
- **Firecracker puts egress filtering on the host.** "All egress traffic from a guest is therefore considered untrusted, and should be filtered at the host-level." Rate limiting applies per network interface. Source: https://raw.githubusercontent.com/firecracker-microvm/firecracker/main/docs/design.md
- **Codespaces private-port credential.** Callers present `GITHUB_TOKEN` in `X-Github-Token`, and the token changes on each restart. This is a documented example of a credential that is bound to the service's lifetime, and the platform must refresh it after every resume. Source: https://docs.github.com/en/codespaces/developing-in-a-codespace/forwarding-ports-in-your-codespace
- **Still unchecked:** whether a resume keeps the same E2B host and the same Cloudflare preview URL, cross-sandbox network isolation, the gVisor, Kata and Modal models, and expiry of the E2B traffic token.
