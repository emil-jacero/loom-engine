# Fact check: Services in Dagger v1 (and last v0.x)

Checked on 2026-11-26 against `dagger-services.md`. Each source was opened: source files as raw files at the pinned tags, and pull requests through the GitHub API (body, state, dates, author, head repo). The question that set the priority: can a durable workflow, whose waits hold no process, run services and present them to a platform, and how?

## Claims

### 1. Grace periods are 10 seconds each
- Note: `DetachGracePeriod = 10s`, `TerminateGracePeriod = 10s` (SIGTERM to SIGKILL), lines 27-34.
- Verdict: **confirmed**. Same values in v1.0.0-beta.30 (line 34).
- Source: https://github.com/dagger/dagger/blob/v0.21.12/core/services.go, https://github.com/dagger/dagger/blob/v1.0.0-beta.30/core/services.go

### 2. Services are keyed by digest and session, and by client when client-specific
- Note: key is digest plus SessionID, plus ClientID when "client specific". The same digest in one session shares one instance.
- Verdict: **confirmed** (`Get`, lines 306-321; `startWithOpts`, lines 423-427).
- Added fact: `Service.start` passes `clientSpecific = true` only when the service is a tunnel (`parent.Self().TunnelUpstream.Self() != nil`). So a container service started with `start` belongs to the session, not to the calling client or function. That is the hook a workflow step would use to leave a service running after the step returns, within the session.
- Source: https://github.com/dagger/dagger/blob/v0.21.12/core/services.go, https://github.com/dagger/dagger/blob/v0.21.12/core/schema/service.go (line 457)

### 3. Session end force-kills every service of the session
- Note: `StopSessionServices` cancels in-flight starts and force-kills each running service of the session. The main client's shutdown calls it. Session removal calls it with a 60 s timeout.
- Verdict: **confirmed**. The code comment says "force kill the service, users should manually shutdown services if they're concerned about graceful termination". The shutdown call site is lines 1624-1626, the removal path lines 467-474. Both call sites are still in beta.30 (`engine/server/session.go` lines 1363 and 3465).
- Source: https://github.com/dagger/dagger/blob/v0.21.12/core/services.go, https://github.com/dagger/dagger/blob/v0.21.12/engine/server/session.go, https://github.com/dagger/dagger/blob/v1.0.0-beta.30/engine/server/session.go

### 4. Docs: 10 second grace period, cache volume for state, explicit start and stop
- Verdict: **confirmed** (docs lines 364, 399, 436, 631, 677). The docs also call relying on the grace period "risky".
- Source: https://github.com/dagger/dagger/blob/v0.21.12/docs/current_docs/extending/modules/services.mdx

