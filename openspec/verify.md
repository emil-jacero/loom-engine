# Verify rules

The `/idea-to-code:verify` command applies this file on every verify run, before OpenSpec's comparison. Each breach of a rule here, and each failed check, is a finding that cites its rule.

## Checks

1. **The code review.** Load the `idea-to-code:code-review` skill once in each verify run. It reviews the diff against the repo's written standards and a smell baseline. A breach of a written standard is a finding. A smell that cites no written rule is a lead.
2. **The check for unasked work.** Read the diff that the code review read. A requirement, a scenario, a task or a Done when line must ask for each behaviour that the diff adds. Each miss is a finding.
3. **The user-story check.** A requirement must cover each story of the proposal. Each story that nothing covers is a finding.

## Rules of the repo

1. The blind evaluation rule of `AGENTS.md` binds the whole verify run: the checks of the verify command, the checks above, OpenSpec's comparison, the fix round, and every brief to a sub-agent. No search, read, diff, `git show` or `git log -p` reaches `eval/baseline/`, `eval/harness/`, `eval/loom/`, `eval/round/` or `.loom/round/`. A search names the paths it reads, and never runs from the repo root.
2. The code review takes this diff command in place of the plain one it captures, with the fixed point that the verify command gives it: `git diff <fixed-point>...HEAD -- . ':(exclude)eval/baseline' ':(exclude)eval/harness' ':(exclude)eval/loom' ':(exclude)eval/round' ':(exclude).loom/round'`. Its check that the diff is not empty and its search for standards sources leave the same folders out. The check for unasked work reads this same diff.
3. The test lock takes the patterns after `Test files:` in `openspec/config.yaml` as they are written. Never add a pattern with no slash, or one that starts with `**`: such a pattern reaches the sealed folders.
4. A proposal with no `## User stories` list, for a change whose diff adds behaviour that a user of Loom or of a workflow can see, breaks the `proposal` rule of `openspec/config.yaml`. That is a finding.
5. The test command, `sh scripts/test.sh`, needs a running Dagger engine. When it fails because no engine answers, stop this verify run before any finding is routed, ask the owner to start the engine, and start `/idea-to-code:verify` again.
