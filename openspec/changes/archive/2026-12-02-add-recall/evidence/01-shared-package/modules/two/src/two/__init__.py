"""PROTOTYPE, throwaway."""
from dagger import function, object_type

import loom_role


@object_type
class Two:
    @function(cache="never")
    def hello(self) -> str:
        return loom_role.greet("two") + " | " + loom_role.engine_types()
