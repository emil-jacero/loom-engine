# Milestone 5: Gateway and secrets

The roadmap describes this milestone in "5. Gateway and secrets" (`docs/roadmap.md`).

**Status:** started on 2026-12-23. The milestone is built as two threads of Towpath.

1. **`gateway`:** a step reaches a service through the gateway and never holds the key, a workflow declares what its steps may reach, each call is in the journal, and a model call has three new fields.
2. **`closed-engine`:** the steps run on an engine of Loom with no network, so that a step cannot go round the gateway.

## What this folder holds

- **Decisions that are no ADRs:** `decisions.md`.
- **ADRs,** in `docs/adr/`:
  - 0033, "A step reaches the outside through the gateway and never holds a key".
  - 0034, "A read without a key passes by its host".
  - 0036, "The steps run on an engine of Loom with no network".
- **Specs:** `outside-calls` and `closed-engine` are new. `model-call-records` and `workflow-manifests` are changed.
- **Research:** the notes [Secrets and the gateway](https://github.com/emil-jacero/loom-design/blob/main/research/secrets-and-gateway.md) and [The numbers of a model call](https://github.com/emil-jacero/loom-design/blob/main/research/model-call-numbers.md) in `loom-design`.
- **Glossary:** the terms Gateway, Connection, Connector, Grant, Act, Actor and Outside call and Closed engine are in `GLOSSARY.md`.

## Open points

What the thread `gateway` saw and left alone:

- **The list of prices gets old.** `internal/kernel/prices.json` is from 2026-12-23, and a person cannot correct a price without a new version of Loom.
- **The viewer does not show the new things as such.** The calls to the outside show as events. The grants of a step and the three new fields of a model call do not show.
- **`gh` does not work in a step,** because it works over GraphQL, where one address does everything. A step uses git and curl.
- **Links in the replies of GitHub** lead to the real address. A step that follows the link to the next page leaves the gateway and has no key there. A few signed links, such as those for build logs, work there for some minutes.
- **The connector `http` does not know the keys that a service hands out by itself.** A service that does this needs a connector of its own.
- **A call of a caller that is no step** is in the journal with an empty run. The threads that use it say where a person sees it.
- **The research step still holds its search key.** It gets `BRAVE_API_KEY` in the old way, as a secret, and may read every public host.
- **Never tried at the real GitHub:** `push-tag`, `delete-branch`, `edit-pull-request` and `comment`, and a GitHub server of a company.

What the thread `closed-engine` saw and left alone:

- **Steps that run at the same moment can reach each other** inside the engine, also those of different runs. An engine for each run would close it, and it belongs to teams.
- **The code of a step module can have the engine read from the image hosts with no grant.** A person writes that code. A command that a model chose cannot.
- **The check of the commands reads Python, Go, TypeScript and JavaScript.** It says nothing about a module in another language, and could refuse it.
- **Only the Python package servers are open while a module is built.** A module in Go or TypeScript that needs packages cannot be built yet.
- **The engine does not say for which launch it reads an image,** so the journal can count that read to another launch of the same moment.
- **`loom status` shows each read of the engine on a line.** A first run that builds everything adds some fifty lines.
- **The page reader of the research step finds no text on some pages,** such as `https://go.dev/doc/devel/release`. It skips all that follows a `<nav>` tag that is not closed (`modules/tools/src/tools/web.py`).
- **Never tried:** a Docker without root, and another Linux than Fedora.
- **The test `TestTheRelayPassesOverTheDoorOfAKilledProcess` fails now and then,** in 4 of 20 runs alone. It can stop `sh scripts/test.sh`.
