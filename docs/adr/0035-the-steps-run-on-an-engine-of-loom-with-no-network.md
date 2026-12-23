# The steps run on an engine of Loom with no network

Status: that the network of a step has one way out was decided by the owner, 2026-12-21 and 2026-12-23. The form was decided by the agent, 2026-12-23, in the Towpath thread `closed-engine`, which builds it.

**Context.** The gateway checks and records each call that a step sends to it (ADR 0033), but a step could go round it. Dagger has no setting that takes the network from a step, and gives every container of its engine the network of the engine. The decision binds the engine that every run uses, how `loom` is built, and what a step module may do. The drivers, in order, are: no address answers a step but the gateway, every workflow still runs, Loom touches nothing that it did not make, and a run is as fast as before.

## Decided

1. **Loom starts a Dagger engine of its own, in a container with no network** (`docker run --network none`). What is not there cannot be got round, by a name, an address or another server of this computer.
2. **The one way out is a door.** The `loom` program also runs inside the container, as a relay. It leads each connection to a socket file on this computer, on which the running `loom` answers. The gateway stays a part of the kernel, and with no running `loom` nothing leaves the engine.
3. **The engine's own reads use an address that no container reaches.** Dagger hands a container only the proxy variables in upper case, and reads those in lower case itself. So the engine has a way to its images that a step cannot hold.
4. **Packages come in only while Loom builds a module.** Loom calls the constructors of the module and of the modules that it uses, before the function of the step. For that time a container may read from the Python package servers.
5. **The relay watches for tries to get past the door, and the journal names them.** It only watches. What closes the network is that there is none.
6. **A command in a step has no API of Dagger.** With that API a command could start containers and read what the engine reads. `loom check` reads the source of a step module and refuses a command that keeps it.
7. **The engine has limits of its own for its cache:** 20 GB at most, and less when the disk has under 10 GB free. Dagger keeps a fifth of the disk free. On a fuller disk that empties the cache after each step.

## Considered

- **A Docker network with no way out, and a second container as the door.** Rejected: three things to find, keep and remove, and the address of this computer on that network would still answer.
- **Rules of a firewall in the engine.** Rejected: a list of what is closed forgets something, and the engine writes rules of its own there.
- **One proxy address with a token for the engine and its containers.** Rejected: each container would hold the token, and could send code to a registry.
- **An engine for each run.** Rejected for now by the plan: each run would read its images again.

## Consequences

- Good: a step with no grant reaches nothing, whatever code it runs.
- Good: a first run on an empty engine took 12 to 21 seconds, and 17 to 20 on an open engine. A warm run took the same time on both.
- Bad: Loom needs Docker on Linux, and a `loom` that is built with `CGO_ENABLED=0`.
- Bad: while one step builds its module, another step that runs at that moment can read from the package servers too.
- Bad: the engine does not say which container belongs to which launch. When several run at once, the journal can name the wrong one for a try, and says so.
- Bad: the steps of runs at the same moment share the network inside the engine, as they do on any Dagger engine.
- Bad: the check of the commands reads the source, so a module that hides its call gets past it. A person writes the module, and a model chooses only what a command does. A remote module is not read.
- Confirmation: `internal/kernel/engine_integration_test.go` tries 13 ways out, on the closed engine and, as the control, on an open one.

## Review when

Dagger can take the network from a container, steps of different people share one computer, or Loom has to run on macOS or Windows.
