# T1: what `research` found

Run `r-b07c7a`, module digest `3b8c06f26fdc`, 2026-11-22. The digest covers `modules/research`, not `modules/tools`.

- **Outcome:** `done`, in 289 seconds.
- **Output:** 127 findings, 45 gaps, 0 dropped findings, from 6 angles.
- **Tool calls:** 53 searches and 146 fetches. 175 sources are stored.
- **Tokens, `claude-opus-5-5`:** 84,168 output, 5,872,689 cache read, 830,594 cache write, 192 other input.
- **Tokens, `claude-haiku-5-5`:** 53 calls, 69,996 output.
- **Cost at list prices:** $7.01 for the researchers, $0.05 for the summaries, $0.27 for Brave.

## Angle 1

What does each of these four sandboxing options actually isolate when running untrusted, LLM-generated code on Linux: gVisor (runsc, with its Systrap and KVM platforms), Firecracker microVMs (with the jailer), Kata Containers (with QEMU, Cloud Hypervisor or Firecracker as the VMM), and plain rootless containers (rootless Podman or rootless Docker, using user namespaces plus seccomp)? For each, describe the boundary between the guest code and the host kernel and the remaining host attack surface, such as syscalls reaching the host kernel or the size of the device-emulation/VMM code. Also give the record of escapes and serious CVEs in the last few years, with CVE IDs and dates. Use official security documentation, CVE databases and independent security research, and report vendor or project claims separately from them.

- gVisor's own security model (gvisor.dev) describes two layers. The Sentry intercepts the application's system calls and implements the System API itself. The Sentry's own access to the host kernel is then cut down to a small, restricted set. This is the project's claim about its own product.
  - <https://gvisor.dev/docs/architecture_guide/security/>
  - "First, the application’s direct interactions with the host System API are intercepted by the Sentry, which implements the System API instead. Second, the System API accessible to the Sentry itself is minimized to a safer, restricted set."
- The gVisor project says the Sentry is a memory-safe Go reimplementation of Linux that never passes a syscall through to the host. On this account, an escape needs exploits against both the Sentry and the host kernel at once. This is the project's own claim.
  - <https://gvisor.dev/docs/architecture_guide/intro/>
  - "In order to break out of a gVisor sandbox, an attacker would need to simultaneously exploit the gVisor Sentry kernel and the host Linux kernel, which do not share any code."
- gVisor's vulnerability policy treats the sandbox as two layers: the Sentry, then seccomp, pivot_root and namespaces. A Sentry exploit alone does not count as an escape. The same policy says that if an operator sets runsc to --network=host and a Linux network-stack exploit then reaches host root, gVisor will not issue a CVE, because the flag deliberately exposes more of the host kernel.
  - <https://gvisor.dev/security/>
  - "As such, escaping the sandbox usually requires chaining multiple exploits in order to simultaneously breach through these layers. A gVisor Sentry exploit is a notable bug, but by itself insufficient to escape out to the host by design."
- gVisor's self-published Security Record lists CVE-2026-95702 (Q4 2026, score 8.5, status 'Patched'). It is a use-after-free in the gVisor VFS layer that gives code execution inside the Sentry, and it affects gVisor before release 20260831.0. The same record says the compromised Sentry is still confined by host seccomp filters and namespaces. In the same record, most listed host-kernel CVEs from 2016 to 2026 are marked 'Defended'. The project compiled this list itself, and says it is curated, not comprehensive.
  - <https://gvisor.dev/security-track-record/>
  - "A use-after-free in the gVisor VFS layer allows a local attacker to double-free the backing MemoryFile of an in-sandbox overlay filesystem and execute code in the Sentry."
- A gVisor blog post (Fabricio Voznika, 18 Sep 2020) describes the default networking. The Sentry runs its own network stack (Netstack), so loopback and parsing stay inside the sandbox and the host network is only a transport. It also admits that the Netstack endpoint, an AF_PACKET socket, gives a compromised Sentry more host surface than the project would like. This bears on jobs that need registry access.
  - <https://gvisor.dev/blog/2020/09/18/containing-a-real-vulnerability/>
  - "The Netstack endpoint in particular is a concern because it gives direct access to the network. It’s an AF_PACKET socket that allows arbitrary L2 packets to be written to the network."
- gVisor's documentation describes plain containers (seccomp-bpf, namespaces, AppArmor, Landlock) this way: the single host kernel still enforces everything, so the workload is one syscall away from host compromise. This is a competing project describing the container model, not an independent measurement.
  - <https://gvisor.dev/docs/architecture_guide/intro/>
  - "This means the workload is only one system call away from host compromise. The Linux kernel security primitives help in reducing the surface, but any attack within that surface (or that undoes the Linux kernel security mechanism itself) can still be executed."
- Docker's own documentation says its default seccomp profile blocks only about 44 of 300+ syscalls and is 'moderately protective'. That profile is used in rootless mode too. The current docs add that io_uring is blocked because of container-breakout bugs, and that AF_ALG sockets are blocked because of CVE-2026-31431.
  - <https://docs.docker.com/engine/security/seccomp/>
  - "provides a sane default for running containers with seccomp and disables around 44 system calls out of 300+. It is moderately protective while providing wide application compatibility."
- Ubuntu's security spec SE045 (Alex Murray, August 2023) says unprivileged user namespaces, which rootless Podman and rootless Docker rely on, open kernel interfaces that normally need root. It calls them a common step in privilege-escalation chains and gives examples: CVE-2022-0185, CVE-2022-1015, CVE-2022-25636 and CVE-2020-14386. This is a distribution vendor's assessment.
  - <https://discourse.ubuntu.com/t/spec-unprivileged-user-namespace-restrictions-via-apparmor-in-ubuntu-23-10/37626>
  - "Unprivileged user namespaces are now often used as a step in several privilege escalation exploit chains as they provide access to various kernel subsystems to nominally unprivileged users within a user namespace where that user can act as root."
- runc advisory GHSA-cgrx-mc8f-2prm (CVE-2025-52881, published 5 Nov 2025) was issued together with CVE-2025-31133 and CVE-2025-52565. They allow container escape through redirected procfs writes, for example to /proc/sys/kernel/core_pattern. Affected versions are runc ≤1.2.7, ≤1.3.2 and ≤1.4.0-rc.2. The runc maintainers say rootless containers fully mitigate the privilege escalation in this particular bug.
  - <https://github.com/opencontainers/runc/security/advisories/GHSA-cgrx-mc8f-2prm>
  - "For this particular bug, the privilege escalation caused by the inadvertent write issue is entirely mitigated with rootless containers because the unprivileged user that the runc process is executing as cannot write to the aforementioned procfs files (even intentionally)."
- Docker's rootless-mode documentation says the daemon and its containers run as a non-root user inside a user namespace. The aim is to limit the damage from bugs in the daemon and runtime. The guest code still shares the host kernel.
  - <https://docs.docker.com/engine/security/rootless/>
  - "Rootless mode lets you run the Docker daemon and containers as a non-root user to mitigate potential vulnerabilities in the daemon and the container runtime."
- Firecracker's design document describes the boundary. KVM is the first layer. Firecracker emulates a small device set: virtio-net, virtio-block, vsock, a serial console and part of a keyboard controller. Seccomp filters are on by default, and the jailer adds cgroups, chroot, namespaces and dropped privileges. The project says production deployments should start Firecracker only through the jailer.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/design.md>
  - "The jailer sets up system resources that require elevated permissions (e.g., cgroup, chroot), drops privileges, and then exec()s into the Firecracker binary, which then runs as an unprivileged process."
- CVE-2026-5747, published 7 Apr 2026 by AWS as the CNA: an out-of-bounds write in Firecracker's virtio-pci transport. It affects 1.13.0 through 1.14.3 and 1.15.0, and is fixed in 1.14.4 and 1.15.1. Scores are CVSS 4.0 8.7 and CVSS 3.1 7.5. Guest root can crash the VMM, and host code execution is possible with extra preconditions. The CVE record credits Anthropic as the finder.
  - <https://app.opencve.io/cve/CVE-2026-5747>
  - "might allow a local guest user with root privileges to crash the Firecracker VMM process or potentially execute arbitrary code on the host via modification of virtio queue configuration registers after device activation."
- Firecracker advisory GHSA-48ww-rqpp-2mgm (CVE-2026-122192, High, published 4 Nov 2026) is a second VMM bug. Guest root can read or write Firecracker process memory. It only applies to VMs restored from a snapshot with the File memory backend and a balloon or virtio-mem device. Affected versions are 0.23.0 through 1.16.1; fixes are in 1.16.2 and 1.17.0. Coinspect reported it.
  - <https://github.com/firecracker-microvm/firecracker/security/advisories/GHSA-48ww-rqpp-2mgm>
  - "An issue in Firecracker v0.23.0 through v1.16.1 can, under certain host memory conditions, let a root user in a guest read or modify memory of the Firecracker process after a failed guest memory discard."
- AWS bulletin 2026-137-AWS (15 Oct 2026) covers CVE-2026-99999 ('PwnEscape'), a bug in the host Linux kernel's virtio-net/TAP path, not in the VMM. It affects KVM hosts on unpatched kernels 4.4 through 6.18, including self-managed Firecracker. There is no workaround; the host kernel must be patched. iTnews reports the kernel CVE team scored it 9.3, while Red Hat, Amazon and SUSE scored it 8.8.
  - <https://aws.amazon.com/security/security-bulletins/2026-137-aws/>
  - "This issue could allow an actor with privileged access inside a guest virtual machine to send specially crafted network packets that corrupt host kernel memory that could result in disclosure of host memory or a denial of service."
- Independent researchers at pwn.ai (Paulos Yibelo) chained CVE-2026-99999 into host-root code execution from inside a Firecracker v1.16.1 guest. They ran Firecracker directly as root without the jailer, which is not the production configuration. They say a jailed deployment would need its own assessment.
  - <https://pwn.ai/blog/firecracker-escape>
  - "We launched Firecracker directly as root under systemd-run and pinned it with taskset. Consequently, the controlled call executed as root on the host."
