"""The work on the code of a repo, in containers.

Two containers take part. The one with git is Loom's own, and only it holds
the history of the change. The commands of the project run in the image that
the person named, on a plain folder: a command can put nothing into the git
folder that git would run later.

No command gets Dagger's own API (docs/reference.md, "The engine"). This file
imports the generated core client of the module that imports the package.
"""

from __future__ import annotations

import base64
from collections.abc import Iterable
from dataclasses import dataclass

from dagger_clients.core import Container, Directory, File, ReturnType, Secret, core

from . import change
from .about import Repo

GIT_IMAGE = "docker.io/library/buildpack-deps:trixie-scm"
CODE = "/code"

# What running the tests of a project leaves behind, for a project whose
# .gitignore does not name it. It never belongs to a change.
LEFTOVERS = "__pycache__/\n*.py[cod]\n.pytest_cache/\n.mypy_cache/\n.ruff_cache/\n*.egg-info/\n.venv/\nnode_modules/\n.coverage\n.DS_Store\n"

GIT_SETUP = """
set -eu
gzip -dc /in/source.tar.gz > /tmp/source.tar
[ "$(git get-tar-commit-id < /tmp/source.tar)" = "$1" ] || { echo "the source is not that of the commit $1" >&2; exit 1; }
mkdir -p "$GIT_WORK_TREE"
tar -xf /tmp/source.tar -C "$GIT_WORK_TREE" --no-same-owner
git init -q -b work
git config core.autocrlf false
git config core.fileMode true
cat > "$GIT_DIR/info/exclude" < /in/leftovers
git add -A -f .
git commit -q --allow-empty -m base
git tag base
"""

# A change that begins from an earlier one. git refuses a path outside the
# folder. It writes the files where it is called and not in the work tree, so
# this has to run in there.
GIT_APPLY = """
set -eu
cd "$GIT_WORK_TREE"
git update-index -q --refresh || true # a step of a container gives each file a new inode
git apply --index --whitespace=nowarn /in/change.patch
git commit -q --allow-empty -m earlier
"""

GIT_TOUCHED = "mkdir -p /out && git diff --name-status --no-renames -z base HEAD > /out/files"

# Puts each file that is named back as it is at the commit, and takes away one that is not there.
GIT_ORIGINAL = """
set -eu
cd "$GIT_WORK_TREE"
while IFS= read -r -d '' path; do
	if git cat-file -e "base:$path" 2> /dev/null; then
		git checkout -q base -- ":(literal)$path"
	else
		git rm -q -f -- ":(literal)$path"
	fi
done < /in/original
"""

# The setup of a project may write files, such as a lock file. What it wrote
# and nobody touched afterwards is not a part of the change, so the state
# after the setup is kept too.
GIT_READY = """
set -eu
git tag begun
git add -A .
git commit -q --allow-empty -m ready
git tag ready
"""

GIT_DIFF = """
set -eu
git add -A .
git diff --name-only --no-renames -z begun ready > /tmp/written
while IFS= read -r -d '' path; do
	if git diff --cached --quiet ready -- ":(literal)$path"; then git reset -q begun -- ":(literal)$path"; fi
done < /tmp/written
mkdir -p /out
show() { git diff --cached --no-renames --no-ext-diff --no-textconv --src-prefix=a/ --dst-prefix=b/ "$@" base; }
show --binary --full-index > /out/diff
# A file in another encoding than UTF-8 cannot stand in a text, so it goes in as git writes a binary file.
if ! iconv -f UTF-8 -t UTF-8 /out/diff > /dev/null 2>&1; then
	echo '* -diff' > "$GIT_DIR/info/attributes"
	show --binary --full-index > /out/diff
fi
show --name-status -z > /out/files
"""

GIT_LARGEST = """
git diff --cached --name-only --no-renames -z base | xargs -0 -I{} stat -c '%s %n' "$GIT_WORK_TREE/{}" 2> /dev/null | sort -rn | head -n 3 | sed "s|^[0-9]* $GIT_WORK_TREE/||"
"""

# Runs a command with a time limit. What it printed is kept with its
# beginning and its end, as base64, because a command can print any bytes.
RUN = """
timeout -k 5 "$1" sh -c "$2" > /tmp/.loom-out 2>&1 < /dev/null
code=$?
size=$(wc -c < /tmp/.loom-out)
if [ "$size" -gt "$3" ]; then
	half=$(($3 / 2))
	{ head -c $half /tmp/.loom-out; echo; echo "[... $((size - 2 * half)) bytes are left out here ...]"; tail -c $half /tmp/.loom-out; } > /tmp/.loom-cut
	mv /tmp/.loom-cut /tmp/.loom-out
fi
base64 < /tmp/.loom-out > /tmp/.loom-said
rm -f /tmp/.loom-out
exit $code
"""

LARGEST = 5_000_000  # bytes of a change

PROXY_VARIABLES = ("HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy")


