# A model call is recorded in the journal before it goes out and after its reply

Status: decided by the owner, 2026-12-21, in the Idea phase of the change `journal-replay`. The change `journal-replay` builds it.

**Context.** Principle 5 says the journal holds what the model saw, but the journal held each conversation only in the end record of a step. A crashed launch lost its conversation, a live run showed nothing during a long call, and no call had its own time, request id or usage. Every call of a step passes the model proxy (ADR 0007), which knows the step by the launch's token. This decision binds the proxy, the journal format (ADR 0006) and every reader of the journal, snapshots included. The drivers, in order, are: nothing the model saw is lost, a live run shows a call that is open, and the order of principle 4.

## Decided

1. **The proxy writes one journal entry before it forwards a request,** with the request, and **one when the reply has ended or failed,** with the reply, its thinking apart from its text, the usage, the time and the request id from the reply header.
2. **The end record of a step keeps its conversation inline** (principle 9). The call entries come beside it.

## Considered

- **One entry when the reply ends.** Rejected: a crash mid-call loses the request, and a live run shows nothing while a call runs.

## Consequences

- Good: each call has its own record, also in a launch that fails.
- Good: a request with no reply shows a call cut off.
- Bad: two new event kinds that a reader pairs, and a public contract: snapshots export them.
- Bad: the conversation is stored twice, inline in the step's end record and in the call entries.
- Confirmation: tests at the proxy's HTTP interface, with a stand-in upstream and a real store, check both entries for a JSON reply, a stream and a failed call.

## Review when

The kernel stops using a proxy, Dagger records model calls itself in a form Loom can read, or the double storage of conversations becomes a cost.
