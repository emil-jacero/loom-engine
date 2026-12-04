# The review page is Plannotator in a Dagger module

Status: decided by the owner, 2026-11-27. Milestone 2 in `docs/roadmap.md`. The change `add-gate-ui` built it. Trimmed on 2026-12-04 to its one architectural decision. The parser, the search for a quote, the way the result comes back and the guards for the port that were not taken moved to `docs/milestones/2-feedback/decisions.md`. The spec `plannotator-page` holds their behaviour.

**Context.** ADR 0009 lets a workflow list a page as a method of a gate, or of an artifact. A page of the kind `annotate` shows an artifact in the browser and takes comments on its passages. Loom needs one program that does this. Loom has no UI code of its own. A new dependency needs a record (principle 10), and the kernel names no product (principle 7). Two prototypes of 2026-11-27 give the facts. Plannotator 0.28.32 runs in a container, and its page reaches the browser of the host. The kernel's own call style, `dagger api call` with `up`, starts a module function that returns a service, hands it a file, and takes a result back through a listener of the host with a token. The decision binds the page code of the kernel (`internal/kernel/page.go`), the module `modules/plannotator` and every workflow that lists a page. The drivers, in order, are: another page program can take the place of this one with no change to the kernel, Loom writes no UI code, and every machine runs the same version of the page program.

## Decided

1. **The first page program is Plannotator.** Its licence is Apache-2.0. The version is pinned. The module fetches the release binary for Linux and checks it against the SHA-256 file of the same release.
2. **Plannotator lives in a Dagger module of its own.** No workflow module holds its code, and no kernel code names it. A workflow names the module in a method's entry (ADR 0009).
3. **The kernel starts the page as a Dagger service on the person's machine.** It hands the page the artifacts as files, and the address of a listener with a token. The kernel stops the page by ending the process group of the Dagger command. A page never outlives the command that opened it.

## Considered

- **A page that Loom writes itself.** Rejected: an annotation page is a product of its own, and Loom has no UI code.
- **Plannotator on the host, started by the kernel.** Rejected: the kernel then names a product, and every machine needs the same version installed.
- **Plannotator code in each workflow module.** Rejected: every workflow carries the same code, and a second workflow cannot reuse it by configuration.

## Consequences

- Good: another page program can replace Plannotator with no change to the kernel, because the module only has to keep the contract of the kind `annotate` (ADR 0009).
- Good: every workflow uses the same module, through one entry in its list of methods.
- Bad: Loom depends on a program whose result format it does not control. The parser of the module depends on the text format of one Plannotator version. A new version needs a new sample and a new look at the parser.
- Bad: the first start needs the network, for the image and the binary. A warm start takes about one second.
- Bad: the page's port is open on all network interfaces. Dagger forwards it so, and this version has no way to limit it to the loopback address. While a review is open, anyone on the local network who finds the port can read the artifact and can answer in the person's place. A forged approve can start paid model calls. The owner accepts this for now: the page gets a random port, the docs say to open a page only on a trusted network, and Loom adds no other guard.
- Confirmation: no Go file under `internal/` or `cmd/` names Plannotator outside the tests, and a review checks that. The scenarios of "The module pins Plannotator" in the spec `plannotator-page`, and of "The kernel starts a page through Dagger" and "A page ends with its command" in the spec `review-pages`, are tests.

## Review when

Plannotator changes its result format or returns the comments as data, Dagger can limit a forwarded port to the loopback address, a second person or an untrusted network uses the page, or a frontend takes the place of local pages.
