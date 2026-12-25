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
import re
from collections.abc import Iterable
from dataclasses import dataclass
from fnmatch import fnmatchcase

from dagger import QueryError
from dagger_clients.core import Container, Directory, File, ReturnType, Secret, core

from . import change
from .about import PROSE, TEST_CODE, Repo

GIT_IMAGE = "docker.io/library/buildpack-deps:trixie-scm"
CODE = "/code"

# The attributes of a repo can make git convert a file, such as its line ends.
# With these set, a file has the bytes that the commit holds, so a change
# fits on that commit in every clone.
AS_STORED = "-text -eol -ident -filter -working-tree-encoding"

# What running the tests of a project leaves behind, for a project whose
# .gitignore does not name it. It never belongs to a change.
LEFTOVERS = "__pycache__/\n*.py[cod]\n.pytest_cache/\n.mypy_cache/\n.ruff_cache/\n*.egg-info/\n.venv/\nnode_modules/\n.coverage\n.DS_Store\n"

GIT_SETUP = f"""
set -eu
gzip -dc /in/source.tar.gz > /tmp/source.tar
[ "$(git get-tar-commit-id < /tmp/source.tar)" = "$1" ] || {{ echo "the source is not that of the commit $1" >&2; exit 1; }}
mkdir -p "$GIT_WORK_TREE"
tar -xf /tmp/source.tar -C "$GIT_WORK_TREE" --no-same-owner
git init -q -b work
git config core.autocrlf false
git config core.fileMode true
cat > "$GIT_DIR/info/exclude" < /in/leftovers
echo '* {AS_STORED}' > "$GIT_DIR/info/attributes"
git add -A -f .
git commit -q --allow-empty -m base
git tag base
"""

# A change that begins from an earlier one. git refuses a path outside the
# folder. It writes the files where it is called and not in the work tree, so
# this has to run in there.
#
# It must not run with --index. git then compares the times of each file with
# those in the index, and never what is in it. The engine keeps a file that
# several layers have only once, with a hard link for each, and a new link
# changes a time of the file. So a step of another run could make git refuse a
# right change, also right after a refresh of the index. Without it git
# compares the lines, and the folder holds nothing but the commit.
GIT_APPLY = """
set -eu
cd "$GIT_WORK_TREE"
git apply --whitespace=nowarn /in/change.patch
git add -A -f .
git commit -q --allow-empty -m earlier
"""

GIT_TOUCHED = "mkdir -p /out && git diff --name-status --no-renames -z base HEAD > /out/files"

# The files that the change touches and that held tests at the commit, or hold
# them now when they are new, by a line that only such a file has.
GIT_TESTED = """
mkdir -p /out
git diff --name-only --no-renames -z base HEAD | while IFS= read -r -d '' path; do
	at=base
	git cat-file -e "base:$path" 2> /dev/null || at=HEAD
	if git show "$at:$path" | grep -qIE "$1"; then printf '%s\\0' "$path"; fi
done > /out/tested
"""

