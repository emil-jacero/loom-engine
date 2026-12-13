"""Tests of loom_arm.py: python3 -m unittest test_loom_arm, from eval/.

The loom arm starts the workflow folder workflows/deep-research and freezes
it (spec workflow-manifests of the change migrate-workflows-to-manifests,
scenario "The loom arm starts the deep-research folder and freezes it"): the
loom start command names workflows/deep-research, the environment of loom
holds no LOOM_MODULES, and the clean-tree list holds workflows.

No test runs a command. A stand-in takes the place of subprocess.run: it
answers git, go build and the loom binary, and fails the test on any other
command. Its loom start fails, so the script stops after one start and serves
no run. The model key and the search key are placeholders, and no model and
no search service is called.
"""

import contextlib
import io
import os
import pathlib
import subprocess
import sys
import tempfile
import unittest
from unittest import mock

import loom_arm

REPO = pathlib.Path(__file__).resolve().parent.parent
FOLDER = REPO / "workflows" / "deep-research"
STUB = REPO / "workflows" / "stub"  # a folder that a caller names with --module, relative to the repo root
# A change under the workflow folder, as git status --porcelain prints it.
CHANGED = " M workflows/deep-research/modules/write/src/deep_research_write/checks.py"


class StandIn:
    """A stand-in for subprocess.run, for the commands that loom_arm.py runs.

    calls keeps each command: its arguments, its folder and its environment.
    dirty is the output of git status --porcelain for the whole tree; the
    stand-in prints the lines whose path lies under a path that the command
    names, as git does.
    """

    def __init__(self, dirty=""):
        self.calls = []
        self.dirty = dirty

    def __call__(self, args, *rest, cwd=None, env=None, **options):
        args = [str(a) for a in args]
        self.calls.append({"args": args, "cwd": cwd, "env": env})
        if args[:3] == ["git", "status", "--porcelain"]:
            paths = args[args.index("--") + 1:] if "--" in args else []
            lines = [line for line in self.dirty.splitlines() if self.under(line[3:], paths)]
            return subprocess.CompletedProcess(args, 0, stdout="\n".join(lines), stderr="")
        if args[:2] == ["git", "rev-parse"]:
            return subprocess.CompletedProcess(args, 0, stdout="0" * 40 + "\n", stderr="")
        if args[:2] == ["go", "build"]:
            return subprocess.CompletedProcess(args, 0, stdout="", stderr="")
        if pathlib.Path(args[0]).name == "loom":
            return subprocess.CompletedProcess(args, 1, stdout="loom: start: refused by the test", stderr=None)
        raise AssertionError(f"loom_arm.py ran a command that the test does not stand in for: {args}")

    @staticmethod
    def under(path, paths):
        return any(path == p or path.startswith(p.rstrip("/") + "/") for p in paths)

    def loom_calls(self):
        return [c for c in self.calls if pathlib.Path(c["args"][0]).name == "loom"]

    def starts(self):
        return [c for c in self.loom_calls() if c["args"][1:2] == ["start"]]

    def clean_tree_checks(self):
        return [c for c in self.calls if c["args"][:3] == ["git", "status", "--porcelain"]]


def no_process(*args, **kwargs):
    raise AssertionError(f"loom_arm.py started a process that the test does not stand in for: {args}")


class LoomArmCase(unittest.TestCase):
    def run_scored(self, stand_in, *extra, where=None):
        """Run the scored round of question 1 with the stand-in. Return the exit code and the output.

        extra goes after the script's own arguments, such as --module; with
        none the script starts its default folder. where is the folder that
        the caller runs the script from; with none it is the test's own.
        """
        home, out = tempfile.TemporaryDirectory(), tempfile.TemporaryDirectory()
        self.addCleanup(home.cleanup)
        self.addCleanup(out.cleanup)
        argv = ["loom_arm.py", "--only", "1", "--home", home.name, "--out", out.name, *extra]
        keys = {"ANTHROPIC_API_KEY": "placeholder", "BRAVE_API_KEY": "placeholder"}
        printed = io.StringIO()
        with (
            mock.patch.object(subprocess, "run", stand_in),
            mock.patch.object(subprocess, "Popen", no_process),
            mock.patch.dict(os.environ, keys),
            mock.patch.object(sys, "argv", argv),
            contextlib.chdir(where or os.getcwd()),
            contextlib.redirect_stdout(printed),
        ):
            # The environment of the test may hold LOOM_MODULES; the script must not add it.
            os.environ.pop("LOOM_MODULES", None)
            with self.assertRaises(SystemExit) as caught:
                loom_arm.main()
        return caught.exception.code, printed.getvalue()

    def only_start(self, stand_in):
        starts = stand_in.starts()
        self.assertEqual(len(starts), 1, f"the script ran loom start {len(starts)} times, want once: {[c['args'][1:3] for c in starts]}")
        return starts[0]


