"""Run with: python3 -m unittest discover -s workflows/deep-research/modules/scope/tests

A guard: it pins what the role scope of the deep-research workflow asks its
model, as the code gave it before the change add-project-artifacts. It
fails when a change alters a prompt. The change migrate-workflows-to-manifests
moves the role into its own step module and SHALL keep its prompts.

The suite reads the step module scope of the workflow folder
workflows/deep-research. It finds the Python package of the module as the
one folder under src that holds prompts.py, and it reads the shared package
loom_role from modules/role.
"""

import hashlib
import sys
import unittest
from pathlib import Path

TESTS = Path(__file__).resolve().parent
STEP = TESTS.parent  # workflows/deep-research/modules/scope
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

# SHA-256 of the system prompt of scope in prompts.py of modules/research at commit 22dfa0f.
SYSTEM_DIGESTS = {
    "SCOPE_SYSTEM": "81bbd15fa565ae2884a48799a44dd7ee954b38925b258124ef859a9902df9ed5",
}


class PromptsAreTheSameAsBefore(unittest.TestCase):
    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)

    # Guard. Requirement: the change SHALL NOT alter what a model is asked.
    def test_the_system_prompts_are_the_same_as_before(self):
        for name, digest in SYSTEM_DIGESTS.items():
            with self.subTest(prompt=name):
                self.assertEqual(hashlib.sha256(getattr(prompts, name).encode()).hexdigest(), digest)

    # Guard. Scope with no gate answer.
    def test_the_first_scope_prompt_is_the_same_as_before(self):
        # Scenario: The prompts of the deep-research roles stay the same
        # Fails when: the prompt of scope for the pinned bundle, which has no memory, changes.
        # Guard: the rename does not change what scope asks.
        self.assertEqual(
            prompts.scope(BUNDLE, TODAY),
            f"Today's date is {TODAY}.\n\n<request>\n{QUESTION}\n</request>",
        )

    # Guard. Scope after the answer revise with a comment.
    def test_the_revised_scope_prompt_is_the_same_as_before(self):
        bundle = {**BUNDLE, "answer": {"step": "plan", "answer": "revise", "comment": "Add the pricing angle"}}
        self.assertEqual(
            prompts.scope(bundle, TODAY),
            f"Today's date is {TODAY}.\n\n<request>\n{QUESTION}\n</request>\n\n"
            "<previous_plan>\n"
            "{\n"
            '  "angles": [\n'
            "    {\n"
            '      "question": "What does a heat pump cost to install?",\n'
            '      "why": "The report compares the cost of each option."\n'
            "    }\n"
            "  ]\n"
            "}\n"
            "</previous_plan>\n\n"
            "<reviewer_comment>\nAdd the pricing angle\n</reviewer_comment>\n\n"
            "The reviewer read your previous plan and asked for a revision. Change what the comment asks for. "
            "Keep the rest unless the change makes it wrong. Reply with the whole revised plan.",
        )


if __name__ == "__main__":
    unittest.main()
