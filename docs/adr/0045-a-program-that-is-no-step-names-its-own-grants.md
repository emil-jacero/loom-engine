# A program that is no step names its own grants

Status: that such a program uses the gateway, and that the engine believes it about the actor and the grant, was approved by the owner, 2026-12-23, with the plan of the Towpath thread `outside-door`. The form was decided by the agent, 2026-12-24, in that thread, which builds it.

**Context.** The check of a trigger and a card with live data reach outside too, and they are no steps. They run in another program than the kernel. The grants of a step stand in a manifest that was fixed before the run, and there is no such file for them. The decision binds the web API, the journal and every program that acts for a person. The drivers, in order, are: no page in a browser can act with the keys of the person, the key never leaves the engine, every call is on record with who asked and for whom, and the rules are those of a step.

## Decided

1. **`POST /api/outside-calls` makes one call through the same gateway,** with the same connectors, the same check of the grants and the same entries in the journal.
2. **The program names the actor and the grants, and Loom takes its word for both.** The person's file of connections still holds: a call passes only when the connection allows it as well. An automation and a live data source must name the person that they act for, and nobody but a person stands there.
3. **A request that a browser sent is refused, also from a page of Loom itself.** A browser sends an `Origin` or a `Sec-Fetch-Site`, and a program sends neither. The other calls of the web API let the page of the viewer through, and this one does not.
4. **On the loopback address the call needs no token,** as every other call (ADR 0023). On another address it needs the token.
5. **A connection that names `workflows` is closed to such a program,** because it is no workflow.
6. **A program can ask that the reply is not kept.** Live data is fetched again and again, and would fill the store. The entry still holds the digest and the size.
7. **The answer is a JSON object with the status of the service in it.** So a 404 of the service is not mixed up with one of Loom.

## Considered

- **Grants that a person writes into a file or an artifact, which the engine reads.** Rejected for now: on one computer the program and the file belong to the same person, so the check would hold nobody back. It is the way to go when they do not.
- **A token on the loopback address for this call only.** Rejected: a program on the computer that could not make the call could still start a run that does, and it could read the token.
- **An address at the gateway for the program, as a step gets one.** Rejected: the address would have to be opened and ended, and a trigger makes one call at a time.

## Consequences

- Good: the program holds no key, and needs no code for one.
- Bad: any program that runs on this computer can act through a connection, as far as the connection allows. `acts`, `on` and `workflows` in the file of connections are what limits it.
- Bad: a reply comes back whole, up to 64 MiB and two minutes. A stream does not work.
- Confirmation: `internal/view/api_outside_test.go`, and `standin/contract` in `loom-platform`, which runs against the engine.

## Review when

A second person uses Loom, or a program that the person does not control makes such calls.
