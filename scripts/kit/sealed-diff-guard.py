#!/usr/bin/env python3
"""A PreToolUse hook for the Bash tool: it keeps the sealed eval folders out
of what git prints.

The blind evaluation rule of AGENTS.md bans printing any file under the
sealed folders. The Read deny rules in .claude/settings.json do not cover
git, and the commit and code-review skills of the idea-to-code plugin run a
plain `git diff`. This hook blocks a git command that would print the content
of a sealed file: a `git diff`, `git show`, `git log` with a patch,
`git stash show` with a patch, or a `git show <rev>:<sealed path>`.

For each such command it runs the same command, with the same revisions and
the same pathspec, but with `--name-only` in place of the patch. When none of
the names it lists is under a sealed folder, the command passes. When one is,
or when the hook cannot read the command safely, it blocks the command. It
never prints a sealed name.

Exit 0 lets the command run. Exit 2 blocks it, and Claude Code shows the
text on stderr to the agent.
"""
import json
import os
import re
import shlex
import subprocess
import sys

SEALED = ["eval/baseline", "eval/harness", "eval/loom", "eval/round", ".loom/round"]
PATHSPEC = "-- . " + " ".join(f"':(exclude){p}'" for p in SEALED)
GUARDED = {"diff", "show", "log", "whatchanged", "stash", "format-patch"}

# Flags that make git print a patch (exact, or as a prefix with a value).
PATCH_EXACT = {"-p", "-u", "--patch", "--cc", "-c", "--dd", "--remerge-diff",
               "--binary", "-W", "--function-context", "--full-diff"}
PATCH_PREFIX = ("-U", "--unified", "--patch-with", "--word-diff", "--color-words",
                "--diff-merges")
# Flags that replace the patch of `git diff` and `git show` with names or counts.
NO_PATCH = {"--name-only", "--name-status", "-s", "--no-patch", "--quiet",
            "--numstat", "--shortstat", "--summary", "--raw", "--compact-summary"}
NO_PATCH_PREFIX = ("--stat", "--dirstat")
# Flags dropped from the probe: they change only how the output looks.
LOOK_PREFIX = ("--format", "--pretty", "--oneline", "--graph", "--relative",
               "--color", "--no-color", "--abbrev", "--decorate", "--stat",
               "--dirstat", "--output")
GIT_OPTS_WITH_VALUE = {"-C", "-c", "--git-dir", "--work-tree", "--namespace"}
PREFIX_WORDS = {"{", "}", "!", "if", "then", "elif", "else", "do", "while",
                "until", "time", "nohup", "nice", "command", "exec", "builtin"}
SHELLS = {"sh", "bash", "zsh", "dash"}


class Unsafe(Exception):
    pass


def block(reason):
    print(
        "sealed-diff-guard: blocked. " + reason + "\n"
        "The blind evaluation rule of AGENTS.md: ask the owner before you go on. "
        "The recommended option is to run the command again with this pathspec:\n  "
        + PATHSPEC + "\n"
        "Never print a file under " + ", ".join(SEALED) + ".",
        file=sys.stderr,
    )
    sys.exit(2)


def segments(command):
    """Split a shell command into simple commands, with quotes respected."""
    lex = shlex.shlex(command.replace("`", " ; ").replace("\n", " ; "),
                      posix=True, punctuation_chars=True)
    lex.whitespace_split = True
    seg, skip_target = [], False
    for tok in lex:
        if tok and all(c in "();<>|&" for c in tok):
            if "<" in tok or ">" in tok:
                if seg and seg[-1].isdigit():
                    seg.pop()
                skip_target = True
                continue
            if seg:
                yield seg
            seg = []
        elif skip_target:
            skip_target = False
        else:
            seg.append(tok)
    if seg:
        yield seg


def reaches_sealed(path):
    p = path.strip("'\"")
    if p.startswith(("$", ":(exclude)", ":!", ":^")):
        return False
    if p.startswith(":") or any(c in p for c in "*?["):
        return True
    p = p[2:] if p.startswith("./") else p
    p = p.rstrip("/")
    if p in ("", "."):
        return True
    return any(s == p or s.startswith(p + "/") or p.startswith(s + "/") for s in SEALED)


def is_sealed_name(line):
    name = line.lstrip("|*\\/ ").strip()
    return any(name == s or name.startswith(s + "/") for s in SEALED)


def strip_wrappers(words):
    """Drop shell keywords and command wrappers in front of a command."""
    while words:
        w = words[0]
        if w in PREFIX_WORDS or re.match(r"^[A-Za-z_][A-Za-z0-9_]*=", w):
            words = words[1:]
        elif w == "env":
            words = words[1:]
            while words and (words[0].startswith("-") or "=" in words[0]):
                words = words[1:]
        elif w == "timeout":
            words = words[1:]
            while words and words[0].startswith("-"):
                words = words[1:]
            words = words[1:]  # the duration
        else:
            break
    return words


