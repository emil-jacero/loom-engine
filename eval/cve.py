#!/usr/bin/env python3
"""Pick the cases of the CVE recall test, check a case file, and run the CVE workflow on the cases.

Compile-only stub of slice S4: each function raises NotImplementedError.
"""


def component(title):
    """Return the component of a CVE title: the text before its first colon, in lowercase."""
    raise NotImplementedError


def pick_teach(rows, fetch, size=100):
    """Return the teaching cases picked from the list rows, with fetch(id) as the download of a record."""
    raise NotImplementedError


def pick_test(rows, fetch, teach, size=500):
    """Return the test cases picked from the list rows, skipping each component of the teaching cases teach."""
    raise NotImplementedError


def read_cases(path, teaching):
    """Return the cases of the case file at path; raise ValueError on a file it cannot use."""
    raise NotImplementedError


def check_unfrozen(folder):
    """Raise ValueError when teach.json or test-1.json exists in folder."""
    raise NotImplementedError
