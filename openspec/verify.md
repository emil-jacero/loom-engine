# Verify rules

The `/idea-to-code:verify` command applies this file on every verify run, before OpenSpec's comparison. Each breach of a rule here, and each failed check, is a finding that cites its rule.

## Checks

3. **The user-story check.** A requirement must cover each story of the proposal. Each story that nothing covers is a finding.

## Rules of the repo

1. The test lock takes the patterns at `repo.commands.test_files` in `i2c.yaml` as they are written. Never add a pattern with no slash, or one that starts with `**`: keep the lock tight to real test folders.
2. A proposal with no `## User stories` list, for a change whose diff adds behaviour that a user of Loom or of a workflow can see, breaks the `proposal` rule of `openspec/config.yaml`. That is a finding.
3. The test command, `sh scripts/test.sh`, needs a running Dagger engine. When it fails because no engine answers, stop this verify run before any finding is routed, ask the owner to start the engine, and start `/idea-to-code:verify` again.
