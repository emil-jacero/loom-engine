"""PROTOTYPE, throwaway: a package that two Dagger modules share."""
from dagger import QueryError
from dagger_clients.core import core

MARK = "shared v1"


def greet(who: str) -> str:
    return f"{MARK} says hello to {who}"


def engine_types() -> str:
    """Use the SDK and the generated core client of the module that imports this package."""
    return f"{QueryError.__name__} {type(core()).__name__}"
