# The code that every role shares is one Python package beside the modules

Status: decided by the owner, 2026-11-29, in the second explore of `add-recall`. Points 1 and 3 are the owner's answer. Points 2 and 4, and the reader of the lesson texts in point 1, are choices of the agent in that explore, and the plan gate of `add-recall` shows them. Milestone 2 in `docs/roadmap.md`. The first change that builds on it is `add-recall`. That change is not planned yet.

**Context.** A role talks to its model through two files. `chat.py` runs one conversation on Dagger's model loop and records it. `role.py` reads a reply, runs the check of the step, sends a failed check back once and builds the envelope (principle 8). Both were written in the research module, and together they are 228 lines. The choice workflow copied both, and the reader of the lesson texts, with a note to keep the copies the same. Nothing checks that note. The recall module is the third that needs the two files. Each module is a Python package of its own folder, and no module imported code from outside its folder. A prototype on Dagger v1.0.0-beta.28 showed three things. Two modules import one package from a folder beside them, through a path source of uv. The package uses the Dagger SDK and the generated client of the module that imports it. An edit of the package reaches both modules on the next call, with no `dagger generate`.

## Decided

1. **One Python package holds the code that every role shares.** It holds the conversation with the model, the check of a reply and the reader of the lesson texts.
2. **The package is a folder beside the modules, with a `pyproject.toml` of its own.** It is no Dagger module, and `dagger.toml` does not list it.
3. **A module copies none of that code.** Each module names the package as a dependency in its own `pyproject.toml`, with a path source of uv.
4. **The file that checks a reply imports nothing of the Dagger SDK.** Its tests run with no engine. The package imports the conversation file nowhere at its top.

## Considered

- **A third copy, and a check in the test command that the copies are equal.** This was the agent's recommendation. Rejected by the owner, who chose the shared package now.
- **A third copy with no check.** Rejected: three copies drift with no notice.
- **A copy that a script writes into each module.** Rejected: it is a copy again.
- **A Dagger module that holds the code.** Rejected: the check of a reply takes Python functions as arguments, and a call across Dagger modules passes none.

## Consequences

- An edit of the package changes every workflow module at once. The tests of every module guard it.
- A later workflow module imports the package from its first line.
- The research module and the choice module lose their copies in the first slice of `add-recall`. That slice changes no behaviour, and the integration tests of the research steps guard it.
- A file of the package that imports the SDK is not importable in a plain unit test. The prototype showed it.
- The path in a `pyproject.toml` binds the layout of the repo. A module and the package keep their place relative to each other.
- A module with a `uv.lock` is not tested. No module of Loom has one.
- The files of the prototype move into the change folder of `add-recall` as evidence.

## Review when

A module needs another state of the shared code than the other modules, a module gets a lock file, a module moves to another repo, or Dagger changes how it loads the source of a module.
