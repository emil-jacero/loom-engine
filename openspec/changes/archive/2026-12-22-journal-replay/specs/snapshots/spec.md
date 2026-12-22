# Spec Delta

## ADDED Requirements

### Requirement: A snapshot holds the model call entries with no body

The journal file of a listed run SHALL hold its `loom.model_call.start` and `loom.model_call.end` entries like any other journal record, with the digests and the sizes of their bodies. The folder SHALL hold no request body and no reply body of a model call.

#### Scenario: The call entries are in the snapshot without their bodies
- **WHEN** a listed run made one model call before the freeze
- **THEN** its journal file holds the start entry and the end entry of that call with their digests, and no file of the folder holds the request body or the reply body
