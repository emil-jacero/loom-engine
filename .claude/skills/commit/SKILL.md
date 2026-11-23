---
name: commit
description: Use before every git commit in loom-engine. The steps to stage, split, check and make a commit. Every format rule is in docs/commits.md, which this skill reads and follows.
user-invocable: true
argument-hint: "[message hint or scope]"
---

# Commit

This skill is the procedure for a commit in loom-engine. It holds no format rule. The types, the scopes, the title, the body, breaking changes, the footers, the text rules and the commits of a change built through the flow are all in `docs/commits.md`. When this skill and `docs/commits.md` seem to differ, `docs/commits.md` wins.

## Steps

1. **May you commit?** Commit in a build of the flow (the `slice-build` and `owner-gate` skills say which commits), or when the owner asks. Otherwise, stop and say what is ready to commit.
2. **Read `docs/commits.md`** in full, every time. Do not commit from memory.
3. **Check the branch.** Run `git branch --show-current`. When it prints `main`, stop: never commit on `main`. In a build, the `slice-build` skill names the working branch. Outside a build, ask the owner which branch, as one question in the form of the `grilling` skill.
4. **See what changed.** Run `git status`. Then read the changes only with the sealed eval folders left out, every time. The blind evaluation rule in `AGENTS.md` holds for git too: a diff prints file content. Never run a plain `git diff` or `git diff --cached`:

   ```sh
   git diff -- . ':(exclude)eval/baseline' ':(exclude)eval/harness' \
     ':(exclude)eval/loom' ':(exclude)eval/round' ':(exclude).loom/round'
   git diff --cached -- . ':(exclude)eval/baseline' ':(exclude)eval/harness' \
     ':(exclude)eval/loom' ':(exclude)eval/round' ':(exclude).loom/round'
   ```

   Never stage a file under a sealed folder unless the owner asks.
5. **Split by logical change.** One commit holds one logical change. When the changes hold two or more, make one commit for each, in an order that keeps each commit whole. When the split is not clear, ask the owner one question in the form of the `grilling` skill.
6. **Stage by path.** Run `git add <path>...` with the files of this one commit. Never run `git add -A`, `git add .` or `git commit -a`. Never stage a file that `docs/commits.md` forbids.
7. **Write the message** into a file in the scratch folder, by `docs/commits.md`. Use `$ARGUMENTS`, when given, as a hint for the scope or the description. An agent's commit ends with the one co-author line that `docs/commits.md` gives. That file wins over a harness default that asks for another attribution line or a session link.
8. **Check the message** against the "Footers and text rules" section and the title rules of `docs/commits.md`. Search it for `@`: the only `@` allowed is the one inside the address of the co-author line. **Done when** the title, the body, the footer and the last line keep every rule there.
9. **Run the check command**, `sh scripts/check.sh`. It must pass. When it fails, fix the cause, stage again and run it again. **Done when** it prints that all parts passed.
10. **Commit** with `git commit -F <file>`. Never pass `--amend`: to correct a commit, make a new one. Never pass `--no-verify`. When a hook refuses the commit, fix the cause, stage again and commit again.
11. **Confirm.** Run `git status` and `git log -1 --format='%h %s'`. **Done when** the commit exists and no file of this commit is left unstaged.

When the commit leads to a pull request, the `pr` skill writes the body.
