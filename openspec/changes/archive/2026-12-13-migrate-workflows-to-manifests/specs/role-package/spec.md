# role-package Specification

## REMOVED Requirements

### Requirement: A module that imports the package asks its model what it asked before

**Reason**: The research module is gone. It is now the three step modules `scope`, `research` and `write` of `workflows/deep-research`, so the requirement and its scenario name a module that no longer exists.

**Migration**: The requirement "The deep-research step modules ask their model what they asked before" holds the same rule for the three step modules.

## ADDED Requirements

### Requirement: The deep-research step modules ask their model what they asked before

The step modules `scope`, `research` and `write` of `workflows/deep-research` SHALL take the conversation with the model, the check of a reply and the reader of the lesson texts from the package. The move SHALL NOT alter what a model is asked, how a reply is checked, or what a step returns.

#### Scenario: The prompts of the deep-research roles stay the same
- **WHEN** the prompts of the roles `scope`, `research` and `write` are built for the bundle that the tests of the three step modules pin
- **THEN** each prompt equals the prompt that the role built before the move

#### Scenario: The deep-research roles still read the lessons
- **WHEN** the bundle holds the slot `recall` with two lessons that have a text
- **THEN** the prompt of each of the three roles holds both texts, the first before the second

#### Scenario: A deep-research step module still runs on a local Dagger engine
- **WHEN** the step module `workflows/deep-research/modules/scope` is launched on a local Dagger engine, with the stand-in for the model API
- **THEN** the step ends with the outcome `done`, and its output holds the plan of the reply
