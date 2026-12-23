# Milestone 5: Gateway and secrets

The roadmap describes this milestone in "5. Gateway and secrets" (`docs/roadmap.md`).

**Status:** started on 2026-12-23. The milestone is built as two threads of Towpath.

1. **`gateway`:** a step reaches a service through the gateway and never holds the key, a workflow declares what its steps may reach, each call is in the journal, and a model call has three new fields.
2. **`closed-engine`:** the network of a step is closed, so that a step cannot go round the gateway. Until then a step can still open a page by itself, with no key.

## What this folder holds

- **Decisions that are no ADRs:** `decisions.md`.
- **ADRs,** in `docs/adr/`:
  - 0033, "A step reaches the outside through the gateway and never holds a key".
  - 0034, "A read without a key passes by its host".
- **Specs:** `outside-calls` is new. `model-call-records` and `workflow-manifests` are changed.
- **Research:** the notes [Secrets and the gateway](https://github.com/emil-jacero/loom-design/blob/main/research/secrets-and-gateway.md) and [The numbers of a model call](https://github.com/emil-jacero/loom-design/blob/main/research/model-call-numbers.md) in `loom-design`.
- **Glossary:** the terms Gateway, Connection, Connector, Grant, Act, Actor and Outside call are in `GLOSSARY.md`.
