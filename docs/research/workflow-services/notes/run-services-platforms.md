# Per-run or per-workspace services exposed by platforms

Research date: 2026-11-26. Scope: how platforms run a service inside a sandbox or workspace and expose it to a person's browser, with lifetime, auth and suspend/resume. Coverage is partial. Verified from primary docs: GitHub Codespaces, Coder, E2B, Modal, Daytona, Hugging Face Spaces, Vercel and Knative. Not verified: Fly Machines suspend, Gitpod/Ona, JupyterHub/Binder, Kubernetes preview environments, oauth2-proxy and Pomerium (see Gaps). Vendor statements are marked as vendor claims. Source dates are given where the page showed one. Several pages show no date and were fetched on 2026-11-26.

## Q1. How do platforms expose a sandbox or workspace service to a browser (URL scheme, auth)?

### Takeaway
Every platform checked gives each forwarded port a URL under a platform-controlled domain. Auth ranges from a sandbox-wide bearer token (E2B, Daytona standard URLs) through per-port sharing levels (Coder, Codespaces) to a random unguessable URL with no auth (Modal tunnels). Auth is not per-run by default. The caller must choose the sharing level.

### Cited Findings

GitHub Codespaces (docs page, undated, fetched 2026-11-26):
- Port visibility options are `private` (the CLI default, visible only to the forwarder), `org` (members of the repository's owning organization; CLI only) and `public` (anyone with the URL and port number). [GitHub Docs, Forwarding ports in your codespace](https://docs.github.com/en/codespaces/developing-in-a-codespace/forwarding-ports-in-your-codespace)
- URL form is `https://CODESPACENAME-PORT.app.github.dev`. The VS Code desktop app also offers a localhost address (same source).
- Private ports at the remote domain require the `GITHUB_TOKEN` in the request, sent as `X-Github-Token` in the page's examples. A new `GITHUB_TOKEN` is generated on each stop and restart of the codespace (same source).
- Ports can be declared in `devcontainer.json` `forwardPorts`. Existing codespaces must be rebuilt for config changes (same source).
- Organization owners can restrict visibility options by policy (same source).

Coder (docs for v2.39, labelled Mainline):
- Four forwarding methods: the Coder Desktop VPN (reachable at `<workspace>.coder:PORT`, which Coder calls "the recommended way"), the `coder port-forward` CLI, the dashboard proxy through the control plane, and SSH `-L`. [Coder docs, Port forwarding](https://coder.com/docs/user-guides/workspace-access/port-forwarding)
- Dashboard URL form is `<port>--<agent>--<workspace>--<user>--apps.<domain>`. Appending `s` to the port (`33295s--...`) makes Coder use HTTPS to the upstream (same source).
- Dashboard forwarding requires a wildcard access URL. Each hostname label must be 63 characters or fewer, or forwarding fails (same source).
- Port sharing levels are `owner` (default), `organization`, `authenticated` and `public`. On licensed deployments the template's maximum sharing level caps these. OSS deployments do not enforce the cap (same source).
- Apps are declared in Terraform with the `coder_app` resource (`agent_id`, `slug`, `url`, `subdomain`, `share`, optional `healthcheck`). The `share` attribute is not capped by the template maximum and uses a different auth method. The page does not detail that method (same source).
- Port auto-detection works only for Windows and Linux agents (same source).

E2B (sandbox docs, redirected from e2b.dev to docs.e2b.dev; undated, but SDK samples show timestamps from 2026-10-04):
- Public URL exposure is documented on a separate "Sandbox public URL" page that I did not fetch. The internet-access page documents `allowPublicTraffic` / `allow_public_traffic` as a create-only option that "cannot be changed after the sandbox is created". [E2B docs, Internet access](https://docs.e2b.dev/sandbox/internet-access)
- Outbound limit: 1,500 outbound TCP connections per sandbox. This limit covers outbound traffic only (same source).
- The lifecycle page mentions Tunnels and links to a guide. The fetched text gave no URL format or auth for tunnels. [E2B docs, Sandbox lifecycle](https://docs.e2b.dev/sandbox/lifecycle)

Modal (tunnels guide, undated, fetched 2026-11-26):
- Tunnels get a random HTTPS URL of the form `https://<random-id>.<region>.modal.host`. TLS terminates on port 443. [Modal docs, Tunnels](https://modal.com/docs/guide/tunnels)
- Unencrypted TCP tunnels come from `modal.forward(port, unencrypted=True)` and expose `host:random-port` (same source).
- The page documents no authentication option for tunnels. Access control is the random URL, and the page says anyone with the URL can reach the app (same source).
- In the example, a tunnel lasts for the `with modal.forward(...)` block. The page does not say how sandbox lifetime affects tunnels (same source).
- The page states no tunnel-specific connection or bandwidth limits. Vendor says active tunnels carry no extra charge and you pay only for container resources (same source, vendor claim).

Daytona (preview docs; page shows a "v2.1" docs label and a 2026 footer):
- Standard preview URL: `https://{port}-{sandboxId}.{daytonaProxyDomain}`. Signed preview URL: `https://{port}-{token}.{daytonaProxyDomain}`. Any HTTP listener on ports 1 to 65535 can be previewed. [Daytona docs, Preview](https://www.daytona.io/docs/en/preview/)
- If the sandbox's `public` property is true, no auth is needed. Otherwise standard URLs need the token from `get_preview_link()`, sent in header `x-daytona-preview-token` (same source).
- Standard tokens are sandbox-wide, cover every port (including 22222, 2280 and 33333), and cannot be revoked. The page says to assume a standard token stays valid while the sandbox runs (same source).
- Signed tokens are bound to one port, expire, and can be revoked with `expire_signed_preview_url()`. `expires_in_seconds` defaults to 60, with minimum 1, maximum 86,400 (24 h) and recommended 3600 (same source).
- Browsers show a warning page on first visit. Skip it with header `X-Daytona-Skip-Preview-Warning: true`, or with a higher tier or a custom preview proxy (same source).
- Port 22222 serves the web terminal (same source).

Hugging Face Spaces (Docker SDK docs; undated, fetched 2026-11-26):
- A Docker Space exposes one port, 7860 by default, set with `app_port` in the README YAML. To expose several ports, the docs suggest a reverse proxy such as nginx inside the container. [HF docs, Docker Spaces](https://huggingface.co/docs/hub/spaces-sdks-docker)
- The container runs as UID 1000 (same source).
- Data written to disk is lost on every restart of a Docker Space. Persistence needs an attached Storage Bucket (mounted at `/data`, runtime only) or external storage (same source).
- Visibility, auth and sleep-after-inactivity behaviour are not on this page (see Gaps).

Vercel (deployment protection docs; `last_updated: 2026-09-15`):
- Protection methods: Vercel Authentication (all plans), Passport (Enterprise), Password Protection ($20 per month per protected project on Pro; not on Hobby; included on Enterprise), and Trusted IPs (Enterprise). [Vercel docs, Deployment Protection](https://vercel.com/docs/deployment-protection)
- Scopes: Standard Protection (all deployments except production domains; all plans), All Deployments (all URLs, including production), and Only Production Deployments (Enterprise, via Trusted IPs) (same source).
- A Protection Bypass for Automation secret skips the Password, Vercel Authentication and Trusted IP checks. It works on all deployments in the project until revoked. Regenerating it breaks CI until redeploy (same source).

### Inferences
- Defaults differ. Codespaces defaults to private, Coder to owner, Daytona to token required, and Modal to "anyone with the URL". A generic layer should pick the restrictive option and treat a Modal-style random URL as a bearer secret.
- Daytona's standard token is sandbox-wide and cannot be revoked. A workflow that hands a service URL to a reviewer should use signed, short-lived, port-bound URLs, not the standard token.
- Coder's dashboard proxy goes through the control plane, while the Desktop VPN does not. The auth boundary therefore depends on the route.

### Gaps
- Codespaces port-count limits, idle timeout and retention were not on the page.
- Coder `subdomain = false` behaviour, and the auth mechanism behind `coder_app` `share`, were not stated.
- Modal tunnel auth beyond the random URL is not documented on the fetched page.
- The E2B "Sandbox public URL" page was not fetched.

## Q2. Lifetime, idle timeouts and cold start

### Takeaway
Live-process lifetimes are short by default and capped at 24 hours on the sandbox products that document a cap. Multi-day lifetimes depend on pause or snapshot, not on keeping a process alive. The pages checked give no cold-start latency for sandboxes, so cold start stays unverified.

### Cited Findings
- E2B: a sandbox can run continuously for up to 24 hours on Pro and 1 hour on Hobby. [E2B docs, Sandbox lifecycle](https://docs.e2b.dev/sandbox/lifecycle)
- E2B: `timeout` is in milliseconds in the JS SDK and in seconds in Python. The page's examples use 60 s. `setTimeout` (JS) or `set_timeout` (Python) resets the window from the call time. `kill` shuts down at once (same source).
- E2B: on timeout the sandbox can auto-pause "to save resources", and "your sandbox's full state is preserved indefinitely". This is a vendor claim. The page does not say whether memory is kept or only the filesystem (same source).
- Modal: default maximum lifetime is 5 minutes. A `timeout` of up to 24 hours can be passed to `Sandbox.create`. [Modal docs, Sandbox guide](https://modal.com/docs/guide/sandbox) (undated, fetched 2026-11-26)
- Modal: `idle_timeout` terminates a sandbox after inactivity. No default or maximum is stated. A sandbox counts as active with a running command, stdin writes, or an open TCP connection through one of its tunnels (same source).
- Modal: for runs longer than 24 hours, the page recommends Filesystem Snapshots, then restoring a new Sandbox from the snapshot. The page does not say whether memory is preserved (same source).
- Daytona: stop or restart issues a new standard preview token and invalidates the old one. Resume from paused keeps the standard token. Signed tokens persist across restarts until they expire or are revoked. [Daytona Preview](https://www.daytona.io/docs/en/preview/)
- Knative v1.24 (the version the page states): `enable-scale-to-zero` defaults to `true` and requires the KnativePodAutoscaler. `scale-to-zero-pod-retention-period` defaults to `0s`. `scale-to-zero-grace-period` defaults to `30s` and is the maximum wait for scale-from-zero machinery, not a retention time. [Knative docs, Scale to zero](https://knative.dev/docs/serving/autoscaling/scale-to-zero/). The page gives no cold-start latency.
- Hugging Face Docker Spaces: disk is lost on restart (same source as Q1).

### Inferences
- For a workflow with multi-day gates, a live sandbox is the wrong primitive. The durable thing must be a snapshot or a persisted filesystem, plus a way to rebuild the service on resume. E2B's "full state preserved indefinitely" is a vendor claim about pause. Whether it covers memory and running processes is not confirmed.
- Modal's 24-hour cap and E2B's 24-hour Pro cap mean a workflow that waits for a person must either stop the service at the gate and restart it later, or use snapshots. This fits the kernel's rule that no process is held during a wait.
- Knative's scale-to-zero shows the pattern "the service exists only while requested". It is cluster-level, not a per-run sandbox.

### Gaps
- Cold-start latency: not found for E2B, Modal, Daytona or Knative on the pages fetched. Unverified.
- Codespaces idle timeout and retention: not on the page fetched.
- Modal `idle_timeout` default and tunnel lifetime relative to the sandbox: not stated.
- Daytona auto-stop and archive defaults, and the difference between pause and stop: not on the page fetched.
- Fly Machines suspend and resume: the docs URL redirected to docs.fly.io and the redirected page returned 404. What state is preserved, resume latency and billing while suspended are unverified.

## Q3. Suspend, resume and state

### Takeaway
Pause and snapshot semantics are documented, but vague about memory. Filesystem persistence is the best-documented state. E2B claims "full state" for pause, but no primary page checked confirms that memory or running processes survive.

### Cited Findings
- E2B: pause preserves "full state" (vendor claim). The page does not say whether memory is preserved. [E2B lifecycle](https://docs.e2b.dev/sandbox/lifecycle)
- Modal: filesystem snapshots are the documented long-run mechanism, and restore goes into a new sandbox. The guide mentions only filesystem state. [Modal Sandbox guide](https://modal.com/docs/guide/sandbox)
- Daytona: pause and resume keep the standard token. Stop and start rotate it. [Daytona Preview](https://www.daytona.io/docs/en/preview/)
- Hugging Face Spaces: disk state is lost on restart unless a Storage Bucket is attached. [HF docs](https://huggingface.co/docs/hub/spaces-sdks-docker)
- Coder: the port-forwarding page checked makes no suspend or resume claim with memory.

### Inferences
- A generic "service in a run" design should persist the service's inputs and filesystem state, and treat in-memory service state as lost on pause. Until a vendor confirms memory restore, rebuild from a snapshot and run a health check.
- Token rotation on restart (Daytona, Codespaces) means the URL given to a reviewer may stop working after a resume. The workflow should re-issue the link on resume, not store it.

### Gaps
- Whether E2B pause keeps memory and running processes: unconfirmed.
- Modal snapshot memory behaviour: the guide confirms filesystem snapshots only.
- Fly Machines suspend semantics: not verified.

## Q4. Cost model

### Takeaway
Some pricing facts are documented per plan or per usage unit. I did not verify rates for the sandbox products, so the cost picture is partial.

### Cited Findings
- Modal: active tunnels carry no extra charge, and you pay for container resources (vendor claim). [Modal Tunnels](https://modal.com/docs/guide/tunnels)
- Vercel: Password Protection costs $20 per month per protected project on Pro. It is not on Hobby, and Enterprise includes it at team level. [Vercel docs](https://vercel.com/docs/deployment-protection)
- Knative: no cost model, because it is open-source cluster software.

### Inferences
- For a service per run, cost is driven by how long the sandbox stays awake. Pause and snapshot behaviour therefore matters more than the port feature itself.

### Gaps
- Per-second or per-GB rates for E2B, Modal, Daytona, Coder and Codespaces: not fetched. One fetched page said billing is max(requested, actual) but I could not tie that statement to a page I can cite, so I do not report it.

## Q5. Security properties of the forwarding layer

### Takeaway
The forwarding layer is the auth boundary, and its defaults vary. Several platforms document a shared secret that lives for the whole sandbox. That is weaker than the per-run trust boundary the kernel expects.

### Cited Findings
- Codespaces: `public` ports need no auth. Anyone with the URL and port can reach them. [GitHub Docs](https://docs.github.com/en/codespaces/developing-in-a-codespace/forwarding-ports-in-your-codespace)
- Coder: `owner` is the default sharing level. [Coder docs](https://coder.com/docs/user-guides/workspace-access/port-forwarding)
- Daytona: the standard token covers every port, including the terminal port 22222, and cannot be revoked. [Daytona Preview](https://www.daytona.io/docs/en/preview/)
- Modal: anyone with a tunnel URL can reach the app. [Modal Tunnels](https://modal.com/docs/guide/tunnels)
- Vercel: "All Deployments" still admits requests carrying a valid automation bypass secret. Blocking Vercel-authenticated users needs a WAF Deny rule. [Vercel docs](https://vercel.com/docs/deployment-protection)
- Hugging Face: secrets reach the container as environment variables at runtime (same source as Q1).

### Inferences
- For a review UI that carries a person's data, a signed or per-port URL with a short expiry (Daytona), or an authenticated sharing level (Coder `authenticated`, Codespaces `private`), is the only pattern here that does not give blanket access.

### Gaps
- Identity-aware proxies (oauth2-proxy, Pomerium) were not fetched. Unverified.

## Not verified
- Gitpod / Ona workspace ports and auth
- JupyterHub / Binder proxying
- Kubernetes preview environments
- Fly Machines suspend and resume, and the Fly API
- oauth2-proxy and Pomerium

## Overall inference for the workflow question
1. Pattern available now: expose one port per sandbox through the platform's own URL (a Daytona signed URL, a Coder `coder_app`, a Modal tunnel). Treat the URL as a bearer credential and re-issue it on each resume.
2. Multi-day gates: do not keep the service process alive across a gate. Persist the artifact and the service's filesystem, then rebuild the service on resume. The sandbox products that document a cap (E2B Pro, Modal) top out at 24 hours per run.
3. Presenting a service to a platform UI safely needs a sharing model the platform enforces. Only Coder documents a sharing model with a template-level cap. The others use token or random-URL auth with no per-workflow policy.
4. Before design, verify: cold-start latency, memory survival on pause, and Fly, Gitpod and JupyterHub behaviour.