- A third-party blog (bex.co, 24 Sep 2026) reports CVE-2026-1386, a symlink-following bug in the Firecracker jailer. It affects ≤1.13.1 and 1.14.0, is fixed in 1.13.2 and 1.14.1, and is rated CVSS 6.0. The attacker must already be a local host user with write access to the jailer directories. The post also says the CVE-2026-5747 virtio-pci transport is opt-in via --enable-pci, and that the default MMIO transport is not affected. This is secondary reporting; the primary AWS bulletin for CVE-2026-1386 could not be fetched.
  - <https://bex.co/blog/2026/09/24/firecracker-escape-cves-microvm-isolation>
  - "CVE-2026-1386 (arbitrary host-file overwrite via symlink in the jailer's init copy, CVSS 6.0 Medium) are Firecracker's first escape-class CVEs in its own code rather than the KVM layer beneath it."
- Kata advisory GHSA-2gv2-cffp-j227 (CVE-2026-47243, Critical, published 21 May 2026) is a guest-root to host-root escape. In runtime-rs ≤3.30.0 (fixed in 3.31.0), the host virtiofsd ran as root with '--sandbox none --seccomp none'. A crafted FUSE_SYMLINK could then plant symlinks in host /etc/cron.d. The reporter verified it with QEMU and with Cloud Hypervisor.
  - <https://github.com/kata-containers/kata-containers/security/advisories/GHSA-2gv2-cffp-j227>
  - "If an attacker has root-equivalent execution inside the Kata guest VM, they can send raw FUSE requests directly to the host virtiofsd."
- GitHub advisory GHSA-rr59-xxvx-96qr (CVE-2026-44210, published 20 May 2026, rated Moderate by GitHub). Kata's default configuration let anyone who creates a pod inject virtiofsd arguments such as '-o source=/'. That served the whole host root filesystem into the VM, giving host file read and write. The reporter tested it on Kata 3.28.0.
  - <https://github.com/advisories/GHSA-rr59-xxvx-96qr>
  - "Kata Containers ships with a default configuration that allows pod creators to inject arbitrary command-line arguments into the virtiofsd process through the io.katacontainers.config.hypervisor.virtio_fs_extra_args pod annotation."
- Kata advisory GHSA-wwj6-vghv-5p64 (CVE-2026-24834, Critical, published 19 Feb 2026, affects ≤3.26.0, fixed in 3.27.0). With Cloud Hypervisor, a container user holding CAP_MKNOD could write to the guest's virtio-pmem root image and run code as root in the guest VM. The reporter judged that the host was not reached.
  - <https://github.com/kata-containers/kata-containers/security/advisories/GHSA-wwj6-vghv-5p64>
  - "Container to Guest micro VM Escape (no escape to Host, no persistence of the overwritten image)"
- QEMU's security documentation names emulated devices as the attack surface QEMU presents to the guest. If a device bug is exploited, the guest runs inside the QEMU process and can make host syscalls. This matters for Kata with QEMU. Kata's own hypervisor table lists QEMU as written in C, and Cloud Hypervisor, Firecracker, Dragonball and StratoVirt as written in Rust.
  - <https://www.qemu.org/docs/master/system/security.html>
  - "QEMU presents an attack surface to the guest in the form of emulated devices. The guest must not be able to gain control of QEMU. Bugs in emulated devices could allow malicious guests to gain code execution in QEMU."

**Gaps**

- No independent measurement was found of how many host syscalls each boundary allows: the gVisor Sentry's seccomp allowlist, Firecracker's per-thread filters, or QEMU and Cloud Hypervisor under Kata. A '~50 syscalls' figure for gVisor and '~24 syscalls' for Firecracker appear only in commentary and search snippets, not in primary documents.
- Lines of code for the VMMs (Firecracker about 50K lines of Rust vs QEMU about 1.4M lines of C, attributed to the NSDI 2020 paper) were seen only in the secondary bex.co post. The paper is a PDF and was not read.
- The security difference between gVisor's Systrap and KVM platforms is only stated qualitatively by the project ('different from a security perspective'). No independent analysis or CVE that separates them was found.
- No independently confirmed full host escape from a default gVisor configuration (both layers broken) was found. Everything on gVisor's record is self-reported. The one audit found (xoreaxeaxeax/schrodingers-toctou, of gVisor's systrap C trampoline at release 20260525.0) lists an AI model as its auditor and covers only the C code, so it was not used.
- Whether CVE-2026-99999 (the host virtio-net/TAP bug) reaches Kata Containers is not stated in any source read. AWS names only KVM with virtio-net. Kata uses KVM and virtio-net, so it is probably affected, but that is an inference.
- Whether CVE-2026-99999 reaches gVisor by default (Netstack over AF_PACKET, with no virtio-net/TAP) is not addressed. gVisor's Security Record does not list it.
- The primary AWS bulletin for Firecracker jailer CVE-2026-1386 (2026-003-AWS) returned 404. Its details come only from bex.co.
- Rootless Podman documentation and Podman-specific CVEs were not read. The rootless-container findings rest on the Docker docs, the runc advisories and Ubuntu's user-namespace spec.
- Severity ratings disagree. CVE-2026-44210 is 'Moderate' in the GitHub Advisory Database, but its CVSS 4.0 vector has high subsequent-system impacts and a network attack vector. CVE-2026-99999 is 9.3 from the kernel CVE team vs 8.8 from Red Hat, Amazon and SUSE (as reported by iTnews).

## Angle 2

What are the measured startup times (cold start to first process running) and per-sandbox memory overhead of gVisor (runsc), Firecracker microVMs, Kata Containers and rootless Podman/Docker containers? Also give their runtime penalties on workloads that matter for agent jobs: syscall-heavy and file-I/O-heavy work such as package installs (pip/npm), and network throughput. Give numbers with the hardware, version and date of each measurement, and say who published them. Keep independent benchmarks and academic papers (for example, studies comparing these runtimes) separate from project or vendor figures such as Firecracker's '<125 ms boot, <5 MiB overhead' claim. Use the most recent versions available as of late 2026.

- Firecracker's own SPECIFICATION.md (project figure, enforced by CI integration tests on AWS m5d.metal and m6g.metal) promises at most 125 ms from the InstanceStart API call to guest /sbin/init. This holds for a 1 vCPU / 128 MiB microVM with the serial console off and a minimal kernel and rootfs.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/SPECIFICATION.md>
  - "It takes <= 125 ms to go from receiving the Firecracker InstanceStart API call to the start of the Linux guest user-space /sbin/init process. The boot time is measured using a VM with the serial console disabled and a minimal kernel and root file system."
- Firecracker's specification (project figure) says the VMM threads add at most 5 MiB of memory for a 1 CPU / 128 MiB microVM. This excludes guest RAM, and the overhead can grow with the workload, for example with many vsock connections.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/SPECIFICATION.md>
  - "Firecracker's virtual machine manager threads have a memory overhead <= 5 MiB. The memory overhead is dependent on the workload (e.g. a workload with multiple [vsock](https://github.com/firecracker-microvm/firecracker/blob/main/docs/vsock.md) connections might generate a memory overhead > 5MiB)"
- Firecracker's project network doc (project figure, iperf3 between host and guest on an EC2 M5d.metal host, guest kernel 4.14) reports up to 25 Gbps ingress/egress at a 1460-byte segment size, and about 0.06 ms of added latency from the virtualization layer.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/network-performance.md>
  - "The virtualization layer, Firecracker emulation thread plus host kernel stack, is responsible for adding on average 0.06ms of network latency."
- A summary of the Firecracker NSDI 2020 paper (Agache et al., AWS) by The Morning Paper (secondary source; the paper PDF was not read) reports a boot time of about 100 ms (150 ms with API processing). It gives about 3 MB memory overhead per microVM against 13 MB for Cloud Hypervisor and 131 MB for QEMU, and a block-I/O ceiling of about 13,000 IOPS.
  - <https://blog.acolyer.org/2020/03/02/firecracker/>
  - "Firecracker MicroVMs boot in around 100ms, 150ms if you also include the API call processing time. The memory overhead is very low, at around 3MB per MicroVM (compared to 13MB for Cloud Hypervisor, and 131MB for QEMU)."
- An independent end-to-end measurement by NumaVM (a Firecracker-based vendor measuring its own pipeline; March 10, 2026; Firecracker v1.14.2, AWS Graviton, NVMe/XFS, Alpine guest with 256 MiB and 2 vCPU) found a cold boot to SSH-ready takes 1,133 ms. InstanceStart itself was only 38 ms; snapshot restore took 176 ms.
  - <https://numavm.com/blog/2026-03-10-1-second-boot/>
  - "The headline number — 1.1 seconds for a cold boot — breaks down to 263ms of host setup, 38ms of Firecracker doing its job, and 560ms of Linux booting. Snapshot restore sidesteps the guest boot entirely: 176ms total"
- An independent blogger benchmark (antonau.tech, Nov 6, 2026; Firecracker v1.17.0, bare-metal Intel i7-6700K, 1 vCPU / 512 MiB Ubuntu 24.04 guest, no jailer) measured the time until a guest agent answers over vsock. Cold boot was 642 ms p50 and snapshot restore 24.5 ms p50.
  - <https://antonau.tech/posts/2026/11/agents-microvm-firecracker/>
  - "Cold boot | 642 ms | 686 ms | 24.4 ms | 1,064 ms | 1,131 ms | 16.1 ms
Restore | 24.5 ms | 55.1 ms | 13.8 ms | 247 ms | 266 ms | 12.7 ms"
- In the same antonau.tech Nov 2026 benchmark (independent), one cold-booted Firecracker VM with a 512 MiB guest held about 54 MiB of host memory (RSS/PSS). Only copy-on-write forks of a shared snapshot fell to about 2.4–2.9 MiB each, and a fork that wrote 64 MiB held about 70 MiB of private memory.
  - <https://antonau.tech/posts/2026/11/agents-microvm-firecracker/>
  - "One cold-booted VM | bare metal | 54.0 MiB | 54.0 MiB | 54.0 MiB | —"
