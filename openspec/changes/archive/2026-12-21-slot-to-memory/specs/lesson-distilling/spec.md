# Spec Delta

## MODIFIED Requirements

### Requirement: The distiller refuses earlier lessons that it cannot read

Reading the earlier lessons SHALL fail, with an error that names the memory `recall`, when the content is not a JSON object with a list `lessons` of objects, when a lesson has no `id` that is a text, when two lessons have the same id, or when an entry of `links` or of `set_aside` lacks a field.

#### Scenario: Content that is not JSON is refused
- **WHEN** the content of the memory `recall` is a text that is not JSON
- **THEN** reading fails, and the error names the memory `recall`

#### Scenario: A lesson with no id is refused
- **WHEN** the second lesson of the bound revision has a text and no `id`
- **THEN** reading fails, and the error names the memory `recall`, the second lesson and the field `id`

#### Scenario: Two lessons with the same id are refused
- **WHEN** two lessons of the bound revision have the id `lesson-2`
- **THEN** reading fails, and the error names the memory `recall` and the id `lesson-2`

#### Scenario: A link with no record is refused
- **WHEN** an entry of `links` names a lesson and no record
- **THEN** reading fails, and the error names the memory `recall` and the list `links`

## REMOVED Requirements

### Requirement: The distiller reads the earlier lessons from its slot
**Reason**: The word slot is renamed to memory.
**Migration**: See the requirement "The distiller reads the earlier lessons from its memory" of this capability.

### Requirement: A run had a lesson when the revision that it bound holds the lesson
**Reason**: The word slot is renamed to memory.
**Migration**: See the requirement "A run had a lesson when the revision of its memory holds the lesson" of this capability.

## ADDED Requirements

### Requirement: The distiller reads the earlier lessons from its memory

The earlier lessons SHALL be the revision that the run bound to the memory `recall`. A memory that is bound to a name with no revision SHALL give no earlier lesson, no link and no record set aside. A revision with no list `links`, or with no list `set_aside`, SHALL be read as one with that list empty.

#### Scenario: A new name gives no earlier lesson
- **WHEN** the bundle names a project artifact for the memory `recall`, with no revision and no content
- **THEN** the distiller has no earlier lesson, no link and no record set aside

#### Scenario: A revision is read with its three lists
- **WHEN** the bound revision holds two lessons, one link and one record set aside
- **THEN** the distiller has the two lessons, the link and the record set aside

#### Scenario: A revision that a person wrote with lessons only is read
- **WHEN** the bound revision holds a list `lessons` whose lessons have an id and a text, and no other list
- **THEN** the distiller has those lessons, no link and no record set aside

### Requirement: A run had a lesson when the revision of its memory holds the lesson

A run of the frozen file SHALL count as a run that had a lesson when a memory that it bound names the project artifact that the distiller run bound to the memory `recall`, and the revision that the run bound holds a lesson with that id. Code SHALL read that revision from the file of its digest in the snapshot folder. A revision that code cannot read SHALL hold no lesson for the count.

#### Scenario: A run that bound a revision with the lesson had it
- **WHEN** a run bound revision 2 of the project artifact, and revision 2 holds `lesson-1`
- **THEN** the run had `lesson-1`

#### Scenario: A run that bound a revision before the lesson did not have it
- **WHEN** a run bound revision 1, and only revision 2 holds `lesson-3`
- **THEN** the run did not have `lesson-3`

#### Scenario: A run that bound no memory did not have the lesson
- **WHEN** a run of the frozen file bound no memory
- **THEN** the run had no lesson

#### Scenario: A run that bound another project artifact did not have the lesson
- **WHEN** a run bound a project artifact with another name, whose revision holds a lesson with the same id
- **THEN** the run did not have the lesson

#### Scenario: A revision that cannot be read holds no lesson
- **WHEN** a run bound a revision whose content is not JSON
- **THEN** the run had no lesson, and the count of every lesson is still computed