### 5. Restored module state does not restart a service (PR #14478)
- Verdict: **confirmed**, quote exact. PR is an open draft by `vito`, created 2026-10-03, updated 2026-10-18, from a fork.
- Added facts from the same body: `__pinned` is hidden from introspection and codegen; a pinned service still starts lazily, only when something binds it; and "`up`'s tunnel already never detaches its upstream". The PR cites #14354, a workaround that calls `start` before every binding.
- Relevance: a workflow that resumes in a new session cannot carry a running service across the wait. At best (with #14478) it carries the intent, and the service cold-starts in the new session. A durable wait that holds no process ends the session, so every service started before the wait is gone.
- Source: https://github.com/dagger/dagger/pull/14478

### 6. PR #13851 dates and status
- Note: "closed, 2026-08-06".
- Verdict: **wrong date**. Created 2026-08-06, closed unmerged 2026-09-10. Draft, by `sipsma`, from a fork. The "Ordinary Dagger sessions end when their main client disconnects" quote is confirmed (body line 3).
- Source: https://github.com/dagger/dagger/pull/13851

### 7. PR #14827 provenance
- Note: "replaces #14481, which was closed, and was itself a fork-sourced copy of the same commits".
- Verdict: **wrong**. #14481 was the fork PR (head `sipsma/dagger`). #14827 is the copy from the main repo (head `dagger/dagger`). Its body says: "Replaces #14481, which was opened from a fork; same commits." #14827 is an open draft by `sipsma`, created 2026-10-22, updated 2026-11-12. The quoted summary paragraph is exact.
- Source: https://github.com/dagger/dagger/pull/14827, https://github.com/dagger/dagger/pull/14481

### 8. Detached-session limits are attributed to PR #14827
- Note: says "PR #14827 limits: request limit 16 MiB, saved result 64 MiB, `result_discarded`", "Engine shutdown terminates all in-memory detachable sessions", and "P0 does not define which cache results ...", each labelled #14827 but linked to #13851.
- Verdict: **wrong attribution**. These sentences are only in the closed #13851 (body lines 78, 117, 147). They describe the abandoned design, not #14827. #14827 says on lifetime: a detached session "ends only when it is stopped or the engine stops", and under "Not solved": "An engine restart ends every session, and a detached session keeps its cache references until it stops, as any session does." So the conclusion (no survival across engine restart, unbounded cache hold) still holds, from #14827's own words. The "survives its creator's shutdown and kill, and its services keep running" test line is in #14827 (confirmed), not in #13851 as the link says.
- Source: https://github.com/dagger/dagger/pull/13851, https://github.com/dagger/dagger/pull/14827

### 9. Detached sessions are not in v1.0.0-beta.30
- Verdict: **confirmed**, with stronger evidence than a path grep. Beta.30's `engine/server/session.go` has no `JoinExistingSession`, the field #14827 adds. No `dagger sessions` or detach source file is in the beta.30 tree.
- Source: https://github.com/dagger/dagger/blob/v1.0.0-beta.30/engine/server/session.go, https://github.com/dagger/dagger/tree/v1.0.0-beta.30

### 10. `up` is a client-specific tunnel; no way to serve a service beyond the local host
- Note: `up` starts the host tunnel with `clientSpecific = true` (confirmed, line 571). The gaps and summary say the docs "describe host-local access only", the bind address is unverified, and "Serving a service to a browser on another machine through the engine alone" is not possible.
- Verdict: **overstated**. The tunnel listener binds `0.0.0.0` on the client's machine, not `127.0.0.1`: `const bindHost = "0.0.0.0"` in `startTunnel`, passed to `ListenHostToContainer`, which the client serves with `net.Listen` (`engine/session/h2c/h2c.go`). Same in beta.30 (line 1233). So any machine that can reach the client host on that port reaches the service, with no auth on the tunnel. It is still not "through the engine alone": the listener lives in a client process, and it dies with that client.
- Added fact: `Service.up` blocks. Its resolver ends with `<-ctx.Done()` ("wait for the request to be canceled"). Presenting a service through `up` therefore needs a live client holding an open request for the whole time the service is shown.
- Source: https://github.com/dagger/dagger/blob/v0.21.12/core/service.go (lines 1196-1215), https://github.com/dagger/dagger/blob/v0.21.12/core/schema/service.go (lines 521-596), https://github.com/dagger/dagger/blob/v1.0.0-beta.30/engine/session/h2c/h2c.go, https://github.com/dagger/dagger/blob/v1.0.0-beta.30/core/service.go

### 11. v1 `[ports]` and `dag://` wiring
- Verdict: **confirmed**. `[ports.<port>]` with `backendService = "<module>:<service>"` and `backendPort`; `PortMapping` struct at `core/workspace/config.go` lines 99-104. The `dag://docusaurus/serve` example and the rule "must return a non-null `Service` and be reachable without required user input" are exact. The v1 page also says "Stop with Ctrl+C", so `dagger start` is a foreground, client-held forward in beta.30.
- Source: https://github.com/dagger/dagger/blob/v1.0.0-beta.30/docs/current_docs/reference/config-files/dagger-toml.mdx, https://github.com/dagger/dagger/blob/v1.0.0-beta.30/core/workspace/config.go, https://github.com/dagger/dagger/blob/v1.0.0-beta.30/docs/current_docs/using/services.mdx

### 12. Security: open engine API, departed credentials, token refresh
- Verdict: **confirmed**, all four quotes exact in #14827. The note misses that #14827 lists "Session-level authorization" under "Not solved, deliberately": "Anyone who can reach the engine can join, attach to or stop a session, as anyone can join one today. The telemetry subscription routes still do not check the client's secret token; that gap predates this change."
- Source: https://github.com/dagger/dagger/pull/14827

### 13. Closed PRs #11454 and #6354
- Note: "Closed".
- Verdict: **overstated as closed**. Both were **merged**: #11454 on 2025-11-20, #6354 on 2024-01-30. They are shipped behaviour, not abandoned work.
- Source: https://github.com/dagger/dagger/pull/11454, https://github.com/dagger/dagger/pull/6354

## Missing

- **Session-owned services can outlive their forwarder (with #14827 only).** #14827 changes `dagger start` to call `Service.start` first, so each service "belongs to the session rather than to the forward, keeps running when its forwarder leaves, and can be forwarded again". Its tests include "a killed client's forward disappears while a separately started service keeps running". In an attached session the services still stop with the session. https://github.com/dagger/dagger/pull/14827
- **The closest fit to "a wait that holds no process" is `dagger start --detach --no-forward` (unmerged).** It starts the services in a detached session and leaves no local process. A later `dagger --session ID start --detach`, from "this or any other machine with the workspace", forwards the same instance. That second command is again a live background client. https://github.com/dagger/dagger/pull/14827
- **What fails after the creator leaves.** In a detached call with no local process, an LLM call, a secret named in workspace config, and a private image pull fail, since their credentials come from the departed client. Registry credentials go to the oldest connected root client; with none, pulls run without credentials. Git push approval fails if the owning client has left. https://github.com/dagger/dagger/pull/14827
- **Background clients do not reconnect.** If one loses its connection, it exits. A forward held by such a client is gone until it is rerun. https://github.com/dagger/dagger/pull/14827
- **Detach is a CLI feature, not an SDK feature.** The new engine session types "are not available to module SDKs", and a command inside another session (for example in a container exec) cannot use `--detach` or `--session`. A Loom module therefore cannot detach its own session from inside a function. https://github.com/dagger/dagger/pull/14827
- **Tunnels bind all interfaces with no auth.** See claim 10. A platform that opens a tunnel on a shared host exposes the service to that host's network unless a firewall or a reverse proxy in front adds auth. https://github.com/dagger/dagger/blob/v0.21.12/core/service.go
- **Not checked:** engine connection auth in general (who may reach the engine socket or TCP listener), and a default health-check timeout. Neither was in the sources read.
