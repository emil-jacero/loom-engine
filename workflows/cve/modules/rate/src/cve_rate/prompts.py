"""The prompts of the role rate: the system prompt, which holds the four-point scale of Red Hat and asks for one call of the tool answer, and the prompt with the CVE of the run, its id, its title and its text, and the lessons of the memory recall.

Both are the prompts of the severity pilot of the change cve-recall-test
(design A3), so the rate that the pilot measured with no lessons holds for
the role.
"""

from __future__ import annotations

import json

from loom_role.lessons import lessons_section

# The tool through which the model gives its answer: the function answer of the module.
TOOL = "answer"

# The fields of the question object that the role reads, in the order of the prompt (design A4).
FIELDS = ["id", "title", "text"]

SYSTEM = f"""\
You triage one security flaw as Red Hat Product Security does. Rate its severity for Red Hat products on Red Hat's four-point scale:
- critical: a remote attacker with no authentication can easily compromise a system, with no action of a user.
- important: a flaw that easily compromises the confidentiality, the integrity or the availability of resources, such as a local user who gains privileges, or a remote denial of service.
- moderate: a flaw that is harder to exploit, or that needs an unlikely configuration or circumstance, and that could still lead to some compromise.
- low: every other flaw with a security impact: exploitation is unlikely, or its consequences are minimal.

Give your answer with one call of the tool {TOOL}, and write no other reply."""


def cve(bundle: dict) -> dict:
    """Return the CVE of the run as {"id": text, "title": text, "text": text}; raise ValueError on a question it cannot read.

    The question of the run is the text of one JSON object. It holds id,
    title and text, each a text that is not empty. Other fields of the
    object, such as a severity or a statement, are not read. The role does
    not read input.prompt.
    """
    raw = (bundle.get("input") or {}).get("question")
    if not isinstance(raw, str):
        raise ValueError("the question is not a JSON object: the question of the run is not a text")
    try:
        value = json.loads(raw)
    except json.JSONDecodeError:
        value = None
    if not isinstance(value, dict):
        raise ValueError('the question is not a JSON object: it holds no {"id": ..., "title": ..., "text": ...}')
    for field in FIELDS:
        field_value = value.get(field)
        if not isinstance(field_value, str) or not field_value.strip():
            raise ValueError(f"the field {field} of the CVE is not a text that is not empty")
    return {field: value[field].strip() for field in FIELDS}


def rate(bundle: dict) -> str:
    """Return the prompt of rate: the id, the title and the text of the CVE, and the lessons; raise ValueError on a question or a memory content it cannot read."""
    c = cve(bundle)
    return f"<cve>{c['id']}</cve>\n\n<title>\n{c['title']}\n</title>\n\n<text>\n{c['text']}\n</text>" + lessons_section(bundle)