# Puts each file that is named back as it is at the commit, and takes away one
# that is not there. A Rust file often holds the code and its tests, so of
# such a file only the tests are put back: each item under cfg(test) or an
# attribute such as test. The rest of it is the repair. A file that is known as
# a test by its name (/in/named) goes back whole, unless it has a module of
# tests: a folder of the product may have such a name too, such as src/spec/.
GIT_ORIGINAL = r"""
set -eu
cd "$GIT_WORK_TREE"
cat > /tmp/tests.pl <<'PERL'
use strict;
use warnings;
my $comment = qr{//[^\n]*|(?<c>/\*(?:[^*/]++|(?&c)|\*(?!/)|/(?!\*))*+\*/)};
my $string = qr{\b[bc]?r(\#*)".*?"\g{-1}|"(?:[^"\\]++|\\.)*+"}s;
my $sign = qr{'(?:[^\\'\x80-\xff]|[\xc0-\xff][\x80-\xbf]+|\\.[^']*)'}s; # and no lifetime
my $token = qr{$comment|$string|$sign|\w+};
my $attribute = qr{\#(?<b>\[(?:$string|$sign|(?&b)|[^\[\]"])*+\])}s;
my $item = qr{(?<attributes>(?:$attribute(?:\s|$comment)*)+)
	(?:pub\b\s*(?:\([^)]*\)\s*)?)? (?:(?:async|unsafe|const|extern|"[^"]*")\s+)*
	(?<name>(?:mod|fn|const|static|struct|enum|union|trait|type|macro_rules!)\s+(?:mut\s+)?\w+ | impl\b[^\{;]* | use\b[^;]*)}xs;

sub of_tests {
	my ($attributes) = @_;
	$attributes =~ s/$token/$& =~ m{^\w+$} ? $& : ""/ge;
	$attributes =~ s/\b(?:not|any)\s*(\((?:[^()]++|(?1))*+\))//g; # the product may have these too
	return $attributes =~ /\#\[\s*(?:cfg\(\s*(?:all\([^\]]*)?\btest\b|(?:\w+::)*(?:test|rstest|test_case|wasm_bindgen_test)\b)/;
}

# The parts of a file in their order: the text, and for a test its name and its place, which is what the braces around it belong to.
sub parts {
	my ($code) = @_;
	my @parts = [""];
	my ($head, @in) = "";
	pos($code) = 0;
	while ((my $from = pos $code) < length $code) {
		if ($code =~ /\G$item/gc) {
			my ($attributes, $name) = @+{qw(attributes name)};
			if (of_tests($attributes)) {
				my $end = $name =~ /^(?:const|static|type|use)\b/ ? qr{;} : qr{[;\}]};
				my $deep = 0;
				while (pos($code) < length $code) {
					next if $code =~ /\G$token/gc;
					$code =~ /\G(.)/gcs;
					my $one = $1;
					$deep += ($one =~ /[(\[{]/) - ($one =~ /[)\]}]/);
					last if !$deep && $one =~ $end;
				}
				push @parts, [substr($code, $from, pos($code) - $from), $name, join("{", @in, $name)], [""];
				$head = "";
				next;
			}
			pos($code) = $from + length $attributes;
		} elsif ($code =~ /\G$comment/gc) {
		} else {
			$code =~ /\G(?:$token|.)/gcs;
			my $one = substr $code, $from, pos($code) - $from;
			push @in, $head if $one eq "{";
			pop @in if $one eq "}";
			$head = $one =~ /^[{};]$/ ? "" : $head . ($one =~ /^\s$/ ? "" : "$one ");
		}
		$parts[-1][0] .= substr $code, $from, pos($code) - $from;
	}
	return @parts;
}

my ($base, $path, $named) = @ARGV;
my ($old, $new) = map { open my $file, "<:raw", $_ or die "$_: $!"; local $/; scalar(<$file>) // "" } $base, $path;
my @old = grep { defined $_->[1] } parts($old);
my @new = parts($new);
exit 3 if ($old || $new) =~ /^(?:\s|$comment|\#!\[[^\]]*\])*?\#!\[\s*cfg\(\s*test\s*\)/;
exit 3 if $named && !grep { $_->[1] =~ /^mod/ && $_->[0] =~ /\}$/ } @old;
# A test takes the place of the one of its name in the same place, or else of its name alone.
for my $by (2, 1) {
	my %was;
	push @{$was{$_->[$by]}}, $_ for @old;
	for (grep { defined $_->[1] && !$_->[3] } @new) {
		$_->[3] = shift @{$was{$_->[$by]}};
	}
	@old = map { @{$was{$_}} } sort keys %was;
}
binmode STDOUT;
print defined $_->[1] ? $_->[3] ? $_->[3][0] : "" : $_->[0] for @new;
print "\n$_->[0]\n" for @old; # the change took these away
PERL
while IFS= read -r -d '' path; do
	mixed=
	case "/$path" in
	*/tests/* | */test.rs | */tests.rs | *_test.rs | *_tests.rs) ;;
	*.rs) if [ -f "$path" ] && [ ! -L "$path" ]; then mixed=1; fi ;;
	esac
	if [ "$mixed" ]; then
		git show "base:$path" > /tmp/base 2> /dev/null || : > /tmp/base
		named=$(grep -zxF -- "$path" /in/named 2> /dev/null | tr -d '\0' || true)
		code=0
		perl /tmp/tests.pl /tmp/base "$path" "$named" > /tmp/original || code=$?
		case "$code" in
		0) cat /tmp/original > "$path"; continue ;;
		3) ;; # a file that is all test
		*) exit "$code" ;;
		esac
	fi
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
git ls-files -z --others --ignored --exclude-per-directory=.gitignore --directory | sort -z > /tmp/ignored
"""

