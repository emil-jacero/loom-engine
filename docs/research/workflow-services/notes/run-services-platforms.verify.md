# Fact check: run-services-platforms.md

Checked 2026-11-26 against the cited primary docs, plus the linked pages they point to. The question is this: can a durable workflow, whose waits hold no process, run services and present them to a platform, and how?

Overall: the URL and auth facts are mostly right. The note's central state claim is wrong. Several platforms document memory and process survival across pause or suspend: E2B, Modal (alpha), Daytona VM sandboxes and Fly. The note says no source confirms this. Its "24 hours per run" ceiling and its "only Coder caps sharing" conclusion are overstated.

## Claims

### 1. E2B pause: memory and running processes are not confirmed (Q2, Q3 takeaway, Q3 gaps)
- Verdict: **wrong**.
- Correct fact: the E2B persistence page says a pause saves "the sandbox's filesystem and the sandbox's memory", so running processes are kept. Resume restores the state at the moment of the pause. A filesystem-only mode (`mode: 'filesystem'`) drops memory, and the sandbox reboots on resume. Pause takes about 4 seconds per GiB of RAM. Resume takes about 1 second. "A paused sandbox is kept indefinitely", with no TTL. While the sandbox is paused, "the service won't be accessible from the outside and all the clients will be disconnected". Clients must reconnect after resume.
- Source: https://docs.e2b.dev/sandbox/persistence

### 2. Sandbox products top out at 24 hours per run (Q2 takeaway, overall inference 2)
- Verdict: **overstated**.
- Correct fact: E2B allows 24 hours of continuous run on Pro and 1 hour on Hobby (confirmed). The persistence page also says that a pause and resume resets this continuous-runtime limit. So with pause, the cap applies to awake time, not to the life of the sandbox. Modal's cap (5 minutes by default, `timeout` up to 24 hours) is confirmed. Codespaces has a lower hard cap: "a codespace has a maximum lifetime of 12 hours" (see Missing).
- Sources: https://docs.e2b.dev/sandbox/lifecycle, https://docs.e2b.dev/sandbox/persistence, https://modal.com/docs/guide/sandbox

### 3. Modal: only filesystem snapshots are documented, and memory is not said to be kept (Q2, Q3)
- Verdict: **overstated** (incomplete). The Sandbox guide does mention only filesystem snapshots. The snapshot guide documents three kinds.
- Correct fact: Modal has Filesystem, Directory and Memory snapshots. After a restore from a memory snapshot, "All running processes will still be running". Background processes started by `exec` are not restored properly. Memory snapshots are alpha and experimental, and they "expire 7 days after creation and cannot currently be extended". Filesystem and directory snapshots have a 30-day default TTL. A snapshot terminates the sandbox. No snapshot can be taken while an `exec` runs. Open TCP connections close. A restore must use the same instance type, and memory-snapshot sandboxes cannot use GPUs.
- Source: https://modal.com/docs/guide/sandbox-snapshots

### 4. Modal tunnels have no auth; access control is the random URL (Q1, Q5, inference)
- Verdict: **overstated**. This is true of the `modal.forward` tunnel guide, but not of Modal sandboxes in general.
- Correct fact: the tunnels guide says tunnel URLs "are also public on the Internet, so anyone can access your application if they are given the URL" (confirmed). The Sandbox API also has `encrypted_ports`, `h2_ports` and `unencrypted_ports`, and `create_connect_token(user_metadata, port)`, which returns "URL and token credentials for connecting to the sandbox over HTTP". The proxy adds the metadata to the forwarded request headers. An `inbound_cidr_allowlist` covers encrypted tunnels and connect tokens. So Modal does offer a token-gated route, and it can carry per-caller metadata to the service.
- Sources: https://modal.com/docs/guide/tunnels, https://modal.com/docs/reference/modal.Sandbox

### 5. Modal `idle_timeout`: no default is stated; tunnel TCP counts as activity (Q2)
- Verdict: activity rule **confirmed**. "No default stated" is **outdated**.
- Correct fact: activity is a running `exec`, a stdin write, or an open TCP connection through a tunnel. The API reference gives the default as `None`, so a sandbox has no idle termination unless one is set.
- Sources: https://modal.com/docs/guide/sandbox, https://modal.com/docs/reference/modal.Sandbox

### 6. Daytona standard token: sandbox-wide, cannot be revoked, covers 22222, 2280 and 33333 (Q1, Q5)
- Verdict: **confirmed**.
- Correct fact: as stated. The token covers any port of the sandbox, including the web terminal (22222), the toolbox API (2280) and the recording dashboard (33333). "Once issued, assume it stays valid for as long as the sandbox runs." It is sent in `x-daytona-preview-token`.
- Source: https://www.daytona.io/docs/en/preview/

### 7. Daytona signed URLs: bound to one port, expire, can be revoked; 60 s default, 1 s to 86,400 s (Q1)
- Verdict: **confirmed**. The token is in the URL, so no header is needed. Signed tokens persist across restarts until they expire or are revoked.
- Source: https://www.daytona.io/docs/en/preview/

### 8. Daytona: stop rotates the standard token, pause keeps it (Q2, Q3)
- Verdict: **confirmed**, with a missing scope note.
- Correct fact: pause exists only for VM sandboxes. Container sandboxes cannot pause. Stopping a container keeps the filesystem and clears memory. A paused VM keeps filesystem and memory state, "offloaded to nearby storage". So "pause keeps the token" applies only to VM sandboxes.
- Sources: https://www.daytona.io/docs/en/preview/, https://www.daytona.io/docs/en/sandboxes.md

