"""Run with: python3 -m unittest discover -s workflows/deep-research/modules/write/tests

The artifact that the step write returns, report.md, with its why. The why
says why the step wrote this revision. The code of the step writes it: no
model is asked for it.

The suite reads the step module write of the workflow folder
workflows/deep-research (change migrate-workflows-to-manifests). It finds the
Python package of the module as the one folder under src that holds
artifacts.py.
"""

import sys
import unittest
from pathlib import Path

TESTS = Path(__file__).resolve().parent
STEP = TESTS.parent  # workflows/deep-research/modules/write
ROOT = TESTS.parents[4]


def package_folder(source):
    """Return the folder of the Python package of the step module: the one folder under src that holds this source file, or None."""
    found = sorted((STEP / "src").glob(f"*/{source}"))
    return found[0].parent if len(found) == 1 else None


PACKAGE = package_folder("artifacts.py")
MISSING = f"the step module {STEP.relative_to(ROOT)} holds no Python package with artifacts.py under src"

if PACKAGE:
    sys.path.insert(0, str(PACKAGE))
    from artifacts import report_artifacts  # noqa: E402
else:
    report_artifacts = None

REPORT = "# Heat pumps\n\nA heat pump costs money.\n"


def findings(count):
    return [
        {"angle": 1, "claim": f"Claim {n}.", "url": f"https://example.org/{n}", "quote": f"Quote {n}.", "source": "ab" * 32}
        for n in range(1, count + 1)
    ]


def only(artifacts, name):
    named = [a for a in artifacts if a["name"] == name]
    if len(named) != 1:
        raise AssertionError(f"expected one artifact named {name!r}, got {artifacts!r}")
    return named[0]


class WriteCase(unittest.TestCase):
    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)


class ReportArtifacts(WriteCase):
    # Scenario: The report says what it was written from.
    def test_the_report_says_from_how_many_findings_it_was_written(self):
        for count in (3, 7):
            with self.subTest(findings=count):
                why = only(report_artifacts(REPORT, findings(count)), "report.md")["why"]
                self.assertRegex(why, rf"(?<!\d){count}(?!\d)", f"the why does not name {count} findings: {why!r}")
                self.assertIn("finding", why.lower())

    # Done when: report.md keeps the envelope form of today, plus why.
    def test_report_md_keeps_its_name_type_and_content(self):
        report = only(report_artifacts(REPORT, findings(3)), "report.md")
        self.assertEqual(
            {k: v for k, v in report.items() if k != "why"},
            {"name": "report.md", "media_type": "text/markdown", "content": REPORT},
        )


class EveryArtifactHasAWhy(WriteCase):
    # Done when: the function of write returns each artifact with a why.
    def test_every_artifact_of_write_has_a_why_that_is_not_empty(self):
        artifacts = report_artifacts("# Report\n", findings(2))
        self.assertTrue(artifacts, "write returned no artifact")
        for artifact in artifacts:
            why = artifact.get("why")
            self.assertIsInstance(why, str, f"{artifact['name']} has no why")
            self.assertTrue(why.strip(), f"{artifact['name']} has an empty why")


if __name__ == "__main__":
    unittest.main()
