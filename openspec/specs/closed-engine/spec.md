# closed-engine Specification

## Purpose

The Dagger engine that Loom runs its steps on: how it is started and taken away, why a step on it has one way out, and how a person chooses another engine.

## Requirements

### Requirement: Loom starts an engine of its own

The kernel SHALL run each step and each page on a Dagger engine that Loom started, in a container with a name and a label of its own. It SHALL start the engine when the first launch needs it, and SHALL use a running one again. When Dagger or the way the engine is made has changed, it SHALL make the container anew and keep its volume, and SHALL refuse to do so while another process uses the engine.

#### Scenario: The second run finds the engine
- **WHEN** a run has ended and another one starts
- **THEN** the second run uses the same container, and the container was not started again

### Requirement: An engine that stopped is started again

When the engine stops while a `loom` process uses it, a launch under way SHALL fail without waiting for its time limit, and the next launch SHALL start the engine again. The kernel SHALL get the engine ready before it counts a launch. When the engine cannot start, the kernel SHALL end with the reason and leave the run as it is.

#### Scenario: The engine stops while nothing runs
- **WHEN** a person stops the container of the engine under a running `loom serve`, and then starts a run
- **THEN** the run goes through, and none of its launches failed

#### Scenario: The engine stops during a launch
- **WHEN** the container of the engine stops while a step runs
- **THEN** one launch fails, and the second one goes through on the engine that was started again

### Requirement: A run from before its grant is not lost

The kernel SHALL NOT launch a step with no grant on the closed engine when the workflow folder has a grant for that step now, or when the folder cannot be read and the run began before Loom recorded the engine of a run. It SHALL leave the run as it is, go on with the next run, and say on standard error how a person finishes it.

#### Scenario: A run that waited at its gate during the update
- **WHEN** a person approves a run of `deep-research` that began before the update, and runs `loom serve`
- **THEN** the run is not launched and no launch is counted, and a line names the run and `LOOM_ENGINE=open`

### Requirement: Loom touches no engine that it did not start

Loom SHALL start, stop, change or remove only a container and a volume that carry its label. When a container or a volume of the same name has no such label, the command SHALL fail and leave it as it is.

#### Scenario: Another container has the name
- **WHEN** a container named `loom-engine` exists that Loom did not make, and a person runs `loom engine start` or `loom engine remove`
- **THEN** the command fails and names the container, and the container is as it was

### Requirement: One command shows, starts and removes the engine

`loom engine` SHALL show the engine, `loom engine start` SHALL start it, and `loom engine remove` SHALL remove the container, the volume and the files of the engine. The command SHALL refuse to remove an engine that a running process uses.

#### Scenario: Nothing is left
- **WHEN** a person runs `loom engine remove`
- **THEN** the container, its volume and its folder are gone, and every other container and volume is as it was

### Requirement: A step has one way out

The engine SHALL have no network. A step SHALL reach the outside only through the gateway, at the addresses that its launch got. No name outside SHALL be resolved, and no address outside the engine SHALL answer, also none of this computer. The containers that run on the engine at the same moment share a network inside it, and can reach each other there.

#### Scenario: A step tries to get out
- **WHEN** a step opens a page by its name, a plain address, a name server, another server of this computer, a package server and the address of the engine's own reads
- **THEN** none of them answers, and the journal holds the tries as calls with the outcome `refused`

### Requirement: The journal says what a step tried

A try to reach an address or a name past the gateway SHALL be in the journal as an entry `loom.outside_call` with the outcome `refused`, once for each address or name of a launch, and at most 100 for a launch. The entry SHALL be in the journal of the launch that the container ran for. When that is not known, and several launches use the engine at that moment, the entry SHALL say that it may have been another one.

#### Scenario: A name that no grant holds
- **WHEN** a step asks for the address of `example.com`
- **THEN** it gets no answer, and the journal of its run names `example.com`

#### Scenario: Two runs at once
- **WHEN** a step of one run asks a package server for a page while another `loom` builds a module
- **THEN** the refusal is in the journal of the first run, and the journal of the other one does not name it

### Requirement: A command cannot reach the API of Dagger

`loom check` and `loom start` SHALL refuse a step module that runs a command without turning Dagger's own API off for it, and one that calls such a module through a generated client. It SHALL read Python, Go, TypeScript and JavaScript, and follow only the generated clients of Python. A module that is not on this computer is not checked. The builtin tool `DangEval` SHALL be refused, because a model reaches that API through it.

#### Scenario: A module that forgets it
- **WHEN** a Python step module calls `with_exec` without `disable_dagger_in_dagger=True`
- **THEN** `loom check` fails and names the file, the line and the argument

### Requirement: The engine reads images through the gateway

The engine SHALL read only through the gateway. It SHALL read images from the hosts that Loom lists and those that `LOOM_ENGINE_HOSTS` adds. From GitHub it SHALL read only while the kernel builds a module, for a page, and for a step whose module is not on this computer. Each read SHALL be in the journal, with the engine as its actor.

#### Scenario: The code of a module asks the engine
- **WHEN** the code of a step module has the engine read a page of `github.com`, and no module is being built
- **THEN** the read fails, and the journal holds it as refused

#### Scenario: Another loom process was killed
- **WHEN** a `loom` process was killed while it built a module, and the engine reads an image for another one
- **THEN** the read goes through the process that still runs

### Requirement: Packages come in only for the build of a module

The kernel SHALL build the module of a step, and each module that its Python clients name, before the function of the step runs. It SHALL build a module that another one calls in the form in which the launch loads it, so that the launch reads no package, however long ago the build was. The containers of that build SHALL read packages only from `pypi.org` and `files.pythonhosted.org`. The containers that build a called module SHALL count to the build that they are part of. No other container SHALL read there without a grant, also not one for which the engine names no launch and no build. Each read SHALL be in the journal, with the engine as its actor.

#### Scenario: The first run on an empty engine
- **WHEN** a run starts on an engine that has no image and no package yet
- **THEN** the module is built and the step runs, and the journal holds each read with its host

#### Scenario: A step while another module is built
- **WHEN** a step with no grant asks `pypi.org` for a page while the kernel builds the module of another step
- **THEN** the step gets no page, and the build reads its packages

#### Scenario: The engine dropped a module from its cache
- **WHEN** the engine dropped what it built, to make room, while `loom serve` runs
- **THEN** the next step still goes through, because its module is built again

#### Scenario: A step calls a module that was built long ago
- **WHEN** the module of a step calls another module, and the engine did nothing since their build for longer than the installer keeps the index of the packages
- **THEN** the step goes through, and its launch reads no package

#### Scenario: Only the called module still has to be built
- **WHEN** the engine still holds the module of a step, it never built the module that this one calls, and the installer holds no index of the packages any more
- **THEN** the build reads the packages of the called module, and none of its reads is refused

### Requirement: A person can choose the open engine

With `LOOM_ENGINE=open` the kernel SHALL use the engine that Dagger uses, and SHALL say on standard error that the network is not closed, for a page as for a step. `DAGGER_ENGINE` alone SHALL NOT change the engine, and the kernel SHALL say that it does not use it.

#### Scenario: A run on the open engine
- **WHEN** a person starts `loom serve` with `LOOM_ENGINE=open`
- **THEN** the journal of the run holds the entry `loom.engine` with the network `open`, and `loom status` says that the network was not closed, also when a later launch ran on the closed engine
