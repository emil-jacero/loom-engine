# Evidence 02: the kernel's call style starts a page

A throwaway prototype of 2026-11-27. It is evidence, not product code. No command of the repo loads it.

**Question.** Can the kernel's own call style, `dagger api call`, keep a module function's service up, hand it a file, take a result back through a listener of the host, and stop it?

**Finding.** Yes, with `up --ports <host>:<container>` after the function. A listener of the host that is passed as a service argument gets the result with its token. A file argument arrives. Killing the process group closes the host port at once. Two limits: `up` listens on all network interfaces and cannot be limited to `127.0.0.1` in Dagger v1.0.0-beta.28, and a new module is ignored until the workspace `dagger.toml` names it.

**Files.** `prototype.md` is the prototype's own note, with every command and its output, and the follow-up on the listen address. `module/src/page/` is the stand-in page. `listener.py` is the host listener. The `run-*.sh` and `h4*.sh` scripts are the runs, and the `.out` and `cb-*.txt` files are their output.

**Left out.** The generated Dagger SDK and client folders of the module, and `dagger.lock`. Three files have `.txt` added to their names, so that Dagger and Python tools do not read them as a workspace or a project: `dagger.toml.txt`, `module/dagger-module.toml.txt` and `module/pyproject.toml.txt`. To run the prototype again, copy the folder outside the repo, remove `.txt` from those three names, move `module/` to `modules/page/`, and run `dagger generate -y`.
