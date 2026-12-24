"""Whether a change holds: what the test runs said, and what that means.

Nothing here believes a model. The tests ran on clean copies, before the
change and with it, and again with the tests, and with what steers them, as
they were at the commit.
"""

from __future__ import annotations

import re
from dataclasses import asdict, dataclass

PASSED, FAILED, WEAKENED, DOES_NOT_APPLY, EMPTY = "passed", "failed", "weakened", "does-not-apply", "empty"

# Files that can say which tests run, and that a change may have good reasons to touch, such as a new package.
STEERS = {"pyproject.toml", "setup.cfg", "package.json", "Makefile", "makefile", "GNUmakefile", "justfile", "Justfile",
          "Taskfile.yml", "Rakefile", "Cargo.toml", "build.gradle", "build.gradle.kts", "pom.xml"}  # fmt: skip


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
        return None if self.setup_failed or self.cut else count(self.said)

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
SUMMARIES = (
    re.compile(r"^=* ?((?:\d+ [a-z]+(?:, )?)+) in [\d.]+s", re.M),  # pytest
    re.compile(r"^test result: \w+\. (.*)$", re.M),  # cargo
    re.compile(r"^\s*Tests:?\s+(\d+ .*)$", re.M),  # jest and vitest
    re.compile(r"^\s*(\d+ (?:passing|failing|pending))\b", re.M),  # mocha
)
UNITTEST = re.compile(r"^Ran (\d+) tests? in [\d.]+s\n+(?:OK|FAILED|NO TESTS RAN)(?: \((.*)\))?", re.M)
RSPEC = re.compile(r"^(\d+) examples?, (\d+) failures?(?:, (\d+) pending)?", re.M)
GO = re.compile(r"^\s*--- (PASS|FAIL|SKIP): ", re.M)
NODE = re.compile(r"^[#ℹ] (pass|fail|cancelled|skipped|todo) (\d+)$", re.M)


def count(said: str) -> Tests | None:
    """Read how many tests ran from what a common runner printed, or None when no line says it."""
    said = re.sub(r"\x1b\[[0-9;]*m", "", said).replace("\r\n", "\n")
    for pattern in SUMMARIES:
        if lines := pattern.findall(said):
            found = [(WORDS.get(word), int(n)) for line in lines for n, word in NUMBERS.findall(line)]
            if any(what for what, _ in found):
                return total(found)
    if runs := UNITTEST.findall(said):
        found = []
        for ran, rest in runs:
            left_out = sum(int(n) for n in re.findall(r"(?:skipped|expected failures)=(\d+)", re.sub(r"unexpected \w+=\d+", "", rest)))
            bad = sum(int(n) for n in re.findall(r"(?:failures|errors)=(\d+)", re.sub(r"expected failures=\d+", "", rest)))
            found += [(OUT, left_out), (BAD, bad), (RAN, max(int(ran) - left_out - bad, 0))]
        return total(found)
    if runs := RSPEC.findall(said):
        return total([x for ran, bad, out in runs for x in ((RAN, int(ran) - int(bad) - int(out or 0)), (BAD, int(bad)), (OUT, int(out or 0)))])
    if words := GO.findall(said):
        return total([({"PASS": RAN, "FAIL": BAD, "SKIP": OUT}[word], 1) for word in words])
    if lines := NODE.findall(said):
        return total([(WORDS[word], int(n)) for word, n in lines])
    return None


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
    apart = settings is not None and (settings.code == 0 or cannot_tell(before, after, original or settings))
    if original and original.code != 0 and not apart:
        named = ", ".join(touched or tests)
        return WEAKENED, f"the tests pass only with what the change did to the files of the tests ({named}), and not with these files as they were" + how_many(original)
    if was and not now:
        return WEAKENED, "the tests could be counted before the change, and with it the output names no number of tests"
    for run, how in ((after, "with it"), (original, "with it when the files of the tests are as they were")):
        if not was or not run or run.code != 0 or not run.tests:
            continue
        if run.tests.ran < was.ran:
            return WEAKENED, f"{was.ran} tests ran before the change, and only {run.tests.ran} run {how}" + where(touched + steers(files))
        if run.tests.left_out > was.left_out:
            return WEAKENED, f"{was.left_out} tests were left out before the change, and {run.tests.left_out} {how}" + where(touched + steers(files))
    return PASSED, "the tests pass with the change" + how_many(after)


def cannot_tell(before: Run, after: Run, run: Run) -> bool:
    """Whether a run with files as they were may fail for another reason than a test that the change leaves out.

    A file such as pyproject.toml also names the packages of the project. When
    the change needs a new one, the tests get less far with the old file than
    they did before the change, or the setup fails.
    """
    if before.tests is None:
        return run.setup_failed or after.tests is not None  # they could not run before, and they do now
    return run.tests is None or run.tests.ran < before.tests.ran


def how_many(run: Run) -> str:
    if (tests := run.tests) is None:
        return ""
    return f" ({tests.ran} ran, {tests.failed} failed, {tests.left_out} left out)"


def failed_before(run: Run) -> str:
    return f". Without the change, {run.tests.failed} failed" if run.tests and run.tests.failed else ""


def where(touched: list[str]) -> str:
    return f": the change touches {', '.join(touched)}" if touched else ""


def notes(files: dict[str, str], tests: dict[str, str], before: Run, after: Run, settings: Run | None = None) -> list[str]:
    """What a person should know beside the verdict."""
    said = []
    if named := ", ".join(steers(files)):
        said.append(f"The change touches {named}, which can say what the test command does. Read it.")
        if settings and settings.code != 0 and cannot_tell(before, after, settings):
            said.append(f"With {named} as it was, the tests do not run far enough. So no program can tell whether the change of it leaves out a test.")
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
