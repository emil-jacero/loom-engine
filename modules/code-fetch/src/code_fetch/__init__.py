"""The step that fetches the code of a repo at one commit.

It reads what a person wrote about the repo, the memory repo, and gives the
files of the newest commit of the branch as source.tar.gz, and the commit as
base. It calls no model. It is the only step that needs a connection to the
repo: the steps after it work on the files, so a model never holds the address
of the repo.

The grant of the step goes through a connection named forge. After a change
here, run `dagger generate -y`.
"""

from __future__ import annotations

import json

from dagger import function, object_type
from dagger_clients.core import Directory, File, ReturnType, Secret, core
from loom_code import about, change
from loom_code.box import AS_STORED, GIT_IMAGE
from loom_role import role

# git archive writes the commit id into the archive, and the same bytes for the
# same commit. The attributes of a repo can leave files out of an archive, and
# a build of the project may need them, so they are set aside.
# No attribute converts a file either, so each has the bytes of the commit.
FETCH = f"""
set -eu
mkdir -p /out
git init -q /repo
cd /repo
from=$LOOM_CONNECTION_FORGE/$1.git branch=$2
if [ -z "$branch" ]; then # the default one, by its name
	branch=$(git ls-remote --symref "$from" HEAD 2> /tmp/why | awk '$1 == "ref:" {{ sub("refs/heads/", "", $2); print $2; exit }}') || true
fi
printf %s "$branch" > /out/branch
ref=HEAD
[ -z "$branch" ] || ref=refs/heads/$branch
if ! git fetch -q --depth 1 --no-tags "$from" "$ref" 2> /tmp/why; then
	sed "s|$LOOM_CONNECTION_FORGE|the connection forge: |g" /tmp/why >&2
	exit 1
fi
commit=$(git rev-parse 'FETCH_HEAD^{{commit}}')
echo '* -export-ignore -export-subst {AS_STORED}' > .git/info/attributes
git -c tar.umask=0022 archive --format=tar "$commit" | gzip -n > /out/source.tar.gz
printf %s "$commit" > /out/commit
git ls-tree -r "$commit" | awk '$1 == "160000"' | cut -f 2- > /out/submodules
"""


@object_type
class CodeFetch:
    @function(cache="never")
    async def run(self, bundle: File, connection_forge: Secret) -> Directory:
        """Return a folder with the envelope and the files of the repo."""
        given = json.loads(await bundle.contents())
        try:
            repo = about.read(given)
        except ValueError as err:
            return folder(role.envelope("invalid", error=str(err)))
        box = (
            core().container().from_(GIT_IMAGE)
            .with_secret_variable("LOOM_CONNECTION_FORGE", connection_forge)
            .with_env_variable("GIT_TERMINAL_PROMPT", "0")
            .with_env_variable("LOOM_RUN", given["run"])
            .with_exec(
                ["bash", "-o", "pipefail", "-c", FETCH, "fetch", repo.repo, repo.branch],
                expect=ReturnType.ANY,
                disable_dagger_in_dagger=True,
            )
        )  # fmt: skip
        if await box.exit_code() != 0:
            where = f"the branch {repo.branch} of {repo.repo}" if repo.branch else repo.repo
            return folder(role.envelope("invalid", error=f"{where} could not be read: {(await box.stderr()).strip()}"))
        base = {"repo": repo.repo, "branch": await box.file("/out/branch").contents(), "commit": await box.file("/out/commit").contents()}
        output: dict = {change.BASE: base}
        if left_out := (await box.file("/out/submodules").contents()).splitlines():
            base["submodules"] = left_out  # they are empty folders in the source
        artifact = {
            "name": change.SOURCE,
            "media_type": "application/gzip",
            "why": f"The files of {repo.repo} at the commit {base['commit']}.",
            "facts": {"source.repo": base["repo"], "source.commit": base["commit"]},
        }
        return folder(role.envelope("done", output, artifacts=[artifact])).with_file(
            change.SOURCE, box.file("/out/source.tar.gz")
        )


def folder(envelope: str) -> Directory:
    return core().directory().with_new_file("envelope.json", envelope)