### 9. Codespaces: private by default, `GITHUB_TOKEN` in `X-Github-Token`, new token on each stop and restart (Q1, Q3)
- Verdict: **confirmed**. Localhost addresses and public ports need no token. Org owners can restrict visibility by policy.
- Source: https://docs.github.com/en/codespaces/developing-in-a-codespace/forwarding-ports-in-your-codespace

### 10. Coder: four routes; sharing levels owner (default), organization, authenticated, public; template cap only on licensed deployments; `coder_app` `share` is not capped (Q1, Q5)
- Verdict: **confirmed**.
- Nuance: the note says dashboard forwarding "requires" a wildcard access URL. The page does say Coder "must be configured with a wildcard access URL". The fetched summary also said that without one, Coder falls back to a public URL. I could not settle this from the text I got, so treat the hard requirement as unsettled.
- Source: https://coder.com/docs/user-guides/workspace-access/port-forwarding

### 11. Only Coder documents a sharing model with a cap the platform enforces (overall inference 3)
- Verdict: **overstated**.
- Correct fact: Codespaces org owners can limit port visibility by policy (the note's own Q1 says so). E2B now has a project-level default for public traffic (claim 12). Coder is the only one with a per-template maximum, and only on licensed deployments.
- Sources: https://docs.github.com/en/codespaces/developing-in-a-codespace/forwarding-ports-in-your-codespace, https://docs.e2b.dev/network/restrict-public-access

### 12. E2B public URL: not fetched; `allowPublicTraffic` is set at create only (Q1 gaps)
- Verdict: create-only **confirmed**. The gap is now filled.
- Correct fact: the URL is `https://<port>-<sandboxId>.e2b.app`, from `sandbox.getHost(port)` or `get_host(port)`. By default, "a sandbox's public URLs are reachable by anyone who knows them", and the docs say to treat the URL as a credential. With `allowPublicTraffic: false`, every request needs header `e2b-traffic-access-token` with `sandbox.trafficAccessToken`. Projects created since 2026-10-30 default to private traffic. Older projects stay public unless the setting is saved. The page does not give the token's scope, lifetime or revocation. The URL works while the sandbox runs "or when it auto-resumes on request". So a request can wake a paused sandbox.
- Sources: https://docs.e2b.dev/network/public-url, https://docs.e2b.dev/network/restrict-public-access, https://docs.e2b.dev/sandbox/internet-access

### 13. Knative v1.24 scale-to-zero defaults (Q2)
- Verdict: **confirmed**. `enable-scale-to-zero` is `true`, needs the KPA and is global only. `scale-to-zero-grace-period` is `30s`, an upper bound for the scale-from-zero machinery, not a retention time. `scale-to-zero-pod-retention-period` is `0s`.
- Source: https://knative.dev/docs/serving/autoscaling/scale-to-zero/

## Missing

- **Fly Machines suspend** (listed as not verified). The redirect target works: https://docs.fly.io/reference/suspend-resume. Suspend takes a Firecracker snapshot of memory, CPU state and open file handles. The machine "picks up exactly where it left off". Resume takes a few hundred milliseconds, against about 2 seconds or more for a cold start. Suspend is limited to machines of 2 GB or less, with no swap and no schedule. Snapshots are not guaranteed: deploys, host migrations and maintenance can force a cold start. A suspended machine is billed like a stopped one (storage only), but it still reserves regional capacity. Fly Proxy can suspend idle machines (`auto_stop_machines = "suspend"`) and resume them on the next request (`auto_start_machines = true`). After resume, outside connections may be dead (`ECONNRESET`), and the clock can lag until NTP syncs.
- **Codespaces lifetime.** The idle timeout defaults to 30 minutes and can be set from 5 to 240 minutes. "Regardless of your idle timeout setting, a codespace has a maximum lifetime of 12 hours." Orgs can set a maximum idle timeout. Source: https://docs.github.com/en/codespaces/setting-your-user-preferences/setting-your-timeout-period-for-github-codespaces
- **Daytona lifecycle defaults.** Auto-stop defaults to 15 minutes. It "triggers even if there are internal processes running": a background server such as `npm run dev` does not count as activity. Preview traffic, SSH, toolbox API calls and state changes do reset the auto-stop timer. VM sandboxes default to auto-pause after 60 minutes, and preview traffic does not reset the auto-pause timer. Stopped container sandboxes auto-archive after 7 days by default (30 days at most). An optional wall-clock TTL (`ttl_minutes`) destroys the sandbox in any state. Source: https://www.daytona.io/docs/en/sandboxes.md
- **Request-driven wake.** E2B (auto-resume on request) and Fly (proxy auto-start from suspend) can wake a paused service when a request hits its URL. This pattern fits a workflow whose waits hold no process: the service sleeps during the gate and wakes when the reviewer opens the link. The note does not name it.
- **Clients drop on pause.** E2B, Modal and Fly all document that open connections break across pause, snapshot or suspend. A service shown to a platform must allow its clients to reconnect.
- **Snapshot expiry.** Modal memory snapshots expire after 7 days and cannot be extended. A gate that waits longer must fall back to a filesystem snapshot and a cold rebuild.
