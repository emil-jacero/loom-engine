# The review page is Plannotator in a Dagger module

Status: decided by the owner, 2026-11-27. Milestone 2 in `docs/roadmap.md`. The first change that builds on it is `add-gate-ui`.

**Context.** ADR 0009 lets a workflow list a page as a method of a gate, or of an artifact. A page of the kind `annotate` shows an artifact in the browser and takes comments on its passages. Loom needs one program that does this. Loom has no UI code of its own. A new dependency needs a record (principle 10), and the kernel names no product (principle 7). Two prototypes of 2026-11-27 give the facts. Plannotator 0.28.32 runs in a container, and its page reaches the browser of the host. The kernel's own call style, `dagger api call` with `up`, starts a module function that returns a service, hands it a file, and takes a result back through a listener of the host with a token.

## Decided

1. **The first page program is Plannotator.** Its licence is Apache-2.0. The version is pinned. The module fetches the release binary for Linux and checks it against the SHA-256 file of the same release.
2. **Plannotator lives in a Dagger module of its own.** No workflow module holds its code, and no kernel code names it. A workflow names the module in a method's entry (ADR 0009).
3. **The kernel starts the page as a Dagger service on the person's machine.** It hands the page the artifacts as files, and the address of a listener with a token. The kernel stops the page by ending the process group of the Dagger command. A page never outlives the command that opened it.
4. **The module turns Plannotator's result into feedback records.** Plannotator returns its comments as one Markdown text. A parser in the module splits that text. A test holds a real result as a fixed sample.
5. **A quote is searched for in the file, and a quote that is not found stays on its record.** Plannotator returns the text as the browser shows it, and the file holds Markdown. The module looks for the passage in the paragraph that Plannotator names, with the Markdown syntax taken out. When the quote is still not found, the comment keeps its quote, and the kernel marks the record as failed with the reason. The person is asked to review again, and the page opens with that comment in it.
6. **The open port is accepted for now.** Dagger forwards the page's port on all network interfaces, and this version has no way to limit it to the loopback address. The page gets a random port, and the docs say to open a page only on a trusted network. Loom adds no other guard.

## Considered

- **A page that Loom writes itself.** Rejected: an annotation page is a product of its own, and Loom has no UI code.
- **Plannotator on the host, started by the kernel.** Rejected: the kernel then names a product, and every machine needs the same version installed.
- **Plannotator code in each workflow module.** Rejected: every workflow carries the same code, and a second workflow cannot reuse it by configuration.
- **The result comes back through a cache volume and a second call.** Rejected: the prototype read a stale result that way once, and the kernel has to ask again and again until the result is there.
- **A key that guards the page,** checked inside the container. Not taken now: the check has to pass Plannotator's live stream through.
- **A confirmation in the terminal before a result is saved.** Not taken: the owner accepts the risk on one person's machine, and it costs a key press for each review.
- **Refuse a review when one quote is not found.** Rejected: a person cannot type a review again after the page has closed.

## Consequences

- The parser depends on the text format of one Plannotator version. A new version needs a new sample and a new look at the parser.
- The first start needs the network, for the image and the binary. A warm start takes about one second.
- A selection across several paragraphs can end as a record that is marked as failed.
- While a review is open, anyone on the local network who finds the port can read the artifact and can answer in the person's place. A forged approve can start paid model calls.
- Another page program can replace Plannotator with no change to the kernel, because the module only has to keep the contract of the kind `annotate` (ADR 0009).

## Review when

Plannotator changes its result format or returns the comments as data, Dagger can limit a forwarded port to the loopback address, a second person or an untrusted network uses the page, or a frontend takes the place of local pages.
