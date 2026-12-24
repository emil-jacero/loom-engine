"""The change of a repo: the artifact change.patch, of the kind change.

It is a text in the form that `git apply` reads. Its first lines name the
repo and the commit that it belongs to. git skips them, so the file can be
applied as it is. A change is always the whole change since that commit.
"""

from __future__ import annotations

import re

NAME = "change.patch"
MEDIA_TYPE = "text/x-diff"
SOURCE = "source.tar.gz"  # the files of the repo at the commit, as code-fetch gives them
BASE = "base"  # which repo, branch and commit they are


def write(base: dict, diff: str) -> str:
    """Return the change as a text, from the output of git diff."""
    return f"Loom-Repo: {base['repo']}\nLoom-Commit: {base['commit']}\n\n{diff}"


def read(text: str) -> tuple[str, str]:
    """Return the repo and the commit that a change belongs to."""
    head = re.match(r"Loom-Repo: (\S+)\nLoom-Commit: ([0-9a-f]{40,64})\n", text)
    if head is None:
        raise ValueError("the change does not say in its first two lines which repo and which commit it belongs to")
    return head[1], head[2]


def diff(text: str) -> str:
    """Return the change without its first lines. It is empty when nothing changed."""
    # The pattern also fits an empty text, so there is always a match.
    return text[re.match(r"(?:Loom-\w+: .*\n)*\n*", text).end() :]


def artifact(base: dict, diff: str, why: str) -> dict:
    """Return the change as a step hands it over."""
    return {
        "name": NAME,
        "media_type": MEDIA_TYPE,
        "content": write(base, diff),
        "why": why,
        "facts": {"change.repo": base["repo"], "change.commit": base["commit"]},
    }


def given(bundle: dict) -> tuple[dict, dict, str]:
    """Return what the step works on: the base, the place of the source, and the change so far, or an empty text."""
    bases = [things[BASE] for things in (bundle.get("outputs") or {}).values() if BASE in things]
    files = [thing for things in (bundle.get("files") or {}).values() for thing in things.items()]
    sources = [thing for name, thing in files if name == SOURCE]
    changes = [thing["content"] for name, thing in files if name == NAME]
    if len(bases) != 1 or len(sources) != 1:
        raise ValueError(f"the step takes no {BASE} and {SOURCE} of a step that fetched a repo, or more than one")
    if len(changes) > 1:
        raise ValueError(f"the step takes more than one {NAME}, and it can begin from one only")
    for text in changes:
        if (belongs := read(text)) != (bases[0]["repo"], bases[0]["commit"]):
            raise ValueError(f"the change belongs to {belongs[0]} at {belongs[1]}, and the source is {bases[0]['repo']} at {bases[0]['commit']}")
    return bases[0], sources[0], changes[0] if changes else ""


def files(name_status: str) -> dict[str, str]:
    """Read `git diff --name-status -z --no-renames`: each path, with A, M, D or T."""
    parts = name_status.split("\0")
    return dict(zip(parts[1::2], parts[0::2], strict=False))