class TheLoomArmStartsTheDeepResearchFolder(LoomArmCase):
    # Scenario: The loom arm starts the deep-research folder and freezes it.
    # The command names workflows/deep-research: the workflow argument of loom
    # start, read from the folder that loom runs in, is that folder.
    def test_the_start_command_names_the_folder_workflows_deep_research(self):
        stand_in = StandIn()
        self.run_scored(stand_in)
        start = self.only_start(stand_in)
        self.assertGreaterEqual(len(start["args"]), 3, f"loom start names no workflow: {start['args']}")
        workflow = pathlib.Path(start["args"][2])
        where = pathlib.Path(start["cwd"] or os.getcwd())
        self.assertEqual(
            (where / workflow).resolve(), FOLDER.resolve(),
            f"loom start names the workflow {start['args'][2]!r}, run in {where}, want the folder {FOLDER}",
        )

    # A caller may name another folder with --module, relative to the folder
    # it runs the script from. loom runs in the store folder, so the script
    # must pass loom start that folder resolved against the caller's folder:
    # --module workflows/stub, run from the repo root, starts the repo's
    # workflows/stub, not a workflows/stub under the store.
    def test_a_relative_module_folder_names_the_folder_under_the_callers_folder(self):
        stand_in = StandIn()
        self.run_scored(stand_in, "--module", "workflows/stub", where=REPO)
        start = self.only_start(stand_in)
        self.assertGreaterEqual(len(start["args"]), 3, f"loom start names no workflow: {start['args']}")
        workflow = pathlib.Path(start["args"][2])
        where = pathlib.Path(start["cwd"] or REPO)
        self.assertEqual(
            (where / workflow).resolve(), STUB.resolve(),
            f"loom start names the workflow {start['args'][2]!r}, run in {where}, want the folder {STUB}",
        )

    # Scenario: the environment holds no LOOM_MODULES.
    def test_no_call_of_loom_has_LOOM_MODULES_in_its_environment(self):
        stand_in = StandIn()
        self.run_scored(stand_in)
        calls = stand_in.loom_calls()
        self.assertTrue(calls, "the script did not run loom")
        for call in calls:
            env = call["env"] if call["env"] is not None else os.environ
            # assertNotIn would print the whole environment, keys and all.
            self.assertFalse("LOOM_MODULES" in env, f"loom {call['args'][1]} runs with LOOM_MODULES={env.get('LOOM_MODULES')!r}")


class TheLoomArmFreezesTheWorkflowFolders(LoomArmCase):
    # Scenario: the clean-tree list holds workflows.
    def test_the_clean_tree_list_holds_workflows(self):
        self.assertIn("workflows", loom_arm.FROZEN)

    def test_a_scored_run_checks_that_the_tree_under_workflows_is_clean(self):
        stand_in = StandIn()
        self.run_scored(stand_in)
        checks = stand_in.clean_tree_checks()
        self.assertEqual(len(checks), 1, f"the script checked the tree {len(checks)} times, want once: {[c['args'] for c in checks]}")
        args = checks[0]["args"]
        paths = args[args.index("--") + 1:] if "--" in args else []
        self.assertIn("workflows", paths, f"the check of a clean tree names the paths {paths}, want workflows among them")

    def test_a_change_under_workflows_stops_a_scored_run_before_loom_starts(self):
        stand_in = StandIn(dirty=CHANGED)
        code, _ = self.run_scored(stand_in)
        started = [c["args"][1:3] for c in stand_in.starts()]
        self.assertFalse(started, f"a scored run started loom with a change under workflows/: {started}")
        self.assertIsInstance(code, str, f"the script ended with the code {code!r}, want an error that names the change")
        self.assertIn(CHANGED.strip(), code)


if __name__ == "__main__":
    unittest.main()
