# closed-engine Specification

## Purpose

The Dagger engine that Loom runs its steps on: how it is started and taken away, why a step on it has one way out, and how a person chooses another engine.

## Requirements

### Requirement: Loom starts an engine of its own

The kernel SHALL run each step and each page on a Dagger engine that Loom started, in a container with a name and a label of its own. It SHALL start the engine when the first launch needs it, and SHALL use a running one again. When Dagger or the way the engine is made has changed, it SHALL make the container anew and keep its volume, and SHALL refuse to do so while another process uses the engine.

#### Scenario: The second run finds the engine
- **WHEN** a run has ended and another one starts
- **THEN** the second run uses the same container, and the container was not started again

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

The engine SHALL have no network. A step SHALL reach the outside only through the gateway, at the addresses that its launch got. No name SHALL be resolved, and no other address SHALL answer, also none of this computer and none of another container.

#### Scenario: A step tries to get out
- **WHEN** a step opens a page by its name, a plain address, a name server, another server of this computer, a package server and the address of the engine's own reads
- **THEN** none of them answers, and the journal holds the tries as calls with the outcome `refused`

### Requirement: The journal says what a step tried

A try to reach an address or a name past the gateway SHALL be in the journal as an entry `loom.outside_call` with the outcome `refused`, once for each address or name of a launch, and at most 100 for a launch. When several launches use the engine at that moment, the entry SHALL say that it may have been another one.

#### Scenario: A name that no grant holds
- **WHEN** a step asks for the address of `example.com`
- **THEN** it gets no answer, and the journal of its run names `example.com`

### Requirement: A command cannot reach the API of Dagger

`loom check` and `loom start` SHALL refuse a local step module that runs a command without turning Dagger's own API off for it. The builtin tool `DangEval` SHALL be refused, because a model reaches that API through it.

#### Scenario: A module that forgets it
- **WHEN** a Python step module calls `with_exec` without `disable_dagger_in_dagger=True`
- **THEN** `loom check` fails and names the file, the line and the argument

### Requirement: Images and packages come through the gateway

The engine SHALL read images, modules and files only through the gateway, from the hosts that Loom lists and those that `LOOM_ENGINE_HOSTS` adds. A container with no address of its own SHALL read packages only from `pypi.org` and `files.pythonhosted.org`, and only while the kernel builds a module. The kernel SHALL build the module of a step, and each module that its clients name, before the function of the step runs. Each read SHALL be in the journal, with the engine as its actor.

#### Scenario: The first run on an empty engine
- **WHEN** a run starts on an engine that has no image and no package yet
- **THEN** the module is built and the step runs, and the journal holds each read with its host

### Requirement: A person can choose the open engine

With `LOOM_ENGINE=open` the kernel SHALL use the engine that Dagger uses, and SHALL say on standard error that the network is not closed. `DAGGER_ENGINE` alone SHALL NOT change the engine, and the kernel SHALL say that it does not use it.

#### Scenario: A run on the open engine
- **WHEN** a person starts `loom serve` with `LOOM_ENGINE=open`
- **THEN** the journal of the run holds the entry `loom.engine` with the network `open`, and `loom status` says that the network was not closed, also when a later launch ran on the closed engine
