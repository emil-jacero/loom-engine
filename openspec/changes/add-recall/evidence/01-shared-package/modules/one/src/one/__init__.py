"""PROTOTYPE, throwaway."""
from dagger import function, object_type

import loom_role


@object_type
class One:
    @function(cache="never")
    def hello(self) -> str:
        return loom_role.greet("one") + " | " + loom_role.engine_types()
