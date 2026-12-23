# Decisions of milestone 5

This file holds the decisions of milestone 5 that are no architectural decisions. The decisions were made on 2026-12-23 in the thread `gateway`. Each ends with who decided it.

1. **The connections of a person stand in `~/.config/loom/connections.json`.** It is outside every repo, so that no workflow brings its own account. `LOOM_CONNECTIONS` names another file. (By: agent.)
2. **A run with a grant that no connection covers does not start.** The kernel checks each call as well. A person learns of a missing connection at once and not in the third step. (By: agent.)
3. **An act has the name of what happens, such as `open-pull-request`.** The method and the address of a web API say it only to someone who knows that API. (By: agent.)
4. **A grant to push on a repo covers every branch, `main` too.** A workflow that means one branch names it, and `{run}` in the name gives each run its own. A rule that leaves `main` out would hide what the grant says. (By: agent.)
5. **What a connector does not know is refused,** and not passed on as an unknown act. (By: agent.)
6. **A reply of more than 64 MiB is not kept,** only its digest and size. A clone of a large repo would fill the store. (By: agent.)
7. **The list of prices is a file of the repo with its date,** and the entry of a call holds the prices as the list has them, with those for a long prompt, for fast mode and for the US. Which of them held is in the usage beside them. A sum is worked out by the reader, because a stored sum stays wrong when its formula was wrong. (By: agent, from the research note.)
8. **Only the first thing that changed since the call before is named.** The cache of a provider is read from the start of a request, so what comes after the first change does not matter to it. (By: agent, from the research note.)
9. **A grant may name every public host with `*`.** The model of the step `research` chooses its pages, so no list can be written before the run. The manifest then says openly that this step reads the whole web, and each read is on record. The other way was to leave that workflow on an open engine. (By: agent, in the thread `closed-engine`.)
10. **The closed engine is the default, and `DAGGER_ENGINE` alone opens nothing.** Whoever has that variable set for other work would run every step on an open network and not notice. (By: agent, in the thread `closed-engine`.)
11. **A run that lacks a grant which its workflow folder has by now waits.** The steps of a run are copied when it starts. `loom serve` says so and goes on with the next run. The other way was to give it the new grant quietly, but then the record of the run no longer says what it may do. (By: agent, in the thread `closed-engine`.)
