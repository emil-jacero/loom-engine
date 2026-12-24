"""Run with: python3 -m unittest discover -s workflows/advisories/modules/program/tests

The step file: which scores wait for a person, what the question says, and
what is written (spec advisory-workflow).
"""

import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "src" / "advisories_program"))
import file  # noqa: E402

MATCH = {
    "advisory": "CVE-2026-12345", "ghsa": "GHSA-abcd-1234-wxyz", "package": "axios", "affects": "web-shop, old-intranet (version not known)", "project": "Example",
    "hits": [
        {"service": "web-shop", "ecosystem": "npm", "package": "axios", "version": "1.6.8", "certain": True, "range": "< 1.7.4", "fixed": "1.7.4"},
        {"service": "old-intranet", "ecosystem": "npm", "package": "axios", "version": "", "certain": False, "range": "< 1.7.4", "fixed": ""},
    ],
}


def run(severity, doubt="", answer=None, summary="axios can be tricked"):
    bundle = {
        "input": {"question": json.dumps({"summary": summary})},
        "outputs": {"match": {"match": MATCH}, "score": {"score": {"severity": severity, "why": "A stranger can read orders.", "doubt": doubt}}},
    }
    if answer:
        bundle["answers"] = {"check": {"step": "check", "answer": answer, "comment": ""}}
    return json.loads(file.file(bundle))


class WhoIsAsked(unittest.TestCase):
    def test_only_a_critical_score_and_one_with_a_doubt_wait(self):
        for severity, doubt, want in [("low", "", "done"), ("moderate", "", "done"), ("important", "", "done"), ("critical", "", "ask"), ("low", "Who can reach it?", "ask"), ("low", "  ", "done")]:
            with self.subTest(severity=severity, doubt=doubt):
                env = run(severity, doubt)
                self.assertEqual(env["outcome"], want)
                self.assertEqual([a["name"] for a in env["artifacts"]], ["score.json"] if want == "done" else ["question.txt"])

    def test_an_approved_score_is_written(self):
        env = run("critical", "Who can reach it?", answer="approve")
        self.assertEqual(env["outcome"], "done")
        self.assertTrue(json.loads(env["artifacts"][0]["content"])["approved"])
        self.assertIn("A person approved it.", env["artifacts"][0]["why"])

    def test_a_new_score_after_send_back_is_asked_again(self):
        self.assertEqual(run("critical", answer="send back")["outcome"], "ask")
        self.assertEqual(run("moderate", answer="send back")["outcome"], "done")


class Words(unittest.TestCase):
    def test_the_question_needs_nothing_else(self):
        asks = run("critical", "Whether the shop is behind a sign-in.")["output"]["asks"]
        self.assertEqual(asks["title"], 'axios: is "critical" right? The model is not sure.')
        for words in (
            "CVE-2026-12345 scores critical for Example: A stranger can read orders.",
            "Affected: web-shop with axios 1.6.8 (fixed in 1.7.4); old-intranet with axios in a version that nobody wrote down (no fixed version yet).",
            "Whether the shop is behind a sign-in.",
            'The publisher says: "axios can be tricked".',
            '"approve" puts the score into the list. "send back" has it scored again, with what you write in the comment.',
        ):
            self.assertIn(words, asks["text"])

    def test_the_words_of_the_publisher_are_one_short_plain_line(self):
        asks = run("critical", summary="a\n\x1b[31mb\u202e" + "x" * 500)["output"]["asks"]
        self.assertNotRegex(asks["text"], "[\x00-\x1f\u202e]")
        self.assertLess(len(asks["text"]), 800)
        self.assertNotIn("The publisher says", run("critical", summary=None)["output"]["asks"]["text"])


class Written(unittest.TestCase):
    def test_the_score_goes_through_the_memory_with_its_fields(self):
        artifact = run("moderate")["artifacts"][0]
        self.assertEqual((artifact["name"], artifact["memory"]), ("score.json", "score"))
        got = json.loads(artifact["content"])
        self.assertEqual({k: got[k] for k in ("severity", "package", "advisory", "affects", "why", "approved", "url")}, {
            "severity": "moderate", "package": "axios", "advisory": "CVE-2026-12345", "affects": MATCH["affects"], "why": "A stranger can read orders.",
            "approved": False, "url": "https://github.com/advisories/GHSA-abcd-1234-wxyz",
        })


if __name__ == "__main__":
    unittest.main()
