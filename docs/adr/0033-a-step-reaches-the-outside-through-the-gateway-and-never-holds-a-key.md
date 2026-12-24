# A step reaches the outside through the gateway and never holds a key

Status: that a step holds no key and that the gateway records every call was decided by the owner, 2026-12-20, in the roadmap. The form was decided by the agent, 2026-12-23, in the Towpath thread `gateway`, which builds it. ADR 0041 adds the calls of a program that is no step.

**Context.** A step that needs a service gets its key as a Dagger secret. The module can read the plain text, and nothing says what it did with it. The next workflows push code and open pull requests, so a step must be able to act outside without being trusted with an account. The kernel already runs a proxy for the model calls that knows which launch is calling (ADR 0007). The decision binds the manifest, the journal, the arguments of a step function and a file on the computer of the person. The drivers, in order, are: the key never reaches a step, an act that nobody allowed does not happen, every call is on record, and a step can keep using git and curl.

## Decided

1. **The gateway is a part of `loom serve` and answers on the listener of the model proxy,** under paths of its own. A launch gets an address with a token of its own for the gateway, which ends with the launch.
2. **The address reaches the step as an argument, and as a secret of Dagger.** Nothing outside a module can set the environment of its container. As a secret the address stays out of the logs and the cache of Dagger, and out of the bundle, which the journal holds.
3. **A workflow declares `grants`, and a person connects an account in a file of their own.** A call passes only when both allow it. The file names the place of the key and never holds it.
4. **A connector in Go says which act a call is.** What it cannot read is refused. There are two: `http`, where the method is the act and the path is the thing, and `github`.
5. **Each call has two entries in the journal,** one before it goes out and one after, for the reason of ADR 0021: a kernel that dies in the middle of a merge leaves a trace of it.
6. **The key is taken out of every reply,** because some services answer with what they got. The gateway holds back a fixed number of bytes of a reply until more arrives or it ends. If it held back only what could begin the key, a step could work out the key from where a reply is cut. A step cannot ask for a part of a reply, because half a key is not found.

## Considered

- **A program of its own beside `loom serve`.** Rejected: it would need the launches and the journal of the kernel, and a second thing to start.
- **The key in a variable of the container, and a list of allowed hosts.** Rejected: it fails the first driver.
- **A proxy that opens the encryption of every call with a certificate of its own.** Rejected: every container would have to trust it, and a program with a fixed certificate would fail.
- **Allow by address and method for every service.** Rejected for GitHub: one address takes a push to any branch, so the address does not say what happens.

## Consequences

- Good: a workflow says what it may do outside, and `loom start` refuses one that asks for more than the person allows.
- Good: git, curl and any client that takes an address work with no change.
- Bad: a client with a fixed address does not work through a connection. The program `gh` is one, because it works over GraphQL.
- Bad: each service whose addresses do not say what happens needs a connector in Go.
- The network of a step was still open when this was decided. ADR 0036 closes it.
- Bad: the last bytes of a stream of events, as many as the key is long, reach the step only with the next event.
- Bad: a service can hand out keys of its own. The connector `github` knows those of GitHub, and the connector `http` knows none.
- Bad: a key that a service puts into a longer text and then encodes is not found in the reply.
- Confirmation: `internal/kernel/gateway_test.go` and `connector_github_test.go` at the HTTP interface, and `gateway_integration_test.go`, where a real step searches for the key.

## Review when

A connector has to come from outside this repo, or Loom runs its steps on another computer than the kernel.
