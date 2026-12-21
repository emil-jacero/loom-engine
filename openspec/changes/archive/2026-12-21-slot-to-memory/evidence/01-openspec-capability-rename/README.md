# Can a change rename a whole spec in OpenSpec 2.1.1?

**Question.** The spec `workflow-slots` should become `workflow-memory`. OpenSpec deltas have RENAMED for a requirement, not for a capability. Does archive accept a change that removes every requirement of one capability and adds them to a new one?

**Check.** A throwaway OpenSpec root with one spec `foo-slots` of one requirement, and one change `rn` whose delta removes that requirement from `foo-slots` and adds a new requirement under a new capability `foo-memory`. Run with the repo's pinned OpenSpec 2.1.1 (`tools/openspec/node_modules/.bin/openspec`), on 2026-12-21. Outside tool.

**Result.**

1. `openspec validate rn --strict` passes.
2. `openspec archive rn -y` refuses: "This change removes the last requirement 'foo-slots' has. To retire the capability and delete its spec, add `retire_capabilities: true` to the change's .openspec.yaml". No file changes.
3. With `retire_capabilities: true` in `.openspec.yaml`, archive creates `openspec/specs/foo-memory/spec.md`, deletes `openspec/specs/foo-slots/spec.md`, and reports `+ 1 added`, `- 1`.

**Finding.** A change can rename a whole capability: REMOVED for every requirement of the old spec, ADDED for each under the new capability, and `retire_capabilities: true` in the change's `.openspec.yaml`. The ADDED requirements need their full text and scenarios, and the new spec needs a Purpose.
