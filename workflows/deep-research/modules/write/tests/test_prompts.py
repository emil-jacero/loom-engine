"""Run with: python3 -m unittest discover -s workflows/deep-research/modules/write/tests

A guard: it pins what the role write of the deep-research workflow asks its
model, as the code gave it before the change add-project-artifacts. It fails
when a change alters a prompt. The change migrate-workflows-to-manifests
moves the role into its own step module and SHALL keep its prompts.

The suite reads the step module write of the workflow folder
workflows/deep-research. It finds the Python package of the module as the
one folder under src that holds prompts.py, and it reads the shared package
loom_role from modules/role.
"""

import hashlib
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


PACKAGE = package_folder("prompts.py")
MISSING = f"the step module {STEP.relative_to(ROOT)} holds no Python package with prompts.py under src"

sys.path.insert(0, str(ROOT / "modules" / "role" / "src"))  # the shared package loom_role
if PACKAGE:
    sys.path.insert(0, str(PACKAGE))
    import prompts  # noqa: E402
else:
    prompts = None

TODAY = "2026-11-28"
QUESTION = "Which heat pump suits a small house?"
ANGLE = {"question": "What does a heat pump cost to install?", "why": "The report compares the cost of each option."}
BUNDLE = {
    "run": "r1",
    "step": "scope",
    "input": {"question": QUESTION},
    "outputs": {
        "scope": {"angles": [ANGLE]},
        "research": {
            "findings": [{"angle": 1, "claim": "It costs 9000 euro.", "url": "https://example.org/cost", "quote": "It costs 9000 euro."}],
            "gaps": [{"angle": 1, "text": "No price for 2026."}],
            "dropped": [],
        },
    },
}

# SHA-256 of the system prompt of write in prompts.py of modules/research at commit 22dfa0f.
SYSTEM_DIGESTS = {
    "WRITE_SYSTEM": "f474ef1de99062cefda777405398ec6fcfc10e760a55d511fdc7e369ff4dc7cf",
}


class PromptsAreTheSameAsBefore(unittest.TestCase):
    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)

    # Guard. Requirement: the change SHALL NOT alter what a model is asked.
    def test_the_system_prompts_are_the_same_as_before(self):
        for name, digest in SYSTEM_DIGESTS.items():
            with self.subTest(prompt=name):
                self.assertEqual(hashlib.sha256(getattr(prompts, name).encode()).hexdigest(), digest)

    # Guard. The writer's prompt.
    def test_the_write_prompt_is_the_same_as_before(self):
        # Scenario: The prompts of the deep-research roles stay the same
        # Fails when: the prompt of write for the pinned bundle, which has no memory, changes.
        # Guard: the rename does not change what write asks.
        self.assertEqual(
            prompts.write(BUNDLE, TODAY),
            f"Today's date is {TODAY}. It is for judging what is recent. The request may forbid stating it.\n\n"
            f"<request>\n{QUESTION}\n</request>\n\n"
            '<angle number="1">\n'
            "What does a heat pump cost to install?\n\n"
            "Finding: It costs 9000 euro.\n"
            "  address: https://example.org/cost\n"
            '  quote: "It costs 9000 euro."\n\n'
            "Gaps:\n"
            "- No price for 2026.\n"
            "</angle>\n\n"
            "Write the report now.",
        )


if __name__ == "__main__":
    unittest.main()
