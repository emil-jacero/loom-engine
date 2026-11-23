---
name: pr
description: "Use when writing a pull request title or body in loom-engine, and before opening the pull request."
metadata:
  credits:
    skill: show-me
    author: Dex Horthy
    organisation: Humanlayer
    url: "https://github.com/humanlayer/skills/blob/main/plugins/show-me/skills/show-me/SKILL.md"
---

The title follows `docs/commits.md`, because the squash merge makes it the one commit on `main`. A breaking change has `!` in the title.

The body has 250 words of prose at most. Fenced code, URLs and trailer lines (`Co-Authored-By: ...`) do not count. Write it in plain English, as the docs of this repo are written: short sentences (at most 20 words in a step the reviewer must do, 25 elsewhere), one idea per sentence, active voice, simple tenses, one meaning per word, no idioms, no hedging (should, may, might, could, probably), no contractions, no em dashes or en dashes. Describe the change, not the author. Write only what the diff and the title cannot tell the reviewer: why, when the reason is not visible; where to look first, when the diff is large; the risk; what the reviewer must do (a migration, a manual check). Link the OpenSpec change instead of restating it: after the archive commit, its folder under `openspec/changes/archive/`. Never write a list of the commits, a "Not in this change" section unless someone asked, a list of tests or gates (name a test only when the reviewer must act on it), a file-by-file walkthrough, a restatement of the title, a summary of what the code plainly does or a generated checklist.

Use this template. Every section is optional, except the breaking change footer under a `!` title:

```markdown
## Summary

<optional: why, when the reason is not visible; then a visual only when it shows where to look first>

## Risk

**Reversible:** <yes or no>

<optional: more detail>

**What breaks if this is wrong:** <one sentence, and what the change does not cover>

<optional: what else can break>

## Reviewer action

<optional: what the reviewer must do>

## Breaking change footer

<only when the title has `!`: the exact footer in a fenced text block, last in the body>
```

## Sections

Skip all preambles and keep prose brief. Use Loom's own words, as `docs/` uses them. Where the repo has a glossary file that its `AGENTS.md` names, use its words.

Write no bare `@` before a word anywhere in the title or the body, backticks and fenced code included. A mention of a real account notifies that person, and it cannot be undone. Glue the `@` to a word (`noreply@anthropic.com`) or leave it out.

## Before you open the pull request

Nothing is pushed before verify has passed. Before the first push of an OpenSpec change, load the `owner-gate` skill and run its push check. Push the working branch with `git push --force-with-lease`, never with `--force` or `-f`, and never to `main`.

Write the title to `title.txt` and the body to `body.md` in the scratch folder, then run these three checks from that folder:

```sh
# 1. Prose words: fenced blocks, URLs and Co-Authored-By lines left out.
awk '/^```/{f=!f;next} !f' body.md | sed -E 's#https?://[^[:space:])>]+##g' \
  | grep -vE '^Co-Authored-By: ' | wc -w
# 2. Bare @: an @ that is not glued to a word. Prints nothing when clean.
grep -nE '(^|[^[:alnum:]._-])@' title.txt body.md
# 3. Under a ! title: the last line of the body that is not empty.
awk 'NF{l=$0} END{print l}' body.md
```

**Done when** the count is 250 or less, check 2 prints nothing, and, when the title has `!`, the body ends with the breaking change footer block: check 3 prints the closing fence, and the block's first line starts with `BREAKING CHANGE:`. Then open the pull request with `gh pr create --title "$(cat title.txt)" --body-file body.md`, and give the owner its link.

### Summary

Add a visual only when the diff is large or the load-bearing part is buried, to show the reviewer where to look first. Never repeat what the diff view shows. For a visual change, a screenshot can be that view. Pick the smallest view that makes the key point clear.

- Show logic or an algorithm as pseudocode:

```text
on(save)
  if content is unchanged
    return cached result
  write new content
  return fresh result
```

- Show runtime control flow as a call tree:

```text
submitForm
  createSession
    persistPrompt
    launchAgent
  navigateToSession
```

- Show UI structure as a component tree, including state and module boundaries that matter:

```text
<SessionPage> (apps/example/src/routes/session.tsx)
  useSessionEvents()
  <SessionToolbar>
    <RunSkillButton> (packages/ui)
```

- Show file responsibility or a broad refactor as a shallow file tree:

```text
src/
├── commands/       # parses user actions
├── sessions/       # owns session state
└── transport/      # sends API requests
```

- Show component interaction, control flow, or data flow with Mermaid:

```mermaid
sequenceDiagram
    participant User
    participant UI
    participant Daemon
    User->>UI: choose command
    UI->>Daemon: send expanded prompt
    Daemon-->>UI: stream result
```

- Use `diff` when the point is what changes and the surrounding shape already exists. Match the diff shape to the topic.

For a component change:

```diff
 <SessionPage>
   useSessionEvents()
   <SessionToolbar>
+    <RunSkillButton />
   <SessionTimeline>
+    <SkillResultCard />
```

For a file-layout change:

```diff
 src/
 ├── commands/
+│   └── show-me.ts       # expands the slash command
 ├── sessions/
-└── transport.ts
+└── transport/
+    ├── client.ts
+    └── stream.ts
```

For a call-tree or call-stack change:

```diff
 submitForm
   createSession
     persistPrompt
+    expandSkillMention
     launchAgent
-  navigateToSession
+  navigateToSession
+    subscribeToEvents
```

For a state or control-flow change:

```diff
 on(save)
-  write content
+  if content is unchanged
+    return cached result
+  write new content
+  invalidate cache
```

- Show the whole block when most of it is new, when omitted context would hide ownership or order, or when the user needs a copyable target shape:

```ts
function expandSkill(command: string): string {
  const skillName = command.slice(1);
  return `use the ${skillName} skill`;
}
```

#### Guidance

Place each visual next to the short text it supports. Keep only the calls, files, props, states, and boundaries needed to answer the user's current question or the options to resolve the current discussion point.

You may use one of these, you may use several, it is unlikely you will use all of them. Use your judgement and don't overwhelm the user.

### Risk

Say if the change is reversible. A change that is cheap to roll back is lower risk. A destructive action or a decision that is hard to reverse is not reversible.

Then say in one sentence what breaks if the change is wrong (for example a changed envelope that breaks a module, or a store schema that an old run cannot read), and what the change does not cover.

### Reviewer action

Write each action as an order, one imperative per sentence: "Run `dagger generate -y` again."

### Breaking change footer

When the title has `!`, end the body with the exact footer in a fenced `text` block. Nothing follows the block. The block does not count toward the 250 words, because it is quoted commit text.

Write the footer by the rules of `docs/commits.md`, "Breaking changes" and "The body": start it with `BREAKING CHANGE:`, and say what broke and how a user moves to the new form. No bare `@`, and no line that starts with a word followed by `(`.

A breaking pull request waits for the owner's approval. A footer that sits only in the body does not reach `main` by itself. So whoever merges gives the block's text, without the fence lines, as the squash commit message (`docs/commits.md`, "Breaking changes"): `gh pr merge <n> --squash --body-file <file>`, where the file holds that text. With the merge button, paste the same text into the commit message box.

Example: for the title `feat(kernel)!: name the closed answers of a gate in the envelope`, the body ends like this:

````markdown
## Breaking change footer

```text
BREAKING CHANGE: a step's envelope carries `answers` in place of
`choices`. A module that writes `choices` must rename the field.
```
````
