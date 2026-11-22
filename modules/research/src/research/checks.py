"""The checks of each step's output.

A check returns the errors it found, and an empty list means the value is
valid. A check looks at shape only. Whether a plan is a good plan is for the
person at the gate.

This file imports nothing from the package, so its tests run without Dagger.
"""

from __future__ import annotations

MIN_ANGLES = 2
MAX_ANGLES = 6  # each angle is one researcher, so this caps the cost of `research`


def check_plan(plan: object) -> list[str]:
    """Check the output of `scope`: {"angles": [{"question", "why"}]}."""
    if not isinstance(plan, dict):
        return ["the plan is not a JSON object"]
    angles = plan.get("angles")
    if not isinstance(angles, list):
        return ['"angles" is missing or is not a list']

    errors = []
    if not MIN_ANGLES <= len(angles) <= MAX_ANGLES:
        errors.append(f"the plan has {len(angles)} angles, and it must have {MIN_ANGLES} to {MAX_ANGLES}")
    seen = set()
    for n, angle in enumerate(angles, 1):
        if not isinstance(angle, dict):
            errors.append(f"angle {n} is not a JSON object")
            continue
        for key in ("question", "why"):
            value = angle.get(key)
            if not isinstance(value, str) or not value.strip():
                errors.append(f'angle {n}: "{key}" is missing or empty')
        question = angle.get("question")
        if isinstance(question, str) and question.strip():
            key = " ".join(question.lower().split())
            if key in seen:
                errors.append(f"angle {n} repeats the question of an earlier angle")
            seen.add(key)
    return errors
