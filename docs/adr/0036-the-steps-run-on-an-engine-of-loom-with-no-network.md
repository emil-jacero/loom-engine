# The steps run on an engine of Loom with no network

Status: that the network of a step has one way out was decided by the owner, 2026-12-21 and 2026-12-23. The form was decided by the agent, 2026-12-23, in the Towpath thread `closed-engine`, which builds it.

**Context.** The gateway checks and records each call that a step sends to it (ADR 0033), but a step could go round it. Dagger has no setting that takes the network from a step, and gives every container of its engine the network of the engine. The decision binds the engine that every run uses, how `loom` is built, and what a step module may do. The drivers, in order, are: no address answers a step but the gateway, every workflow still runs, Loom touches nothing that it did not make, and a run is as fast as before.

## Decided

1. **Loom starts a Dagger engine of its own, in a container with no network** (`docker run --network none`). What is not there cannot be got round, by a name, an address or another server of this computer.
2. **The one way out is a door.** The `loom` program also runs inside the container, as a relay. It leads each connection to a socket file on this computer, on which the running `loom` answers. The gateway stays a part of the kernel, and with no running `loom` nothing leaves the engine.
3. **The engine's own reads use an address that no container reaches.** Dagger hands a container only the proxy variables in upper case, and reads those in lower case itself. So the engine has a way to its images that a step cannot hold.
4. **Packages come in only for the build of a module.** Loom calls the constructors of the module and of the modules that it uses, before the function of the step. The containers of that build may read from the Python package servers, and no other container. The modules that the module of a step calls are built by a call from a small module, which Loom puts beside a copy of their files (2026-12-25). Dagger keeps what it built for a called module apart from what it built for the same module loaded on its own. So the launch had to install its packages again, which no container of a launch may do. It went unseen for ten minutes after a build, in which the installer still held the index of the packages.
5. **The relay knows for whom a container runs.** Dagger hands the trace id of a `dagger` command on to each container that it starts for it. So Loom gives each launch and each build a trace id of its own, and the relay reads it where the engine wrote it down, which no container can see. Dagger does not hand it on through the session that a container of a build uses. So the small module that builds the called modules gives that session the trace of its own build, and reads nothing when it got none (2026-12-25). Without it, the containers of a called module had no trace, and their packages were refused.
6. **The relay watches for tries to get past the door, and the journal names them.** It only watches. What closes the network is that there is none.
7. **A command in a step has no API of Dagger.** With that API a command could start containers and have the engine read for it. `loom check` reads the source of a step module, and of the modules that it calls, and refuses a command that keeps it. For the same reason a model gets no `DangEval`, the tool of Dagger that runs code there.
8. **The engine reads images from a fixed list of hosts, and a person can add to it** with `LOOM_ENGINE_HOSTS`. It reads from GitHub only when a module or a program of a page comes from there. With no list, the code of a module could read any page through the engine.
9. **The engine has limits of its own for its cache:** 20 GB at most, and less when the disk has under 10 GB free. Dagger keeps a fifth of the disk free. On a fuller disk that empties the cache after each step.

## Considered

- **A Docker network with no way out, and a second container as the door.** Rejected: three things to find, keep and remove, and the address of this computer on that network would still answer.
- **Rules of a firewall in the engine.** Rejected: a list of what is closed forgets something, and the engine writes rules of its own there.
- **One proxy address with a token for the engine and its containers.** Rejected: each container would hold the token, and could send code to a registry.
- **Packages for every container while something is built.** Tried first, and rejected: a step that ran beside a build could read from the package servers, and the journal counted it to the build.
- **A grant for the package servers in the launch, or a longer time for the build,** so that a called module can install its packages there. Rejected: a step could then read there too.
- **A lock file in each called module,** which the installer follows without the index. Rejected: it holds only for a module that has one, and the next module would fail in the same way after ten minutes.
- **An engine for each run.** Rejected for now by the plan: each run would read its images again.

## Consequences

- Good: no command in a step reaches the outside without a grant, whatever command a model chooses.
- Good: a first run on an empty engine took 12 to 21 seconds, and 17 to 20 on an open engine. A warm run took the same time on both.
- Bad: Loom needs Docker on Linux, and a `loom` that is built with `CGO_ENABLED=0`.
- Bad: the code of a step module, which a person writes, can have the engine read from the hosts of its images at any time, and from GitHub while a module is built. The journal names the host of each read, and not what was read. Data can leave with it.
- Bad: the engine does not say for which launch it reads something itself. When several run at once, the journal can count such a read to the wrong one, and says so when it was refused.
- Bad: when two `loom` processes build the same module at the same moment and the first is stopped, the build of the second can fail and has to be started again.
- Bad: the steps of runs at the same moment share the network inside the engine, as they do on any Dagger engine. A step that opens a port there can be reached by a step of another run.
- Bad: Loom depends on where Dagger keeps the description of a container. When a new version moves it, no build gets its packages, and the tests show it.
- Bad: a build calls a module through the API of Dagger inside a container. Only the `loom` program runs in that container, with no command of the module or of a model, and it ends with the build.
- Bad: Loom finds the modules that a module calls by its Python clients, in a folder on this computer. What a module in another language calls, or a module from elsewhere, is not built before the launch, and gets no packages in it. A called module from elsewhere is built as its address says, and not at the commit that the client pins.
- Bad: the check of the commands reads the source, so a module that hides its call gets past it. A person writes the module, and a model chooses only what a command does. It reads Python, Go, TypeScript and JavaScript, and follows only the clients of Python. The source of a remote module is not read at all.
- Confirmation: `internal/kernel/engine_integration_test.go` tries 13 ways out, on the closed engine and, as the control, on an open one. It also runs a step beside a build. `internal/kernel/module_build_integration_test.go` takes the index of the packages away between a build and its launch, and between the build of a step module and that of the module that it calls.

## Review when

Dagger can take the network from a container, steps of different people share one computer, or Loom has to run on macOS or Windows.
