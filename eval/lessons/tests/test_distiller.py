"""The programs ask the model what a real loom run asks it. tests/loom/ was recorded on 2026-12-23."""

import copy
import json
import sys
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent))
import cases  # noqa: E402
import distiller  # noqa: E402
import model  # noqa: E402
import ways  # noqa: E402

LOOM = HERE / "loom"
REQUESTS = json.loads((LOOM / "requests.json").read_text())
FILES = {p.relative_to(LOOM / "snapshot").as_posix(): p.read_text() for p in (LOOM / "snapshot").rglob("*") if p.is_file()}


def replies():
    """What the stand-in answered in the recorded run, read from the last request and the end of the run."""
    said = [m["content"] for m in REQUESTS["distill"][-1]["messages"] if m["role"] == "assistant"]
    return said + [[{"type": "text", "text": "Done."}]]


class SameAsLoom(unittest.TestCase):
    maxDiff = 4000

    def test_every_request_of_the_distiller_is_the_one_that_loom_sent(self):
        sent, answers = [], iter(replies())

        def call(**given):
            sent.append(copy.deepcopy(model.request(**given)))
            content = next(answers)
            stop = "tool_use" if content[-1]["type"] == "tool_use" else "end_turn"
            return {"content": content, "stop_reason": stop, "usage": dict.fromkeys(("input", "output", "cache_read", "cache_write"), 0), "cost": 0, "seconds": 0}

        result = distiller.distill(call, FILES, None, workflow="tender-sort", artifact="tl2")
        self.assertEqual(result["outcome"], "done")
        self.assertEqual(len(sent), len(REQUESTS["distill"]))
        for ours, looms in zip(sent, REQUESTS["distill"]):
            self.assertEqual(ours, looms)

    def test_a_round_with_nothing_new_says_so_and_asks_no_model(self):
        frozen = json.loads(FILES["snapshot.json"]) | {"feedback": []}
        result = distiller.distill(self.fail, FILES | {"snapshot.json": json.dumps(frozen)}, None, workflow="tender-sort", artifact="tl2")
        self.assertEqual((result["outcome"], result["text"], result["bills"]), ("escalate", None, []))
        self.assertIn("No comment and no correction of the workflow tender-sort is new", result["error"])

    def test_a_request_of_the_bid_desk_has_the_form_of_a_step_of_loom(self):
        looms = REQUESTS["decide"][0]
        company, notice = cases.company("dry"), cases.notices()[805]
        ours = model.request(**ways.asked(company, notice, ""))
        same = ("model", "max_tokens", "stream", "thinking", "output_config")
        self.assertEqual({k: ours[k] for k in same}, {k: looms[k] for k in same})
        self.assertEqual(set(ours), set(looms))

        def shape(value):
            if isinstance(value, dict):
                return {k: shape(v) for k, v in value.items() if k != "properties"}
            return [shape(v) for v in value] if isinstance(value, list) else type(value).__name__

        for key in ("system", "messages"):
            self.assertEqual(shape(ours[key]), shape(looms[key]))
        self.assertEqual(set(ours["tools"][0]), set(looms["tools"][0]))

    def test_the_tools_are_still_the_ones_in_the_code_of_loom(self):
        code = (distiller.STEP / "__init__.py").read_text() + (distiller.SNAPSHOT / "__init__.py").read_text()
        for tool in distiller.TOOLS:
            first = tool["description"].split(". ")[0].split('"')[0]
            self.assertIn(first, code, tool["name"])
        self.assertEqual({t["name"] for t in distiller.TOOLS}, set(distiller.step.TOOLS) | set(distiller.step.reply.TOOLS))


class Snapshot(unittest.TestCase):
    def answer(self, n, review, revision=0):
        return {"run": f"r-{n}", "question": "{}", "answer": "bid", "reason": "why", "conversation": {"messages": []}, "revision": revision, "review": review}

    def test_the_folder_has_the_form_that_the_kernel_writes(self):
        correction = {"kind": "correction", "right": "skip", "reason": "No reason given."}
        ours = distiller.snapshot([self.answer(1, {"kind": "accept", "right": "bid", "reason": ""}), self.answer(2, correction)], [])
        frozen, looms = json.loads(ours["snapshot.json"]), json.loads(FILES["snapshot.json"])
        self.assertEqual(list(frozen), list(looms))
        self.assertEqual(list(frozen["runs"][0]), list(looms["runs"][0]))
        self.assertEqual([list(r) for r in frozen["feedback"]], [list(r) for r in looms["feedback"][:2]])
        self.assertEqual([list(r["target"]) for r in frozen["feedback"]], [list(r["target"]) for r in looms["feedback"][:2]])
        ours_line = json.loads(ours["journals/r-1.jsonl"].splitlines()[0])
        self.assertEqual(list(ours_line), list(json.loads(FILES["journals/r-aa045b.jsonl"].splitlines()[0])))
        for record in frozen["feedback"]:
            self.assertIn("artifacts/" + record["target"]["artifact"].removeprefix("sha256:"), ours)

    def test_a_run_that_had_lessons_counts_for_them(self):
        lessons = json.dumps({"lessons": [{"id": "lesson-1", "text": "x", "records": ["f-1"]}], "links": [], "set_aside": []})
        correction = {"kind": "correction", "right": "skip", "reason": "x"}
        answers = [self.answer(1, correction), self.answer(2, correction, 1), self.answer(3, {"kind": "accept", "right": "bid", "reason": ""}, 1)]
        files = distiller.snapshot(answers, [{"number": 1, "text": lessons, "run": "r-9", "why": "w"}])
        read = distiller.step.lessons_read
        counts = read.count(json.loads(files["snapshot.json"]), read.earlier_lessons({"memory": {"recall": {"content": lessons}}}), distiller.ARTIFACT, files.__getitem__)
        self.assertEqual(tuple(counts["lesson-1"]), (0, 2))


if __name__ == "__main__":
    unittest.main()
