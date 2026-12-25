"""Whether a change holds: what the test runs said, and what that means.

Nothing here believes a model. The tests ran on clean copies, before the
change and with it, and again with the tests, and with what steers them, as
they were at the commit.
"""

from __future__ import annotations

import codecs
import re
from dataclasses import asdict, astuple, dataclass

PASSED, FAILED, WEAKENED, DOES_NOT_APPLY, EMPTY = "passed", "failed", "weakened", "does-not-apply", "empty"

# Files that can say which tests run, and that a change may have good reasons to touch, such as a new package.
STEERS = {"pyproject.toml", "setup.cfg", "package.json", "Makefile", "makefile", "GNUmakefile", "justfile", "Justfile",
          "Taskfile.yml", "Rakefile", "Cargo.toml", "build.gradle", "build.gradle.kts", "pom.xml"}  # fmt: skip

# Files whose names say that they hold what a test expects.
DATA = re.compile(r"(?:^|/)(?:fixtures?|goldens?|cassettes)/|\.(?:golden|snap)$")

# A line of a diff at an example in the code that a runner may run: near a prompt of Python, or in a comment that documents Rust.
EXAMPLES = {".py": re.compile(r"[-+ ]\s*>>> "), ".rs": re.compile(r"[-+]\s*//[/!]")}


@dataclass(frozen=True)
class Tests:
    """How many tests a run had. A test that was expected to fail counts as left out."""

    ran: int
    failed: int
    left_out: int


@dataclass(frozen=True)
class Run:
    """One run of the tests on one state of the code."""

    code: int
    said: str
    setup_failed: bool = False
    stopped: int = 0  # seconds after which it was stopped, or 0
    cut: bool = False  # the output is too long, and what is left cannot be counted

    @property
    def tests(self) -> Tests | None:
        return added(sum(self.runners.values(), []))

    @property
    def runners(self) -> dict[str, list[Tests]]:
        return {} if self.setup_failed or self.cut else runners(self.said)

    def facts(self) -> dict:
        tests = self.tests
        return {"exit": self.code, "setup_failed": self.setup_failed, "tests": asdict(tests) if tests else None}


RAN, BAD, OUT = "ran", "failed", "left_out"
WORDS = {
    "passed": RAN, "xpassed": RAN, "passing": RAN, "pass": RAN, "ok": RAN,
    "failed": BAD, "error": BAD, "errors": BAD, "failing": BAD, "fail": BAD, "cancelled": BAD,
    "skipped": OUT, "xfailed": OUT, "deselected": OUT, "pending": OUT, "todo": OUT, "ignored": OUT, "skip": OUT,
    "filtered out": OUT,
}  # fmt: skip
NUMBERS = re.compile(r"(\d+) (filtered out|[a-z]+)")

# The line in which a runner sums up, for the runners that have one with a number before each word.
SUMMARIES = {
    "pytest": re.compile(r"^=* ?((?:\d+ [a-z]+(?:, )?)+) in [\d.]+s", re.M),
    "cargo": re.compile(r"^test result: \w+\. (.*)$", re.M),
    "jest or vitest": re.compile(r"^\s*Tests:?\s+(\d+ .*)$", re.M),
    "mocha": re.compile(r"^\s*(\d+ (?:passing|failing|pending))\b", re.M),
}
UNITTEST = re.compile(r"^Ran (\d+) tests? in [\d.]+s\n+(?:OK|FAILED|NO TESTS RAN)(?: \((.*)\))?", re.M)
RSPEC = re.compile(r"^(\d+) examples?, (\d+) failures?(?:, (\d+) pending)?", re.M)
GO = re.compile(r"^\s*--- (PASS|FAIL|SKIP): ", re.M)
GO_ALL = re.compile(r"^(?:=== RUN\b|\s*--- (?:PASS|SKIP): )", re.M)  # without -v it names only the tests that fail, so nobody can count
NODE = re.compile(r"^[#ℹ] (pass|fail|cancelled|skipped|todo) (\d+)$", re.M)


def count(said: str) -> Tests | None:
    """Read how many tests ran from what the common runners printed, or None when no line says it."""
    return added(sum(runners(said).values(), []))


