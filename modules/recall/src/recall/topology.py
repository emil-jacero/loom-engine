"""The topology of the recall workflow (assumption A5 of the change add-recall).

It stands in a plain file that imports nothing of Dagger, so that a Python
test reads it with no engine.
"""

TOPOLOGY = {
    "name": "recall",
    # The kernel freezes a snapshot of the workflow that the question names,
    # and hands its folder to each step that names it (docs/snapshots.md).
    "snapshot": {
        "description": "The feedback records, the runs and the journals of the workflow that the question names.",
    },
    "steps": [
        # A run writes at most three drafts: the first, and one after each
        # of two answers revise.
        {"id": "distill", "kind": "agent", "function": "distill", "snapshot": "folder", "max_visits": 3},
        {
            "id": "review",
            "kind": "gate",
            "answers": ["approve", "revise"],
            "continue_on": "approve",
            "jumps": [{"on": "revise", "to": "distill"}],
            # A person answers the draft on the command line, or on a page
            # that shows review.md (modules/plannotator).
            "methods": [
                {"kind": "command"},
                {
                    "kind": "annotate",
                    "module": "plannotator",
                    "function": "annotate",
                    "inputs": ["review.md"],
                    "results": {"approve": "approve", "feedback": "revise"},
                },
            ],
        },
    ],
    # A run reads the bound revision through this slot, bound with
    # --slot recall=<project artifact> at loom start, and writes the next
    # revision (the spec workflow-slots).
    "slots": {
        "recall": {
            "description": "The lessons of one workflow: a JSON object with the lists lessons, links and set_aside. The run reads the bound revision as the earlier lessons, and writes the next revision.",
            "write": True,
        },
    },
}
