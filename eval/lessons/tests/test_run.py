"""What goes wrong in a run, and what the person that code plays says. No test calls a real model."""

import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent))
import cases  # noqa: E402
import model  # noqa: E402
import report  # noqa: E402
import standin  # noqa: E402
import ways  # noqa: E402
from look import Look  # noqa: E402

SMALL = cases.Shape(("harrow",), rounds=4, batch=10, test=20, counts=True)
QUIET = {"say": lambda *_: None}


class Person(unittest.TestCase):
    def setUp(self):
        self.notices = cases.notices()[: cases.TEST_FROM]
        self.companies = [cases.company(n) for n in cases.LOOK.companies]

    def every(self, kind, answer="bid", changed=False):
        return [(c, n, cases.review(kind, c, n, answer, changed)) for c in self.companies for n in self.notices]

    def test_a_reason_holds_no_rule_and_the_whole_condition_of_five_rules_only(self):
        whole = {(c.name, i) for c in self.companies for i, r in enumerate(c.rules, 1)
                 if len(r["when"]) == 1 and len(r["when"][0].get("is", ())) == 1}
        self.assertEqual(whole, {("harrow", 2), ("harrow", 5), ("mellin", 1), ("mellin", 4), ("tarn", 1)})
        for company, notice, review in self.every("full"):
            for rule in company.rules:
                self.assertNotIn(rule["text"], review["reason"])
            for word in ("Nordic", "any kind", "more than", "under", "over", "skip", "partner", "watch"):
                self.assertNotIn(word, review["reason"])

    def test_full_is_always_right_and_noisy_is_wrong_about_15_times_in_100(self):
        self.assertTrue(all(r["right"] == c.answer(n) and not r["slip"] for c, n, r in self.every("full")))
        noisy = self.every("noisy")
        self.assertTrue(all((r["right"] != c.answer(n)) == r["slip"] for c, n, r in noisy))
        self.assertAlmostEqual(sum(r["slip"] for *_, r in noisy) / len(noisy), 0.15, delta=0.02)

    def test_sparse_says_something_about_one_answer_in_four(self):
        sparse = self.every("sparse")
        self.assertAlmostEqual(sum(r is not None for *_, r in sparse) / len(sparse), 0.25, delta=0.02)

    def test_one_sided_sees_no_skip_and_praises_nothing(self):
        self.assertTrue(all(r is None for *_, r in self.every("one-sided", "skip")))
        self.assertEqual({r["kind"] for *_, r in self.every("one-sided") if r}, {"correction"})

    def test_a_change_moves_the_notices_of_one_rule_only(self):
        for company in self.companies:
            moved = {company.rule(n) for n in self.notices if company.answer(n) != company.answer(n, True)}
            self.assertEqual(moved, {company.change["rule"] - 1})

    def test_the_agent_never_gets_a_hidden_fact(self):
        notice = next(n for n in self.notices if n["fields"]["activity"] == "education")
        for text in (ways.question(self.companies[0], notice), ways.prompt(self.companies[0], notice, "")):
            for field in ("contract", "category", "activity", "buyer"):
                self.assertNotIn(f'"{field}"', text)
                self.assertNotIn(f"- {field}:", text)


class Cases(unittest.TestCase):
    def test_no_notice_has_two_parts(self):
        all_notices = cases.notices()
        teaching, first = cases.batches(cases.LOOK, all_notices, 1)
        second = cases.batches(cases.LOOK, all_notices, 2)[1]
        dry_teaching, dry_test = cases.batches(cases.DRY, all_notices)
        dry = [n for b in dry_teaching["dry"] for n in b] + dry_test
        taught = [n for rounds in teaching.values() for b in rounds for n in b]
        self.assertEqual(len(dry), 10)
        parts = [n["id"] for n in taught + first + second + dry]
        self.assertEqual(len(parts), len(set(parts)))
        self.assertFalse({cases._title(n) for n in taught + dry} & {cases._title(n) for n in first + second})


