# run-abandon Specification

## Purpose

How a person ends an open run for good before it reaches its end: the command `loom abandon`, the stop request of a running run, the status `stopping`, and how `loom serve` honours a stop.

## Requirements

### Requirement: loom abandon ends an open run

`loom abandon <run> [--reason "<text>"]` SHALL end an open run for good. A ready, waiting or inside run SHALL end as `abandoned` at once, and the command SHALL print `<run>: abandoned at <state>`. A running run SHALL get a stop request, and the command SHALL print `<run>: stopping, loom serve ends it`. Both SHALL exit with 0. The command MUST refuse an unknown, an ended or a stopping run with exit 1 and a message on standard error, and change nothing.

#### Scenario: A waiting run is abandoned
- **WHEN** a run waits at the gate `plan`, and a person runs `loom abandon <run>`
- **THEN** the command prints `<run>: abandoned at plan` and exits with 0, and `loom status <run>` shows the status `abandoned`

#### Scenario: A ready run is abandoned
- **WHEN** a run is ready and no `loom serve` runs, and a person runs `loom abandon <run>`
- **THEN** the command prints `<run>: abandoned at <state>` and exits with 0, and the run is never launched

#### Scenario: An unknown run is refused
- **WHEN** a person runs `loom abandon` with a run id that the store does not hold
- **THEN** the command exits with 1, prints `run <run>: not found` on standard error, and the store is the same as before

#### Scenario: A command with no run is refused
- **WHEN** a person runs `loom abandon` with no run id, or with two
- **THEN** the command exits with 1, prints its usage line, and the store is the same as before

#### Scenario: An unknown flag is refused
- **WHEN** a person runs `loom abandon` with a flag other than `--reason`, or with `--reason` and no text after it
- **THEN** the command exits with 1, prints its usage line, and the store is the same as before

#### Scenario: A running run gets a stop request
- **WHEN** a run is running, and a person runs `loom abandon <run> --reason "wrong question"`
- **THEN** the command prints `<run>: stopping, loom serve ends it` and exits with 0, and the run's status is `stopping`

#### Scenario: An ended run is refused
- **WHEN** a person runs `loom abandon` on a run that is delivered
- **THEN** the command exits with 1, prints `run <run>: has ended as delivered` on standard error, and the run's row and journal are the same as before

#### Scenario: A stopping run is refused
- **WHEN** a person runs `loom abandon` on a run that is stopping
- **THEN** the command exits with 1, prints `run <run>: is already stopping` on standard error, and the run's row and journal are the same as before

### Requirement: The end of an abandoned run says who ended it and why

The `loom.run.end` entry of a run that a person ended SHALL hold the status `abandoned`, who asked (`cli` for `loom abandon`, `viewer` for the viewer) and the reason when the person gave one. The end entry of a run that its workflow ended SHALL hold the status alone, as before.

#### Scenario: The end entry names the command line and the reason
- **WHEN** a person runs `loom abandon <run> --reason "no longer needed"` on a waiting run
- **THEN** the run's last journal entry is `loom.run.end` with the status `abandoned`, who asked `cli` and the reason `no longer needed`

#### Scenario: An abandon with no reason holds no reason
- **WHEN** a person runs `loom abandon <run>` on a waiting run with no `--reason`
- **THEN** the run's `loom.run.end` entry holds the status `abandoned` and who asked `cli`, and no reason

#### Scenario: A run ended by its workflow names no one
- **WHEN** a step ends with an outcome that its `on` map does not hold, and the run ends as `abandoned`
- **THEN** the run's `loom.run.end` entry holds the status `abandoned` and no one who asked

### Requirement: A stop request marks a running run as stopping

A stop request SHALL set a running run's status to `stopping` and write a `loom.stop_request.start` entry, with who asked and the reason when given, in one transaction. A stopping run SHALL be open and not final: `loom serve` ends it. `loom status` SHALL show the status `stopping`.

#### Scenario: The stop request is recorded with the status
- **WHEN** a person runs `loom abandon <run> --reason "too slow"` on a running run
- **THEN** the run's status is `stopping`, and its last journal entry is `loom.stop_request.start` with who asked `cli` and the reason `too slow`

