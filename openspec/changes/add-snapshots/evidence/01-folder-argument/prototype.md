# Directory argument from a host folder (PROTOTYPE, throwaway)

## Hypothesis
`dagger api call -m <module> <fn> --records <host folder>` hands a function a Directory that it can list and read, pass to a second module's object, and that follows host changes; and `llm.with_tools(<that object>)` lists the object's functions as tools without a model call.

## Setup
Copied from loom-engine @ 4c44db0: dagger.toml (python-sdk pin), the pyproject shape of modules/tools. `git init` was needed in this folder, or Dagger finds no workspace. Modules: modules/recs (object `Recs`, field `records: Directory`, functions `snippet`, `names`), modules/distill (functions h1, h3, h5). Generate in two stages: first without the client of recs (a client for a module not yet generated fails: "the schema attributes nothing to the client"), then add `clients = ["./modules/recs"]` to the distill scope plus the `dagger-clients-recs` lines in its pyproject, then `dagger generate -y` twice. Do not put `[entrypoint]` in dagger-module.toml by hand. Make records/ with 20 x 1.65 MB synthetic text files (run-NN.log, a NEEDLE_n marker in the middle) and a.json, b.json (code in the transcript; 32 MB total).

## Run
`./run.sh` (all dagger commands run with the Anthropic variables unset, except H5).

## Outcome
H1: `dagger api call --silent -m $M h1 --records $PWD/records --name run-03.log` printed `{"n": 22, "first": ["a.json", "b.json", "run-00.log"], "read": {"len": 1650051, "head": "delta plan gamma result delta step plan "}}`. Hypothesis held. A Directory arrived; entries() and file().contents() worked.

H2: first call 3.48 s wall (with upload of 32 MB), second identical call 0.71 s. Hypothesis held (numbers recorded; the step function was cache="never" and still ran, the upload was reused).

H3: `h3 --records ... --name run-05.log --word NEEDLE_5` returned "run-05.log: 1650054 chars, hit at 825023" and the cut, via recs(records).snippet() through the generated client, 3.60 s. Hypothesis held.

H4: after `sed -i s/NEEDLE_5/CHANGED_X/ records/run-05.log` the same call said "no hit for 'NEEDLE_5' ... (1650055 chars)" and a search for CHANGED_X hit at 825023. A prepend to a.json showed up as `"head":"ZZZ-new-head\n{\"a\":1}"`. Hypothesis held, with cache="never" on the step function. (Not tested: without it.)

H5: with the stand-in key and base URL 127.0.0.1:9, `core().llm(model="claude-opus-5-5").with_tools(desk)` accepted the object and `await llm.tools()` returned the docs of `names` and `snippet` with JSON schemas, no model call. Without `except_`, Dagger's built-in tools (ListSkills, ReadSkill, FindArtifacts, DangCheck, DangEval, ReadLogs, ...) are listed too. Hypothesis held.
