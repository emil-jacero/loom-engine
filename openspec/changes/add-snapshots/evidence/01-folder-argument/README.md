# Evidence 01: a folder as an argument of a module function

A prototype from the explore of `add-recall`, 2026-11-28, on Dagger v1.0.0-beta.28. It is throwaway code and no part of Loom. Nothing in the repo loads it.

## The question

Does `dagger api call` hand a folder of the host to a module function, as it hands the bundle file today? The design of `add-snapshots` rests on it.

## The verdict

Yes. `prototype.md` holds the five hypotheses, the commands and the output that decides each one. In short:

- `--records <absolute host folder>` gives the function an argument of the type `Directory`. The function lists it and reads a file in it.
- A folder of 22 files and 32 MB took 3.48 s on the first call and 0.71 s on the second.
- A function with `cache="never"` saw a changed file on the next call.
- An object of a second module with a `Directory` field read a file of the folder and returned a cut.
- `with_tools` took that object and listed its functions as tools, with no model call.

## The files

- `prototype.md`: the note of the prototype, as it was written.
- `run.sh`: the three calls.
- `make-records.py`: makes the `records` folder that the calls read.
- `modules/distill` and `modules/recs`: the two scratch modules.
- `dagger.toml.txt` and `dagger_full.toml.txt`: the workspace file before and after the client of `recs` was added.

## What was left out

- The `records` folder, 32 MB of made-up text. `make-records.py` makes it again. The script of the prototype was not kept in the scratch folder, so this one was written again from the note. The words differ, and the sizes and the markers match.
- The generated folders `sdk` and `clients` of both modules, and `dagger.lock`. `dagger generate -y` makes them again.
- The `.git` folder of the scratch folder.

## To run it again

1. Copy this folder to a place outside any repo, and run `git init` in the copy. Dagger finds no workspace without it.
2. Remove the ending `.txt` from each `.toml.txt` file. Use `dagger.toml` first.
3. Run `dagger generate -y`. Then replace `dagger.toml` by `dagger_full.toml`, and run `dagger generate -y` twice.
4. Run `python3 make-records.py`, then `./run.sh`.

No call needs a model key. `run.sh` unsets the model variables, and its last call sets a stand-in key and an address that nothing listens on.
