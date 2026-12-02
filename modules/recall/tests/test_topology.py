"""Run with: python3 -m unittest discover -s modules/recall/tests

The gate review and the limit of visits of the step distill (spec
recall-workflow of the change add-recall, assumption A5 of its design). The
tests read the topology from its plain file topology.py, so no test needs
Dagger.
"""

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "src" / "recall"))

from topology import TOPOLOGY  # noqa: E402


def step(step_id):
    """Return the step with this id; fail when the topology holds none."""
    for entry in TOPOLOGY["steps"]:
        if entry["id"] == step_id:
            return entry
    raise AssertionError(f"the topology holds no step {step_id}")


def method(gate, kind):
    """Return the method of this kind of the gate; fail when it lists none."""
    for entry in gate.get("methods", []):
        if entry.get("kind") == kind:
            return entry
    raise AssertionError(f"the gate {gate['id']} lists no method {kind}")


class APersonReviewsTheDraftAtAGate(unittest.TestCase):
    """Requirement: A person reviews the draft at a gate."""

    def test_the_gate_has_the_answers_approve_and_revise(self):
        last = TOPOLOGY["steps"][-1]
        self.assertEqual(last["id"], "review")
        self.assertEqual(last["kind"], "gate")
        self.assertEqual(last["answers"], ["approve", "revise"])

    def test_the_gate_follows_the_step_distill(self):
        ids = [entry["id"] for entry in TOPOLOGY["steps"]]
        self.assertEqual(ids, ["distill", "review"])

    def test_approve_delivers_the_run(self):
        self.assertEqual(TOPOLOGY["steps"][-1]["id"], "review")  # no step follows it
        self.assertEqual(step("review")["continue_on"], "approve")

    def test_revise_goes_back_to_the_step_distill(self):
        self.assertEqual(step("review")["jumps"], [{"on": "revise", "to": "distill"}])

    def test_the_gate_lists_the_command_line_and_a_page_that_shows_the_review_text(self):
        gate = step("review")
        self.assertEqual([entry.get("kind") for entry in gate.get("methods", [])], ["command", "annotate"])
        self.assertEqual(method(gate, "command"), {"kind": "command"})
        annotate = method(gate, "annotate")
        self.assertEqual(annotate["module"], "plannotator")
        self.assertEqual(annotate["function"], "annotate")
        self.assertEqual(annotate["inputs"], ["review.md"])
        self.assertEqual(annotate["results"], {"approve": "approve", "feedback": "revise"})


class ARunWritesAtMostThreeDrafts(unittest.TestCase):
    """Requirement: A run writes at most three drafts."""

    def test_the_step_distill_has_a_limit_of_three_visits(self):
        self.assertEqual(step("distill").get("max_visits"), 3)


if __name__ == "__main__":
    unittest.main()