#### Scenario: loom status shows a stopping run
- **WHEN** a run is stopping, and a person runs `loom status` and `loom status <run>`
- **THEN** both show the run with the status `stopping`

### Requirement: loom serve cuts the launch of a stopping run

While `loom serve` launches a step of a run, it SHALL read the run's status at its poll interval. When the run is stopping, `loom serve` SHALL cut the launch as the launch timeout does, and end the run as `abandoned` with no new launch. The `loom.run.end` entry SHALL hold who asked and the reason, as the run's stop request holds them.

#### Scenario: A running step is cut
- **WHEN** a step of a run is at work under `loom serve --poll 1s`, and a person runs `loom abandon <run> --reason "wrong question"`
- **THEN** the launch is cut within about one poll interval, the run ends as `abandoned`, its `loom.run.end` entry holds who asked `cli` and the reason `wrong question`, and the step is not launched again

#### Scenario: A cut launch leaves no retry
- **WHEN** `loom serve` has cut the launch of a stopping run
- **THEN** the run's journal holds no `loom.retry` entry for that launch, and `loom serve` goes on with the next ready run

#### Scenario: A failed read of the run's status during a launch stops serve
- **WHEN** `loom serve` cannot read the status of the run whose launch it watches
- **THEN** it reads no more for that launch, writes the launch's result as usual, and then stops with the error of the read

### Requirement: loom serve ends each stopping run when it starts

When `loom serve` starts, it SHALL end each stopping run as `abandoned`, with no launch, and with who asked and the reason of the run's stop request in its `loom.run.end` entry.

#### Scenario: A stop asked while no serve runs
- **WHEN** a run was left running by a `loom serve` that ended, a person runs `loom abandon <run>`, and then `loom serve` starts
- **THEN** the run ends as `abandoned` with no new launch, and its `loom.run.end` entry holds who asked and the reason of its stop request

#### Scenario: Only a stopping run is ended as stopped
- **WHEN** the kernel ends as stopped a run that is ready, running, waiting or ended
- **THEN** it gets an error, and the run's row and journal are the same as before

#### Scenario: A stopping run with no stop request is still ended
- **WHEN** the kernel ends as stopped a stopping run whose journal holds no `loom.stop_request.start` entry
- **THEN** the run ends as `abandoned`, and its `loom.run.end` entry names no one who asked and holds no reason

### Requirement: A run ends once, with its row and its journal in step

Every end of a run SHALL set its status and write its one `loom.run.end` entry in one transaction. A run that has ended SHALL take no further end, stop request, answer or step result. When a run ended under `loom serve`, serve SHALL leave it alone and go on. When a step ends or a launch fails while its run is stopping, the run SHALL end as `abandoned`, and the step's result SHALL NOT be applied.

#### Scenario: An abandoned run has one end
- **WHEN** a person abandons a waiting run
- **THEN** its row says `abandoned`, and its journal holds exactly one `loom.run.end` entry, the last one

#### Scenario: An abandoned gate takes no answer
- **WHEN** a person abandons a run that waits at a gate, and then runs `loom answer <run> approve`
- **THEN** the answer is refused because the run is not waiting for an answer, and the run stays `abandoned`

#### Scenario: A run abandoned before its launch is left alone
- **WHEN** `loom serve` has picked a ready run, and a person abandons the run before serve records the launch
- **THEN** `loom serve` records no launch for that run, does not stop, and goes on with the next ready run, and the run's journal holds one `loom.run.end` entry

#### Scenario: The stop wins over a step that ends
- **WHEN** a step returns a valid envelope after a person asked to stop its run
- **THEN** the run ends as `abandoned`, its journal holds no end record of that step and one `loom.run.end` entry, no revision of the envelope is added, and the run does not enter the next step

#### Scenario: A launch that fails while the run is stopping ends the run
- **WHEN** a launch returns no valid envelope after a person asked to stop its run
- **THEN** the run ends as `abandoned`, its journal holds no `loom.retry` entry for that launch, and the step is not launched again