- ComputingForGeeks' independent benchmark (updated Nov 10, 2026; runsc release-20261026.0, Kata 4.3.1 with QEMU and runtime-rs, runc 1.5.2; Ubuntu 26.04; i7-6700 Proxmox VM with Kata running nested). Median cold start for `nerdctl run --rm alpine true` was 0.61 s for both runc and gVisor and 4.60 s for Kata. Idle host memory per sandbox was 5.3 MiB (runc), 30.9 MiB (gVisor) and 179.9 MiB (Kata).
  - <https://computingforgeeks.com/gvisor-vs-kata-containers-vs-runc/>
  - "Container cold start, nerdctl run --rm | 0.61 s | 0.61 s | 4.60 s | 29.1 s to SSH
Pod create to Ready (p95) | 0.84 s (0.86) | 0.95 s (3.87) | 4.76 s (4.89) | n/a
Host memory per idle sandbox | 5.3 MiB | 30.9 MiB | 179.9 MiB | 717.5 MiB"
- In the same ComputingForGeeks Nov 2026 test (independent), gVisor ran a one-byte-per-call dd syscall loop 5x slower than runc (12.06 s vs 2.31 s). Kata was faster (0.68 s) only because its guest kernel had Spectre/retbleed mitigations disabled. On nginx/wrk, gVisor served 4,700 req/s and Kata 1,966 req/s, against 41,762 for runc.
  - <https://computingforgeeks.com/gvisor-vs-kata-containers-vs-runc/>
  - "Syscall loop, 1M-byte dd bs=1 | 2.31 s | 12.06 s | 0.68 s | 3.17 s"
- ComputingForGeeks (Nov 2026, independent) found that 1 GiB sequential write with fsync ran at about 246 MiB/s on both runc and gVisor, but the Kata virtiofs path halved it to 128.7 MiB/s. gVisor's high random-IOPS figure came from the Sentry's cache, not from the disk.
  - <https://computingforgeeks.com/gvisor-vs-kata-containers-vs-runc/>
  - "there gVisor and runc both land at 246 MiB/s, so the gVisor disk path is not the bottleneck for large writes. The Kata virtiofs path halved sequential write throughput."
- SandboxBench (independent GitHub benchmark, runsc on the systrap platform built from a gVisor go-branch commit, one 2-vCPU VM without KVM) measured agent-shaped workloads. `pip install` into a venv (pytest, flask, requests, numpy) took 9.75 s under gVisor vs 5.45 s under runc (+79%); git clone was +150% and building Lua was +155%.
  - <https://github.com/athish-shubhan/sandboxbench>
  - "pip install into a venv (pytest, flask, requests, numpy) | 5.45 s | 9.75 s | +79% [+71, +89] | +2% [-3, +9]"
- SandboxBench (independent) measured create + start + first exec at 70 ms for runc vs 232 ms for gVisor, and teardown at 116 ms vs 1.36 s. It found an idle runsc sandbox costs 13.3 MiB PSS, and a raw getpid costs 146 ns under runc vs 5.0 µs under runsc.
  - <https://github.com/athish-shubhan/sandboxbench>
  - "Lifecycle (40 repetitions): claim to first exec (create + start + first exec) 70 ms runc vs 232 ms runsc (3.3x, CI 3.1 to 3.5; A/A 1.01x); teardown 116 ms vs 1.36 s."
