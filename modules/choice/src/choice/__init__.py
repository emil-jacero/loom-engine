"""The choice workflow module: a compile-only stub.

Slice S1 of the change add-choice-workflow fills in `workflow`, and
section 3 fills in `decide`. Until then both raise NotImplementedError.
"""

from __future__ import annotations

from dagger import function, object_type
from dagger_clients.core import File


@object_type
class Choice:
    @function
    def workflow(self) -> str:
        """Return the topology as JSON."""
        raise NotImplementedError("not implemented")

    @function(cache="never")
    async def decide(self, bundle: File) -> str:
        """Return the envelope of the step decide."""
        raise NotImplementedError("not implemented")