class Run(unittest.TestCase):
    def setUp(self):
        self.folder = Path(self.enterContext(tempfile.TemporaryDirectory())) / "run"

    def client(self, url, limit=100.0):
        return model.Model(model.Bill(limit), base=url, key="stand-in", wait=0.001)

    def numbers(self, look):
        return report.numbers(look, json.loads(report.MARKS.read_text())["marks"])

    def test_a_run_that_was_stopped_goes_on_and_ends_as_one_that_was_not(self):
        with standin.running(SMALL) as url:
            whole = Look(self.folder / "whole", SMALL)
            whole.run(self.client(url).call, **QUIET)
            client, asked = self.client(url), []

            def fails(**given):
                asked.append(1)
                if len(asked) > 150:
                    client.stopped = model.SignIn("the token was revoked")
                return client.call(**given)

            with self.assertRaises(model.SignIn):
                Look(self.folder / "cut", SMALL).run(fails, **QUIET)
            # The process also died in the middle of a line.
            path = next((self.folder / "cut" / "answers").rglob("round 2.jsonl"))
            path.write_text(path.read_text()[:-40])
            again = Look(self.folder / "cut", SMALL)
            again.run(self.client(url).call, **QUIET)
        got, want = self.numbers(again), self.numbers(whole)
        for name in ("by kind", "learners", "rules", "marks", "met", "once", "no answer"):
            self.assertEqual(got[name], want[name], name)

    def test_a_dry_run_asks_about_ten_notices_and_judges_no_mark(self):
        with standin.running(cases.DRY) as url:
            look = Look(self.folder, cases.DRY)
            look.run(self.client(url).call, **QUIET)
        asked = {json.loads(line)["id"] for path in self.folder.rglob("*.jsonl") for line in path.read_text().splitlines()}
        self.assertEqual(len(asked), 10)
        numbers = self.numbers(look)
        self.assertFalse(numbers["counts"])
        page = report.text(numbers, json.loads(report.MARKS.read_text()))
        self.assertIn("Its cases never count", page)
        self.assertNotIn("The test passes", page)
        self.assertNotIn("does not pass", page)

    def test_a_key_that_is_refused_is_no_wrong_answer(self):
        class Refuses(standin._Handler):
            def do_POST(self):
                self.send_response(401)
                self.end_headers()
                self.wfile.write(b"OAuth access token has been revoked")

        server = standin.ThreadingHTTPServer(("127.0.0.1", 0), Refuses)
        self.addCleanup(server.server_close)
        self.addCleanup(server.shutdown)
        standin.threading.Thread(target=server.serve_forever, daemon=True).start()
        look = Look(self.folder, SMALL)
        with self.assertRaisesRegex(model.SignIn, "revoked"):
            look.run(self.client(f"http://127.0.0.1:{server.server_port}").call, **QUIET)
        self.assertFalse(list(self.folder.rglob("*.jsonl")))

    def test_a_run_stops_at_its_limit(self):
        with standin.running(SMALL) as url:
            look = Look(self.folder, SMALL)
            with self.assertRaises(model.Budget):
                look.run(self.client(url, limit=0.02).call, **QUIET)
        self.assertLess(look.spent(), 0.02 + 8 * 0.011)

    def test_a_scored_run_is_refused_while_the_marks_are_proposed(self):
        self.assertEqual(json.loads(report.MARKS.read_text())["status"], "proposed")
        ran = subprocess.run([sys.executable, HERE.parent / "run.py", "look", "1", "--limit", "1"], capture_output=True, text=True)
        self.assertEqual(ran.returncode, 1)
        self.assertIn("needs the word of the owner", ran.stderr)


class Reply(unittest.TestCase):
    def test_a_reply_that_breaks_off_or_is_cut_is_no_answer(self):
        with self.assertRaises(model._Later):
            model.read_stream(['data: {"type":"message_start","message":{}}'])
        cut = {"content": [{"type": "tool_use", "name": "answer", "input": {}}], "stop_reason": "max_tokens"}
        self.assertIsNone(ways.read_answer(cut)[0])

    def test_thinking_goes_back_with_its_signature(self):
        events = [
            {"type": "message_start", "message": {"usage": {"input_tokens": 5, "cache_read_input_tokens": 7}}},
            {"type": "content_block_start", "index": 0, "content_block": {"type": "thinking", "thinking": "", "signature": ""}},
            {"type": "content_block_delta", "index": 0, "delta": {"type": "thinking_delta", "thinking": "hm"}},
            {"type": "content_block_delta", "index": 0, "delta": {"type": "signature_delta", "signature": "abc"}},
            {"type": "message_delta", "delta": {"stop_reason": "end_turn"}, "usage": {"output_tokens": 9}},
            {"type": "message_stop"},
        ]
        reply = model.read_stream(["data: " + json.dumps(e) for e in events])
        self.assertEqual(reply["content"], [{"type": "thinking", "thinking": "hm", "signature": "abc"}])
        self.assertEqual(reply["usage"], {"input": 5, "output": 9, "cache_read": 7, "cache_write": 0})


if __name__ == "__main__":
    unittest.main()