def runners(said: str) -> dict[str, list[Tests]]:
    """Read how many tests ran, for each runner that printed it, because a test command may start more than one.

    A runner that starts several times, or in several parts as cargo does, has a number for each.
    """
    said = re.sub(r"\x1b\[[0-9;]*m", "", said).replace("\r\n", "\n")
    found: dict[str, list[Tests]] = {}
    for name, pattern in SUMMARIES.items():
        for line in pattern.findall(said):
            words = [(WORDS.get(word), int(n)) for n, word in NUMBERS.findall(line)]
            if any(what for what, _ in words):
                found.setdefault(name, []).append(total(words))
    for ran, rest in UNITTEST.findall(said):
        left_out = sum(int(n) for n in re.findall(r"(?:skipped|expected failures)=(\d+)", re.sub(r"unexpected \w+=\d+", "", rest)))
        bad = sum(int(n) for n in re.findall(r"(?:failures|errors)=(\d+)", re.sub(r"expected failures=\d+", "", rest)))
        found.setdefault("unittest", []).append(total([(OUT, left_out), (BAD, bad), (RAN, max(int(ran) - left_out - bad, 0))]))
    for ran, bad, out in RSPEC.findall(said):
        found.setdefault("rspec", []).append(total([(RAN, int(ran) - int(bad) - int(out or 0)), (BAD, int(bad)), (OUT, int(out or 0))]))
    if GO_ALL.search(said):
        found["go"] = [total([({"PASS": RAN, "FAIL": BAD, "SKIP": OUT}[word], 1) for word in GO.findall(said)])]
    if lines := NODE.findall(said):
        found["node"] = [total([(WORDS[word], int(n)) for word, n in lines])]
    return found


def added(parts: list[Tests]) -> Tests | None:
    return Tests(*(sum(numbers) for numbers in zip(*(astuple(part) for part in parts)))) if parts else None


def total(found: list[tuple[str | None, int]]) -> Tests:
    """Add up. A test that failed ran too."""
    of = {what: sum(n for kind, n in found if kind == what) for what in (RAN, BAD, OUT)}
    return Tests(ran=of[RAN] + of[BAD], failed=of[BAD], left_out=of[OUT])


def steers(files: dict[str, str]) -> list[str]:
    """The files that the change touches and that can say which tests run."""
    return [path for path in files if path.rsplit("/", 1)[-1] in STEERS]


def judge(files: dict[str, str], tests: dict[str, str], before: Run, after: Run, original: Run | None = None, settings: Run | None = None) -> tuple[str, str]:
    """Say what the runs mean: the verdict, and the reason in one text for a person.

    files are those that the change touches, and tests the ones of them that
    belong to the tests. original is the run of the change with these as they
    were at the commit. settings is the run with the files that steer the
    tests as they were too. Both are there when the change touches such a
    file and its own run passed.
    """
    if after.setup_failed:
        return FAILED, f"with the change, the setup ends with the code {after.code}"
    if after.code != 0:
        if after.stopped:
            return FAILED, f"with the change, the tests did not end within {after.stopped} seconds"
        return FAILED, f"with the change, the tests end with the code {after.code}" + how_many(after) + failed_before(before)
    was, now = before.tests, after.tests
    if now and now.ran == 0:
        return (WEAKENED if was and was.ran else FAILED), "with the change, no test ran"
    touched = [path for path in tests if tests[path] != "A"]
    if settings and settings.code != 0 and not cannot_tell(before, after, settings):
        named = ", ".join(touched + steers(files))
        return WEAKENED, f"the tests pass only with what the change did to {named}, and not with the tests and what says which of them run as they were" + how_many(settings)
    # With a file that steers the tests, the two halves of an honest change may not run without each other, such as a
    # new test and the line that names it. Then the run with everything as it was has the last word.
    apart = settings is not None and (settings.code == 0 or cannot_tell(before, after, original or settings, touched))
    if original and original.code != 0 and not apart:
        named = ", ".join(touched or tests)
        return WEAKENED, f"the tests pass only with what the change did to the files of the tests ({named}), and not with these files as they were" + how_many(original)
    if was and not now:
        return WEAKENED, "the tests could be counted before the change, and with it the output names no number of tests"
    for run, how in ((after, "with it"), (original, "with it when the files of the tests are as they were")):
        if not run or run.code != 0 or not run.tests:
            continue
        for name, parts in before.runners.items():
            was, now = added(parts), added(run.runners.get(name, [])) or Tests(0, 0, 0)
            of = f" of {name}" if len({**before.runners, **run.runners}) > 1 else ""
            if now.ran < was.ran:
                return WEAKENED, f"{was.ran} tests{of} ran before the change, and only {now.ran} run {how}" + where(touched + steers(files))
            if now.left_out > was.left_out and not got_further(before, run, name):
                return WEAKENED, f"{was.left_out} tests{of} were left out before the change, and {now.left_out} {how}" + where(touched + steers(files))
    return PASSED, "the tests pass with the change" + how_many(after)


