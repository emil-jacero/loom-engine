# Evidence 01: a Python package that two Dagger modules share

A prototype from the second explore of `add-recall`, 2026-11-29, on Dagger v1.0.0-beta.28. It is throwaway code and no part of Loom. Nothing in the repo loads it.

## The question

Does a Dagger module load Python code from outside its own folder? The shared package of ADR 0015 rests on it, and so does the first slice of `add-recall`.

## The verdict

Yes. `prototype.md` holds the hypothesis, the setup, the command and the output that decides it. In short:

- Two modules of one workspace imported one package through `loom-role = { path = "../role" }` under `[tool.uv.sources]` of their `pyproject.toml`.
- The package used the Dagger SDK and the generated core client of the module that imported it.
- An edit of the package reached both modules on the next call, in 2.85 s and 2.75 s, with no `dagger generate`.
- The same call worked from an empty folder, with the absolute path of the module, as the kernel calls Dagger.
- A file that imports the SDK at its top does not load in a plain Python process. So the file that checks a reply stays free of the SDK.

Not tested: a module with a `uv.lock`, and a package outside the git folder of the workspace.

## The files

- `prototype.md`: the note of the prototype, as it was written.
- `run.sh`: the call of each module.
- `modules/role`: the shared package, `loom_role`.
- `modules/one` and `modules/two`: the two scratch modules that import it.
- `dagger.toml.txt`: the workspace file.

## What was left out

- The generated folders `sdk` and `clients` of both modules, and `dagger.lock`. `dagger generate -y` makes them again.
- The `.git` folder of the scratch folder.

## To run it again

1. Copy this folder to a place outside any repo, and run `git init` in the copy. Dagger finds no workspace without it.
2. Remove the ending `.txt` from each `.toml.txt` file.
3. Run `dagger generate -y`.
4. Run `./run.sh`.

No call needs a model key. `run.sh` unsets the model variables.
