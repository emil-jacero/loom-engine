#!/usr/bin/env python3
"""Pick the cases of the CVE recall test, and check a case file.

The cases come from the Red Hat security data (CC BY 4.0,
https://access.redhat.com/security/data). A case file is one JSON list of
cases. A case holds the id of the CVE, its title, its text, the severity that
Red Hat gave, the date on which it became public, and its component: the text
of the title before its first colon, in lowercase. A teaching case also holds
the statement of Red Hat. A test case holds no statement.

The pick takes the CVEs of a window in the order of the SHA-256 of the CVE id,
so that only the ids fix the cases and no person chose one. It takes a CVE
while its component has fewer than two cases in the file, until the file is
full. The record of each CVE decides: the pick skips a CVE whose record holds
a severity outside the four, no title or no text. The teaching pick skips a
CVE with no statement. The test pick skips every component of a teaching case.
The pick gets the download of a record as an argument, so that no test
touches the web.

The two case files are eval/cve/teach.json and eval/cve/test-1.json. Once
written, they are never written again.
"""

import hashlib
import json
import pathlib

LEVELS = ("low", "moderate", "important", "critical")

# The windows of the public dates, first and last day included.
TEACH_WINDOW = ("2026-01-01", "2026-06-30")
TEST_WINDOW = ("2026-07-01", "2026-10-31")

TEACH_FILE = "teach.json"
TEST_FILE = "test-1.json"

# At most this many cases of one component in a case file.
PER_COMPONENT = 2

# The fields of every case, and the field that only a teaching case holds.
FIELDS = ("id", "title", "text", "severity", "public", "component")
STATEMENT = "statement"


def component(title):
    """Return the component of a CVE title: the text before its first colon, in lowercase."""
    return title.split(":", 1)[0].strip().lower()


def hash_key(id):
    """The place of a CVE id in the order of the pick: the SHA-256 of the id."""
    return hashlib.sha256(id.encode()).hexdigest()


def candidates(rows, window):
    """Return the CVE ids of the list rows that became public in window, in the order of the pick.

    A row that holds no CVE id or no public date is left out. An id that is in two rows counts once.
    """
    first, last = window
    found = set()
    for r in rows:
        if not isinstance(r, dict) or not isinstance(r.get("CVE"), str):
            continue
        if first <= str(r.get("public_date") or "")[:10] <= last:
            found.add(r["CVE"])
    return sorted(found, key=hash_key)


def case_of(id, record, window, teaching):
    """Return the case of the Red Hat record of id, or None when the record cannot be a case.

    The record cannot be a case when it holds a severity outside the four, no title, no text,
    or a public date outside window; for a teaching case, also when it holds no statement.
    """
    if not isinstance(record, dict):
        return None
    severity = str(record.get("threat_severity") or "").strip().lower()
    bugzilla = record.get("bugzilla")
    title = bugzilla.get("description") if isinstance(bugzilla, dict) else None
    title = title.strip() if isinstance(title, str) else ""
    details = record.get("details")
    details = details if isinstance(details, list) else []
    text = "\n\n".join(t.strip() for t in details if isinstance(t, str) and t.strip())
    public = str(record.get("public_date") or "")[:10]
    first, last = window
    if severity not in LEVELS or not title or not text or not first <= public <= last:
        return None
    found = {"id": id, "title": title, "text": text, "severity": severity, "public": public,
             "component": component(title)}
    if teaching:
        statement = record.get(STATEMENT)
        statement = statement.strip() if isinstance(statement, str) else ""
        if not statement:
            return None
        found[STATEMENT] = statement
    return found


def pick(rows, fetch, window, size, teaching, taken=()):
    """Return up to size cases from the list rows, with fetch(id) as the download of a record.

    The pick skips each component in taken.
    """
    taken = set(taken)
    cases = []
    count = {}
    for id in candidates(rows, window):
        if len(cases) >= size:
            break
        found = case_of(id, fetch(id), window, teaching)
        if found is None:
            continue
        name = found["component"]
        if name in taken or count.get(name, 0) >= PER_COMPONENT:
            continue
        count[name] = count.get(name, 0) + 1
        cases.append(found)
    return cases


def pick_teach(rows, fetch, size=100):
    """Return the teaching cases picked from the list rows, with fetch(id) as the download of a record."""
    return pick(rows, fetch, TEACH_WINDOW, size, teaching=True)


def pick_test(rows, fetch, teach, size=500):
    """Return the test cases picked from the list rows, skipping each component of the teaching cases teach."""
    return pick(rows, fetch, TEST_WINDOW, size, teaching=False, taken=(c["component"] for c in teach))


def read_cases(path, teaching):
    """Return the cases of the case file at path; raise ValueError on a file it cannot use.

    The error names the case and what is wrong: a field that is missing or not a string, an empty
    title or text, a second case with the same id, a severity outside the four, a third case of
    one component, a teaching case with no statement, or a test case with a statement.
    """
    with open(path, encoding="utf-8") as f:
        cases = json.load(f)
    if not isinstance(cases, list):
        raise ValueError(f"{path}: the case file is not a JSON list")
    seen = set()
    count = {}
    for n, c in enumerate(cases):
        if not isinstance(c, dict) or not isinstance(c.get("id"), str) or not c["id"].strip():
            raise ValueError(f"{path}: case {n + 1} holds no id")
        id = c["id"]
        for field in FIELDS:
            if not isinstance(c.get(field), str):
                raise ValueError(f"{path}: case {id} holds no {field}")
        for field in ("title", "text", "component"):
            if not c[field].strip():
                raise ValueError(f"{path}: case {id} holds an empty {field}")
        if id in seen:
            raise ValueError(f"{path}: two cases have the id {id}")
        seen.add(id)
        if c["severity"] not in LEVELS:
            raise ValueError(f"{path}: case {id} holds the severity {c['severity']!r}, not one of {', '.join(LEVELS)}")
        name = c["component"]
        count[name] = count.get(name, 0) + 1
        if count[name] > PER_COMPONENT:
            raise ValueError(f"{path}: case {id} is case {count[name]} of the component {name}, "
                             f"and a file holds at most {PER_COMPONENT}")
        statement = c.get(STATEMENT)
        if teaching and not (isinstance(statement, str) and statement.strip()):
            raise ValueError(f"{path}: the teaching case {id} holds no statement")
        if not teaching and STATEMENT in c:
            raise ValueError(f"{path}: the test case {id} holds a statement")
    return cases


def check_unfrozen(folder):
    """Raise ValueError when teach.json or test-1.json exists in folder."""
    folder = pathlib.Path(folder)
    found = [name for name in (TEACH_FILE, TEST_FILE) if (folder / name).exists()]
    if found:
        raise ValueError(f"{', '.join(str(folder / name) for name in found)}: a frozen case file is never written again")


def freeze(folder, get):
    """Write teach.json and test-1.json in folder, with get(url) as the download of a page."""
    raise NotImplementedError
