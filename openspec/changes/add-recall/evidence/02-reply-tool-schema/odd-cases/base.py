"""PROTOTYPE, throwaway. One case of the workspace ws-odd: the base, a list of texts, which generates.

check.py copies this file to ws-odd/modules/odd/src/odd/__init__.py and runs
dagger generate. The function take has one argument, entries, of the type
under test. The function ping shows whether the module still loads.
"""

from __future__ import annotations

from dagger import function, object_type


@object_type
class Odd:
    @function
    def ping(self) -> str:
        """Say that the module loads."""
        return "the module loads"

    @function
    def take(self, entries: list[str]) -> str:
        """Take the entries."""
        return repr(entries)
