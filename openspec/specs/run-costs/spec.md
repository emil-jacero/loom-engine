# run-costs Specification

## Purpose

What runs cost: how Loom works it out from the model calls of a run, what it says when it cannot know, and how a program asks for the cost of several runs, such as to hold a budget. Loom holds no budget itself.

## Requirements

### Requirement: The cost of a run is worked out from its model calls

The cost of a run SHALL be the sum over the end entries of its model calls, each at the list prices that its entry holds, by the usage that its entry holds. The usage SHALL choose between the prices of the model: for a long prompt, for fast mode, and for a call that stays in the US. The cost SHALL be worked out when it is asked for, and SHALL be stored nowhere.

#### Scenario: A call with every kind of token
- **WHEN** a call reads tokens from the cache, writes some for five minutes and some for one hour, and gives an output
- **THEN** each kind of token is paid at its own price

#### Scenario: A long prompt that is mostly cached
- **WHEN** a model has other prices for a prompt of more than 100,000 tokens, and a call has 20,001 plain tokens and 80,000 from the cache
- **THEN** the prices for a long prompt hold for the whole call

### Requirement: A cost that is not known is said to be so

When the cost of one call is not known, `cost` SHALL be `null` and never 0, `known_cost` SHALL be the sum of the calls whose cost is known, and `unknown` SHALL say for each model how many calls it is and why.

#### Scenario: A model with no price
- **WHEN** a run made one call to a model of the list and two to a model that the list does not name
- **THEN** `cost` is `null`, `known_cost` is the cost of the first, and `unknown` names the other model with two calls

### Requirement: Loom says when it cannot know what a call cost

The cost SHALL be not known for a model with no price in the list, an entry with no prices or no usage, a reply that broke off, a call with no reply after it was sent, a call that was not made at list price, and a web search by the provider. An error reply, and a model API that could not be reached, SHALL cost nothing.

#### Scenario: Loom stopped in the middle of a call
- **WHEN** a step was launched again or has ended, and a call of its earlier launch has no end
- **THEN** the cost of that call is not known, also while the run works

#### Scenario: A run from before model calls were recorded
- **WHEN** a step of the run holds conversations, and ended before the first model call that the store holds
- **THEN** the cost of the run is not known, and is not 0

#### Scenario: A reply that broke off
- **WHEN** a streamed reply ends before the model API has counted its output
- **THEN** the cost of the call is not known, and is not worked out from the part that arrived

### Requirement: A run says what it cost so far

For a run at work the cost SHALL be the sum of the calls that have ended, and `open_calls` the number of those that have not. In a run that has ended, a call with no end entry SHALL count as one whose cost is not known.

#### Scenario: A run between two calls
- **WHEN** one call of a run has ended and another is under way
- **THEN** the cost is that of the first call, and `open_calls` is 1

### Requirement: The cost of several runs is asked for in one call

`GET /api/costs` SHALL answer the sum over the runs and a row for each run, the newest first. `run` SHALL keep one run, `started_by` the runs that an actor of a kind, or of a kind and a name, started, and `since` the runs that were started at that time or later. An unknown run SHALL be answered with 404, and a query that is not well formed or that Loom does not know with 400.

#### Scenario: What an automation cost today
- **WHEN** a program asks with `started_by=automation:new advisories` and `since` at midnight
- **THEN** it gets the sum over the runs of that automation that were started since then, and no other run

#### Scenario: A misspelled question
- **WHEN** a program asks with `startedby` in place of `started_by`
- **THEN** it is answered with 400, and not with the cost of every run

### Requirement: The cost of a run holds that of its inner runs

The cost of a run SHALL hold the cost of every run inside it, at any depth. An inner run SHALL have no row of its own, unless `run` names it.

#### Scenario: A run that starts others
- **WHEN** an automation started a run, and a step of that run started two more
- **THEN** the answer has one row, with the calls of all three

### Requirement: A person sees the cost of a run

`loom status <run>` SHALL show the cost of a run that called a model.

#### Scenario: A finished run
- **WHEN** a person runs `loom status` for a run with one model call
- **THEN** a line gives its cost in dollars and the number of calls
