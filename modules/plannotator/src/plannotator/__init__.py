"""The Plannotator module: a page of the kind annotate (ADR 0009, ADR 0010).

`annotate` serves Plannotator on an artifact, in a container of its own,
and hands the person's review to the kernel's listener as the result of a
page. The parser and the check of the pin are pure functions in review.py,
which the container runs with plain Python. After a change here, run
`dagger generate -y`: the function list that Dagger reads is generated.
"""

from __future__ import annotations

from pathlib import Path, PurePosixPath

from dagger import function, object_type
from dagger_clients.core import File, Service, core

# The pinned Plannotator: the release binary for Linux x86-64 and the SHA-256
# of the release's own checksum file, plannotator-linux-x64.sha256.
VERSION = "0.28.32"
BINARY_URL = f"https://github.com/backnotprop/plannotator/releases/download/v{VERSION}/plannotator-linux-x64"
SHA256 = "1e7864ace095e7849230f27d3df6ec13fa2af21b6e67fda287f22caeebfa09f9"
PLATFORM = "linux/amd64"

IMAGE = "python:3.14-slim"
PORT = 8080
HERE = Path(__file__).parent


@object_type
class Plannotator:
    @function
    async def annotate(
        self,
        artifact: File,
        name: str,
        callback: Service,
        callback_port: int,
        token: str,
        comments: File | None = None,
    ) -> Service:
        """Serve Plannotator on the artifact on port 8080.

        It keeps the contract of the kind annotate: callback is the kernel's
        listener, and when the person ends the review the page posts its one
        result to /result there, with the token. comments is the file of the
        marked comments to show again, as {"records": [...]}: the page shows
        each one as a general comment that starts with its id. The binary is
        Plannotator 0.28.32 for Linux x86-64, checked against its SHA-256.
        """
        platform = str(await core().default_platform())
        if platform != PLATFORM:
            raise ValueError(f"Plannotator {VERSION} is pinned for {PLATFORM}, and this engine runs {platform}")
        path = f"/review/{PurePosixPath(name).name or 'artifact'}"
        ctr = (
            core()
            .container()
            .from_(IMAGE)
            .with_file("/usr/local/bin/plannotator", core().http(BINARY_URL), permissions=0o755)
            .with_new_file("/page/review.py", (HERE / "review.py").read_text())
            .with_new_file("/page/serve.py", (HERE / "serve.py").read_text())
            .with_exec(["python3", "/page/serve.py", "check", "/usr/local/bin/plannotator", SHA256])
            .with_file(path, artifact)
            .with_env_variable("PLANNOTATOR_REMOTE", "1")
            .with_env_variable("PLANNOTATOR_PORT", str(PORT))
            .with_env_variable("LOOM_ARTIFACT", path)
            .with_env_variable("LOOM_NAME", name)
            .with_env_variable("LOOM_CALLBACK", f"http://callback:{callback_port}/result")
            .with_env_variable("LOOM_TOKEN", token)
            .with_service_binding("callback", callback)
            .with_exposed_port(PORT)
        )
        if comments is not None:
            ctr = ctr.with_file("/page/comments.json", comments).with_env_variable(
                "LOOM_COMMENTS", "/page/comments.json"
            )
        return ctr.as_service(args=["python3", "/page/serve.py"])
