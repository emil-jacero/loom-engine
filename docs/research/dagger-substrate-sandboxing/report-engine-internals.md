# Per-run sandboxes for Loom: how the Dagger engine runs containers, and what Substrate can and cannot do with it

Date: 2026-11-19. Method: read the source of both projects (shallow clones, [Dagger](https://github.com/dagger/dagger) at `fcce0f8` of 2026-11-18, [Agent Substrate](https://github.com/agent-substrate/substrate) at `1117caed` of 2026-11-19). Nothing was run. Every "verified" below means "read in the code"; every "untested" means a hands-on spike is needed. This replaces the Dagger half of `report.md`, which rested on web pages and inference.

## Bottom line

1. **A Loom run in its own Substrate sandbox is not possible today.** Substrate refuses the privileges the Dagger engine needs. The API only lets an actor container add 12 capabilities, and `SYS_ADMIN` and `NET_ADMIN` are not among them (`internal/resources/validate.go:426`). The engine runs privileged in every deployment path Dagger ships (`helm/dagger/templates/engine-daemonset.yaml:122`, `engine/client/drivers/docker.go:80`).
2. **A small fork of Substrate would probably work.** The block is an allowlist in the API validator plus the OCI spec that `atelet` builds. The microVM class puts a real guest kernel between the engine and the host, which is the same design as Docker Sandboxes. Untested: whether the Kata guest kernel has overlayfs, netfilter, and cgroup v2 with the controllers the engine needs.
3. **You cannot orchestrate individual Dagger containers from outside.** The engine creates, runs and kills every container itself, with `crun`, from an OCI spec it builds in-process. The only seams are the engine as a whole and the OCI runtime binary.
4. **You can orchestrate whole engines.** The Dagger client picks its engine through a driver (`tcp://`, `unix://`, `kube-pod://`, `tls://`, `ssh://`, `image://`). A kernel that starts one engine per run and points the run's Dagger calls at it needs no change to Dagger.
5. **Recommended path:** one engine per Loom run, inside one microVM per run, with the VM's state saved while the run waits. First prove it by hand with Cloud Hypervisor, a stock Kata kernel and the engine image (about 2 days). Then choose between forking Substrate and building a small VM supervisor of your own (section 5).

## 1. How the Dagger engine executes a container (verified)

| Layer | What happens | Where |
|---|---|---|
| Engine process | One privileged Go process per engine. Holds the cache in memory, serves a gRPC session per client. | `cmd/engine`, `engine/server/server.go` |
| Executor | For every `withExec`, builds an OCI runtime spec, then calls the runtime CLI (`create`, `start`, `exec`, `kill`, `state`) through `go-runc`. Code is derived from BuildKit's `runcexecutor`. | `engine/engineutil/executor.go`, `executor_spec.go` |
| OCI runtime | `crun`, path hardcoded to `/usr/local/bin/crun`, state in `/run/crun`. The config key `workers.oci.binary` exists, but `server.go:439` and `linux_namespace.go:428` use the constant. | `engine/distconsts/consts.go:15`, `cmd/engine/config.go:52` |
| Root filesystem | Overlay mounts assembled by the engine's snapshotter on the engine's own filesystem, then bind-mounted into the bundle. | `engine/snapshots`, `engine/engineutil/executor_spec.go` |
| Network | A network namespace per exec from a CNI bridge pool (128 pre-made), plus engine DNS. The engine later enters the container's namespace to open tunnels and run health checks. | `network/netinst`, `engine/engineutil/linux_namespace.go`, `core/c2h.go:49`, `core/healthcheck.go:80` |
| Resource accounting | Reads the exec's cgroup directly, attaches eBPF programs for profiling, adjusts OOM score. | `executor_spec.go:576-605`, `engine/ebpf` |
| Init | Injects `dagger-init` into each container as `/.init`. | `distconsts.DaggerInitPath` |
| Nested Dagger | A container that runs a Dagger client calls back into the same engine, as a nested client of the caller's session. | `ExecutionMetadata.DaggerInDaggerNewSession` |

What this means:

- **A Dagger "container" is a crun container in the engine's own kernel.** No VM, no user-space kernel. Isolation between two containers in one engine is Linux namespaces, cgroups and seccomp. That is the weak boundary the user would be trusting for hostile workloads.
- **The engine reaches into the container's host-side namespaces.** Netns entry, cgroup reads and overlay mounts all assume the container lives in the engine's kernel. Any runtime that moves the container into a VM or a user-space kernel (gVisor, Kata, libkrun) breaks those paths unless Dagger changes. Untested, and a likely source of failures for the "swap the runtime binary" idea.
- **State is cache plus snapshots.** The dagql cache lives in memory and is written to disk **only on graceful shutdown**. A crash or kill loses it (`internal-docs/cache_persistence.md`). Layer data on disk survives, but without the cache metadata the next start re-executes the work. This matters for suspend (section 4).
- **Cache is shared across every client of one engine**, keyed by content. Secrets and sockets are gated per session (`internal-docs/session_resources.md`) so a cache hit does not leak one client's secret to another. That is an application-level fence, not a kernel one. One engine for several hostile tenants relies on it holding.

## 2. Where you can orchestrate (verified)

| Seam | Granularity | Effort | Fit for per-run isolation |
|---|---|---|---|
| **Engine driver** (`engine/client/drivers`). The client dials `tcp`, `unix`, `tls`, `ssh`, `kube-pod`, or starts `image://`/`container://`. `_EXPERIMENTAL_DAGGER_RUNNER_HOST` selects one. | Whole engine | None to Dagger | **Yes.** This is how Loom picks the engine for a run. |
| **Provision-and-claim driver.** The `dagger-cloud` driver asks a service for an engine, gets an address, a client certificate and a `ClaimID`, then dials over mTLS (`drivers/cloud.go`, `driver.go:38`). | Whole engine | A new driver is Go code in the Dagger tree | Shows the shape of a per-run engine lease. Not extensible from outside: the driver table is compiled in. |
| **Engine config** (`engine.toml`, Helm `engine.config`). Registries, network mode, GC, entitlements. | Whole engine | Config | Tunes an engine. Does not isolate. |
| **OCI runtime binary** at `/usr/local/bin/crun`. | Per container | Replace the file in a custom engine image | Possible shim to another runtime. High risk because of the host-namespace assumptions above. |
| **Helm chart.** DaemonSet (one engine per node) or StatefulSet (several). | Whole engine | Config | Kubernetes-level placement only. Both set `privileged: true`. |
| **Engine API** (GraphQL over a gRPC session). | Per call | None | You can drive the engine. You cannot create or place a single container through it. |

There is no public API to run one exec in a different sandbox than its neighbours.

## 3. What Substrate gives you, and what blocks the Dagger engine (verified)

What Substrate is, from the code and docs:

- **Actor = one OCI image** (digest-pinned) plus resources, volumes and a snapshot policy (`ActorTemplate`). Many actors share a pool of **warm worker pods** (`WorkerPool`), and an idle actor is snapshotted and its worker reused.
- **Two sandbox classes.** `gvisor` (`runsc` checkpoint/restore) and `microvm` (Kata guest on Cloud Hypervisor, memory restored on demand through `userfaultfd`). Plain containers are not supported.
- **Snapshot fidelity per template:** `VOLUMES` (durable directories only), `ROOTFS` (plus the writable layer), `MEMORY` (plus processes and RAM). Lower fidelities cold-boot on restore.
- **Control plane:** a gRPC API server over Postgres creates, resumes, suspends and deletes actors and assigns them to workers. `atelet` on each node drives the worker, which drives the sandbox.
- **Egress and identity:** per-actor SPIFFE identity, default-deny network, an egress gateway that injects credentials outside the sandbox.

Why the Dagger engine does not fit as shipped:

| Engine needs | Substrate today | Verdict |
|---|---|---|
| `privileged` / `SYS_ADMIN` to mount overlays and start crun | Actor containers may add only `AUDIT_WRITE, CHOWN, DAC_OVERRIDE, FOWNER, FSETID, KILL, NET_BIND_SERVICE, SETFCAP, SETGID, SETPCAP, SETUID, SYS_CHROOT`; `ALL` is rejected (`internal/resources/validate.go:425-450`) | **Blocked by validation** |
| `NET_ADMIN` for CNI bridges and iptables | Same allowlist | **Blocked** |
| A kernel with overlayfs, netfilter, cgroup v2 controllers, eBPF | The microVM guest kernel is a fixed asset (`vmlinux`) from `kata-static`, set per `SandboxConfig` | Unknown. The kernel asset is replaceable per pool, so fixable. |
| A graceful stop to flush the cache | Suspend captures a VM snapshot or filesystem bundles. Nothing signals the workload first. | Needs a pre-suspend hook (does not exist) |
| Open client connections | Not preserved across suspend and restore (the GKE page, found in the first pass) | Acceptable. Loom clients reconnect per step. |

The cap limit is a policy choice, not a technical wall. Inside the microVM class the guest kernel is the boundary, so giving the engine container full capabilities there matches what Docker Sandboxes do. Substrate's own workers already hold `SYS_ADMIN` and `NET_ADMIN` on the host side.

## 4. Fit with Loom's design

Loom's current design (`loom-engine/docs/design.md`) puts the trust boundary at one Dagger engine per project, with each step a short Dagger call and waits holding no session. A per-run sandbox changes the boundary to one engine per run.

- **A run is a natural actor.** It is created at run start, mostly waiting, resumed for each step, deleted at the end. That is the lifecycle Substrate is built for.
- **Snapshot at `VOLUMES` or `ROOTFS`, not `MEMORY`.** The engine keeps its important state on disk under `/var/lib/dagger` and is designed to survive restarts (milestone 1 requires it). Restoring a memory image of a privileged engine with live CNI state, eBPF programs and cgroups is the riskiest path. Cold-booting the engine on a restored state directory is the safest one.
- **Add a graceful-stop step before suspend.** Send the engine SIGTERM, wait for the cache flush, then snapshot. Without it, a resumed engine starts with a cold cache and re-runs steps. This costs time, not correctness, but it erases the point of keeping state.
- **Cost.** Per run you pay engine boot plus cache reload on each resume. Substrate's headline resume time is under 500 ms for small actors. An engine with a large state directory will be slower. Measure before committing.
- **Per-run isolation also gives per-run egress policy**, which one engine per project cannot (the gateway only sees the actor). That fits "a role reaches the network only through the tools it is granted".
- **Cross-run cache sharing is lost** unless you add a read-only shared layer or a registry cache. Decide whether runs in one project may share build cache. If they must not share anything, you pay the cold start every time.

## 5. If you build the sandbox yourself: what Substrate uses

Everything below is open source and Apache-2.0 or compatible. `cmd/ateworker-microvm` is about 13,000 lines of Go and shows the full recipe.

| Part | Tool | What Substrate does with it |
|---|---|---|
| VMM | [Cloud Hypervisor](https://www.cloudhypervisor.org/) | Started per actor. Controlled over a REST socket: create, boot, pause, snapshot, restore (`internal/ch`). |
| Guest kernel and rootfs | `vmlinux`, `rootfs.img` from [Kata Containers](https://katacontainers.io/) `kata-static` | Pinned by sha256 in a `SandboxConfig`. |
| Guest agent | `kata-agent` | The worker talks ttrpc over vsock: `CreateSandbox`, `CreateContainer`, `StartContainer`, `SignalProcess`, `WaitProcess` (`internal/kata/agentclient.go`). |
| Filesystem | [`virtiofsd`](https://virtio-fs.gitlab.io/) | Shares a host-built overlay (read-only OCI image plus a per-actor writable upper) into the guest. Writes cost host page cache, not guest RAM. |
| Restore | `userfaultfd` demand paging | A memory snapshot restores lazily, which is how resume stays under 500 ms. |
| Network | tap devices with a netns per actor, tunnel to an egress gateway | `internal/ateworker/actornet`, `cmd/ateworker-microvm/net.go`. |
| Storage mover | object-store plugin (GCS or S3) | Uploads snapshots, so any worker can resume any actor. |

Two ways to get a Dagger-specific sandbox:

| Path | What you write | Pros | Cons |
|---|---|---|---|
| **A. Fork Substrate** | Allow `SYS_ADMIN`/`NET_ADMIN` (or a `privileged` flag) for microVM templates, a custom guest kernel `SandboxConfig`, a pre-suspend signal, an engine-aware readiness probe. | You keep scheduling, snapshots, identity, egress, multi-node. Smallest code. | Upstream says it may not merge changes outside its core goals. You carry a fork against a young, fast-moving 1.0. Runs on Kubernetes with Postgres and an object store. |
| **B. Build a small VM supervisor** | A Go service that starts Cloud Hypervisor with a Kata kernel, boots a guest whose init starts the Dagger engine (no `kata-agent` needed), exposes the engine's socket over vsock, and snapshots the state directory on suspend. | Fits one purpose. No Kubernetes dependency in the MVP, matches "SQLite, local Dagger" in milestone 1. You own every privilege decision. | You rebuild image-to-rootfs, networking, restore and snapshot storage. Egress control and identity are yours too. Expect weeks, not days. |

Recommendation: **spike path B's core first, decide A or B after.** Both start with the same experiment.

## 6. Spike (2 days, answers the open questions)

1. Boot a stock Kata guest on Cloud Hypervisor with `/dev/kvm`. Share the engine image's rootfs through `virtiofsd`.
2. Start `dagger-engine` as the guest's workload with all capabilities. Check: it starts, overlay mounts work, CNI bridge comes up, a `withExec` runs, a nested Dagger call works.
3. Point a client at it through the `tcp://` driver over a vsock-to-TCP bridge. Run one Loom-shaped call.
4. Send SIGTERM, wait for exit, take a Cloud Hypervisor snapshot (or copy `/var/lib/dagger`), start a new VM from it, and check the cache is reused.
5. Time boot, first call, and restore-then-call.

If step 2 fails on kernel features, swap the guest kernel for one with those options. If it fails on anything else, the whole idea needs a rethink.

## 7. What was not verified

- **Nothing ran.** All of the above comes from reading code and docs. In particular, no one has tried the Dagger engine in a Kata guest.
- **The Kata guest kernel config** was not inspected (the asset is fetched at install time).
- **gVisor class** was only looked at for its limits. Whether a privileged crun engine runs inside `runsc` is untested. The microVM class is the likelier fit.
- **Dagger's engine-side isolation between sessions** (cache sharing, secret gating) was read in design documents, not audited in code.
- **Crun with libkrun** (a microVM per container, behind the same OCI CLI) is an idea from outside this research and was not checked against Dagger's netns and cgroup use. The code reading above suggests it breaks them.
- **Substrate's roadmap.** Issues for custom sandbox classes or privileged actors may exist upstream. Not searched.

## Answers to the two questions

- **"Can I orchestrate Dagger's containers?"** Not individually. The engine owns the container lifecycle through crun and in-process specs. You can orchestrate whole engines through client drivers, and you can replace the runtime binary at the cost of breaking namespace-dependent features.
- **"Can each Loom run be in its own Substrate sandbox?"** Not as released, because of the capability allowlist. With a fork that lifts it, and a suitable guest kernel, probably yes, using the microVM class and `VOLUMES`/`ROOTFS` snapshots with a graceful engine stop before suspend. Otherwise build a Dagger-specific supervisor from the same parts: Cloud Hypervisor, a Kata kernel, `virtiofsd`, and snapshot restore.
