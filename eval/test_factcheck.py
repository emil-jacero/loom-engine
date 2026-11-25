"""Tests of factcheck.py: python3 -m unittest discover -s eval -p 'test_*.py'"""

import unittest

import factcheck


class Prompt(unittest.TestCase):
    def test_the_brief_comes_first_then_the_question_then_each_report_by_letter(self):
        prompt = factcheck.prompt_for("The brief.\n", "The question?", {"B": "# Two\n", "A": "# One\n"})
        self.assertEqual(prompt, "The brief.\n\n# The question\n\nThe question?\n\n# Report A\n\n# One\n\n# Report B\n\n# Two\n")

    def test_the_prompt_names_no_arm(self):
        prompt = factcheck.prompt_for(factcheck.BRIEF.read_text(), "Q?", {"A": "# x", "B": "# y", "C": "# z"})
        for arm in ("loom", "Loom", "baseline", "harness"):
            self.assertNotIn(arm, prompt)


def claim(report, wrong=True, matters=True):
    return {"report": report, "claim": "c", "wrong": wrong, "why": "w", "source": "s", "matters": matters}


class Proposal(unittest.TestCase):
    def test_a_report_with_a_wrong_fact_that_matters_loses(self):
        self.assertEqual(factcheck.facts_verdict(["A", "B"], [claim("A")]), "B")

    def test_a_wrong_fact_that_does_not_matter_decides_nothing(self):
        verdict = factcheck.facts_verdict(["A", "B"], [claim("A", matters=False), claim("B", wrong=False, matters=False)])
        self.assertTrue(verdict.startswith("no decision on facts"))

    def test_every_report_with_a_wrong_fact_that_matters_is_a_tie(self):
        self.assertTrue(factcheck.facts_verdict(["A", "B"], [claim("A"), claim("B")]).startswith("tie on facts"))

    def test_three_reports_rank_the_clean_ones_first(self):
        self.assertEqual(factcheck.facts_verdict(["A", "B", "C"], [claim("B")]), "A = C, then B")

    def test_claims_come_from_the_last_json_block(self):
        text = 'x\n```json\n{"claims": []}\n```\n```json\n{"claims": [%s]}\n```' % __import__("json").dumps(claim("C"))
        self.assertEqual(factcheck.parse_claims(text), [claim("C")])

    def test_a_reply_without_json_is_refused(self):
        with self.assertRaises(ValueError):
            factcheck.parse_claims("no block")

    def test_the_agent_lines_go_after_each_arm_guess_and_only_once(self):
        form = "# V\n\n## q01 (A, B)\n\n- **Verdict:** B\n- **Arm guess:** A\n\n## q02 (A, B)\n\n- **Arm guess:**\n"
        filled = factcheck.fill_verdicts(form, {"q01": ["L1"], "q02": ["L2"]})
        self.assertIn("- **Arm guess:** A\nL1\n", filled)
        self.assertIn("- **Arm guess:**\nL2\n", filled)
        self.assertIn("- **Verdict:** B\n", filled)
        with self.assertRaises(ValueError):
            factcheck.fill_verdicts(filled + factcheck.AGENT_VERDICT, {"q01": ["L1"]})


if __name__ == "__main__":
    unittest.main()
