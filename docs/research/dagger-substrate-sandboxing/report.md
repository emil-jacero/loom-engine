# Dagger engine inside Substrate: per-workflow or whole-engine sandboxing?

Date: 2026-11-16. Raw data: `raw/workflow-result.json` (synthesized), `raw/journal.jsonl` (all agent outputs).

## Bottom line

- **Sandbox the whole Dagger engine, in one Substrate actor.** Substrate's isolation unit is the actor. Nothing verified shows Dagger can isolate individual workflows at kernel or VM level. Workflows inside one engine share its kernel, cache and trust boundary. This is an inference from verified Substrate facts, not a documented pattern (medium confidence).
- **Per-workflow isolation means one actor plus one engine per workflow or tenant.**
- **No source confirms Dagger runs inside Substrate at all.** The Substrate README and docs never mention Dagger, buildkit or nested containers. Treat it as untested.
- **The Dagger side is the main gap.** Every claim about Dagger's isolation model, privileged engine, multi-tenancy and engine-in-engine or Kubernetes runners was refuted or never verified. The conclusion above rests on Substrate's model plus inference.

## 1. What Substrate is (high confidence)

- Every actor runs in its own sandbox: gVisor (runsc) or a Cloud Hypervisor microVM. Plain Linux containers are not supported.
- Compute, network and storage are segregated per actor. Actors are mutually untrusted. Networking is default-deny.
- Firecracker and Kata are not named in Substrate's own docs.
- GKE variant constraints:
  - Needs x86 nodes with nested virtualization or bare metal.
  - GKE Sandbox must be off on the node pools.
  - No GPU passthrough.
  - Open network connections are not preserved across suspend and restore.
- Actors are multiplexed onto warm worker pods, suspended when idle, and resumed on any worker.
- Maturity: the README calls the project "VERY young" and says it may not merge contributions outside its core goals. It also claims 1.0 and API stability. Releases looked empty when fetched. Do not assume upstream will accept a Dagger integration.

## 2. Options for Dagger

| Option | Isolation | Status |
|---|---|---|
| **A. One engine inside one actor** (recommended) | Actor is the trust boundary. Workflows share the engine. | Unverified. Needs a hands-on test. |
| **B. One actor and one engine per workflow or tenant** | Hard per-workflow boundary | Same untested feasibility, plus engine cold-start cost. |
| **C. Shared engine outside Substrate** | Container-level only, shared kernel | Defeats the purpose of Substrate. |

- Precedent for A: Docker Sandboxes give each sandbox a microVM with its own kernel and its own Docker Engine, with no path to the host daemon (3-0, Docker's primary docs). This is a design analogy, not evidence about Dagger or Substrate.
- Runtime choice: gVisor is acceptable defense-in-depth but weaker for adversarial multi-tenancy. The Cloud Hypervisor microVM mode is the stronger boundary and is preferable for hostile Dagger workloads. The source for this is an Edera vendor blog (competitor bias), though Kata's VMM list was corroborated.
- A privileged buildkit/runc engine needs cgroups and mounts. Whether it starts inside gVisor or the microVM is untested, and the microVM is the likelier fit.

## 3. agent-gateway and egress (medium confidence)

- The repo has no component named agent-gateway. The closest is the egress gateway `atenet-egress`.
- Per the README and the AgentMesh guide, actors hold no credentials. The gateway injects them into approved outbound requests from outside the sandbox, through a CredentialProvider. The claim passed 2-1.
- Header injection relies on MITM interception. Containers nested in a Dagger engine likely need the Substrate trust-bundle CA mounted in, because nested containers do not inherit the host trust store. That is an inference (2-1). Plain HTTP with placeholder headers through the atunnel mTLS tunnel needs no CA.
- The gateway sees actor-level traffic. It cannot distinguish individual Dagger workflows inside one engine, so per-workflow egress policy is not available in option A.
- Related claims that tied the gateway directly to Dagger egress were refuted or split, because no source mentions Dagger.

## 4. Caveats

- Several verification results conflict. Some claims restating the per-actor and gVisor/microVM facts were refuted 0-3, while the synthesized findings on the same facts passed 3-0. The refutations targeted the added Dagger inferences, not the Substrate facts. Read the `refuted` list in the raw JSON before relying on any single line.
- Only the Substrate README and the GKE page were read. The repo's `docs/` pages (egress-credential-injection, egress-trust-bundle) were not checked.
- Dagger's own docs pages (Kubernetes integration, custom runner, engine configuration) were fetched as "unreliable" and yielded no claims. The scaling page produced claims that were refuted.
- The AgentMesh guide is pinned to Substrate v0.5.0, and the README now says 1.0.
- Several sources are vendor blogs (Edera, Blaxel, Solo.io).
- Run stats: 15 sources fetched, 57 claims extracted, 25 verified, 15 confirmed, 10 killed.

## 5. Open questions

1. Does a privileged Dagger engine start and work inside a gVisor actor and inside a Cloud Hypervisor actor?
2. Does Dagger offer per-session or per-client isolation in a shared engine, and what are its multi-tenancy limits?
3. How do Dagger's long-lived engine, cache volume and client connections interact with Substrate suspend, snapshot and resume on any worker?
4. How does `atenet-egress` apply policy to traffic from containers nested in the engine, and how is the CA distributed to them?

## Sources

- https://github.com/agent-substrate/substrate
- https://docs.cloud.google.com/kubernetes-engine/ai-ml/about-agent-substrate
- https://google.github.io/agentmesh/docs/guides/openshell-and-substrate/
- https://docs.docker.com/ai/sandboxes/security.md
- https://docs.dagger.io/next/adopting/scaling
- https://www.solo.io/blog/why-sandboxing-your-agent-is-not-enough
- https://edera.dev/stories/kata-vs-firecracker-vs-gvisor-isolation-compared
- https://blaxel.ai/blog/egress-proxy-api-credentials-ai-agent-sandboxes
