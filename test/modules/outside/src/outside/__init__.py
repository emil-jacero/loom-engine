"""A test step module that calls the outside through the gateway.

It runs the script of its config in a container with git and curl, with the
addresses that the kernel gave it. The script stands for a command that a model
chose, so it cannot call Dagger's own API, unless the config says dagger_api. With
module_reads in the config, the code of the module has the engine read an
address too. Then it looks for a text in everything that the step can read: the environment and the files of the module and of the
container, and the secrets that a module can ask Dagger for. The integration
tests give it the credential of a stand-in service, in two halves, to look for.
After a change here, run `dagger generate -y`.
"""

from __future__ import annotations

import json
import os
import pathlib

from dagger import DaggerError, function, object_type
from dagger_clients.core import Container, File, ReturnType, Secret, core

# It has git and curl, so that a step with no grant for a host can use them.
IMAGE = "docker.io/library/buildpack-deps:trixie-scm"

# Looks through the environment of every process and through every file. The
# text comes in two halves, so that the search does not find itself.
SEARCH = """
text="$1$2"
cat /proc/[0-9]*/environ 2>/dev/null | tr '\\0' '\\n' | grep -F "$text" >/dev/null && echo "in an environment"
find / \\( -path /proc -o -path /sys -o -path /dev \\) -prune -o -type f -exec grep -lF "$text" {} + 2>/dev/null
exit 0
"""


def found_here(text: str) -> list[str]:
    """Return where the module itself can read the text."""
    found = [f"variable {name}" for name, value in os.environ.items() if text in value]
    for root, folders, files in os.walk("/"):
        if root == "/":
            folders[:] = [f for f in folders if f not in ("proc", "sys", "dev")]
        for name in files:
            path = pathlib.Path(root, name)
            try:
                if path.is_file() and text.encode() in path.read_bytes():
                    found.append(str(path))
            except OSError:
                continue
    return found


async def asked_for(uri: str) -> str:
    """Ask Dagger for a secret of the computer, as any module can."""
    try:
        return await core().secret(uri).plaintext()
    except DaggerError:
        return ""


@object_type
class Outside:
    @function(cache="never")
    async def run(
        self,
        bundle: File,
        connection_service: Secret | None = None,
        connection_forge: Secret | None = None,
        gateway_proxy: Secret | None = None,
    ) -> str:
        """Run the script and return what it printed and what was found."""
        given = json.loads(await bundle.contents())
        config = given["config"]
        box: Container = core().container().from_(IMAGE)
        for name, secret in (
            ("LOOM_CONNECTION_SERVICE", connection_service),
            ("LOOM_CONNECTION_FORGE", connection_forge),
            ("HTTP_PROXY", gateway_proxy),
            ("http_proxy", gateway_proxy),
            ("HTTPS_PROXY", gateway_proxy),
            ("https_proxy", gateway_proxy),
        ):
            if secret:
                box = box.with_secret_variable(name, secret)
        box = box.with_env_variable("RUN", given["run"])
        box = box.with_exec(
            ["sh", "-c", config["script"]],
            expect=ReturnType.ANY,
            disable_dagger_in_dagger=not config.get("dagger_api", False),
        )
        printed = await box.stdout() + await box.stderr()

        found = []
        if halves := config.get("look_for"):
            text = "".join(halves)
            found += [f"module: {place}" for place in found_here(text)]
            searched = await box.with_exec(
                ["sh", "-c", SEARCH, "search", *halves], expect=ReturnType.ANY, disable_dagger_in_dagger=True
            ).stdout()
            found += [f"container: {place}" for place in searched.splitlines()]
            found += [f"secret {uri}" for uri in config.get("ask_for", []) if text in await asked_for(uri)]
            if text in printed:
                found.append("printed")
        if url := config.get("module_reads"):
            # What the code of the module asks the engine for, and no command.
            try:
                printed += f"the module read {len(await core().http(url).contents())} characters\n"
            except DaggerError:
                printed += "the module read nothing\n"
        output = {"printed": printed, "exit": await box.exit_code(), "found": found}
        return json.dumps(
            {"outcome": "done", "output": output, "artifacts": [], "conversations": [], "tool_calls": {}, "error": ""}
        )
