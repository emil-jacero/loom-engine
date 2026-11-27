# Services in Dagger v1 (and last v0.x)

Research date: 2026-11-26. Sources are pinned to tags: v0.21.12 (latest v0.x, published 2026-11-17), v1.0.0-beta.30 (latest v1 beta tag, commit dated 2026-11-25). Source code was read via the GitHub API at those tags. Vendor/PR claims are marked as such. Where I only checked file paths or grep hits, I say so.

Naming note: the public repo has no v1 GitHub release objects, only `v1.0.0-beta.N` git tags. "v1 beta" below means the v1.0.0-beta.30 tag.

## Key question 1: What a Service is and how a container becomes one

### Takeaway
A Service is a content-addressed, session-scoped handle on a running container (or host tunnel), created with `Container.asService` and started just-in-time, de-duplicated, and health-checked before clients connect. Its lifetime is bound to the Dagger client session, not to the function call that created it.

### Cited Findings
- Service containers have a canonical content-addressed hostname and optional exposed ports; they are started just-in-time, de-duplicated, stopped when no longer needed, and health-checked before clients run. [v0.21.12 modules services docs](https://github.com/dagger/dagger/blob/v0.21.12/docs/current_docs/extending/modules/services.mdx) (docs vendor claim, verified against source in part below)
- The schema for `Service` in v0.21.12 exposes: `hostname`, `ports`, `endpoint`, `start`, `up`, `stop`, `terminal`, `withHostname`, `tunnel`; `Container` exposes `asService` and `up`. [core/schema/service.go @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/core/schema/service.go) (lines ~100-145, ~304-390)
- `Service.start` "starts the service and waits for its health checks to succeed"; `up` "creates a tunnel that forwards traffic from the caller's network to this service"; `stop` "stops the service". Endpoint, start, up and stop are all `DoNotCache`. [core/schema/service.go @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/core/schema/service.go)
- Health checks: if the container has a Docker `HEALTHCHECK`, that check runs; otherwise a port-health check runs against the exposed ports. [core/service.go @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/core/service.go) (lines ~872-882, ~1049, ~1364). A service that exits before its health check fails with "service exited before healthcheck" (same file, ~1087).
- `Service.terminal` (interactive shell) exists but is container-only: it returns "terminal not supported on non-container services". [core/schema/service.go @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/core/schema/service.go) (~493-496)
- Services are keyed by digest plus SessionID, and by ClientID when started "client specific". Two calls for the same digest in one session share one running instance. [core/services.go @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/core/services.go) (~306-321)
- The v1 beta source has the same core: `StopSessionServices`, `DetachGracePeriod`, `TerminateGracePeriod` both present. [core/services.go @ v1.0.0-beta.30](https://github.com/dagger/dagger/blob/v1.0.0-beta.30/core/services.go) (lines ~31-38; `StopSessionServices` appears twice)

### Inferences
- The "service" abstraction is an engine-side object. Nothing in the function's return value keeps it running; the engine's session bookkeeping does.
- `Container.asService` plus `Service.up` is the v0.x path for "run this container and reach it from the host". Ports must be declared with `withExposedPort` before `up`, per the schema doc strings.

### Gaps
- I did not find the Go/Python SDK source for the `Service` type to confirm the Python SDK's exact method names (`as_service`, `up`, `start`). The names above come from the engine schema.
- No published, versioned statement of the default health-check timeout. I did not find one in the docs.

## Key question 2: How long a service lives (session-bound vs. detached)

### Takeaway
In v0.21.12 and v1 beta.30, a service's lifetime is the engine client session. A session's services are force-killed when the main client disconnects. There is a 10-second grace period before an unused service is detached, which exists to avoid restart churn. Keeping state past that requires a cache volume. Surviving client exit is only available in an unmerged, experimental detachable-session design.

### Cited Findings
- `DetachGracePeriod = 10 * time.Second`: "an arbitrary amount of time between when a service is no longer actively used and before it is detached." `TerminateGracePeriod = 10 * time.Second`: time between SIGTERM and SIGKILL. [core/services.go @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/core/services.go) (lines 27-34)
- `Services.StopSessionServices(ctx, sessionID)` "stops all of the services being run by the given server." It cancels in-flight starts and force-kills (`StopRunning(..., true)`) every running service whose key has that session ID. [core/services.go @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/core/services.go) (~617-660)
- The engine calls `StopSessionServices` when the main client shuts down, "since the main client is going away, and we want the client to see them stop." [engine/server/session.go @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/engine/server/session.go) (~1620-1626). Session removal also calls it, with a 60-second timeout (~468-474).
- The docs say: "Dagger cancels each service run after a 10 second grace period to avoid frequent restarts. To avoid relying on the grace period, use a cache volume to persist a service's data." [services docs @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/docs/current_docs/extending/modules/services.mdx) (~line 364)
- `Service.start` / `stop` exist to pin lifecycle explicitly "without the need for a persistent cache volume." [services docs @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/docs/current_docs/extending/modules/services.mdx) (~430-436)
- PR #14478 (open, a prototype by its author; not merged) states the problem directly: "Whether a service is kept running lives only in the engine session. `Service.start` increments the session's binding count and never releases it, but it returns the receiver's own ID." When a module's stored service state is restored in a new session, the service is not started, and each binding starts it for one call and stops it `DetachGracePeriod` later. The prototype proposes a pinned service value, `__pinned`. [PR #14478](https://github.com/dagger/dagger/pull/14478) (author's problem statement; the prototype is unmerged).
- PR #13851 (closed, 2026-08-06), its body: "Ordinary Dagger sessions end when their main client disconnects." It added an opt-in `--detach` mode. [PR #13851](https://github.com/dagger/dagger/pull/13851).
- PR #14827 (open, last updated 2026-11-12; replaces #14481, which was closed, and was itself a fork-sourced copy of the same commits). Its body says: "This adds sessions that outlive the command that started them, background client processes that keep serving a command's host access, detached calls that run in the engine with no local process when they need nothing from this machine, a way to join and follow a running session, and an experimental engine API and CLI to list, inspect and stop sessions. All of it is marked experimental." [PR #14827](https://github.com/dagger/dagger/pull/14827); [PR #14481](https://github.com/dagger/dagger/pull/14481) (closed)
- PR #14827 (vendor/PR claim, not independently run): "a detached session survives its creator's shutdown and kill, and its services keep running" appears in its test-plan list. Also: "Engine shutdown terminates all in-memory detachable sessions ... Sessions do not survive engine restart." [PR #13851](https://github.com/dagger/dagger/pull/13851)
- PR #14827 on cache: "a detached session keeps its cache references until it stops, as any session does." It also says "P0 does not define which cache results a session that remains alive indefinitely should keep." [PR #14827](https://github.com/dagger/dagger/pull/14827); [PR #13851](https://github.com/dagger/dagger/pull/13851)
- PR #14827 limits: detached-query request limit 16 MiB; saved result limit 64 MiB, oversized results discarded with `result_discarded` while the session stays alive. [PR #13851](https://github.com/dagger/dagger/pull/13851)
- PR #14827: `--detach` is not supported on Windows. `dagger start --detach --no-forward` starts services in the session and exits with no local process. A later `dagger --session ID start --detach` forwards the same instance. [PR #14827](https://github.com/dagger/dagger/pull/14827)
- Searching v1 beta.30's tree by path for `detach` or `sessions` returned no matching source files (grep on file names only, not a full read). The detachable-session feature is therefore not in beta.30 as far as the tree shows. [v1.0.0-beta.30 tree](https://github.com/dagger/dagger/tree/v1.0.0-beta.30)

### Inferences
- A "run a service for days" pattern is not supported in v0.21.12 or v1 beta.30. The only route is a detached session, and that route is unmerged. Expect the session to be kept alive by the engine, not by a process, so it would also be bounded by engine restarts.
- Restarting an engine loses every running service, detached or not, per PR #13851's stated design.

### Gaps
- No documented maximum lifetime for a service or a detached session. I found none in docs or source.
- No cost figures (CPU, memory, storage) for a long-running service. I found none.
- Whether PR #14827 will land in a v1 beta, and when, is not known from the sources.

## Key question 3: Networking (container-to-container, container-to-host, host-to-container)

### Takeaway
Container-to-container works through service bindings on a function's container (an alias-based `/etc/hosts` binding, plus a stable endpoint). Container-to-host works through `Service.up` or `dagger call ... up`, which opens a host tunnel on the caller's machine. Host-to-container works by passing a `tcp://` or `udp://` host address as a `Service` argument, which needs the service already listening on the host.

### Cited Findings
- Service bindings work at the `/etc/hosts` level, not DNS. "a small number of applications might fail to resolve the service using the alias" in that case, so the docs suggest using `endpoint` instead. [services docs @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/docs/current_docs/extending/modules/services.mdx) (~lines 298-303)
- `dagger call <svc> up` (and `up` in Dagger Shell) forwards each service port to the same host port by default. `--ports 9000:8080` maps a different host port. [services docs @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/docs/current_docs/extending/modules/services.mdx) (~lines 95-155)
- Host services are passed to functions as `Service` arguments in the form `tcp://<host>:<port>`, and "implies that a service is already listening on a port on the host, out-of-band of Dagger." [services docs @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/docs/current_docs/extending/modules/services.mdx) (~lines 157-163)
- `up` creates a host tunnel that is client-specific and not cached. The engine's `Service.up` path calls `svcs.Start(ctx, hostSvcDig, hostSvc.Self(), true)` with `clientSpecific = true`. [core/schema/service.go @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/core/schema/service.go) (~528-580)
- PR #14827 (open): "Tunnels of a client that leaves are stopped." When a client's attachables connection ends, the engine stops the client-specific tunnels that client started with `host.tunnel(...).start()` or `Service.up`. [PR #14827](https://github.com/dagger/dagger/pull/14827)
- v1 beta.30 workspace config maps host ports to a service: `[ports.<port>]` with `backendService = "<module>:<service>"` and `backendPort`, and `dagger start` forwards that host port to the service. [dagger.toml reference @ v1.0.0-beta.30](https://github.com/dagger/dagger/blob/v1.0.0-beta.30/docs/current_docs/reference/config-files/dagger-toml.mdx); the `BackendService` field is in [core/workspace/config.go @ v1.0.0-beta.30](https://github.com/dagger/dagger/blob/v1.0.0-beta.30/core/workspace/config.go) (~lines 99-104).
- v1 beta.30 docs describe "Container-to-host networking" through `dagger start web` and `curl http://localhost:80`, and host-to-container through `dagger api call integration-test --db=tcp://localhost:5432`. [using/services docs @ v1.0.0-beta.30](https://github.com/dagger/dagger/blob/v1.0.0-beta.30/docs/current_docs/using/services.mdx)
- v1 beta.30 docs describe generic wiring between modules: a `Service` constructor argument can be set in `dagger.toml` to a `dag://module/function` address. Example: a `playwright` module's `app` argument set to `dag://docusaurus/serve`. The selected function must return a non-null `Service` and be reachable without required input. [using/services docs @ v1.0.0-beta.30](https://github.com/dagger/dagger/blob/v1.0.0-beta.30/docs/current_docs/using/services.mdx) (note: "Generic modules can compose through workspace settings"; this is a documented feature, the example module names are placeholders)
- Interdependent services work via global hostnames (`withHostname`), "without requiring an explicit service binding." [services docs @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/docs/current_docs/extending/modules/services.mdx) (~lines 235-276)

### Inferences
- The v1 `[ports]` and `dag://` mechanisms give a declarative route from "a module returns a Service" to "the host can reach it on a port", without any custom code in the platform. This is the closest existing primitive to "present a service through the workflow".
- Because the tunnel is opened by the calling client, a platform that hosts a UI on a server would need its own client process holding the tunnel open, or a detached session. Neither is a generic mechanism in these sources.

### Gaps
- No documented way to reach a service from outside the machine that runs the engine (for example a browser on another host). The docs describe host-local access only.
- The v1 `[ports]` section does not state whether host ports bind on `127.0.0.1` or `0.0.0.0`. I did not verify the bind address in source.

## Key question 4: Start/stop control, endpoints, and API surface

### Takeaway
Services can be started and stopped from a function (`start`, `stop`), inspected (`hostname`, `ports`, `endpoint`), and reached from the caller (`up`). The Dagger API (GraphQL) is the surface; no separate long-lived service API exists in the sources. Engine-level session control for detached work is only in PR #14827, and it is experimental.

### Cited Findings
- `Service.stop(kill)` stops a service; `Service.start` returns the same service ID after starting and waiting for health checks. [core/schema/service.go @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/core/schema/service.go) (~441-480)
- `Service.endpoint(port, scheme)` returns an address clients can use. It is `DoNotCache`, "a tunnel service's endpoint can change if tunnel service is restarted." [core/schema/service.go @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/core/schema/service.go) (~113-122)
- PR #14827 proposes an engine API: `Engine.session(id)`, `EngineSession.client(id)`, `stop` (schedules teardown, returns without waiting), and `close`. The API is "open to anyone who can reach the engine, like joining a session is today." [PR #14827](https://github.com/dagger/dagger/pull/14827) (experimental, unmerged)

### Inferences
- A platform process could in principle call the engine API to stop a session, but only once PR #14827 lands, and the sources say the API is open to anyone who can reach the engine, so it must sit behind a trust boundary.

### Gaps
- I did not verify a GraphQL introspection listing for `Service` in v1 beta.30 (no running engine). The schema reference page for v1 (`docs/current_docs/reference/api/service.mdx`) is a generated shell that loads its content from the type partial.
- No interactive `terminal` check on v1 beta.30 source.

## Key question 5: Persistent state for services

### Takeaway
A service's state lives in its container. To keep it across restarts, mount a cache volume. Cache volumes are the documented mechanism. Cache references held by a live detachable session are not bounded.

### Cited Findings
- Docs example: use a cache volume so a Redis service can `SAVE` its data and a new instance reloads it. [services docs @ v0.21.12](https://github.com/dagger/dagger/blob/v0.21.12/docs/current_docs/extending/modules/services.mdx) (~lines 362-400)
- PR #13851 on cache for indefinitely live sessions: "Cache resources associated with a live detachable session remain held by the existing session ownership model for that session's lifetime ... P0 does not define which cache results a session that remains alive indefinitely should keep." [PR #13851](https://github.com/dagger/dagger/pull/13851)

### Inferences
- A long-lived service's disk growth is not capped by any source I found. It would need an explicit cache-retention policy.

### Gaps
- No documented cache size limit or eviction for service volumes.

## Key question 6: Security properties

### Takeaway
Service containers run inside the engine's container runtime with the engine's session boundary. The sources do not describe a per-service isolation or threat model beyond that. Host access (sockets, secrets, Git credentials) that a detached session uses is tied to the client that created it.

### Cited Findings
- PR #14827: a detached background process "serves the command's own host access exactly as the foreground command would have: file sync for `.` and the workspace, secrets, sockets and the SSH agent, Git credentials and registry credentials." [PR #14827](https://github.com/dagger/dagger/pull/14827)
- PR #14827: "A service can outlive the client whose secrets or host sockets it uses; anything that needs those values again fails at once." [PR #14827](https://github.com/dagger/dagger/pull/14827)
- PR #14827: "Cloud token refresh after the creator leaves ... continues until the token expires." [PR #14827](https://github.com/dagger/dagger/pull/14827)
- PR #14827: "The API is open to anyone who can reach the engine." [PR #14827](https://github.com/dagger/dagger/pull/14827)

### Inferences
- A service running after its creator leaves keeps whatever credentials were in use until the token expires, which is a limit to design around for any multi-tenant platform.
- There is no per-service network policy in the sources. Anything the engine can reach, a service can reach, unless the platform builds the restriction outside Dagger.

### Gaps
- No Dagger security documentation on service-to-service isolation or egress policy was found in these sources.
- No CVE or advisory search was run for services.

## Key question 7: Issues and discussions on detached or long-running services

### Takeaway
The detached-service problem is an active open area in the repo. Two PRs address it (#14478 pinning, #14827 detachable sessions). Neither is merged on the sources I could see.

### Cited Findings
- Open PR #14827 "Detachable sessions (experimental)" (created 2026-10-22, updated 2026-11-12). [PR #14827](https://github.com/dagger/dagger/pull/14827)
- Closed PR #14481 "Detachable sessions (experimental)" (2026-10-04), superseded by #14827. [PR #14481](https://github.com/dagger/dagger/pull/14481)
- Closed PR #13851 "feat: add experimental detachable sessions with source callback lifecycle" (2026-08-06). [PR #13851](https://github.com/dagger/dagger/pull/13851)
- Open PR #14478 "core: pin services returned by Service.start" (2026-10-03). [PR #14478](https://github.com/dagger/dagger/pull/14478)
- Closed PR #11454 "core: fix service detaching race condition" (2025-11-20). [PR #11454](https://github.com/dagger/dagger/pull/11454) (title only; body not read)
- Closed issue/PR #6354 "feat: improve service stop semantics" (2024-01-02). [#6354](https://github.com/dagger/dagger/pull/6354) (title only; body not read)

### Inferences
- The maintainers' own design acknowledges that the current lifetime is session-bound and that restored module state does not restart services. That gap is what a generic "run a service in a workflow and present it" feature would hit first.

### Gaps
- I did not read the full discussion threads on #11454 or #6354.

## Summary of what is NOT possible (as far as these sources show)
- Keeping a service running after its creator client disconnects in any non-experimental build (v0.21.12, v1 beta.30). Explicit exception: detached sessions, unmerged.
- Surviving an engine restart. PR #13851 says sessions do not survive engine restart.
- A service with no lifetime cap. None documented.
- Serving a service to a browser on another machine through the engine alone. Sources describe host-local tunnels only.
- Restoring a previously started service from saved module state in a new session without a restart. PR #14478 (unmerged prototype) describes this as the problem.

## Sources and dates
- Dagger latest release v0.21.12, published 2026-11-17 (GitHub releases API).
- Dagger v1 beta tag v1.0.0-beta.30, commit 0b5f50dad4 dated 2026-11-25 (GitHub commits API).
- Search-result note (secondary, not verified against source): a search summary says the 1.0-beta docs use `dagger up` where the repo's beta.30 docs say `dagger start`. PR #14481 used `dagger up`; PR #14827 uses `dagger start`. This suggests a rename between those PRs. [devel.docs.dagger.io/cli/services](https://devel.docs.dagger.io/cli/services) (secondary, unverified)
