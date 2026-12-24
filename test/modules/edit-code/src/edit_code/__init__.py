"""A test step that changes the code of a repo with a command, which is the question of the run.

The command stands for one that a model chose. It runs where the commands of
the model run, so the tests see with it what such a command can reach. It
calls no model. After a change here, run `dagger generate -y`.
"""

from __future__ import annotations

import json

from dagger import function, object_type
from dagger_clients.core import Directory, File, Secret
from loom_code import about, box, change
from loom_role import role


@object_type
class EditCode:
    @function(cache="never")
    async def run(self, bundle: File, files: Directory, gateway_proxy: Secret | None = None) -> str:
        """Run the command on the code and hand over the change."""
        given = json.loads(await bundle.contents())
        repo = about.read(given)
        base, source, so_far = change.given(given)
        history = await box.applied(await box.unpacked(files.file(source["path"]), base["commit"]), so_far)
        shop = box.workshop(repo, history.directory(box.CODE), gateway_proxy, given["run"])
        if repo.setup:
            shop = (await box.ran(shop, repo.setup, seconds=60, keep=4000)).box
        history = box.ready(history, shop.directory(box.CODE))
        done = await box.ran(shop, given["input"]["question"], seconds=60, keep=4000)
        tested = await box.ran(shop, repo.test, seconds=60, keep=4000)
        diff, changed, _ = await box.difference(history, done.box.directory(box.CODE), tested.box.directory(box.CODE))
        output = {"printed": done.said, "exit": done.code, "changed": changed}
        return role.envelope("done", output, artifacts=[change.artifact(base, diff, "The command changed the code.")])
