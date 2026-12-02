"""Run with: python3 -m unittest discover -s modules/research/tests

A guard: it pins what each role of the deep-research workflow asks its model,
as the code gave it before the change add-project-artifacts. It passes before
that change by design, and it fails when a change alters a prompt.
"""

import hashlib
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "research"))
sys.path.insert(0, str(Path(__file__).parents[2] / "role" / "src"))  # the shared package loom_role (design A2 of add-recall)

import prompts  # noqa: E402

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

# SHA-256 of each system prompt in prompts.py at commit 22dfa0f.
SYSTEM_DIGESTS = {
    "SCOPE_SYSTEM": "81bbd15fa565ae2884a48799a44dd7ee954b38925b258124ef859a9902df9ed5",
    "RESEARCH_SYSTEM": "6d0ad9a53134f03ec64e0caa3f23076df5249b0b3274ff912f63813f13952400",
    "RESEARCH_WRAP_UP": "280456b09e91e81d06fc19ebd5fef41c2ddc519cdc757503d2802b07fc788ee8",
    "WRITE_SYSTEM": "f474ef1de99062cefda777405398ec6fcfc10e760a55d511fdc7e369ff4dc7cf",
}


class PromptsAreTheSameAsBefore(unittest.TestCase):
    # Guard. Requirement: the change SHALL NOT alter what a model is asked.
    def test_the_system_prompts_are_the_same_as_before(self):
        for name, digest in SYSTEM_DIGESTS.items():
            with self.subTest(prompt=name):
                self.assertEqual(hashlib.sha256(getattr(prompts, name).encode()).hexdigest(), digest)

    # Guard. Scope with no gate answer.
    def test_the_first_scope_prompt_is_the_same_as_before(self):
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

    # Guard. One researcher's prompt.
    def test_the_research_prompt_is_the_same_as_before(self):
        self.assertEqual(
            prompts.research(BUNDLE, ANGLE, TODAY),
            f"Today's date is {TODAY}.\n\n<request>\n{QUESTION}\n</request>\n\n"
            "<your_angle>\nWhat does a heat pump cost to install?\n\n"
            "Why it matters: The report compares the cost of each option.\n</your_angle>\n\n"
            "The request may end with instructions for the shape of the final report. They are for the writer, not for you.",
        )

    # Guard. The writer's prompt.
    def test_the_write_prompt_is_the_same_as_before(self):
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