@dataclass(frozen=True)
class Ran:
    """A command that has run, with the container that it left."""

    box: Container
    code: int
    said: str


class TooLarge(ValueError):
    """The change is too large to be read by a person or a model."""


class DoesNotApply(ValueError):
    """The change does not fit on the commit that it names."""


def git() -> Container:
    """The container in which Loom runs git, with the history outside the code."""
    box = core().container().from_(GIT_IMAGE).with_env_variable("GIT_DIR", "/git").with_env_variable("GIT_WORK_TREE", CODE)
    for who in ("AUTHOR", "COMMITTER"):
        box = (
            box.with_env_variable(f"GIT_{who}_NAME", "Loom")
            .with_env_variable(f"GIT_{who}_EMAIL", "loom.invalid")
            .with_env_variable(f"GIT_{who}_DATE", "2000-01-01T00:00:00Z")
        )
    return box


async def unpacked(source: File, commit: str) -> Container:
    """The git container with the code at the commit. The tag base is that commit."""
    box = git().with_file("/in/source.tar.gz", source).with_new_file("/in/leftovers", LEFTOVERS)
    return await box.with_exec(["bash", "-c", GIT_SETUP, "setup", commit], disable_dagger_in_dagger=True).sync()


async def applied(history: Container, text: str) -> Container:
    """The git container with a change put on the code."""
    if not change.diff(text):
        return history
    box = history.with_new_file("/in/change.patch", text)
    box = box.with_exec(["bash", "-c", GIT_APPLY], expect=ReturnType.ANY, disable_dagger_in_dagger=True)
    if await box.exit_code() != 0:
        raise DoesNotApply((await box.stderr()).strip())
    return box


async def names(history: Container) -> list[str]:
    """The names of the files of the code."""
    listed = history.with_exec(["bash", "-c", "mkdir -p /out && git ls-files -z > /out/names"], disable_dagger_in_dagger=True)
    return [name for name in (await listed.file("/out/names").contents()).split("\0") if name]


async def touched(history: Container) -> dict[str, str]:
    """Each file that the change put on the code touches, with A, M, D or T. The history comes from applied."""
    box = history.with_exec(["bash", "-c", GIT_TOUCHED], disable_dagger_in_dagger=True)
    return change.files(await box.file("/out/files").contents())


def with_original(history: Container, paths: Iterable[str]) -> Container:
    """The git container with these files as they are at the commit."""
    box = history.with_new_file("/in/original", "".join(f"{path}\0" for path in paths))
    return box.with_exec(["bash", "-c", GIT_ORIGINAL], disable_dagger_in_dagger=True)


def ready(history: Container, tree: Directory) -> Container:
    """The git container that knows the code as it was before the setup, and as the setup left it."""
    return with_tree(history, tree).with_exec(["bash", "-c", GIT_READY], disable_dagger_in_dagger=True)


def with_tree(history: Container, tree: Directory) -> Container:
    return history.without_directory(CODE).with_directory(CODE, tree)


async def difference(history: Container, tree: Directory) -> tuple[str, dict[str, str]]:
    """What changed from the commit to the tree: the diff, and each file with how it changed.

    The history comes from ready. What only the setup changed is left out.
    A change that nobody could read is a TooLarge.
    """
    box = with_tree(history, tree).with_exec(["bash", "-c", GIT_DIFF], disable_dagger_in_dagger=True)
    diff = box.file("/out/diff")
    if (size := await diff.size()) > LARGEST:
        listed = await box.with_exec(["bash", "-c", GIT_LARGEST], disable_dagger_in_dagger=True).stdout()
        raise TooLarge(f"the change has {size} bytes, and {LARGEST} is the most. Its largest files are {', '.join(listed.splitlines())}")
    return await diff.contents(), change.files(await box.file("/out/files").contents())


def workshop(repo: Repo, tree: Directory, proxy: Secret | None, run: str) -> Container:
    """The container in which the commands of the project run, on a copy of the code.

    The proxy is the way to the hosts that the person listed, and there is no
    other. The id of the run is there so that no result of another run is
    taken from the cache of the engine.
    """
    box = core().container().from_(repo.image).with_user("root").with_env_variable("LOOM_RUN", run)
    for name in PROXY_VARIABLES if proxy else ():
        box = box.with_secret_variable(name, proxy)
    return box.with_directory(CODE, tree).with_workdir(CODE)


async def ran(box: Container, command: str, *, seconds: int, keep: int) -> Ran:
    """Run a command of the project, for so many seconds at most, and keep so many bytes of what it prints."""
    box = box.with_exec(
        ["sh", "-c", RUN, "run", str(seconds), command, str(keep)], expect=ReturnType.ANY, disable_dagger_in_dagger=True
    )
    code = await box.exit_code()
    said = base64.b64decode(await box.file("/tmp/.loom-said").contents()).decode("utf-8", "replace")
    if code in (124, 137):
        said += f"\n[the command was stopped after {seconds} seconds]"
    return Ran(box, code, said)