GIT_DIFF = """
set -eu
mkdir -p /out
# The new files and the new folders that a run of the tests writes, such as a report or target/. They are no part of a change.
: > /tmp/left
if [ -d /in/tested ]; then (cd /in/tested && GIT_WORK_TREE=/in/tested git ls-files -z --others --exclude-standard --directory --no-empty-directory > /tmp/left); fi
git add -A .
while IFS= read -r -d '' path; do
	git diff --cached --name-only --no-renames --diff-filter=A -z base -- ":(literal)$path" > /tmp/new
	[ -s /tmp/new ] || continue
	git update-index -z --force-remove --stdin < /tmp/new
	printf '%s\\0' "$path" >> /tmp/left-out
done < /tmp/left
git diff --name-only --no-renames -z begun ready > /tmp/written
while IFS= read -r -d '' path; do
	if git diff --cached --quiet ready -- ":(literal)$path"; then git reset -q begun -- ":(literal)$path"; fi
done < /tmp/written
show() { git diff --cached --no-renames --no-ext-diff --no-textconv --src-prefix=a/ --dst-prefix=b/ "$@" base; }
show --binary --full-index > /out/diff
# A file in another encoding than UTF-8 cannot stand in a text, so it goes in as git writes a binary file.
if ! iconv -f UTF-8 -t UTF-8 /out/diff > /dev/null 2>&1; then
	echo '* -diff' >> "$GIT_DIR/info/attributes"
	show --binary --full-index > /out/diff
fi
show --name-status -z > /out/files
# And what the .gitignore of the project leaves out and was not there before the work.
git ls-files -z --others --ignored --exclude-per-directory=.gitignore --directory | sort -z | comm -z -13 /tmp/ignored - >> /tmp/left-out
cp /tmp/left-out /out/left-out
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
    seconds: int = 0  # after which it was stopped, or 0
    cut: bool = False  # said has a hole


class NoImage(ValueError):
    """The image that the person named cannot run a command."""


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


async def with_tests(history: Container) -> set[str]:
    """The files that the change touches and that hold tests, whatever their names are."""
    box = history.with_exec(["bash", "-c", GIT_TESTED, "tested", TEST_CODE], disable_dagger_in_dagger=True)
    return {path for path in (await box.file("/out/tested").contents()).split("\0") if path and not path.endswith(PROSE)}


def with_original(history: Container, paths: Iterable[str], named: Iterable[str]) -> Container:
    """The git container with these files as they are at the commit, and of a Rust file with its code only the tests.

    named are the files that are tests by their name, and not only by what is in them.
    """
    box = history
    for name, listed in (("original", paths), ("named", named)):
        box = box.with_new_file(f"/in/{name}", "".join(f"{path}\0" for path in listed))
    return box.with_exec(["bash", "-c", GIT_ORIGINAL], disable_dagger_in_dagger=True)


def ready(history: Container, tree: Directory) -> Container:
    """The git container that knows the code as it was before the setup, and as the setup left it."""
    return with_tree(history, tree).with_exec(["bash", "-c", GIT_READY], disable_dagger_in_dagger=True)


def with_tree(history: Container, tree: Directory) -> Container:
    return history.without_directory(CODE).with_directory(CODE, tree)


async def difference(history: Container, tree: Directory, tested: Directory | None = None) -> tuple[str, dict[str, str], list[str]]:
    """What changed from the commit to the tree: the diff, each file with how it changed, and which new files are left out.

    The history comes from ready. What only the setup changed is left out, and
    so is a new file or folder that a run of the tests writes, and one that
    .gitignore names. tested is the code after such a run, before the work
    began.
    A change that nobody could read is a TooLarge.
    """
    box = with_tree(history, tree)
    if tested:
        box = box.with_directory("/in/tested", tested)
    box = box.with_exec(["bash", "-c", GIT_DIFF], disable_dagger_in_dagger=True)
    diff = box.file("/out/diff")
    if (size := await diff.size()) > LARGEST:
        listed = await box.with_exec(["bash", "-c", GIT_LARGEST], disable_dagger_in_dagger=True).stdout()
        raise TooLarge(f"the change has {size} bytes, and {LARGEST} is the most. Its largest files are {', '.join(listed.splitlines())}")
    left_out = [name for name in (await box.file("/out/left-out").contents()).split("\0") if name and not is_leftover(name)]
    return await diff.contents(), change.files(await box.file("/out/files").contents()), left_out


def is_leftover(path: str) -> bool:
    """Whether a tool left this behind, by its name or that of a folder above it."""
    patterns = [pattern.rstrip("/") for pattern in LEFTOVERS.split()]
    return any(fnmatchcase(part, pattern) for part in path.strip("/").split("/") for pattern in patterns)


async def usable(repo: Repo) -> None:
    """Try the image that the person named, so that a wrong one has a reason that names it. That is a NoImage."""
    try:
        await core().container().from_(repo.image).with_exec(["sh", "-c", "command -v timeout base64"], disable_dagger_in_dagger=True).sync()
    except QueryError as err:
        why = (str(err).strip().splitlines() or ["no reason"])[-1][:300]
        raise NoImage(f"the image {repo.image!r} could not be used: it has to be there, and to have sh, timeout and base64 ({why})") from None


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
    cut = re.search(r"^\[\.\.\. \d+ bytes are left out here \.\.\.\]$", said, re.M) is not None
    stopped = code in (124, 137)
    if stopped:
        said += f"\n[the command was stopped after {seconds} seconds]"
    return Ran(box, code, said, seconds if stopped else 0, cut)