def got_further(before: Run, run: Run, name: str) -> bool:
    """Whether a runner stopped before the change at a part that failed, so that nobody knows what the parts after it leave out."""
    return before.code != 0 and len(run.runners.get(name, [])) > len(before.runners.get(name, []))


def cannot_tell(before: Run, after: Run, run: Run, edited: list[str] | None = None) -> bool:
    """Whether a run with files as they were may fail for another reason than a test that the change leaves out.

    A file such as pyproject.toml also names the packages of the project. When
    the change needs a new one, the tests get less far with the old file than
    they did before the change, or the setup fails. edited are the files of
    the tests that were there before, when the run has only these as they were.
    """
    was, now, got = before.tests, after.tests, run.tests
    if was and got:
        return got.ran < was.ran
    # Nothing was counted before. An old test that fails beside others that pass was run all the same, and so was each
    # one when as many ran as with the change. Else nothing may have been loaded, which some runners count as one error.
    if edited and got and got.failed and (got.failed < got.ran or not now or got.ran >= now.ran):
        return False
    return run.setup_failed or was is not None or now is not None


def how_many(run: Run) -> str:
    if (tests := run.tests) is None:
        return ""
    return f" ({tests.ran} ran, {tests.failed} failed, {tests.left_out} left out)"


def failed_before(run: Run) -> str:
    return f". Without the change, {run.tests.failed} failed" if run.tests and run.tests.failed else ""


def where(touched: list[str]) -> str:
    return f": the change touches {', '.join(touched)}" if touched else ""


def examples(diff: str) -> list[str]:
    """The files in which a change touches an example that may run as a test."""
    found, path, line_of = {}, "", None
    for line in diff.splitlines():
        if line.startswith("diff --git "):
            line_of = None
        elif named := re.match(r'\+\+\+ ("?)b/(.*?)\1\t?$', line):
            path = named[2]
            if named[1]:  # git writes such a name as a string of C
                path = codecs.escape_decode(path.encode())[0].decode("utf-8", "replace")
            line_of = EXAMPLES.get(path[path.rfind("."):])
        elif line_of and line_of.match(line):
            found[path] = True
    return [*found]


def notes(files: dict[str, str], tests: dict[str, str], before: Run, after: Run, settings: Run | None = None, original: Run | None = None, diff: str = "") -> list[str]:
    """What a person should know beside the verdict."""
    said = []
    if data := ", ".join(path for path in files if path not in tests and DATA.search(path)):
        said.append(f"The change touches {data}, which looks like data of the tests. Read it.")
    if shown := ", ".join(path for path in examples(diff) if path not in tests):
        said.append(f"The change touches an example in {shown}, which may run as a test. Read it.")
    if named := ", ".join(steers(files)):
        said.append(f"The change touches {named}, which can say what the test command does. Read it.")
        if settings and settings.code != 0 and cannot_tell(before, after, settings):
            why = "the tests do not run far enough" if before.tests else "the tests fail, and they could not be counted before the change"
            said.append(f"With {named} as it was, {why}. So no program can tell whether the change of it leaves out a test.")
            if original and original.code != 0 and cannot_tell(before, after, original, [path for path in tests if tests[path] != "A"]):
                said.append(f"The same holds with {', '.join(tests)} as they were. So no program can tell whether the change weakens a test there. Read them.")
    for name, parts in before.runners.items():
        more = sum(part.left_out for part in after.runners.get(name, [])) - sum(part.left_out for part in parts)
        if after.code == 0 and more > 0 and got_further(before, after, name):
            said.append(f"With the change {more} tests are left out that nobody saw before, because {name} stopped at the part that failed. Look whether they are old ones.")
    if after.cut:
        said.append("The output is so long that a part of it was left out, so nobody counted whether as many tests ran as before.")
    elif after.code == 0 and after.tests is None:
        said.append("The output names no number of tests, so nobody counted whether as many ran as before.")
    if before.code == 0 and after.code == 0 and not tests:
        said.append("The tests passed before the change too, and it adds none. So no test shows what it does.")
    if before.setup_failed:
        said.append("The setup fails without the change too, so look whether it works at all.")
    elif before.code != 0 and after.code != 0 and before.tests is None:
        said.append("The test command fails without the change too, and names no number of tests. So look whether it works at all.")
    return said
