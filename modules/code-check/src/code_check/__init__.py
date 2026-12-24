"""The step that proves a change of a repo. It is a program and calls no model.

It puts the change on a clean copy of its commit and runs the tests of the
project there. It runs them without the change too, and once more with the
files of the tests as they were at the commit when the change touches them. It
takes nothing that a step with a model says about the tests.

It ends as done only when the change passed. What it found is kept in any
case: result for a program, check.md for a person. After a change here, run
`dagger generate -y`.
"""

from __future__ import annotations

import asyncio
import json

from dagger import function, object_type
from dagger_clients.core import Container, Directory, File, Secret
from loom_code import about, box, change, proof
from loom_role import role

MINUTES = 6  # for the setup, and again for each run of the tests: 24 at most, and loom serve ends a launch after 30
KEEP = 400_000  # bytes of the output that are read to count the tests
SHOW = 6_000  # signs of the output that a person gets to read


@object_type
class CodeCheck:
    @function(cache="never")
    async def run(self, bundle: File, files: Directory, gateway_proxy: Secret | None = None) -> str:
        """Run the tests before and with the change, and say what it is worth."""
        given = json.loads(await bundle.contents())
        try:
            repo = about.read(given)
            base, source, text = change.given(given)
            if not text:
                raise ValueError(f"the step takes no {change.NAME}")
        except ValueError as err:
            return role.envelope("invalid", error=str(err))
        clean = await box.unpacked(files.file(source["path"]), base["commit"])
        found: dict = {"repo": base["repo"], "commit": base["commit"], "command": repo.test}
        if not change.diff(text):
            return report(repo, found, proof.EMPTY, "the change is empty")
        try:
            changed = await box.applied(clean, text)
        except box.DoesNotApply as err:
            return report(repo, found, proof.DOES_NOT_APPLY, f"the change does not fit on its commit: {err}")
        touched = await box.touched(changed)
        found["files"] = touched

        async def tests(state: Container) -> proof.Run:
            shop = box.workshop(repo, state.directory(box.CODE), gateway_proxy, given["run"])
            if repo.setup:
                ready = await box.ran(shop, repo.setup, seconds=MINUTES * 60, keep=KEEP)
                if ready.code != 0:
                    return proof.Run(ready.code, ready.said, setup_failed=True)
                shop = ready.box
            ended = await box.ran(shop, repo.test, seconds=MINUTES * 60, keep=KEEP)
            return proof.Run(ended.code, ended.said)

        before, after = await asyncio.gather(tests(clean), tests(changed))
        of_tests = {path: how for path, how in touched.items() if repo.is_test(path)}
        original = await tests(box.with_original(changed, of_tests)) if of_tests and after.code == 0 else None
        verdict, reason = proof.judge(repo, touched, before, after, original)
        found["runs"] = {name: run.facts() for name, run in (("before", before), ("after", after), ("original_tests", original)) if run}
        found["test_files"] = of_tests
        found["notes"] = proof.notes(repo, touched, before, after)
        return report(repo, found, verdict, reason, before=before, after=after, original=original)


TITLES = {
    "before": "Without the change",
    "after": "With the change",
    "original": "With the change, and the files of the tests as they were",
}
HOW = {"A": "new", "M": "changed", "D": "deleted", "T": "of another type now"}


def report(repo: about.Repo, found: dict, verdict: str, reason: str, **runs: proof.Run | None) -> str:
    """Return the envelope with the result, and with the same as a text for a person."""
    result = {"verdict": verdict, "reason": reason, **found}
    lines = [f"# The check of the change: {verdict}", "", f"{reason[:1].upper()}{reason[1:]}.", ""]
    lines += [f"- Repo: {found['repo']}, commit {found['commit']}", f"- Test command: `{found['command']}`"]
    for path, how in found.get("files", {}).items():
        lines.append(f"- {path}: {HOW.get(how, how)}" + (", a file of the tests" if repo.is_test(path) else ""))
    if noted := found.get("notes"):
        lines += ["", *noted]
    for name, run in runs.items():
        if run:
            what = "The setup" if run.setup_failed else "The test command"
            lines += ["", f"## {TITLES[name]}", "", f"{what} ended with the code {run.code}.", "", fenced(run.said)]
    artifact = {"name": "check.md", "media_type": "text/markdown", "content": "\n".join(lines) + "\n", "why": f"The check of the change: {reason}.",
                "facts": {"check.verdict": verdict, "check.commit": found["commit"]}}  # fmt: skip
    error = "" if verdict == proof.PASSED else f"the change is not proved ({verdict}): {reason}"
    return role.envelope("invalid" if error else "done", {"result": result}, artifacts=[artifact], error=error)


def fenced(said: str) -> str:
    """The end of an output, in a fence that nothing in it can close."""
    if len(said) > SHOW:
        said = f"[... {len(said) - SHOW} signs are left out here ...]\n{said[-SHOW:]}"
    fence = "```"
    while fence in said:
        fence += "`"
    return f"{fence}text\n{said.rstrip() or '(it printed nothing)'}\n{fence}"
