# A Python package that two Dagger modules share (PROTOTYPE, throwaway)

A prototype from the explore of `add-recall`, 2026-11-29, on Dagger v1.0.0-beta.28. It is throwaway code and no part of Loom.

## Hypothesis

Two Dagger modules of one workspace import one Python package that lives beside them, outside the folder of each module, through a path source of uv in the `pyproject.toml` of each module.

## Setup

Copied from loom-engine at 20d2f59: the python-sdk pin of `dagger.toml`, and the shape of a module's `pyproject.toml`. `git init` in this folder, then `dagger generate -y` once. The package is `modules/role` (`loom_role`), with a `pyproject.toml` of its own and no dependency. Each of `modules/one` and `modules/two` names it as a dependency, with `loom-role = { path = "../role" }` under `[tool.uv.sources]`. No module has a `uv.lock`, as in loom-engine. The package imports `dagger` and `dagger_clients.core` at its top, as `chat.py` of `modules/research` does.

## Run

`./run.sh`

## Outcome

1. `dagger api call --silent -m $PWD/modules/one hello` printed `shared v1 says hello to one | QueryError Query`, and the same call on `modules/two` printed `shared v1 says hello to two | QueryError Query`. Both modules imported the package, and the package used the SDK and the generated core client of the module that imported it.
2. After `sed -i 's/shared v1/shared v2/' modules/role/src/loom_role/__init__.py`, both calls printed `shared v2 ...`, in 2.85 s and 2.75 s. An edit of the package reaches both modules on the next call, with no `dagger generate`.
3. The same call from an empty folder, with the absolute path of the module after `-m`, printed the same line. The kernel calls Dagger that way.
4. `PYTHONPATH=modules/role/src python3 -c "import loom_role"` fails with `ModuleNotFoundError: No module named 'dagger'`. A file that imports the SDK at its top is not importable in a plain unit test. A file that imports nothing of the SDK, as `role.py` of `modules/research`, has to stay importable on its own.

Why it works, read in `modules/research/sdk/entrypoint/` of loom-engine: `build.dang` mounts the whole context of the module "so relative paths resolve", and `workspace_reader.py` follows each `path` under `[tool.uv.sources]` and adds it to the files that the install of the dependencies reads.

Not tested: a module with a `uv.lock`, and a package outside the git folder of the workspace.

Hypothesis held. Two modules imported one package from `../role`, and an edit of it reached both on the next call.
