"""What a person writes about a repo: the memory repo of a workflow.

It is one JSON object, so that a person says once which repo it is, how its
tests are run and in which image. Every step that works on the repo reads it
here. An error is a ValueError whose text is for the person who wrote it.
"""

from __future__ import annotations

import json
import re
from dataclasses import dataclass

MEMORY = "repo"

# The files that belong to the tests of nearly every project. A person can
# name more of them in test_files. What steers a test run counts too, such as
# conftest.py: with it a change could leave out a test.
TEST_FILES = (
    "**/test/**", "**/tests/**", "**/__tests__/**", "**/testdata/**", "**/spec/**",
    "**/test_*.py", "**/*_test.py", "**/conftest.py", "**/*_test.go", "**/*_spec.rb",
    "**/*.test.*", "**/*.spec.*", "**/*Test.java", "**/*Tests.java", "**/*Test.kt",
    "**/pytest.ini", "**/.pytest.ini", "**/tox.ini", "**/noxfile.py", "**/jest.config.*", "**/vitest.config.*",
)  # fmt: skip


@dataclass(frozen=True)
class Repo:
    repo: str  # owner/name
    image: str  # the image in which the commands run
    test: str  # the command that runs the tests, and fails when one fails
    branch: str = ""  # the default branch of the repo when it is empty
    setup: str = ""  # a command that runs once before the tests, such as an install
    hosts: tuple[str, ...] = ()  # the package servers that a command may reach. The kernel holds it to them
    test_files: tuple[str, ...] = ()  # more patterns of files that belong to the tests

    def is_test(self, path: str) -> bool:
        """Whether a file belongs to the tests. A script that the test command names does too."""
        if path in {part.removeprefix("./") for part in re.split(r"[\s;&|()'\"]+", self.test)}:
            return True
        return any(matches(pattern, path) for pattern in TEST_FILES + self.test_files)


TEXTS = ("repo", "image", "test", "branch", "setup")
LISTS = ("hosts", "test_files")
REQUIRED = ("repo", "image", "test")


def read(bundle: dict) -> Repo:
    """Return what the memory repo of the bundle says."""
    content = ((bundle.get("memory") or {}).get(MEMORY) or {}).get("content")
    if not content:
        raise ValueError(f"the memory {MEMORY} is bound to nothing: give --memory {MEMORY}=<name>")
    try:
        said = json.loads(content)
    except json.JSONDecodeError as err:
        raise ValueError(f"the memory {MEMORY} is not JSON: {err}") from None
    if not isinstance(said, dict):
        raise ValueError(f"the memory {MEMORY} is not a JSON object")
    if unknown := sorted(set(said) - set(TEXTS) - set(LISTS)):
        raise ValueError(f"the memory {MEMORY} has the unknown key {unknown[0]!r} (keys: {', '.join(TEXTS + LISTS)})")
    for key in TEXTS:
        if key in said and not isinstance(said[key], str):
            raise ValueError(f"the memory {MEMORY}: {key} is not a text")
    for key in LISTS:
        value = said.get(key, [])
        if not isinstance(value, list) or not all(isinstance(item, str) and item for item in value):
            raise ValueError(f"the memory {MEMORY}: {key} is not a list of texts")
    for key in REQUIRED:
        if not said.get(key, "").strip():
            raise ValueError(f"the memory {MEMORY} does not say {key}")
    if not re.fullmatch(r"(?!\.+/)[A-Za-z0-9_.-]+/(?!\.+$)[A-Za-z0-9_.-]+", said["repo"].strip()):
        raise ValueError(f"the memory {MEMORY}: repo is {said['repo']!r}, and it is written owner/name")
    if said.get("branch", "").startswith("-"):
        raise ValueError(f"the memory {MEMORY}: branch is {said['branch']!r}, which is no name of a branch")
    return Repo(**{key: tuple(value) if key in LISTS else value.strip() for key, value in said.items()})


def matches(pattern: str, path: str) -> bool:
    """Whether a pattern covers a path of the repo.

    ** stands for any number of folders, also for none, * for a part of a
    name, and a pattern that names a folder covers what is in it.
    """
    regex = ""
    for part in re.split(r"(\*\*/|\*\*|\*|\?)", pattern.strip("/")):
        regex += {"**/": "(?:.*/)?", "**": ".*", "*": "[^/]*", "?": "[^/]"}.get(part, re.escape(part))
    return re.fullmatch(regex + "(?:/.*)?", path) is not None
