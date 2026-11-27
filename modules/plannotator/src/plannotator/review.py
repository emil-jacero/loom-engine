"""Compile-only stub for the tests of slice S6. The code writer replaces it."""

from __future__ import annotations


def page_result(plannotator_result: str, source: str, name: str) -> dict:
    raise NotImplementedError


def check_sha256(data: bytes, pinned: str) -> None:
    raise NotImplementedError
