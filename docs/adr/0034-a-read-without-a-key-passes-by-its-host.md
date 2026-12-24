# A read without a key passes by its host

Status: decided by the agent, 2026-12-23, in the Towpath thread `gateway`, which builds it.

**Context.** A step also reads things that need no key, such as the packages of a build. The programs that fetch them know their own addresses and use encryption. The plan asks that such a read passes only for the hosts that the step names. The drivers, in order, are: the programs work with no change, only the named hosts are reached, and the read is on record.

## Decided

1. **The gateway is the web proxy of the step for these reads,** the way that nearly every such program knows.
2. **An encrypted read stays encrypted from end to end.** The journal holds the host and the sizes, and not the path or the reply. The greeting of the read names its site in plain text, and the gateway refuses one for another site than the host, because many sites can stand behind one host.
3. **A name that leads to this computer or into a private network is refused.** Its owner outside decides where it leads. A grant may name such an address itself.
4. **A grant may hold `*`, which is every public host, or `*.example.org`** (decided by the agent, 2026-12-23, in the Towpath thread `closed-engine`). A step whose model chooses the pages cannot name them before. The journal still holds each host.

## Considered

- **Open the encryption to keep the path and the reply.** Rejected: every container would have to trust a certificate of Loom, and the first driver fails.
- **A mirror for each kind of package.** Rejected for now: one more program for each kind.

## Consequences

- Good: a program that knows the usual proxy variables works with no change. `apk` and `pip` were tried.
- Bad: a replay cannot give such a read back, because its reply is not kept.
- Bad: a read can name one site in its greeting and ask for another one inside the encryption. The gateway cannot see that.
- Bad: a host can hold more than the thing that was meant. A grant for a host allows all that it serves, and data can leave with a request to it.
- Confirmation: `internal/kernel/gateway_reads_test.go`.

## Review when

Playback has to repeat a build without the network, or a step has to be held to single packages.
