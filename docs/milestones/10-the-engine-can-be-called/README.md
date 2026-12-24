# Milestone 10: The engine can be called

The roadmap describes this milestone in "10. The engine can be called" (`docs/roadmap.md`).

**Status:** built on 2026-12-23, as the thread `way-in` of Towpath.

## Done when

A small program starts a run, is told when its gate opens, answers the gate, and reads the artifact that the run wrote. It never reads the store of the engine. `examples/drive.py` is that program, and `cmd/loom/up_test.go` runs it with each run of the tests.

## What this folder holds

- **Decisions that are no ADRs:** `decisions.md`.
- **ADR,** in `docs/adr/`: 0035, "News is told by entries of the journal that belong to no run".
- **Specs:** `web-api` is new. `gate-kinds`, `gate-methods`, `feedback-records`, `artifact-revisions` and `workflow-memory` are changed.
- **Glossary:** News, Rule and Key of a start are in `GLOSSARY.md`.
- **The seams** that this milestone builds are 1, 2, 4 and 5 of `docs/seams.md` in `loom-design`.

## Open points

- **A run has no fact `thread`.** Seam 10 wants one, set at the start. A start takes no facts yet.
- **A record of feedback has no key.** A program that sends one again after a lost answer stores it twice.
- **A list by rule has no pages.** It gives every row at once. With 3,000 artifacts that takes 0.2 seconds and 2.4 MB.
- **Two processes that open a new store at the same moment** can fail with "database is locked". It was so before this milestone. One command on the new store first avoids it.
- **The viewer does not show the title and the text that a gate declares.** `GET /api/gates` gives them, and since milestone 11 `loom status <run>` prints them. No mock shows where they go on the page.
- **`loom artifact add` cannot give an artifact a kind.** Only a step and the web API can.
- **An artifact that its workflow does not list takes no feedback over the web API** (ADR 0009). Whether it should is a question for the owner.
