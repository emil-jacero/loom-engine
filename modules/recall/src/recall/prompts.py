"""The prompt of the role distill (assumption A13 of the change add-recall).

Compile-only stub of slice S7: the tests in modules/recall/tests/test_prompts.py
call it. The code writer of S7 replaces the body.
"""

from __future__ import annotations

from collections.abc import Callable


def distill(bundle: dict, read_file: Callable[[str], str]) -> str:
    """Return the prompt of distill for the bundle of the step and a function that reads one file of the snapshot folder by its path."""
    raise NotImplementedError