- A gVisor maintainer (EtiennePerot, gVisor GitHub issue #13182, May 2026, runsc release-20260504.0) said about 300 ms is a reasonable approximation of current gVisor startup. He said the often-quoted 50–100 ms figure is not something he knows gVisor ever hitting, and that Firecracker's 100–200 ms figures leave out bundle prep and in-VM agent setup.
  - <https://github.com/gvisor/gvisor/issues/13182>
  - "startup time on the order of 300ms seems like a reasonable approximation of the current state of gVisor startup performance at the moment. I am not sure how the author in the blog post quoted in the OP gets the 50-100ms figure from, I'm not aware of gVisor ever hitting that."
- A Kata Containers project member (issue #14469, Nov 20, 2026; project figure) gives a baseline end-to-end sandbox start for Kata 4.4.0 with Dragonball VM templates. With a cached image and 50 concurrent starts, P50 was 427.7 ms and P99 476.2 ms, excluding containerd CNI setup.
  - <https://github.com/kata-containers/kata-containers/issues/14469>
  - "Measured end to end with Kata 4.4.0 and Dragonball VM templates, using a cached OCI image and 50 concurrent starts. The baseline includes 300 requests, timed from sandbox creation request to RUNNING."
- gVisor's own performance guide (vendor) says CPU-bound code runs with no overhead, but network and file-system costs are partly implementation costs. The guide's charts come from GCE n1-standard-4 VMs using the slow ptrace platform, and the docs recommend Systrap in practice; the page text gives no numbers.
  - <https://gvisor.dev/docs/architecture_guide/performance/>
  - "Except where specified, all tests below are conducted with the ptrace platform. The ptrace platform works everywhere and does not require hardware virtualization or kernel modifications but suffers from the highest structural costs by far."
- gVisor project blog (vendor, June 27, 2023): directfs, now the default in runsc, cut absolute runtime of real-world file-system benchmarks by 12% and Ruby load time by 17%, measured on the systrap platform on bind mounts.
  - <https://gvisor.dev/blog/2023/06/27/directfs/>
  - "We see a 12% reduction in the absolute time to run these workloads and 17% reduction in Ruby load time!"
- Google Open Source Blog (vendor, April 21, 2023; gLinux desktop, KVM platform): the gVisor rootfs overlay, now default, cut an fsstress microbenchmark from 262.79 s to 3.18 s and halved sandboxing overhead for an abseil bazel build.
  - <https://opensource.googleblog.com/2023/04/gvisor-improves-performance-with-root-filesystem-overlay.html>
  - "Rootfs overlay reduced the time to run this fsstress program from 262.79 seconds to 3.18 seconds! However, note that such microbenchmarks are not representative of real-world applications"
- Docker's official rootless-mode docs rate the network throughput of all default rootless network drivers (slirp4netns, gvisor-tap-vsock, pasta) as 'Slow', because they use a user-mode TCP/IP stack. Only lxc-user-nic (needs a privileged helper) and bypass4netns are rated 'Fast'.
  - <https://docs.docker.com/engine/security/rootless/troubleshoot/>
  - "The TCP/IP stack in user mode is generally slower than the one in kernel mode, and the performance may vary depending on the network driver used."
- A user benchmark in a Podman GitHub discussion (May 2024; nginx in a Podman container, ab from a second physical machine) found pasta beats slirp4netns only up to concurrency 8. At concurrency 32, slirp4netns reached 28,931 req/s and rootful 37,610 req/s, against 15,166 req/s for pasta.
  - <https://github.com/podman-container-tools/podman/discussions/22559>
  - "As you can see, pasta performs better than slirp4netns only up to a certain parallelism (specifically up to 8). Then slirp4netns starts to perform significantly better. Rootfull network scales best, which is to be expected."
- A blog benchmark by Luca Berton (June 2026; Docker 27.5.1, Podman 5.3.1, AMD EPYC 9654, kernel 6.8; methodology thinly described, so weak evidence) reports rootless cold start p50 of 168 ms (Docker) and 171 ms (Podman) vs 142 ms rootful, and about 5–7 MB overhead per container. It gives iperf3 throughput of 18.4 Gbps for pasta and 2.1 Gbps for slirp4netns vs 28.2 Gbps rootful.
  - <https://lucaberton.com/blog/docker-rootless-vs-rootful-performance-benchmarks-2026/>
  - "Docker rootless adds ~18-25% cold start latency versus rootful (p95: 224ms vs 187ms, p99: 289ms vs 231ms), plus ~3 MB more memory overhead per container (7 MB vs 4 MB)"

**Gaps**

- No independent study measured all four runtimes (gVisor, Firecracker, Kata, rootless Podman/Docker) on the same hardware and versions. ComputingForGeeks (Nov 2026) left Firecracker out and ran Kata nested. SandboxBench covers only runc vs gVisor without KVM. The Firecracker numbers come from separate blogs on different hardware.
- Academic papers (VEE 2020 'Blending Containers and Virtual Machines' by Anjali et al.; NSDI 2020 Firecracker paper; HotCloud 2019 'True Cost of Containing'; Middleware 2021 van Rijn & Rellermeyer; Wang et al. Cluster Computing 2022 on runc/gVisor/Kata) exist only as PDFs and could not be read. Only the Middleware abstract was read: it says secure containers 'suffer from various overheads'. Their figures are also several major versions out of date.
- No measurement found of npm install time under any runtime, and none of pip install under Firecracker or Kata. The only pip figure is SandboxBench's runc-vs-gVisor result (+79%).
- No measured Firecracker or Kata figure for throughput to an external package registry. Firecracker's 25 Gbps is a project host-to-guest iperf figure. ComputingForGeeks' Kata nginx figure (1,966 req/s) was taken on a nested host, and the author blames Kata's tcfilter networking rather than nesting.
- Startup figures conflict depending on what is counted. Firecracker: under 125 ms to /sbin/init (spec), 38 ms InstanceStart vs 1,133 ms to SSH (NumaVM), 642 ms to agent ready (antonau). gVisor: 0.61 s via nerdctl, the same as runc (ComputingForGeeks); 232 ms create-to-exec (SandboxBench); about 300 ms full lifecycle per a maintainer. Kata: 4.6 s nested QEMU (ComputingForGeeks) vs 428 ms P50 with Dragonball templates (Kata project). These cannot be put on one baseline.
- gVisor idle memory differs between independent sources: 30.9 MiB per pod including shims (ComputingForGeeks) vs 13.3 MiB PSS without a containerd shim (SandboxBench). gVisor's own guide shows memory only in charts, with no text numbers.
- Rootless network figures conflict: pasta at 18.4 Gbps on Luca Berton's blog (~15 Gbps in a related article by the same author) vs Docker docs rating all defaults 'Slow', vs a Podman user finding pasta scales worse than slirp4netns above concurrency 8. No primary benchmark from the passt project was found; its page claims only '4 to 50 times IPv4 TCP throughput of existing, conceptually similar solutions'.
- No official Kata Containers benchmark page with boot time or memory per sandbox for the current 4.x releases was found. Nor was an independent Kata-with-Firecracker measurement for current versions.

## Angle 3

What does it take for one person to install, configure and maintain gVisor (runsc) and rootless containers (rootless Podman and rootless Docker) on a single Linux server for running untrusted code jobs that last minutes? Cover the current release versions and dates, installation steps, integration with Docker, Podman or containerd, kernel and distribution requirements, and cgroup v2 support for CPU, memory and time limits. Also cover known compatibility gaps, such as unsupported syscalls in gVisor, and the ongoing maintenance burden, such as upgrade cadence. Exclude networking configuration. Use official documentation and current release notes.

- gVisor's official install guide (gvisor.dev) says gVisor runs on x86_64 and ARM64 and needs Linux kernel 5.6 or later. The apt repository is the preferred install method.
  - <https://gvisor.dev/docs/user_guide/install/>
  - "Note: gVisor supports x86_64 and ARM64, and requires Linux 5.6+."
- According to the gVisor install guide, installing the runsc apt package configures Docker for runsc automatically if Docker is present.
  - <https://gvisor.dev/docs/user_guide/install/>
  - "If you have Docker installed, it will be automatically configured."
- The gVisor install guide says releases changed from two binaries to a multi-file layout (runsc plus a gvisor-bin/ sidecar directory) in 2026-07. The runsc install fallback that auto-downloads missing files was to be dropped at the end of September 2026, so older manual installs have to change how they install.
  - <https://gvisor.dev/docs/user_guide/install/>
  - "This auto-download functionality will be dropped at the end of September 2026. You are responsible for updating your install procedure before then."
- gVisor uses date-based versions and ships about once a week. The GitHub releases page lists 20261116.0 as Latest (published 17 Nov), with 20261109.0 (11 Nov) before it. The binaries also go to the apt repository. The 20261116.0 notes include 'Fix cgroup pids.max enforcement and parsing' and 'Confine the sandbox to a device cgroup'.
  - <https://github.com/google/gvisor/releases>
  - "Binaries are also available from the apt repository and the release bucket;"
- gVisor's Docker Quick Start says Docker is wired up by adding a runtime entry to /etc/docker/daemon.json, most easily with 'sudo runsc install', and then restarting Docker. Containers are then run with --runtime=runsc, and the guide's example passes --cpus=0.5.
  - <https://gvisor.dev/docs/user_guide/quick_start/docker/>
  - "First you will need to configure Docker to use runsc by adding a runtime entry to your Docker configuration (e.g. /etc/docker/daemon.json). The easiest way to this is via the runsc install command."
- gVisor's compatibility page says resource limits are not enforced inside the sandbox. CPU and memory limits only apply when the sandbox is placed in a host Linux cgroup, which is what Docker's --cpus and --memory do.
  - <https://gvisor.dev/docs/user_guide/compatibility/>
  - "While in-sandbox cgroups (CPU, memory) exist and can be used for resource accounting, resource limits are not enforced within the sandbox. It is possible to restrict a sandbox’s resources by placing gVisor in a Linux-native host cgroup"
- gVisor documentation says the runsc systemd cgroup driver (--systemd-cgroup) needs host systemd 244 or later and cgroup v2. By default runsc uses its own fs cgroup driver. Memory max, CPU quota and pids limits are mapped to systemd properties such as MemoryMax, CPUQuota and TasksMax.
  - <https://gvisor.dev/docs/user_guide/systemd/>
  - "Runsc requires the host systemd version to be at least 244 and for unified cgroups (aka cgroupv2) to be enabled."
- gVisor's auto-generated syscall table for Linux/amd64 says 292 of 352 syscalls are fully or partly implemented and 60 are unsupported. gVisor adds that most runtimes fall back to syscalls it does support.
  - <https://gvisor.dev/docs/user_guide/compatibility/linux/amd64/>
  - "Of 352 syscalls, 292 syscalls have a full or partial implementation. There are currently 60 unsupported syscalls."
- gVisor's compatibility page lists known gaps: io_uring is off by default, iptables is only partly supported, block-device filesystems cannot be mounted inside the sandbox, and KVM cannot be used from inside. It also says each release runs the regression tests of Python, Java, Node.js, PHP and Go.
  - <https://gvisor.dev/docs/user_guide/compatibility/>
  - "io_uring is disabled by default. When enabled, its implementation is limited to basic I/O operations. Similar for nftables rules support."
- gVisor's own Production guide says it does not cover running untrusted or user-provided code. It is written for running an existing trusted stack. Operators get no official hardening guide for this exact use case.
  - <https://gvisor.dev/docs/user_guide/production/>
  - "Safely running untrusted code, such as when running third-party/user-provided code, or for software forensics. Note: This guide is not appropriate for this use-case, and will instead focus on how to run an existing trusted stack with gVisor."
- gVisor documentation says the default platform is systrap and that KVM is faster but recommended only on bare metal. Inside a VM, systrap usually performs better, and nested virtualization is not recommended for production.
  - <https://gvisor.dev/docs/user_guide/platforms/>
  - "For best performance, use the KVM platform on bare-metal machines only. If you have to run gVisor within a virtual machine, the systrap platform will often yield better performance than KVM."
- gVisor's Rootless page describes three ways to run rootless. The built-in runsc --rootless flag does not support 'create' (mainly 'runsc do' only), has no save/restore and no Netstack, and ignores cgroup configuration errors. Docker or Podman in rootless mode can instead set up the user namespace with rootlesskit and newuidmap before calling runsc.
  - <https://gvisor.dev/docs/user_guide/rootless/>
  - "The create command is not supported. Using runsc create is the common case. The --rootless flag is mainly only suitable for runsc do."
- A gVisor GitHub issue (#15756, opened 13 Oct 2026, runsc release-20261005.0) reports, with outside confirmations, that a Kubernetes pod under runsc on a node with swap was not held to its 128Mi memory limit. It swapped instead of being OOM-killed, and swapping it off fixed it. The issue was still open in Nov 2026, and the report comes from users rather than vendor docs.
  - <https://github.com/google/gvisor/issues/15756>
  - "On a node with swap and the kubelet's default swap behaviour, NoSwap, a pod running under runsc is not held to its memory limit"
- Docker's official rootless docs say the host needs newuidmap/newgidmap (from the uidmap package) and at least 65,536 subordinate UIDs/GIDs per user. After that, the non-root user runs dockerd-rootless-setuptool.sh install, which ships with Docker 20.10+ DEB/RPM packages.
  - <https://docs.docker.com/engine/security/rootless/>
  - "/etc/subuid and /etc/subgid should contain at least 65,536 subordinate UIDs/GIDs for the user."
- Docker's rootless docs say --cpus, --memory and --pids-limit only work with cgroup v2 and systemd. By default systemd delegates only the memory and pids controllers to non-root users, so a CPU limit needs a root-written drop-in, /etc/systemd/system/user@.service.d/delegate.conf (Delegate=cpu cpuset io memory pids).
  - <https://docs.docker.com/engine/security/rootless/tips/>
  - "Limiting resources with cgroup-related docker run flags such as --cpus, --memory, --pids-limit is supported only when running with cgroup v2 and systemd."
- Docker's rootless troubleshooting docs say Ubuntu 24.04 and later restrict unprivileged user namespaces through AppArmor. Installing via the docker-ce-rootless-extras deb ships the needed rootlesskit profile, but the install script needs a manual AppArmor profile. Known limitations: overlay2 needs kernel 5.11+, and AppArmor and checkpoint are not supported.
  - <https://docs.docker.com/engine/security/rootless/troubleshoot/>
  - "Ubuntu 24.04 and later enables restricted unprivileged user namespaces by default, which prevents unprivileged processes in creating user namespaces unless an AppArmor profile is configured to allow programs to use unprivileged user namespaces."
- Docker's rootless tips say the rootless daemon runs as a per-user systemd user service. Starting it at boot needs 'loginctl enable-linger', and a system-wide unit is not supported.
  - <https://docs.docker.com/engine/security/rootless/tips/>
  - "Starting Rootless Docker as a systemd-wide service (/etc/systemd/system/docker.service) is not supported, even with the User= directive."
- Docker's release notes list Engine 29.10.0 dated 2026-11-16, after 29.9.0 (2026-10-08), 29.9.1 (10-14), 29.9.2 (10-20) and 29.9.3 (11-03). Several of these were security releases, so upgrades come every one to two weeks. 29.10.0 includes a potentially breaking registry change and rootless fixes.
  - <https://docs.docker.com/engine/release-notes/>
  - "If you explicitly configure insecure-registries in daemon.json or use --insecure-registry, Docker Engine no longer automatically treats loopback addresses (127.0.0.0/8 and ::1/128) as insecure registries."
- Podman v6.0.0 (released 24 Jun 2026, per its release page) removed support for cgroups v1, iptables, CNI and slirp4netns. A cgroup v2 host is now required.
  - <https://github.com/podman-container-tools/podman/releases/tag/v6.0.0>
  - "Support for running on cgroups v1 systems has been removed. Please update your system to use cgroups v2."
- The latest Podman releases are v6.2.0 and the v5.8.10 backport, both published 10 Nov (2026) with the same three CVE fixes. One fix closes a bypass of the default seccomp socket deny rule by a malicious container, so security patches matter for untrusted workloads.
  - <https://github.com/containers/podman/releases>
  - "default seccomp profile socket deny rule could be bypass by a malicious container."
- Podman's podman-run docs list a built-in --timeout option for capping job wall-clock time. Its CPU and memory limit flags are marked unsupported on cgroups v1 rootless systems.
  - <https://docs.podman.io/en/latest/markdown/podman-run.1.html>
  - "Maximum time a container is allowed to run before conmon sends it the kill signal. By default containers run until they exit or are stopped by podman stop."
- Podman's 'Shortcomings of Rootless Podman' page says native overlayfs for unprivileged users needs kernel 5.12+ (otherwise the slower fuse-overlayfs is used). Rootless Podman also needs /etc/subuid and /etc/subgid entries, does not work on NFS home directories, and cannot checkpoint.
  - <https://github.com/containers/podman/blob/main/rootless.md>
  - "Support for using native overlayfs as an unprivileged user is only available for Podman version >= 3.1 on a Linux kernel version >= 5.12, otherwise the slower fuse-overlayfs will be used."

**Gaps**

- No official gVisor doc found that walks through registering runsc with a rootless Docker daemon (~/.config/docker/daemon.json) or with Podman (containers.conf runtimes, --runtime=runsc). gVisor's Rootless page only says Docker and Podman 'use tools like rootlesskit' before calling runsc. Search results mention community guides and an issue saying runsc 'create' fails in --rootless mode, but none were read as primary sources.
- gVisor publishes no support window, LTS branch or upgrade policy. The releases page only shows about weekly date-stamped releases, so how often to upgrade and how long each release gets fixes is unstated.
- Docker Engine has no documented per-container max-runtime flag in the pages read (Podman has --timeout). A time limit under Docker or runsc probably needs an outside timer, but no doc confirming this was read. Docker 29.10.0 added an experimental 'jobs' extension, not investigated.
- The gVisor memory-limit-with-swap issue (#15756) is Kubernetes/kubelet-specific. Whether plain Docker plus runsc with --memory on a host with swap has the same gap was not checked.
- Startup time and memory overhead numbers for runsc or rootless containers were not collected here; they belong to another angle. The gVisor Production guide only says I/O- and network-heavy workloads degrade most.
- The CVE IDs in the Podman and Docker release notes (e.g. CVE-2026-123876) were copied as printed. The linked advisories were not opened to check severity.

## Angle 4

What does it take for one person to install, configure and maintain Firecracker microVMs and Kata Containers on a single Linux server for running untrusted code jobs that last minutes? Cover current release versions and dates, and the hardware requirements: KVM access, bare metal versus nested virtualization on cloud VMs, and which cloud instance types support it. Cover building guest kernels and root filesystems for Firecracker, using the jailer, and orchestration layers such as firecracker-containerd or Kata's containerd shim. Cover resource limits, and the day-to-day maintenance burden. Exclude networking configuration. Use official documentation and current release notes.

- Firecracker v1.18.0 is the latest release, per the Firecracker GitHub releases page. It adds 'Nitro Sandboxes', which on EC2 drive /dev/nitro_enclaves instead of /dev/kvm and keep the same API and jailer. This is a vendor (AWS) statement.
  - <https://github.com/firecracker-microvm/firecracker/releases>
  - "Added support for Nitro Sandboxes. Firecracker can now launch and manage isolated VMs that the Nitro Hypervisor carves out of the parent EC2 instance, as an alternative to KVM."
- Firecracker's own release policy table lists v1.18 as released 2026-11-09, with a minimum end of support of 2027-05-09. v1.17 was released 2026-09-10. Minor releases come about every 2–3 months.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/RELEASE_POLICY.md>
  - "v1.18 | 2026-11-09 | v1.18.0 | 2027-05-09 | Supported v1.17 | 2026-09-10 | v1.17.0 | 2027-03-10 | Supported"
- Firecracker maintainers patch critical bugs and security issues only for a limited window: the last two MAJOR.MINOR releases for up to 1 year, and any minor release for at least 6 months. A single operator therefore has to upgrade Firecracker roughly every 6–12 months to stay supported.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/RELEASE_POLICY.md>
  - "the last two Firecracker vMAJOR.MINOR releases for up to 1 year from release date;"
- Firecracker's getting-started guide (main branch) requires read/write access to /dev/kvm. It says the project uses only EC2 .metal instances because, by its statement, EC2 supports KVM only on .metal. That statement now conflicts with AWS's nested-virtualization documentation.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/getting-started.md>
  - "We exclusively use .metal instance types, because EC2 only supports KVM on .metal instance types."
- AWS EC2 documentation says nested virtualization (KVM or Hyper-V as the L1 hypervisor) is now supported on some virtual, non-bare-metal instances: M7i, M7i-flex, M8i, M8id, M8i-flex, C7i, C7i-flex, C8i, C8id, C8i-flex, R7i, R7iz, R8i, R8id, R8i-flex, X8i, I7i and I7ie. It is enabled per instance through CPU options and costs nothing extra.
  - <https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/amazon-ec2-nested-virtualization.html>
  - "Supported instance types – Nested virtualization is currently supported on the following instance types:"
- AWS itself tells users with performance-sensitive or latency-sensitive workloads that need virtualization extensions to look at bare metal instances rather than nested virtualization.
  - <https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/amazon-ec2-nested-virtualization.html>
  - "AWS recommends that customers who want to run workloads that require access to hardware virtualization extensions, and are performance sensitive or have strict latency requirements, to evaluate bare metal instances."
- Google Compute Engine documentation (last updated 2026-11-17) says nested virtualization supports only Linux KVM as the L1 hypervisor. It warns of a performance drop of 10% or more for CPU-bound nested workloads, and possibly more for I/O-bound ones.
  - <https://cloud.google.com/compute/docs/instances/nested-virtualization/overview>
  - "Even with hardware-assisted nested virtualization, nested VMs might experience a 10% or greater decrease in performance for workloads that are CPU-bound and possibly greater than a 10% decrease for workloads that are input/output bound."
- Kata Containers' installation guide says Kata runs on bare metal or in a VM with nested virtualization. It also says some Azure instance types are backed by the Microsoft Hypervisor and expose /dev/mshv instead of KVM. On those, a KVM-only VMM such as Firecracker cannot run, and Kata needs its Cloud Hypervisor mshv runtime classes.
  - <https://github.com/kata-containers/kata-containers/blob/main/docs/installation.md>
  - "On hosts backed by the Microsoft Hypervisor — including nested Linux VMs on Windows and some Azure instance types — KVM is not available and the equivalent device is /dev/mshv."
- Firecracker needs a guest kernel and an ext4 rootfs that the operator supplies. The official getting-started guide uses CI-built kernel and Ubuntu rootfs artifacts, and says those are for demonstration and not for production. Production users must build and maintain their own images.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/getting-started.md>
  - "All resources are used for demonstration purposes and are not intended for production."
- Firecracker's kernel support policy says Firecracker is tightly coupled to the guest and host kernels. Each validated kernel version is supported for at least 2 years. Validated host and guest kernels are currently 6.1 and 6.18. The guest kernel configs it publishes are meant for Amazon Linux microVM kernels, not upstream kernels.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/kernel-policy.md>
  - "We do not guarantee that using these configurations to build upstream kernels, will work or produce usable kernel images."
- Firecracker's own docs disagree about supported kernels. The rootfs/kernel build guide still lists only 5.10, 5.10-no-acpi and 6.1, while the kernel policy and the v1.17 notes add 6.18. Some of the documentation an operator will follow is out of date.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/rootfs-and-kernel-setup.md>
  - "Currently supported kernel versions are: 5.10, 5.10-no-acpi (same as 5.10 but without ACPI support) and 6.1."
- The Firecracker jailer docs say the jailer is run as root. The operator has to hard-link or copy every kernel, disk image and named pipe into each jail's chroot, and has to clean up jails afterwards. These are all extra work for each job.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/jailer.md>
  - "It’s up to the user to handle cleanup after running the jailer. One way to do this involves registering handlers with the cgroup notify_on_release mechanism, while being wary about potential race conditions"
- Firecracker's jailer applies only rlimits (fsize, no-file) and the cgroup values passed with --cgroup. Firecracker deliberately sets no default memory or CPU limits, so the operator has to set cgroup limits for each microVM.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/prod-host-setup.md>
  - "Firecracker's customers are strongly advised to use the provided resource-limits and cgroup functionalities encapsulated within jailer, in order to control Firecracker's resource consumption in a way that makes the most sense to their specific workload."
- Firecracker's production host guide lists ongoing host duties. Host kernels, guest kernels and microcode must be patched regularly. The guide also recommends disabling SMT, KSM and swap, and running a watchdog that SIGKILLs unresponsive Firecracker processes.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/prod-host-setup.md>
  - "we recommend that customers have an overwatcher process on the host, that periodically looks for Firecracker processes that are unresponsive, and kills them, by SIGKILL."
- Firecracker's own specification, enforced by its CI on m5d.metal and m6g.metal, says boot from InstanceStart to guest /sbin/init takes 125 ms or less, and VMM memory overhead is 5 MiB or less, for a 1 vCPU / 128 MiB microVM with a minimal kernel and rootfs. These are vendor figures measured on bare metal, not independent measurements.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/SPECIFICATION.md>
  - "It takes <= 125 ms to go from receiving the Firecracker InstanceStart API call to the start of the Linux guest user-space /sbin/init process."
- AWS archived firecracker-containerd, the containerd orchestration layer for Firecracker, on Nov 10, 2026, and it is no longer maintained. The project points users to Kata Containers as the closest open-source alternative. A single operator would be left with Kata or a custom orchestrator.
  - <https://github.com/firecracker-microvm/firecracker-containerd>
  - "This repository was archived by the owner on Nov 10, 2026. It is now read-only."
- Kata Containers 4.4.0 is the latest Kata release (GitHub releases page, released 17 Nov, with assets dated 2026-11-17). Its notes retire the kata-manager install script in favour of the supported deployment methods. The same notes raise the minimum containerd version to v2.3 (PR #14183).
  - <https://github.com/kata-containers/kata-containers/releases>
  - "utils: Retire kata-manager in favor of supported deployment methods by [@fidencio](https://github.com/fidencio) in [#14265](https://github.com/kata-containers/kata-containers/pull/14265)"
- Kata's installation guide recommends the kata-deploy Helm chart on Kubernetes. For a single node without Kubernetes, the path is the pre-built release tarball, and the operator handles upgrades and removal by hand. runtime-rs has been the default runtime since 4.0.0, and the Go runtime is deprecated. Docker support is tested with QEMU as the VMM.
  - <https://github.com/kata-containers/kata-containers/blob/main/docs/installation.md>
  - "Pre-built release tarball | Docker, single nodes | Manual install; you are responsible for upgrading and removing the artifacts yourself."
- Running Kata with Firecracker as the VMM needs extra host storage setup, according to Kata's how-to: a containerd devmapper thin-pool, plus a systemd unit that rebuilds the pool on every reboot. Kata's default QEMU and Dragonball paths do not need this.
  - <https://github.com/kata-containers/kata-containers/blob/main/docs/how-to/how-to-use-kata-containers-with-firecracker.md>
  - "In order to run Kata with AWS Firecracker a block device as the backing store for a VM is required. To interact with containerd and Kata we use the devmapper snapshotter."
- Kata's security policy (updated 2026-06-12) describes a rolling release with a new minor version each month. Only the latest monthly release gets security fixes and there are no LTS branches, so a single operator has to upgrade about monthly to stay patched. The release process doc adds that minor releases may occasionally contain breaking changes.
  - <https://github.com/kata-containers/kata-containers/blob/main/SECURITY.md>
  - "Kata Containers is a rolling-release project: every monthly release replaces the previous one, and only the current release series receives security fixes. There are no long-term-support branches."
- Kata's host cgroup design doc says that by default (sandbox_cgroup_only = false) only vCPU threads go into the sandbox cgroup. The VMM, I/O threads and shim run in an unconstrained /kata_overhead cgroup, and the operator has to size it.
  - <https://github.com/kata-containers/kata-containers/blob/main/docs/design/host-cgroups.md>
  - "Kata Containers does not add any constraints or limitations on the overhead cgroup. It is up to the infrastructure owner to either:"
- In the Kata runtime-rs build defaults (main-branch Makefile), each sandbox VM gets 2048 MiB of memory and 1 vCPU unless workload limits or configuration override that. Kata's per-VM guest memory default is far larger than Firecracker's 128 MiB reference configuration.
  - <https://raw.githubusercontent.com/kata-containers/kata-containers/main/src/runtime-rs/Makefile>
  - "##VAR DEFMEMSZ=<number> Default memory size in MiB DEFMEMSZ := 2048"

**Gaps**

- No independent (non-vendor) measurements were found of Firecracker or Kata startup time and memory on a single self-run server, and none of either running under nested virtualization on the newly supported EC2 virtual instance types. The only startup and memory figures found are Firecracker's own CI specification on .metal hosts.
- Contradiction: Firecracker's getting-started guide says EC2 supports KVM only on .metal instances. AWS's nested-virtualization docs (announced February 2026) list M7i/C7i/R7i/8th-gen Intel virtual instances as supporting KVM. Firecracker's docs do not say whether Firecracker is supported or tested on nested EC2 instances.
- No official Azure-wide list of nested-virtualization-capable sizes was read. The Dv5 page marks nested virtualization 'Supported', but its quote could not be extracted cleanly. Kata's docs say some Azure types expose /dev/mshv instead of KVM, and which ones was not established.
- Kata's own docs disagree. installation.md says the tarball is a manual install with the shim at /opt/kata/runtime-rs/bin. containerd-install.md still references the Go-runtime path /opt/kata/bin/containerd-shim-kata-v2 and recommends distro packages. Upgrading.md still covers 1.x→2.x upgrades. Which document is current for a non-Kubernetes single host is unclear.
- The Firecracker version pinned by Kata 4.4.0 (in versions.yaml) was not checked. Neither was whether Kata-with-Firecracker works with the runtime-rs default, or still needs the deprecated Go runtime configuration-fc.toml.
- No Kata startup-time or per-sandbox host memory overhead figures from the Kata project were found. Only the 2048 MiB default guest size and a 32 MiB 'overhead_memory' budget for QEMU/CLH/Dragonball runtime-rs were seen in build defaults.
- No source quantifies the real hours a single operator spends maintaining either stack. The maintenance burden is inferred from release cadence (Kata monthly, Firecracker every 2–3 months with 6–12 month support) and documented duties.

## Angle 5

How does each of gVisor (runsc netstack or host networking), Firecracker microVMs (TAP devices, NAT), Kata Containers and rootless Podman/Docker (slirp4netns or pasta) give a sandboxed job outbound network access? How can that access be restricted so a job reaches only a package registry (for example PyPI or npm, or a local mirror or caching proxy) and nothing else on the host or internal network? Include setup steps, known pitfalls such as DNS and metadata-endpoint exposure, and any measured network performance costs. Name sources such as official documentation and security write-ups.

- gVisor's official networking docs say that by default (netstack) runsc runs the whole TCP/IP stack inside the Sentry, apart from the host network stack. It writes link-layer packets into the network namespace that Docker or Kubernetes set up, so normal host-side bridge and firewall rules still apply to the traffic.
  - <https://gvisor.dev/docs/user_guide/networking/>
  - "All aspects of the network stack are handled inside the Sentry — including TCP connection state, control messages, and packet assembly — keeping it isolated from the host network stack."
- gVisor docs: the --network=host passthrough mode uses the host network stack, including loopback, and lowers isolation from the host. --network=none turns external networking off completely.
  - <https://gvisor.dev/docs/user_guide/networking/>
  - "For high-performance networking applications, you may choose to disable the user space network stack and instead use the host network stack, including the loopback. Note that this mode decreases the isolation to the host."
- gVisor's experimental --network-proxy-path mode sends the sandbox's primary interface over a unix socket to an external process, and that process must do all egress filtering. Only the default-route interface goes through the proxy. Any other interfaces bypass it.
  - <https://gvisor.dev/docs/user_guide/networking/>
  - "The external peer is responsible for any egress filtering. Only the primary interface (which carries the default route) is proxied and keeps its host IP addresses; any other non-loopback interfaces still use AF_PACKET sockets (with host addresses removed) and bypass the proxy."
- gVisor project blog (Ian Gudger, 2 April 2020, a vendor's own measurement): netstack scored about 17 Gbps download and 8 Gbps upload on iperf3, against about 42/43 Gbps for native Linux. The post also says passthrough (hostinet) mode weakens gVisor's security model. These numbers are old and may not match current releases.
  - <https://gvisor.dev/blog/2020/04/02/gvisor-networking-security/>
  - "Current numbers are about 17 Gbps download and about 8 Gbps upload versus about 42 Gbps and 43 Gbps for native (Linux) respectively."
- gVisor's rootless docs: with runsc --rootless, netstack is not supported and external connectivity has to use the host network. Under rootless Docker/Podman (rootlesskit), netstack can run on TAP devices behind a user-mode stack such as slirp.
  - <https://gvisor.dev/docs/user_guide/rootless/>
  - "gVisor’s Netstack is not supported, meaning you have to use the host network for external connectivity."
- Independent benchmark by ComputingForGeeks (updated Nov 2026; runsc release-20261026.0, Kata 4.3.1 on QEMU, nested on Proxmox, so Kata figures are a ranking rather than bare-metal values): nginx/wrk throughput fell from 41,762 req/s under runc to 4,700 req/s under gVisor netstack and 1,966 req/s under Kata's tcfilter networking.
  - <https://computingforgeeks.com/gvisor-vs-kata-containers-vs-runc/>
  - "nginx under runc answered 41,762 requests per second with a 2.70 ms p99. The gVisor netstack, which reimplements TCP/IP in user space, dropped that to 4,700 req/s and 34 ms. Kata reached only 1,966 req/s at 63 ms."
- Firecracker's official network-setup guide: Firecracker supports only a TUN/TAP backend. Each microVM needs its own tap device, and the operator writes the routing and NAT, e.g. nftables masquerade plus a forward-accept rule from tap0 to eth0. With only those rules the guest can reach anything the host can reach.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/network-setup.md>
  - "Each microVM requires a host network interface (like eth0) and a Linux tap device (like tap0) used by Firecracker, but the differences in configuration stem from routing: how packets from the tap get to the network interface (egress) and vice-versa (ingress)."
- Firecracker's production host setup doc: Firecracker does no network filtering, so the operator must write host firewall rules. The doc gives a sample nft rule that drops tap traffic to the cloud IMDS address 169.254.169.254.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/prod-host-setup.md>
  - "Firecracker does not perform any network traffic filtering. Packets are forwarded directly from the guest's virtual network interface to the TAP device. Firewall rules should therefore be implemented on the host to ensure that a malicious VM cannot access restricted addresses."
- Firecracker's production doc, sample IMDS rule: an nft rule in the forward filter chain drops packets from any tap* interface addressed to 169.254.169.254.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/prod-host-setup.md>
  - "One commonly used rule is to drop packets from VMs with the host's IMDS store as the destination."
- Firecracker's MMDS design doc: operators should not rely on Firecracker's built-in metadata service (MMDS) stack to filter guest traffic aimed at the metadata IP. MMDS frames also never reach the TAP device, so the TX rate limiter does not count them.
  - <https://github.com/firecracker-microvm/firecracker/blob/main/docs/mmds/mmds-design.md>
  - "Operators should not rely on the MMDS network stack to filter packets with the MMDS IP as the destination from the guest's outbound traffic."
- Kata Containers architecture docs: the default networking model connects the CNI/engine veth in the pod network namespace to a VM tap device with tc redirect filters. Egress still leaves through the ordinary container veth, so host-side bridge and iptables rules apply as they do for runc.
  - <https://github.com/kata-containers/kata-containers/blob/main/docs/design/architecture/networking.md>
  - "Kata Containers will create a tap device for the VM, tap0_kata, and setup a TC redirection filter to redirect traffic from eth0's ingress to tap0_kata's egress, and a second TC filter to redirect traffic from tap0_kata's ingress to eth0's egress."
- Kata's Limitations doc: host networking is not supported and can break the host's network setup. The same doc says Kata does not support Podman, recommends containerd/nerdctl, and notes Docker support since 22.06.
  - <https://github.com/kata-containers/kata-containers/blob/main/docs/Limitations.md>
  - "It should be noted, currently passing the --net=host option into a Kata Container may result in the Kata Container networking setup modifying, re-configuring and therefore possibly breaking the host networking setup. Do not use --net=host with Kata Containers."
- Podman docs (podman-run, latest): pasta is the default rootless network mode. Podman passes --no-map-gw by default to block reaching the host through the gateway address. It also passes --map-guest-addr 169.254.1.2 by default, which does allow connections to the host (host.containers.internal). DNS is forwarded through 169.254.1.1.
  - <https://docs.podman.io/en/latest/markdown/podman-run.1.html>
  - "To make the host.containers.internal /etc/hosts entry work and allow connections to the host, --map-guest-addr 169.254.1.2 is passed by default. Again, it can be set explicitly to choose a different IP address."
- A Podman maintainer (Luap99, GitHub discussion #27099, Sept 2025) says pasta has no firewall. Its outbound traffic leaves as ordinary host TCP/UDP sockets, so filtering must go inside the container's netns (safe only without CAP_NET_ADMIN) or into the rootless-netns used by custom networks.
  - <https://github.com/containers/podman/discussions/27099>
  - "For the default case (--network pasta) there is only the container netns and the host netns, pasta doesn't have any sort of firewall so the only way (if you cannot add them on the host) is to add them into the container."
- slirp4netns README (project's own benchmark, iperf3 netns->host, 28 Aug 2018 on RootlessKit CI): throughput was 1.07 Gbps at MTU 1500 and 9.21 Gbps at MTU 65520. The quick start runs slirp4netns with --disable-host-loopback. The figures are old.
  - <https://github.com/rootless-containers/slirp4netns>
  - "slirp4netns | 1.07 Gbps | 2.78 Gbps | 4.55 Gbps | 9.21 Gbps"
- A user benchmark (GitHub discussion #22559, May 2024, nginx + ab across two machines) found pasta faster than slirp4netns only up to concurrency 8, and rootful networking fastest at every concurrency level tested. A passt maintainer replied that pasta was single-threaded at that time.
  - <https://github.com/containers/podman/discussions/22559>
  - "As you can see, pasta performs better than slirp4netns only up to a certain parallelism (specifically up to 8). Then slirp4netns starts to perform significantly better. Rootfull network scales best, which is to be expected."
- Docker docs: user rules appended to FORWARD never see container traffic that Docker's own chains have already accepted, so egress filters for bridge containers (including gVisor runsc under Docker) go in DOCKER-USER. The docs also warn that Docker's NAT diverts packets before ufw's INPUT/OUTPUT chains.
  - <https://docs.docker.com/engine/network/firewall-iptables/>
  - "Packets that get accepted or rejected by rules in these custom chains will not be seen by user-defined rules appended to the FORWARD chain. So, to add additional rules to filter these packets, use the DOCKER-USER chain."
- Security write-up (Simon Edwardsson, 5 June 2026, Docker + gVisor agent sandboxes): an internal Docker network still leaves DNS (the embedded resolver at 127.0.0.11) as an exfiltration channel. Containers can reach host services through the bridge gateway (INPUT chain), and IPv4-only rules miss IPv6.
  - <https://simedw.com/2026/06/05/proxy-agents/>
  - "A container may also reach host-side services through its bridge gateway IP, which hits the host's INPUT chain rather than the FORWARD chain. And unless you explicitly handle it, IPv6 is another path; IPv4 iptables rules don't touch IPv6 traffic."
- Same write-up: HTTP_PROXY environment variables are only a convenience, because a raw socket bypasses them. The enforced design has per-run bridge firewall rules that allow only the proxy IP:port, drop UDP/DNS and ICMP, and use an HTTPS proxy that resolves names itself and rejects private, link-local and metadata IPs.
  - <https://simedw.com/2026/06/05/proxy-agents/>
  - "On every connection, it rejects the request if any resolved IP is loopback, private, link-local, multicast, reserved, or otherwise not globally routable. It also pins the connection to the resolved IP, so the upstream cannot pivot mid-request through a TTL=0 rebinding trick."
- Same write-up, a gVisor-specific pitfall: when sandboxes reuse network namespaces, runsc removes eth0's IP and the default route during init, and both must be re-added after each run.
  - <https://simedw.com/2026/06/05/proxy-agents/>
  - "During sandbox init, runsc removes the IP address from eth0 via netlink.AddrDel to configure its own internal stack, which also removes the default route."
- Anthropic's Claude Science network-requirements doc (a vendor allowlist) lists the hosts PyPI installs need: pypi.org, *.pypi.org and files.pythonhosted.org. npm uses registry.npmjs.org. Configuring a Python index mirror lets those PyPI hosts be removed from the allowlist.
  - <https://claude.com/docs/claude-science/network-requirements>
  - "When you configure a conda channel mirror, Claude Science removes only the conda hosts (conda.anaconda.org, repo.anaconda.com, anaconda.org, *.anaconda.org) from the allowlist, and a Python index mirror removes only pypi.org, *.pypi.org, and files.pythonhosted.org."

**Gaps**

- No measured network throughput or latency for Firecracker's virtio-net/TAP path came up in official docs or independent tests. The ComputingForGeeks Kata figure is for QEMU, nested, not Firecracker.
- No current (2025-2026) official gVisor netstack throughput figures were found. The 17/8 Gbps numbers date from April 2020, and the independent nginx test is an HTTP req/s figure on a nested host.
- The pasta-vs-slirp4netns comparisons conflict. The slirp4netns README (2018) gives high iperf3 numbers. A 2024 user benchmark shows pasta ahead only at low concurrency. Search snippets (not read) also gave blog figures of ~15 Gbps for pasta and ~3 Gbps for slirp4netns. Nothing settles this for current versions.
- No official doc was found that shows a working host OUTPUT-chain uid-owner rule for restricting rootless pasta/slirp4netns egress. Sources only say pasta has no firewall and point to rules inside the container netns or rootless-netns.
- No official Kata doc on egress filtering or metadata-endpoint blocking was found. The inference that host veth/bridge iptables rules apply comes from the tc-filter architecture, not from a stated Kata recommendation.
- Setup and configuration docs for package-registry caching proxies (devpi, Verdaccio, Nexus, Squid allowlists) were not fetched, so the steps for a local mirror are not sourced.
- DNS-exfiltration risk is sourced only from security write-ups (simedw, shayon.dev), not from official runtime docs. The Firecracker guide only says to pick 'the right DNS server for your environment'.

## Angle 6

Which isolation technology do current production sandboxes for AI-agent or untrusted code execution use, and why? Examples include E2B, Modal, Daytona, Fly.io Machines, AWS Lambda, Google Cloud Run and gVisor-based sandboxes such as those used by OpenAI or Anthropic code tools. Also cover open-source self-hostable agent sandbox projects available as of 2026 that run on a single Linux server. Give each one's underlying runtime (gVisor, Firecracker, Kata Containers or plain containers), any published rationale or incident, and the date of the source. Separate engineering blog posts and documentation from marketing claims.

- E2B's open-source runtime README (e2b-dev/runtime on GitHub, read 2026-11) says each sandbox runs in its own Firecracker microVM. The orchestrator also puts each sandbox in its own cgroup and network namespace and gives it an nftables egress firewall that can allow or deny domains. This is the vendor's own documentation.
  - <https://github.com/e2b-dev/runtime>
  - "Hardware-isolated sandboxes. One Firecracker microVM per sandbox, in its own cgroup and network namespace, with a per-sandbox nftables egress firewall and SNI/Host-inspecting domain allow and deny lists."
- E2B gives a design reason for fast starts: a new sandbox is restored from a snapshot of a pre-booted VM, so no kernel boots at creation time. This is the vendor's own engineering description and no latency figure is attached to it.
  - <https://github.com/e2b-dev/runtime>
  - "A sandbox is a resumed snapshot. Templates are pre-booted VMs (memory, disk, and machine state) stored in object storage. "Creating" a sandbox means restoring one, not booting a kernel."
- E2B Embed is Apache-2.0 and packages the full E2B stack for one machine, installed with Docker Compose. Its README lists two limits: it needs Linux with hardware virtualization (KVM), and it serves plain HTTP with no TLS, so it belongs inside a private network. This is vendor documentation, read 2026-11.
  - <https://github.com/e2b-dev/runtime/blob/main/embed/README.md>
  - "Runs on Linux. Embed needs a Linux machine with hardware virtualization, and the Terraform installs create one for you. On a Mac, it runs inside a Linux virtual machine (Apple silicon M3 or newer, macOS 15 or newer)."
- A third-party blog (Helix, Aug 31 2026, updated Sep 15 2026), written by a competing vendor, says self-hosting E2B means Terraform plus a Nomad/Consul control plane, with GCP fully supported and AWS in beta. This conflicts with E2B's own Embed README, which describes a single-host Docker Compose install. The Helix description may predate Embed.
  - <https://helix.ml/blog/self-hosted-agent-sandboxes>
  - "Self-hosting means deploying that infra with Terraform and operating a Nomad/Consul control plane — GCP is fully supported, AWS is in beta at the time of writing."
- Modal's Sandboxes docs (read 2026-11) say sandboxes run on one of two runtimes. One is gVisor, which Modal calls suitable for most workloads. The other is a VM with its own Linux kernel, for workloads that need a full Linux environment such as Docker-in-sandbox, FUSE or nested cgroups. GPU sandboxes are gVisor-only. This is vendor documentation.
  - <https://modal.com/docs/guide/sandboxes>
  - "VMs run the Sandbox in a virtual machine with its own Linux kernel. Use the VM runtime for workloads that expect a full Linux environment, such as running Docker inside the Sandbox,"
- Daytona's isolation docs (read 2026-11) say the default 'Container' sandbox class is a namespaced container with resource limits, so the sandbox shares the host kernel. A separate 'VM sandbox' class gives a full VM with its own kernel. The docs do not name the container runtime.
  - <https://www.daytona.io/docs/en/isolation/>
  - "Isolated container with dedicated namespaces and enforced resource limits. Code runs as root inside the sandbox without affecting the runner."
- Daytona's own advisory (Apr 30 2026) covers CVE-2026-31431 ('Copy Fail'), a Linux kernel bug. Before patching, the page-cache corruption primitive could be reached from inside a Daytona container sandbox and could affect co-tenants on the same runner. Daytona says it saw no escape to the host and that its Sysbox runtime boundary held. This is a real shared-kernel incident reported by the vendor.
  - <https://www.daytona.io/dotfiles/updates/security-update-cve-2026-31431-copy-fail>
  - "Before remediation the corruption primitive was reachable from inside a Daytona sandbox, and on runners hosting more than one tenant it could affect cached content observable to co-tenant sandboxes on the same runner. We did not observe a sandbox escape to the underlying runner host. The Sysbox runtime boundary itself was not breached in our testing."
- On June 11 2026 Daytona announced it was moving its production codebase to closed source, citing security. The existing open repository stays public but will not be maintained. Daytona therefore can no longer be self-hosted from a maintained open-source codebase.
  - <https://www.daytona.io/dotfiles/updates/daytona-is-going-closed-source>
  - "Today we are moving Daytona's production codebase to closed source. There is one reason behind this, and it is the only reason that matters to us: security."
- gVisor's adopters page (read 2026-11) says Anthropic uses gVisor to contain code execution in claude.ai. Anthropic's engineering post 'How we contain Claude across products' (May 25 2026) says the same.
  - <https://gvisor.dev/users/>
  - "Anthropic is a regular open-source contributor to gVisor. They use gVisor to securely contain code execution within claude.ai."
- Anthropic's engineering post (May 25 2026) reports that gVisor, seccomp and the hypervisor held across its products. The failure came from Anthropic's own allowlist proxy: in Claude Cowork, a prompt-injected agent uploaded workspace files through an allowed domain (api.anthropic.com) using an attacker's key. This is a first-party incident report.
  - <https://www.anthropic.com/research/how-we-contain-claude>
  - "The egress proxy checked the destination, saw api.anthropic.com, and let it through. The files were uploaded to the attacker's Anthropic account. The sandbox worked perfectly, and yet the data was exfiltrated."
- The same Anthropic post (May 25 2026) describes Claude Code's local sandbox: bubblewrap on Linux and Seatbelt on macOS, with network denied by default. Anthropic reports this cut permission prompts by 84%. Claude Cowork instead uses a full VM.
  - <https://www.anthropic.com/research/how-we-contain-claude>
  - "we shipped an OS-level sandbox (Seatbelt on macOS, bubblewrap on Linux) that hardens the boundary: reads are allowed, writes are allowed inside the workspace, but network is denied by default."
- A Fly.io article (Sep 9 2026, vendor) cites gVisor's adopters page as listing OpenAI and Anthropic for code execution, and says Google runs gVisor under Cloud Run and GKE Sandbox. The gVisor adopters page itself says OpenAI uses gVisor for 'some higher-risk tasks' such as code execution. No OpenAI primary page was read.
  - <https://fly.io/learn/firecracker-vs-gvisor/>
  - "Google runs gVisor under Cloud Run and GKE Sandbox, and gVisor lists OpenAI and Anthropic among its users for code execution."
- Google Cloud Run docs (last updated 2026-11-18) say the first-generation environment is based on gVisor, with fast cold starts and emulation of most but not all syscalls. The second generation is a microVM with full Linux compatibility but longer cold starts for some services. Cloud Run jobs always use the second generation.
  - <https://docs.cloud.google.com/run/docs/configuring/execution-environments>
  - "Cloud Run jobs and worker pools only use the second generation execution environment, and this cannot be changed."
- AWS's NSDI 2020 paper on Firecracker gives the reason AWS built it: public providers would not accept a choice between VMs (strong security, high overhead) and containers (weaker security, low overhead). The paper says Firecracker runs Lambda and Fargate in production. This is a peer-reviewed paper by AWS engineers.
  - <https://www.usenix.org/conference/nsdi20/presentation/agache>
  - "The traditional view is that there is a choice between virtualization with strong security and high overhead, and container technologies with weaker security and minimal overhead. This tradeoff is unacceptable to public infrastructure providers, who need both strong security and minimal overhead."
- The Firecracker project site (read 2026-11) claims under 125 ms startup and under 5 MiB memory footprint per microVM, attributed to its minimal device model. These are the project's own figures, with no host hardware or test conditions stated.
  - <https://firecracker-microvm.github.io/>
  - "This, along with a streamlined kernel loading process enables a < 125 ms startup time and a < 5 MiB memory footprint."
- Fly.io (Sep 9 2026, vendor article) says every Fly Machine and Sprite is a Firecracker microVM, and that outbound network is open until a policy is applied. It argues against gVisor for agent loops on syscall-overhead grounds. That argument is commentary, not a measurement.
  - <https://fly.io/learn/firecracker-vs-gvisor/>
  - "An agent loop is the wrong shape for that: git clone, npm install and a test suite are thousands of small file and socket operations, and each pays the toll."
- Vercel's Sandbox security docs (read 2026-11) say each sandbox has a dedicated kernel in a Firecracker microVM, so sudo and Docker can run inside. Outbound HTTP is allowed by default so packages can be installed from npm or PyPI, and a firewall policy can restrict it.
  - <https://vercel.com/docs/sandbox/concepts/security>
  - "Sandboxes can make outbound HTTP requests by default, so you can install packages from public registries like npm or PyPI."
- Northflank's sandbox product page (read 2026-11, marketing) says each sandbox is a Cloud Hypervisor microVM with its own guest kernel, and GPU sandboxes use gVisor. It claims 'ready in 0.8 seconds' with a cached image, a figure the vendor reports about itself.
  - <https://northflank.com/product/sandboxes>
  - "Each sandbox runs in its own microVM on Cloud Hypervisor, with a guest kernel of its own. GPU sandboxes run under gVisor, which intercepts system calls in user space."
- The Kubernetes blog (Mar 20 2026, SIG Apps authors) introduces kubernetes-sigs/agent-sandbox. Its Sandbox CRD supports gVisor or Kata Containers runtimes. The post says pod startup adds about a second of overhead, which a warm-pool extension (SandboxWarmPool) is meant to hide. The post also calls the project 'currently in development', and it requires running Kubernetes.
  - <https://kubernetes.io/blog/2026/03/20/running-agents-on-kubernetes-with-agent-sandbox/>
  - "The Sandbox custom resource natively supports different runtimes, like gVisor or Kata Containers. This provides the necessary kernel and network isolation required for multi-tenant, untrusted execution."
- microsandbox (superradcompany, Apache-2.0, about 9.2k stars when read 2026-11) is a self-hostable microVM runtime that runs OCI images. It needs KVM on Linux and claims average boot times under 100 ms (the project's own figure). Its README warns that it is beta software.
  - <https://github.com/superradcompany/microsandbox>
  - "Warning: Microsandbox is still beta software. Expect breaking changes, missing features, and rough edges."
- Docker's blog (Apr 16 2026, co-written by a product marketing manager and an engineer) says Docker Sandboxes run each agent session in a microVM on a VMM that Docker built itself. It rejects plain containers because Docker-in-Docker needs elevated privileges. This is vendor marketing, and the product targets developer machines.
  - <https://www.docker.com/blog/why-microvms-the-architecture-behind-docker-sandboxes/>
  - "But for an autonomous agent that needs to build and run its own Docker containers, which coding agents routinely do, you hit Docker-in-Docker, which requires elevated privileges that undermine the isolation you set up in the first place."
- gVisor's adopters page also lists AI-agent sandbox operators. Deductive AI uses gVisor for disposable sandboxes running agent-generated code, and Tines 3B uses gVisor with checkpoint/restore for single-use sandboxes. Both are self-descriptions submitted to the gVisor project.
  - <https://gvisor.dev/users/>
  - "Deductive uses gVisor as the compute isolation boundary for disposable sandboxes that execute agent-generated code, combined with Cilium network isolation and direct mTLS communication."

**Gaps**

- OpenAI: no OpenAI primary page was read. The 'securing research infrastructure' URL redirected to the trust portal, so the claim that OpenAI uses gVisor for code execution rests only on gVisor's adopters page and Fly.io's restatement of it.
- Kata Containers in production for agent sandboxes: only Northflank (Cloud Hypervisor, possibly via Kata, from search snippets of its blog, not fetched) and the alpha Kubernetes agent-sandbox project were found. No major provider confirmed running Kata for agent code in its own docs.
- Plain rootless containers: no production AI-sandbox provider was found that documents rootless Podman/Docker as its isolation boundary. Daytona's default container class uses Sysbox, per its CVE advisory, not plain rootless containers.
- Daytona's VM sandbox class does not name its hypervisor. Third-party claims about its default runtime (Sysbox vs plain OCI vs Kata opt-in) disagree in search snippets; only Daytona's Copy Fail advisory confirms Sysbox.
- No independent (non-vendor) startup-time or memory benchmarks comparing gVisor, Firecracker, Kata and containers were found. All numbers here (Firecracker <125 ms/<5 MiB, microsandbox <100 ms, Northflank 0.8 s, about 1 s Kubernetes pod start) are self-reported.
- AWS Lambda MicroVMs (a managed Firecracker sandbox product named on the Firecracker site) was not read on its own docs page. Details such as 8-hour state persistence come from the Firecracker project site only.
- E2B self-hosting effort is contested: E2B's Embed README describes a single-host Docker Compose install, while Helix (Aug/Sep 2026) describes Terraform plus Nomad/Consul. The sources may reflect different points in time, and the difference could not be resolved.
- The maturity and production-readiness of kubernetes-sigs/agent-sandbox was not checked on its own release notes. The 'alpha APIs' status comes from a third-party blog.
