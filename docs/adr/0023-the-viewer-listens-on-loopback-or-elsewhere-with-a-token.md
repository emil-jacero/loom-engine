# The viewer listens on the loopback address, or on another address with a token

Status: decided by the owner, 2026-12-21, in the Idea phase of the change `journal-replay`. The change `journal-replay` builds it.

**Context.** The viewer shows every prompt and reply of every run, and its Start button queues a run that spends money once `loom serve` takes it. Any web page in the person's browser can send a request to a server on localhost. ADR 0010 accepted an open port for a page that lives a few minutes; the viewer can run for days. The owner reaches other local services over a private network from other devices. This decision binds the server of `loom view` and its command line. The drivers, in order, are: no prompt and no paid run reachable by default, and a way to open the viewer from another device on purpose.

## Decided

1. **By default `loom view` listens on 127.0.0.1 only,** and refuses a request whose Host or Origin is not its own.
2. **`--addr` opens it on another address.** Then the command prints a URL with a random token, and the server refuses every request to a route under `/api/` without it, in the header `Authorization: Bearer <token>` or in `?token=`. It sets no cookie.

## Considered

- **The loopback address only.** Rejected: no way to open the viewer from another device.
- **Every interface with no check.** Rejected: anyone on the network could read every prompt and start paid runs.

## Consequences

- Good: the default exposes nothing outside the machine, and a forged request from another site is refused.
- Bad: with `--addr`, the token is in the URL, so whoever sees the URL has full access.
- Confirmation: tests of the HTTP API refuse a wrong Host, a wrong Origin and a missing or wrong token, and the command tests check the default address and the printed URL.

## Review when

A second person uses Loom, the viewer gets a login, or it is served behind a proxy that does the checks.