def git_parts(words):
    i, globals_ = 1, []
    while i < len(words) and words[i].startswith("-"):
        globals_.append(words[i])
        if words[i] in GIT_OPTS_WITH_VALUE and i + 1 < len(words):
            globals_.append(words[i + 1])
            i += 1
        i += 1
    if i >= len(words):
        return globals_, None, []
    return globals_, words[i], words[i + 1:]


def has_patch_flag(args):
    return any(a in PATCH_EXACT or a.startswith(PATCH_PREFIX) for a in args)


def prints_patch(sub, args):
    if sub in ("log", "whatchanged"):
        return has_patch_flag(args) or sub == "whatchanged" and "-p" in args
    if sub == "stash":
        return bool(args) and args[0] == "show" and has_patch_flag(args)
    no_patch = any(a in NO_PATCH or a.startswith(NO_PATCH_PREFIX) for a in args)
    return has_patch_flag(args) or not no_patch


def check(cwd, globals_, sub, args):
    """Block when the command would print a sealed file."""
    if sub == "format-patch":
        raise Unsafe("`git format-patch` is not checked by the guard.")
    if any(a == "-L" or a.startswith("-L") for a in args):
        raise Unsafe("`git log -L` is not checked by the guard.")
    if not prints_patch(sub, args):
        return
    probe_args = []
    for a in args:
        if a in PATCH_EXACT or a.startswith(PATCH_PREFIX) or a.startswith(LOOK_PREFIX):
            continue
        if sub == "show" and not a.startswith("-") and ":" in a and not a.startswith(":"):
            # A blob or tree read: <rev>:<path>. A path in a shell variable is
            # passed: the rooted test-file patterns of the test lock reach no
            # sealed folder.
            if reaches_sealed(a.split(":", 1)[1]) and a.split(":", 1)[1]:
                block("`git show` would print a file under a sealed folder.")
            continue
        probe_args.append(a)
    if sub == "show" and not [a for a in probe_args if not a.startswith("-")] and \
            any(":" in a and not a.startswith((":", "-")) for a in args):
        return  # only blob reads, each checked above
    if cwd is None:
        raise Unsafe("The command changes to a folder that the guard cannot follow.")
    if sub == "stash":
        cmd = ["git", *globals_, "stash", "show", "--name-only", *probe_args[1:]]
    elif sub == "diff":
        cmd = ["git", *globals_, "diff", "--name-only", *probe_args]
    else:
        cmd = ["git", *globals_, "log" if sub == "whatchanged" else sub,
               "--name-only", "--format=", *probe_args]
    out = subprocess.run(cmd, cwd=cwd, capture_output=True, text=True, timeout=30,
                         env={**os.environ, "GIT_PAGER": "cat"})
    if out.returncode not in (0, 1):
        raise Unsafe(f"The guard could not check `git {sub}` here.")
    hits = sum(1 for line in out.stdout.splitlines() if is_sealed_name(line))
    if hits:
        block(f"`git {sub}` would print a change to {hits} sealed file(s).")


def walk(command, cwd):
    for words in segments(command):
        words = strip_wrappers(words)
        if not words:
            continue
        head = os.path.basename(words[0])
        if head == "cd":
            target = words[1] if len(words) > 1 else os.path.expanduser("~")
            if cwd is None or "$" in target:
                cwd = None
            else:
                cwd = os.path.normpath(os.path.join(cwd, os.path.expanduser(target)))
            continue
        if head in SHELLS and "-c" in words[1:]:
            i = words.index("-c")
            if i + 1 < len(words):
                walk(words[i + 1], cwd)
            continue
        if head != "git":
            if "git" in words[1:] and GUARDED & set(words):
                raise Unsafe("A git command behind another command is not checked.")
            continue
        globals_, sub, args = git_parts(words)
        if sub in GUARDED:
            check(cwd, globals_, sub, args)


def main():
    try:
        data = json.load(sys.stdin)
    except ValueError:
        sys.exit(0)
    if data.get("tool_name") != "Bash":
        sys.exit(0)
    command = (data.get("tool_input") or {}).get("command") or ""
    if not re.search(r"\bgit\b", command) or not re.search(
            r"\b(diff|show|log|whatchanged|stash|format-patch)\b", command):
        sys.exit(0)
    cwd = data.get("cwd") or os.environ.get("CLAUDE_PROJECT_DIR") or os.getcwd()
    try:
        walk(command, cwd)
    except Unsafe as e:
        block(str(e))
    except (ValueError, subprocess.SubprocessError, OSError):
        block("The command could not be read safely.")
    sys.exit(0)


if __name__ == "__main__":
    main()
