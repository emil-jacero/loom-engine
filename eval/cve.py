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

    python3 eval/cve.py freeze    # download the data and write the two case files once

The command freeze writes the two case files, eval/cve/teach.json and
eval/cve/test-1.json. It downloads the list of CVEs of both windows and the
record of each candidate, one request at a time, picks the teaching cases
first and the test cases next, and writes both files only when both picks are
full. It stops before any download when one of the files exists: once
written, they are never written again. It calls no model.
"""

import argparse
import datetime
import hashlib
import itertools
import json
import pathlib
import sys
import time
import urllib.error
import urllib.request

# The Red Hat security data: a page of the list of CVEs, and the record of one CVE.
LIST = ("https://access.redhat.com/hydra/rest/securitydata/cve.json"
        "?after={after}&before={before}&per_page={per_page}&page={page}")
RECORD = "https://access.redhat.com/hydra/rest/securitydata/cve/{id}.json"
PER_PAGE = 1000
AGENT = "loom-eval-cve/1.0 (python urllib)"
PAUSE = 0.2
TRIES = 4

# The folder of the case files, beside this script.
CASES = pathlib.Path(__file__).resolve().parent / "cve"
TEACH_SIZE = 100
TEST_SIZE = 500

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


def set_cases(name, folder=CASES):
    """Return the cases of the set name, teach or test-1, read from folder; raise ValueError on an unknown name."""
    raise NotImplementedError("set_cases: slice S6")


def question_object(case):
    """Return the question of the run for case: {"id": ..., "title": ..., "text": ...}."""
    raise NotImplementedError("question_object: slice S6")


def start_args(case, slot=None):
    """Return the arguments of loom for the start of a run for case, with --slot slot when slot is given."""
    raise NotImplementedError("start_args: slice S6")


def select(cases, only):
    """Return the cases whose id is named in only, in the order of the set; raise ValueError on an unknown id."""
    raise NotImplementedError("select: slice S6")


def plan(cases, name, slot, kept=None):
    """Return the cases of a pass over the set name that need a run, from the file kept of an earlier call."""
    raise NotImplementedError("plan: slice S6")


def score(results, cases):
    """Return the score text of a pass for its results."""
    raise NotImplementedError("score: slice S6")


def list_rows(get, window):
    """Return the rows of the Red Hat list of CVEs for window, page by page, with get(url) as the download.

    The list is asked for the CVEs from the day before the window to the day after it, so that the
    first and the last day are in it whether the list counts its bounds or not. The pick still
    filters each row by its own public date, so a list that ignores the dates gives the same pick.
    """
    first, last = window
    after = (datetime.date.fromisoformat(first) - datetime.timedelta(days=1)).isoformat()
    before = (datetime.date.fromisoformat(last) + datetime.timedelta(days=1)).isoformat()
    rows = []
    for page in itertools.count(1):
        found = get(LIST.format(after=after, before=before, per_page=PER_PAGE, page=page))
        if found is None:
            break
        if not isinstance(found, list):
            raise ValueError(f"page {page} of the list of {first} to {last} is not a JSON list")
        rows.extend(found)
        if len(found) < PER_PAGE:
            break
    return rows


def freeze(folder, get):
    """Write teach.json and test-1.json in folder, with get(url) as the download of a page.

    get returns the JSON value of the page, or None when the page does not exist. The freeze
    stops before it downloads anything when a case file exists in folder. It picks the teaching
    cases first and the test cases next, and it writes both files only when both picks are full.
    It calls no model. It returns the two picks.
    """
    folder = pathlib.Path(folder)
    check_unfrozen(folder)

    def fetch(id):
        return get(RECORD.format(id=id))

    teach = pick_teach(list_rows(get, TEACH_WINDOW), fetch, TEACH_SIZE)
    if len(teach) < TEACH_SIZE:
        raise ValueError(f"the teaching pick holds {len(teach)} cases, not {TEACH_SIZE}: no file is written")
    test = pick_test(list_rows(get, TEST_WINDOW), fetch, teach, TEST_SIZE)
    if len(test) < TEST_SIZE:
        raise ValueError(f"the test pick holds {len(test)} cases, not {TEST_SIZE}: no file is written")
    folder.mkdir(parents=True, exist_ok=True)
    texts = {TEACH_FILE: teach, TEST_FILE: test}
    check_unfrozen(folder)
    for name, cases in texts.items():
        # Mode "x" never writes over a file that came in the meantime.
        with open(folder / name, "x", encoding="utf-8") as f:
            json.dump(cases, f, indent=1, ensure_ascii=False)
            f.write("\n")
    return teach, test


class Web:
    """The download of a page of the Red Hat security data, one request at a time.

    It waits PAUSE seconds before each request, and it tries a request again after a network
    error, a 429 or a 5xx answer, up to TRIES times. A 404 answer gives None. It counts the
    requests and the pages that did not exist.
    """

    def __init__(self):
        self.requests = 0
        self.missing = []

    def __call__(self, url):
        for attempt in range(1, TRIES + 1):
            time.sleep(PAUSE)
            self.requests += 1
            request = urllib.request.Request(url, headers={"User-Agent": AGENT, "Accept": "application/json"})
            try:
                with urllib.request.urlopen(request, timeout=60) as answer:
                    return json.load(answer)
            except urllib.error.HTTPError as e:
                if e.code == 404:
                    self.missing.append(url)
                    return None
                if e.code != 429 and e.code < 500 or attempt == TRIES:
                    raise
            except (urllib.error.URLError, TimeoutError, ConnectionError):
                if attempt == TRIES:
                    raise
            time.sleep(2 ** attempt)
        raise AssertionError("unreachable")


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    commands = parser.add_subparsers(dest="command", required=True, metavar="command")
    commands.add_parser("freeze", help="download the Red Hat security data and write the two case files once",
                        description=f"Download the list of CVEs of both windows and the record of each candidate "
                                    f"from the Red Hat security data, pick {TEACH_SIZE} teaching cases and "
                                    f"{TEST_SIZE} test cases, and write eval/cve/{TEACH_FILE} and "
                                    f"eval/cve/{TEST_FILE}. It stops before any download when one of them exists, "
                                    f"and it writes neither when a pick is not full. It calls no model.")
    args = parser.parse_args()
    if args.command == "freeze":
        web = Web()
        start = time.monotonic()
        try:
            teach, test = freeze(CASES, web)
        except ValueError as e:
            sys.exit(f"cve.py freeze: {e}")
        print(f"wrote {len(teach)} teaching cases and {len(test)} test cases in {CASES}")
        print(f"{web.requests} requests in {time.monotonic() - start:.0f} s; {len(web.missing)} pages did not exist")
        for url in web.missing:
            print(f"  missing: {url}")


if __name__ == "__main__":
    main()
