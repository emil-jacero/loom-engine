#!/usr/bin/env python3
"""Pick the notices of the policy test from TED, check the notices file and a policy, run a round, correct it, distill its lessons, run the final passes and the probes, and report the numbers of a policy.

The notices come from the search API of TED, the EU's Tenders Electronic
Daily (https://ted.europa.eu). The notices file, eval/policy/notices.json, is
one JSON list of 1,400 notices. A notice holds its id, the publication number
of TED, the date of its publication, its title, its text, and its ten fields:
country, contract, procedure, category, buyer, activity, framework, eu-funds,
value-eur and days-to-deadline. A field with no value in TED is null.

The pick takes the calls for tenders in English that TED published from
2026-07-01 to 2026-11-30, in the order of the SHA-256 of the id, so that only
the ids fix the notices and no person chose one. It takes a notice until the
file is full. It skips a notice with no title or no text, a notice whose title
and text have fewer than 30 or more than 400 words together, a notice whose
title or text holds an e-mail address or a phone number, and a notice whose
estimated value is in a currency with no fixed rate in RATES.

    python3 eval/policy.py freeze           # download the notices from TED and write the notices file once
    python3 eval/policy.py check <policy>   # show what eval/policy/<policy>.json does with the notices
    python3 eval/policy.py round <policy> <n>   # sort teaching batch n with the lessons so far, and print the score
    python3 eval/policy.py correct <policy> <n> # store the feedback records of round n
    python3 eval/policy.py distill <policy> <n> # distill the lessons of round n, and close it
    python3 eval/policy.py final <policy> <kind>  # sort the final batch with no lessons (base) or the last lessons (recall)
    python3 eval/policy.py probes <policy> <kind> # sort the twins of the probes with no lessons or the last lessons
    python3 eval/policy.py report <policy> [--json <file>]  # print the numbers of a policy, and write them to file

The command freeze asks the search API of TED, with no key, for every notice
of the window, one page at a time. It writes the notices file only when the
pick holds 1,400 notices, and it prints how many notices each skip rule
skipped. It stops before any request when the notices file exists: once
written, it is never written again. It calls no model and no loom.

A policy file eval/policy/<policy>.json holds its name and its list of
clauses. A clause holds a bin, one of alder, birch, cedar and maple, and a list
of conditions. A condition names a field of a notice and one test: is with a
list of values, over with a number, under with a number, or missing with true.
The last clause has no condition: it is the default clause. The bin of a
notice is the bin of the first clause whose conditions all hold for it. Code
writes the text of a clause from its bin and its conditions.

The command check reads the policy file and the notices file, and refuses a
policy that it cannot use or a notices file that holds another number of
notices than 1,400, an id twice, a notice that lacks a key, or a notice whose
fields are not the ten names. Then it reads eval/policy/large.json for the
size limit of the lessons. It prints the count of the notices that each clause
decides with the text of the clause, the count of the notices that each bin
gets, and the size limit. It exits with an error when a clause decides fewer
than 4% of the notices or a bin gets fewer than 15% or more than 35% of them.
It calls no model and no loom.

The notices 1 to 900 of the file are the six teaching batches of 150 notices,
in the order of the file, and the notices 901 to 1,400 are the final batch.
Both policies use the same batches.

The command round sorts teaching batch n for one policy. It builds loom into
the store of the rounds of the policy, .loom/policy/<policy>/rounds, which is
never committed. It starts one run of the workflow folder workflows/tender for each
notice of the batch, one after the other, and serves it with loom serve
--drain. The question of a run holds only the id, the title, the text and the
fields of the notice: no right bin, no name of a policy and no clause. Round 1
runs with no slot. A later round runs with --slot recall=lessons, the newest
revision of the lessons that counts, when an earlier round closed as
approved, and with no slot when none did: a round closed with the earlier
lessons or with no correction leaves no revision that counts, and loom refuses
a start whose name has none. The command keeps the result
of each run, with its run id, its status and the bin it gave, in
passes/round-<n>.json of the store as soon as the run ends. A second call goes
on: it runs only the notices with no result with a run. A run that ended is
final, also with no answer. A run whose status after loom serve --drain is not
delivered or abandoned, or cannot be read, did not end: the command exits with
an error that names the run and its status, starts no further run, and keeps
no result for that notice. The command distill closes the file of a round; a
round refuses to start while the round before it is not closed. It also
refuses a round number outside 1 to 6 and a store with an unfinished run. It
reads the store only through loom. It prints how many notices got the right
bin under the policy, and how many runs gave no answer: a run that ended as
abandoned, or whose bin.json cannot be read.

The command correct stores the feedback records of round n, with the author
kind person. Code plays the person: a right bin gets an accept on bin.json,
and a wrong bin gets a correction of the field bin of the item bin, with the
right bin as its value and the text of the clause that decides the notice as
its reason, and nothing else. A run with no answer gets no record. It stores
the records of each run with one loom feedback import in the store of the
rounds, and it marks the run as stored with the key feedback in its result in
the file of the round: the ids of the records that loom printed. A second
call stores only the records that are new. It refuses a round that never ran
and a round that has not a result with a run for each notice of its batch,
and it names how many notices have no run. It refuses the final batch: no
run outside a teaching round gets a feedback record. It calls no model.

The command distill starts the distiller run of round n, once its records are
stored: one run of the recall workflow folder workflows/recall on the workflow
tender-sort, in the store of the rounds, with --slot recall=lessons and a
--prompt of one sentence that names the size limit of the lessons in words and
nothing of the policy. The project artifact of the lessons is lessons in the
store of each policy: no argument of a loom start of a round, a pass or a
distiller run holds the name of the policy, but the notice in a question. The
size limit comes from the texts of the clauses of eval/policy/large.json, for
both policies. It serves the run, and at each draft it reads the draft
lessons.json, the revision of lessons that the step distill of the run made,
and counts the words of the texts of its lessons. A count at or under the
limit gets loom answer approve, and a count over it gets revise with a comment
that names the count and the limit. The file of the round keeps the run as distiller, the count of
each draft as drafts, and the revision of the approved draft as revision. An
approve closes the round. A third draft over the limit gets revise too: the
kernel then abandons the run with no new revision that counts, and the round
is closed with the earlier lessons. A round with no correction gets no
distiller run and is closed with no correction. A run that ends with no draft
to answer leaves the round open, and the command exits with an error that
names the run and its status; a later call starts a new run. A distiller run
whose status cannot be read leaves the round open too: the command exits with
an error that names the run, starts no new run, and the file of the round
keeps the run, so that a later call goes on with it. It refuses a round that
is not complete or whose records are not stored.

The command final sorts the final batch once for each kind. The kind base
starts each run with no slot, in a store of its own, .loom/policy/<policy>/base,
that no distiller reads. The kind recall starts each run in the store of the
rounds, with --slot recall=lessons when a round closed as approved and with
no slot when none did, and refuses to start while
round 6 never ran or is not closed. Each keeps its results in
passes/final-<kind>.json of its store as a round does, goes on after a stop
with the notices that have no result with a run, and prints its score as a
round does. The pass is complete when it holds a result with a run for each of
the 500 notices of the final batch.

The command probes builds the probes of the policy and sorts their twins in
the store of its kind, with the slot of that kind. For each condition of each
clause but the default one, a probe is a notice of the final batch that the
clause decides, in the order of the file, and its twin: a copy with a new id in
which only the field of the condition has another value, so that the condition
does not hold. For is, the value is the most common value of the field in the
notices file that is not in the list; for over, half the number; for under,
twice the number; for missing, the median of the field in the notices file. A
pair whose twin has the right bin of its notice is left out, and the next
notice is tried, up to five probes for each condition. The same policy gives
the same probes with the same ids. Only the twins run, and the bin of the
notice of a probe is its bin in the final pass of the same kind: probes refuses
to start while that pass is not complete. It keeps the probes and the results
of the twins in passes/probes-<kind>.json of the store, goes on after a stop,
and prints how many probes count as right: both the notice and its twin got
their right bins.

The command report reads only the policy file, the notices file and the files
of the rounds and the passes. It prints the right bins of the rounds 1 to 6 and
of the final pass with lessons as the seven points of the curve, the right bins
of both final passes, the wins (the notices that only the pass with lessons got
right) and the losses (the notices that only the pass with no lessons got
right). It prints a line for each clause, with the notices of the final batch
that it decides, the right bins of both final passes among them and the probes
that count as right in both kinds, and a line for each round, with the words of
each draft, the words of the lessons that the round ended with and its closed
mark. A run with no answer is no match. With --json <file> it also writes the
same numbers to the file. It refuses a round that never ran or is not closed,
and a final pass or a probe pass that has not a result with a run for each
notice or twin, and it names each missing part. It states no pass mark and no
verdict. It calls no model and no loom.

Each run of a round, of a final pass and of a twin, and each distiller run, is a
real model call and costs money: run round, distill, final or probes only with
the owner's word. The key and ANTHROPIC_BASE_URL of the model calls come
from the environment of the script.
"""

import argparse
import collections
import datetime
import hashlib
import json
import math
import os
import pathlib
import re
import statistics
import subprocess
import sys
import time
import urllib.error
import urllib.request

# The search API of TED, its largest page, and how far its paging by page number reaches.
SEARCH = "https://api.ted.europa.eu/v3/notices/search"
LIMIT = 250
REACH = 15000
AGENT = "loom-eval-policy/1.0 (python urllib)"
PAUSE = 0.2
TRIES = 4

# The folder of the script, the repo, and the data folder of the policy test with its notices file.
EVAL = pathlib.Path(__file__).resolve().parent
REPO = EVAL.parent
DATA = EVAL / "policy"
NOTICES = DATA / "notices.json"

# The folder of the stores of the policies (design A6). It is never committed.
STORES = REPO / ".loom" / "policy"

# The size of the notices file, the teaching rounds, and the notices of a teaching batch.
# The final batch is every notice after the last teaching batch: 500.
SIZE = 1400
ROUNDS = 6
BATCH = 150

# The workflow of a run, the slot of the lessons and the name of the project artifact that a
# run binds to it after an approved round (design A7), the artifact of the bin, and the statuses of loom that a round reads.
MODULE = "workflows/tender"
WORKFLOW = "tender-sort"
SLOT = "recall"
LESSONS = "lessons"
BIN_FILE = "bin.json"
DELIVERED = "delivered"
UNFINISHED = ("ready", "running")

# The distiller run of a round: the recall workflow, its step that writes a draft, the most
# drafts of a run (max_visits of distill), the statuses of loom that distill reads, and the
# closed marks of a round.
RECALL = "workflows/recall"
DRAFT_STEP = "distill"
MAX_DRAFTS = 3
WAITING = "waiting"
ABANDONED = "abandoned"
APPROVED = "approved"
KEPT = "kept the earlier lessons"
NO_CORRECTION = "no correction"

# The kinds of the final pass and of the probes: base runs with no lessons in a store of its own,
# recall with the last lessons in the store of the rounds (design A6). The most probes of a
# condition (design A9).
KINDS = ("base", "recall")
PROBES = 5

# The feedback records of a round: what a correction names, and who gave the answer.
ITEM = "bin"
FIELD = "bin"
AUTHOR = "person"

# The keys of a notice that the question of a run holds, and no other.
QUESTION = ("id", "title", "text", "fields")

# The window of the publication dates, first and last day included, and the query for its notices.
WINDOW = ("2026-07-01", "2026-11-30")
QUERY = (f"publication-date>={WINDOW[0].replace('-', '')} AND publication-date<={WINDOW[1].replace('-', '')} "
         "AND official-language=ENG AND notice-type=cn-standard")

# The keys of a notice, and the ten fields of a notice with the field of TED that gives each (design A4).
KEYS = ("id", "published", "title", "text", "fields")
FIELDS = {
    "country": "buyer-country",
    "contract": "contract-nature-main-proc",
    "procedure": "procedure-type",
    "category": "main-classification-proc",
    "buyer": "buyer-legal-type",
    "activity": "main-activity",
    "framework": "framework-agreement-lot",
    "eu-funds": "eu-fund-lot",
    "value-eur": "estimated-value-proc",
    "days-to-deadline": "deadline-receipt-tender-date-lot",
}
NUMBERS = ("value-eur", "days-to-deadline")
ID = "publication-number"
PUBLISHED = "publication-date"
TITLE = "title-proc"
TEXT = "description-proc"
CURRENCY = "estimated-value-cur-proc"

# The fields that the freeze asks TED for. It asks for no contact and no winner field.
ASKED = [ID, PUBLISHED, TITLE, TEXT, *FIELDS.values(), CURRENCY]

# The fixed rate of each currency of an estimated value: the euros that one unit buys.
# They are the fixed rates of the test, chosen by the build and named in eval/policy/README.md.
RATES = {"EUR": 1, "NOK": 0.0855, "SEK": 0.0909, "DKK": 0.1340}

# The four bins, the tests of a condition, and the policy whose texts give the size limit of the lessons.
BINS = ("alder", "birch", "cedar", "maple")
TESTS = ("is", "over", "under", "missing")
LARGE = "large"

# The bounds of the check of a policy in percent of the notices, all taken (design A10): the
# fewest notices that a clause decides, and the fewest and the most that a bin gets.
CLAUSE_LEAST = 4
BIN_LEAST = 15
BIN_MOST = 35

# The bounds of the words of the title and the text together, both taken.
FEWEST = 30
MOST = 400

# An e-mail address, and a phone number: a + with a country code and at least six more digits,
# or the word tel, tlf, phone or mobile before at least seven digits. Spaces, dots, dashes,
# slashes and brackets may part the digits. A CPV code, a year or an amount has no + and no such word.
EMAIL = re.compile(r"[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,}")
PHONE = re.compile(
    r"\+\s?\d{1,4}(?:[\s().\-/]{0,2}\d){6,}"
    r"|\b(?:tel|tlf|telephone|phone|mobile|mob)\b\.?(?:\s*(?:no|nr|number)\b\.?)?\s*[:.]?\s*"
    r"\(?\+?\d(?:[\s().\-/]{0,2}\d){6,}",
    re.IGNORECASE,
)

# The form of the published of a notice: four, two and two ASCII digits, parted by dashes.
DAY = re.compile(r"[0-9]{4}-[0-9]{2}-[0-9]{2}")

# The skip rules of the pick, in the order in which they are tried, with the words that freeze prints.
RULES = {
    "empty": "no title or no text",
    "short": f"fewer than {FEWEST} words in the title and the text",
    "long": f"more than {MOST} words in the title and the text",
    "contact": "an e-mail address or a phone number in the title or the text",
    "currency": f"an estimated value in a currency with no fixed rate ({', '.join(RATES)} have one)",
}


def first(value):
    """Return the one value that TED gives for a field: the first value of a list, the eng value of a language map.

    A list or a map inside the value is read the same way. An empty list and a map with no
    eng value give None.
    """
    while isinstance(value, (list, dict)):
        if isinstance(value, list):
            value = value[0] if value else None
        else:
            value = next((v for k, v in value.items() if isinstance(k, str) and k.lower() == "eng"), None)
    return value


def text_of(value):
    """Return the text of a field of TED, stripped, or "" when it holds no text."""
    value = first(value)
    if value is None or isinstance(value, bool):
        return ""
    return str(value).strip()


def code_of(value):
    """Return the value of a code field of TED as a text, or None when it holds no value."""
    return text_of(value) or None


def date_of(value):
    """Return the date of a date field of TED, such as 2026-07-01+02:00, or None when it holds none."""
    try:
        return datetime.date.fromisoformat(text_of(value)[:10])
    except ValueError:
        return None


def amount_of(value):
    """Return the number of an amount field of TED, such as "75000", or None when it holds no finite number."""
    value = first(value)
    if value is None or isinstance(value, bool):
        return None
    try:
        amount = float(str(value).strip())
    except ValueError:
        return None
    return amount if math.isfinite(amount) else None


def category_of(value):
    """Return the first two digits of a CPV code, or None when the code does not start with two digits."""
    code = text_of(value)
    return code[:2] if re.match(r"\d\d", code) else None


def hash_key(id):
    """The place of a notice in the order of the pick: the SHA-256 of its id."""
    return hashlib.sha256(id.encode()).hexdigest()


def make_notice(record):
    """Return the notice of a notice of TED, with its ten fields (design A4), and the rule that skips it or None.

    The estimated value is given in euro at the rate of its currency. A notice whose value
    has no rate gets the rule currency, and its value-eur is None. Raise ValueError when
    the notice of TED holds no id or no date of publication.
    """
    id = text_of(record.get(ID))
    if not id:
        raise ValueError(f"a notice of TED holds no {ID}")
    published = date_of(record.get(PUBLISHED))
    if published is None:
        raise ValueError(f"the notice {id} of TED holds no {PUBLISHED}")
    fields = {name: code_of(record.get(ted)) for name, ted in FIELDS.items() if name not in NUMBERS}
    fields["category"] = category_of(record.get(FIELDS["category"]))

    amount = amount_of(record.get(FIELDS["value-eur"]))
    currency = (code_of(record.get(CURRENCY)) or "").upper()
    value = None
    priced = amount is None or currency in RATES
    if amount is not None and priced:
        value = round(amount * RATES[currency], 2)
        value = int(value) if value.is_integer() else value
    fields["value-eur"] = value

    deadline = date_of(record.get(FIELDS["days-to-deadline"]))
    fields["days-to-deadline"] = (deadline - published).days if deadline else None

    title, text = text_of(record.get(TITLE)), text_of(record.get(TEXT))
    notice = {"id": id, "published": published.isoformat(), "title": title, "text": text,
              "fields": {name: fields[name] for name in FIELDS}}
    return notice, skip_rule(title, text, priced)


def skip_rule(title, text, priced):
    """Return the skip rule of a notice with title and text, or None when the pick takes it.

    priced tells whether the estimated value is missing or in a currency with a fixed rate.
    """
    if not title or not text:
        return "empty"
    count = len(title.split()) + len(text.split())
    if count < FEWEST:
        return "short"
    if count > MOST:
        return "long"
    if any(EMAIL.search(t) or PHONE.search(t) for t in (title, text)):
        return "contact"
    if not priced:
        return "currency"
    return None


def pick(records, size=SIZE):
    """Return the notices that the pick takes from the notices of TED, and the count of each skip rule.

    The pick takes the notices in the order of the SHA-256 of the id until it holds size
    notices. An id that TED gives twice counts once. Only the notices that the pick meets
    before it is full count in a skip rule.
    """
    by_id = {}
    for record in records:
        notice, rule = make_notice(record)
        by_id.setdefault(notice["id"], (notice, rule))
    notices = []
    skipped = dict.fromkeys(RULES, 0)
    for id in sorted(by_id, key=hash_key):
        if len(notices) >= size:
            break
        notice, rule = by_id[id]
        if rule:
            skipped[rule] += 1
        else:
            notices.append(notice)
    return notices, skipped


def download():
    """Return the notices of TED in the window, with search(body) as the request, and the count of the requests.

    It asks one page of LIMIT notices at a time, from page 1, until it holds the count that TED
    names. Raise ValueError when TED names more notices than its paging reaches, when an answer
    timed out or holds no list of notices, or when the pages hold fewer different ids than the count.
    """
    records = []
    page = 0
    total = None
    while total is None or len(records) < total:
        page += 1
        if page * LIMIT > REACH:
            break
        answer = search({"query": QUERY, "fields": ASKED, "page": page, "limit": LIMIT,
                         "scope": "ALL", "paginationMode": "PAGE_NUMBER"})
        found = answer.get("notices") if isinstance(answer, dict) else None
        if not isinstance(found, list) or not isinstance(answer.get("totalNoticeCount"), int):
            raise ValueError(f"the answer of TED for page {page} holds no list of notices and no count")
        if answer.get("timedOut"):
            raise ValueError(f"the answer of TED for page {page} timed out")
        total = answer["totalNoticeCount"]
        if total > REACH:
            raise ValueError(f"TED names {total} notices in the window, more than the {REACH} that its paging reaches")
        records.extend(r for r in found if isinstance(r, dict))
        if len(found) < LIMIT:
            break
    different = len({text_of(r.get(ID)) for r in records} - {""})
    if different < total:
        raise ValueError(f"the pages of TED hold {different} different ids, and TED names {total} notices in the window")
    return records, page


def check_unfrozen():
    """Exit when the notices file exists."""
    if NOTICES.exists():
        sys.exit(f"policy.py freeze: {NOTICES} exists, and a frozen notices file is never written again")


def freeze():
    """Download the notices of the window, pick them, print the count of each skip rule, and write the notices file once."""
    check_unfrozen()
    start = time.monotonic()
    try:
        records, requests = download()
        notices, skipped = pick(records)
    except ValueError as e:
        sys.exit(f"policy.py freeze: {e}")
    print(f"{len(records)} notices of TED in {requests} requests in {time.monotonic() - start:.0f} s")
    for rule, count in skipped.items():
        print(f"skipped {count} {rule}: {RULES[rule]}")
    if len(notices) < SIZE:
        sys.exit(f"policy.py freeze: the pick holds {len(notices)} notices, not {SIZE}: no file is written")
    NOTICES.parent.mkdir(parents=True, exist_ok=True)
    check_unfrozen()
    # Mode "x" never writes over a file that came in the meantime.
    with open(NOTICES, "x", encoding="utf-8") as f:
        json.dump(notices, f, indent=1, ensure_ascii=False)
        f.write("\n")
    print(f"wrote {len(notices)} notices in {NOTICES}")


def readable(value):
    """Tell whether a value of fields is a text, a finite number or null. JSON true and false are no numbers."""
    if value is None or isinstance(value, str):
        return True
    if isinstance(value, bool):
        return False
    return isinstance(value, int) or isinstance(value, float) and math.isfinite(value)


def is_day(value):
    """Tell whether value is a text in the form YYYY-MM-DD, with ten characters, that names a real date.

    The other forms of ISO 8601 that Python reads, such as 20260701 or 2026-W27-3, are no such text.
    """
    if not isinstance(value, str) or not DAY.fullmatch(value):
        return False
    try:
        datetime.date.fromisoformat(value)
    except ValueError:
        return False
    return True


def read_notices(path):
    """Return the notices of the notices file at path; raise ValueError on a file that a run or a policy cannot use.

    The error names the notice or the number: another number of notices than SIZE, an id
    twice, a notice that lacks a key or holds another key, a title, a text or a date that is
    not one, or fields that are not the ten names, each a text, a number or null.
    """
    try:
        with open(path, encoding="utf-8") as f:
            notices = json.load(f)
    except OSError as e:
        raise ValueError(f"{path}: the notices file cannot be read: {e.strerror}") from None
    except json.JSONDecodeError as e:
        raise ValueError(f"{path}: the notices file is not JSON: {e}") from None
    if not isinstance(notices, list):
        raise ValueError(f"{path}: the notices file is not a JSON list")
    seen = set()
    for n, notice in enumerate(notices):
        if not isinstance(notice, dict) or not isinstance(notice.get("id"), str) or not notice["id"].strip():
            raise ValueError(f"{path}: notice {n + 1} holds no id")
        id = notice["id"]
        if id in seen:
            raise ValueError(f"{path}: two notices have the id {id}")
        seen.add(id)
        for key in KEYS:
            if key not in notice:
                raise ValueError(f"{path}: the notice {id} lacks the key {key}")
        for key in notice:
            if key not in KEYS:
                raise ValueError(f"{path}: the notice {id} holds the key {key}, which is not one of {', '.join(KEYS)}")
        for key in ("title", "text"):
            if not isinstance(notice[key], str) or not notice[key].strip():
                raise ValueError(f"{path}: the {key} of the notice {id} is not a text that is not empty")
        if not is_day(notice["published"]):
            raise ValueError(f"{path}: the published of the notice {id} is not a date YYYY-MM-DD")
        fields = notice["fields"]
        if not isinstance(fields, dict):
            raise ValueError(f"{path}: the fields of the notice {id} are not a JSON object")
        for name in FIELDS:
            if name not in fields:
                raise ValueError(f"{path}: the notice {id} lacks the field {name}")
        for name, value in fields.items():
            if name not in FIELDS:
                raise ValueError(f"{path}: the notice {id} holds the field {name}, which is not one of the ten")
            if not readable(value) or name in NUMBERS and isinstance(value, str):
                kind = "a number or null" if name in NUMBERS else "a text, a number or null"
                raise ValueError(f"{path}: the field {name} of the notice {id} is not {kind}")
    if len(notices) != SIZE:
        raise ValueError(f"{path}: the notices file holds {len(notices)} notices, not {SIZE}")
    return notices


def size_limit(texts):
    """Return the size limit of the lessons for texts, the texts of the clauses of the large policy.

    It is twice the words of all texts together, rounded up to the next multiple of 50. A word
    is a run of characters with no white space.
    """
    words = 2 * sum(len(text.split()) for text in texts)
    return -(-words // 50) * 50


def is_number(value):
    """Tell whether value is a finite number. JSON true and false are no numbers."""
    return isinstance(value, (int, float)) and not isinstance(value, bool) and math.isfinite(value)


def condition_problem(condition):
    """Return what makes condition one that a policy cannot use, or None when it can be used."""
    if not isinstance(condition, dict):
        return "a condition is not a JSON object"
    field = condition.get("field")
    if not isinstance(field, str) or field not in FIELDS:
        return f"the field {field} is not one of the ten fields of a notice: {', '.join(FIELDS)}"
    tests = [key for key in condition if key in TESTS]
    other = [key for key in condition if key != "field" and key not in TESTS]
    if other:
        return f"the condition on {field} holds the key {other[0]}, which is not field or one of {', '.join(TESTS)}"
    if len(tests) != 1:
        found = f"{len(tests)}: {', '.join(tests)}" if tests else "none"
        return f"the condition on {field} must hold one test of {', '.join(TESTS)}, and it holds {found}"
    test, value = tests[0], condition[tests[0]]
    if test == "is":
        if not isinstance(value, list) or not value or not all(isinstance(v, str) or is_number(v) for v in value):
            return f"the test is of the condition on {field} is not a list of texts and numbers that is not empty"
    elif test in ("over", "under"):
        if not is_number(value):
            return f"the test {test} of the condition on {field} is not a number"
    elif value is not True:
        return f"the test missing of the condition on {field} is not true"
    return None


def read_policy(path):
    """Return the clauses of the policy file at path; raise ValueError on a policy that a check or a run cannot use.

    The error names the clause by its number, counted from 1: a bin outside the four, a field
    that is not one of the ten, a condition with no test or with two, a key that a clause or a
    condition does not hold, a last clause with a condition, or an earlier clause with none.
    """
    try:
        with open(path, encoding="utf-8") as f:
            policy = json.load(f)
    except OSError as e:
        raise ValueError(f"{path}: the policy file cannot be read: {e.strerror}") from None
    except json.JSONDecodeError as e:
        raise ValueError(f"{path}: the policy file is not JSON: {e}") from None
    if not isinstance(policy, dict) or set(policy) != {"name", "clauses"}:
        raise ValueError(f"{path}: the policy file is not a JSON object with the keys name and clauses only")
    name = pathlib.Path(path).stem
    if policy["name"] != name:
        raise ValueError(f"{path}: the name of the policy is {policy['name']!r}, not {name!r}, the name of its file")
    clauses = policy["clauses"]
    if not isinstance(clauses, list) or not clauses:
        raise ValueError(f"{path}: the clauses of the policy are not a list that is not empty")
    for n, clause in enumerate(clauses, 1):
        last = n == len(clauses)
        if not isinstance(clause, dict) or set(clause) != {"bin", "when"}:
            raise ValueError(f"{path}: clause {n} is not a JSON object with the keys bin and when only")
        if clause["bin"] not in BINS:
            raise ValueError(f"{path}: clause {n}: the bin {clause['bin']} is not one of {', '.join(BINS)}")
        when = clause["when"]
        if not isinstance(when, list):
            raise ValueError(f"{path}: clause {n}: its conditions, when, are not a list")
        if last and when:
            raise ValueError(f"{path}: clause {n}: the last clause must have no condition, and it holds {len(when)}")
        if not last and not when:
            raise ValueError(f"{path}: clause {n}: a clause before the last must have at least one condition")
        for condition in when:
            problem = condition_problem(condition)
            if problem:
                raise ValueError(f"{path}: clause {n}: {problem}")
    return clauses


def holds(condition, value):
    """Tell whether condition holds for value, the value of its field in a notice.

    over and under hold only for a number, missing only for null. No other test holds for null.
    """
    if "missing" in condition:
        return value is None
    if value is None:
        return False
    if "is" in condition:
        # A text never equals a number: "79" is not 79.
        return value in condition["is"]
    if not is_number(value):
        return False
    return value > condition["over"] if "over" in condition else value < condition["under"]


def deciding(clauses, fields):
    """Return the index of the clause that decides a notice with fields: the first clause whose conditions all hold."""
    for n, clause in enumerate(clauses):
        if all(holds(c, fields.get(c["field"])) for c in clause["when"]):
            return n
    raise AssertionError("no clause fits, and the last clause fits every notice")


def show(value):
    """The value of a condition as the policy file writes it: a text as it is, a number in its JSON form."""
    return value if isinstance(value, str) else json.dumps(value)


def phrase(condition):
    """The words of one condition in the text of a clause, such as "whose value-eur is over 5000000"."""
    field = condition["field"]
    if "missing" in condition:
        return f"whose {field} is missing"
    if "over" in condition:
        return f"whose {field} is over {show(condition['over'])}"
    if "under" in condition:
        return f"whose {field} is under {show(condition['under'])}"
    values = [show(v) for v in condition["is"]]
    named = values[0] if len(values) == 1 else f"{', '.join(values[:-1])} or {values[-1]}"
    return f"whose {field} is {named}"


def clause_text(clause):
    """The text of a clause (design A5): one English sentence from its bin and its conditions.

    It names each field, each test and each value, and no number of the clause and no word on
    the order. The text of the default clause says that a notice that no other clause fits goes to its bin.
    """
    if not clause["when"]:
        return f"A notice that no other clause fits goes to {clause['bin']}."
    return f"A notice {' and '.join(phrase(c) for c in clause['when'])} goes to {clause['bin']}."


def check_name(name, command="check"):
    """Exit when name is not a name of letters, digits, dots, dashes and underscores. The error names command."""
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*", name):
        sys.exit(f"policy.py {command}: the policy {name!r} is not a name of letters, digits, dots, dashes and "
                 f"underscores")


def check(name):
    """Show what the policy of name does with the notices, and the size limit of the lessons.

    Exit with an error on a policy or a notices file that the check cannot use, before any
    count. Exit with an error after the counts when a clause decides fewer than CLAUSE_LEAST
    percent of the notices or a bin gets fewer than BIN_LEAST or more than BIN_MOST percent.
    """
    check_name(name)
    path = DATA / f"{name}.json"
    if not path.is_file():
        sys.exit(f"policy.py check: no policy file {path}")
    try:
        clauses = read_policy(path)
        notices = read_notices(NOTICES)
        large = clauses if name == LARGE else read_policy(DATA / f"{LARGE}.json")
    except ValueError as e:
        sys.exit(f"policy.py check: {e}")
    total = len(notices)
    decided = [0] * len(clauses)
    for notice in notices:
        decided[deciding(clauses, notice["fields"])] += 1
    gets = dict.fromkeys(BINS, 0)
    for clause, count in zip(clauses, decided):
        gets[clause["bin"]] += count

    print(f"{NOTICES}: {total} notices")
    for n, (clause, count) in enumerate(zip(clauses, decided), 1):
        print(f"clause {n}: {count} notices, {100 * count / total:.1f}%: {clause_text(clause)}")
    for bin, count in gets.items():
        print(f"bin {bin}: {count} notices, {100 * count / total:.1f}%")
    print(f"size limit of the lessons: {size_limit([clause_text(c) for c in large])} words, "
          f"from the texts of the clauses of {DATA / f'{LARGE}.json'}")

    errors = []
    for n, count in enumerate(decided, 1):
        if 100 * count < CLAUSE_LEAST * total:
            errors.append(f"clause {n} decides {count} of the {total} notices, fewer than {CLAUSE_LEAST}%")
    for bin, count in gets.items():
        if 100 * count < BIN_LEAST * total:
            errors.append(f"bin {bin} gets {count} of the {total} notices, fewer than {BIN_LEAST}%")
        elif 100 * count > BIN_MOST * total:
            errors.append(f"bin {bin} gets {count} of the {total} notices, more than {BIN_MOST}%")
    if errors:
        sys.exit("\n".join(f"policy.py check: the policy {name} fails the check: {e}" for e in errors))


def batch(notices, n):
    """Return the notices of batch n of the notices file: n is an int from 1 to ROUNDS, or the text final.

    Teaching batch n is the notices BATCH * (n - 1) + 1 to BATCH * n of the file, in its order.
    The final batch is every notice after the last teaching batch. Raise ValueError for another n.
    """
    if n == "final":
        return notices[ROUNDS * BATCH:]
    if isinstance(n, bool) or not isinstance(n, int) or not 1 <= n <= ROUNDS:
        raise ValueError(f"the batch {n!r} is not a number from 1 to {ROUNDS} or final")
    return notices[BATCH * (n - 1):BATCH * n]


def build(home):
    """Build loom from the repo into the store folder home, as home/loom. Exit when the build fails."""
    home = pathlib.Path(home)
    home.mkdir(parents=True, exist_ok=True)
    made = subprocess.run(["go", "build", "-o", str(home / "loom"), "./cmd/loom"], cwd=REPO,
                          capture_output=True, text=True)
    if made.returncode:
        sys.exit(f"policy.py: go build failed:\n{made.stderr}")


def loom(home, args, cwd=None, log=None):
    """Run the loom binary of home on the store in home. Return (exit code, output).

    The run gets the environment of the script, with LOOM_HOME set to home and LOOM_MODULES to
    the modules of the repo. So the key and ANTHROPIC_BASE_URL of a model run through the local
    proxy come from the environment in which the script runs. The errors of loom are folded into
    the output. With log, the output goes to the end of that file, and the output returned is empty.
    """
    home = pathlib.Path(home)
    env = dict(os.environ, LOOM_HOME=str(home), LOOM_MODULES=str(REPO / "modules"))
    out = open(log, "a") if log else subprocess.PIPE
    try:
        proc = subprocess.run([str(home / "loom"), *map(str, args)], cwd=cwd or REPO, env=env, stdout=out,
                              stderr=subprocess.STDOUT, text=True)
    finally:
        if log:
            out.close()
    return proc.returncode, (proc.stdout or "").strip()


def rounds_store(name):
    """The store of the rounds of the policy name (design A6)."""
    return STORES / name / "rounds"


def round_file(name, n):
    """The file of round n of the policy name: its results and its closed mark."""
    return rounds_store(name) / "passes" / f"round-{n}.json"


def kind_store(name, kind):
    """The store of the kind base or recall of the policy name (design A6).

    The kind recall runs in the store of the rounds, where the lessons are. The kind base runs
    in a store of its own, .loom/policy/<policy>/base, that no distiller reads.
    """
    return rounds_store(name) if kind == "recall" else STORES / name / "base"


def pass_file(name, kind, what):
    """The file of the pass what, final or probes, of kind for the policy name."""
    return kind_store(name, kind) / "passes" / f"{what}-{kind}.json"


def read_round(path, what="the round"):
    """Return the file of a round or a pass at path as a dict, or None when it does not exist.

    Raise ValueError when it cannot be read. The error names the file as what.
    """
    if not path.exists():
        return None
    try:
        record = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError) as e:
        raise ValueError(f"{path}: the file of {what} cannot be read: {e}") from None
    if not isinstance(record, dict) or not isinstance(record.get("results", []), list):
        raise ValueError(f"{path}: the file of {what} is not a JSON object with a list of results")
    return record


def write_round(path, record):
    """Write the file of a round whole: first to a file beside it, then in its place, so that a stop leaves no half file."""
    path.parent.mkdir(parents=True, exist_ok=True)
    part = path.with_name(path.name + ".part")
    part.write_text(json.dumps(record, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    os.replace(part, path)


def question(notice):
    """The question of the run of notice: a JSON object with its id, title, text and fields, and nothing else."""
    return json.dumps({key: notice[key] for key in QUESTION}, ensure_ascii=False)


def unfinished(home):
    """Return the ids of the runs in the store of home that are not finished, from the table of loom status.

    Raise ValueError when loom status fails.
    """
    code, out = loom(home, ["status"], cwd=home)
    if code:
        raise ValueError(f"loom status failed in the store {home}: {out[:300]}")
    left = []
    for line in out.splitlines()[1:]:
        cells = line.split()
        if len(cells) >= 3 and cells[2] in UNFINISHED:
            left.append(cells[0])
    return left


def run_status(home, run):
    """Return the status of run from the line status of loom status <run>.

    Raise ValueError, with an error that names run, when loom status fails or names no status.
    """
    code, out = loom(home, ["status", run], cwd=home)
    if code:
        raise ValueError(f"the status of the run {run} cannot be read: loom status {run} failed: {out[:300]}")
    for line in out.splitlines():
        cells = line.split()
        if len(cells) == 2 and cells[0] == "status":
            return cells[1]
    raise ValueError(f"the status of the run {run} cannot be read: loom status {run} names no status")


def run_bin(home, run):
    """Return the bin that run stored in its bin.json, or None when it stored none or its bin.json cannot be read."""
    code, out = loom(home, ["artifact", "show", f"{run}/{BIN_FILE}"], cwd=home)
    if code:
        return None
    try:
        bin = json.loads(out)["bins"][0]["bin"]
    except (ValueError, KeyError, IndexError, TypeError):
        return None
    return bin if bin in BINS else None


def run_notice(home, notice, slot, log):
    """Start and serve the run of notice. Return its result: id, run, status and bin.

    A run whose loom start failed has the run null. A run that ended as abandoned, or that is
    delivered and whose bin.json cannot be read, has the bin null: it gave no answer. Raise
    ValueError, with an error that names the run and its status, when the run did not end
    after loom serve --drain, or its status cannot be read: such a run gets no result.
    """
    result = {"id": notice["id"], "run": None, "status": "not started", "bin": None}
    args = ["start", MODULE, question(notice)]
    if slot:
        args += ["--slot", slot]
    code, out = loom(home, args, cwd=REPO)
    if code or not out.strip():
        print(f"{notice['id']}  FAILED loom start: {out[:300]}", flush=True)
        return result
    result["run"] = out.splitlines()[-1].strip()
    loom(home, ["serve", "--drain"], cwd=home, log=log)
    try:
        result["status"] = run_status(home, result["run"])
    except ValueError as e:
        raise ValueError(f"the notice {notice['id']}: {e}") from None
    if result["status"] not in (DELIVERED, ABANDONED):
        raise ValueError(f"the run {result['run']} of the notice {notice['id']} did not end: its status is "
                         f"{result['status']} after loom serve --drain")
    if result["status"] == DELIVERED:
        result["bin"] = run_bin(home, result["run"])
    print(f"{notice['id']}  {result['status']}  {result['bin'] or 'no answer'}  ({result['run']})", flush=True)
    return result


def plural(count, word):
    """Return count and word, with an s when count is not 1."""
    return f"{count} {word}{'' if count == 1 else 's'}"


def open_store(home, command, what):
    """Build loom into the store home. Exit when loom status fails or the store has an unfinished run.

    The error names command, and what, the pass that cannot start, such as "a round".
    """
    build(home)
    try:
        left = unfinished(home)
    except ValueError as e:
        sys.exit(f"policy.py {command}: {e}")
    if left:
        sys.exit(f"policy.py {command}: the store {home} has unfinished runs ({', '.join(left)}); "
                 f"end them before {what} starts")


def run_each(home, path, record, todo, slot, log, command):
    """Start and serve the run of each notice of todo in the store home, one after the other. Return the results.

    The result of each run goes into record and the whole record into the file at path as soon
    as the run ends, so that a stop loses no result. A notice whose start failed and that runs
    again keeps one result: the newest. A run that did not end after loom serve --drain, or
    whose status cannot be read, gets no result: the command exits with an error that names
    command, the run and its status, and starts no further run.
    """
    results = list(record.get("results") or [])
    for notice in todo:
        try:
            result = run_notice(home, notice, slot, log)
        except ValueError as e:
            sys.exit(f"policy.py {command}: {e}; no further run starts, and the file keeps no result for "
                     f"that notice")
        results = [r for r in results if r.get("id") != notice["id"]] + [result]
        record = {**record, "results": results}
        write_round(path, record)
    return results


def tally(results, notices, clauses):
    """Return the ids of the notices with the right bin, the count of the runs with no answer, and the count of the runs.

    results are the results of a round or a pass, notices the notices of its batch, and clauses
    the clauses of its policy. Only a result with a run for a notice of the batch counts. A run
    that is not delivered, or whose bin.json cannot be read, has no answer and is no match.
    """
    by_id = {n["id"]: n for n in notices}
    right, no_answer, ran = set(), 0, 0
    for r in results:
        if not isinstance(r, dict) or r.get("id") not in by_id or not r.get("run"):
            continue
        ran += 1
        if r.get("bin") is None:
            no_answer += 1
        elif r["bin"] == clauses[deciding(clauses, by_id[r["id"]]["fields"])]["bin"]:
            right.add(r["id"])
    return right, no_answer, ran


def round_score(results, notices, clauses):
    """Return the score text of a round: the right bins, the runs with no answer, and the notices with no run.

    results are the results of the round, notices the notices of its batch, and clauses the
    clauses of its policy (tally).
    """
    right, no_answer, ran = tally(results, notices, clauses)
    right = len(right)
    lines = [f"{right} of {len(notices)} notices have the right bin",
             f"{plural(no_answer, 'run')} with no answer"]
    if ran < len(notices):
        lines.append(f"{plural(len(notices) - ran, 'notice')} with no run yet: run the round again to start them")
    return "\n".join(lines) + "\n"


def run_round(name, n):
    """The command round <policy> <n>: run batch n with the lessons so far, or go on with it, and print the score.

    It refuses a round number outside 1 to ROUNDS, a round whose earlier round is not closed,
    and a store with an unfinished run. It starts and serves one run for each notice of the
    batch that has no result with a run in the file of the round, and keeps each result at once.
    """
    check_name(name, "round")
    try:
        number = int(n)
    except (TypeError, ValueError):
        number = None
    if number is None or not 1 <= number <= ROUNDS:
        sys.exit(f"policy.py round: the round {n} is not a number from 1 to {ROUNDS}")
    path = DATA / f"{name}.json"
    if not path.is_file():
        sys.exit(f"policy.py round: no policy file {path}")
    home = rounds_store(name)
    kept_path = round_file(name, number)
    try:
        clauses = read_policy(path)
        notices = batch(read_notices(NOTICES), number)
        if number > 1:
            earlier = read_round(round_file(name, number - 1))
            if earlier is None:
                raise ValueError(f"round {number - 1} of the policy {name} never ran: run and close it first")
            if not earlier.get("closed"):
                raise ValueError(f"round {number - 1} of the policy {name} is not closed: close it before "
                                 f"round {number}")
        slot = lessons_slot(name, number - 1)
        record = read_round(kept_path) or {}
    except ValueError as e:
        sys.exit(f"policy.py round: {e}")

    results = list(record.get("results") or [])
    ran = {r.get("id") for r in results if isinstance(r, dict) and r.get("run")}
    todo = [notice for notice in notices if notice["id"] not in ran]
    if todo:
        kept_path.parent.mkdir(parents=True, exist_ok=True)
        open_store(home, "round", "a round")

    went_on = f", {len(results)} results kept" if results else ""
    print(f"round {number}, policy {name}: {plural(len(todo), 'run')}, "
          f"{f'--slot {slot}' if slot else 'no slot'}{went_on}, store {home}", flush=True)
    log = kept_path.with_name(f"round-{number}.serve.log")
    record = {**record, "policy": name, "round": number, "slot": slot}
    results = run_each(home, kept_path, record, todo, slot, log, "round")
    print(round_score(results, notices, clauses), end="")


def run_records(result, notice, clauses):
    """Return the feedback records of the run of result on notice under clauses: a list for one loom feedback import.

    A right bin gives an accept on bin.json, with no value and no reason. A wrong bin gives a
    correction of the field bin of the item bin, with the right bin as its value and the text of
    the clause that decides the notice as its reason, and nothing else (design A5). A run with no
    answer, the bin null, gives none. The author kind is person.
    """
    if result.get("bin") is None:
        return []
    clause = clauses[deciding(clauses, notice["fields"])]
    if result["bin"] == clause["bin"]:
        return [{"target": {"artifact": BIN_FILE}, "kind": "accept", "author": {"kind": AUTHOR}}]
    return [{
        "target": {"artifact": BIN_FILE, "selector": {"item": ITEM, "field": FIELD}},
        "kind": "correction",
        "value": clause["bin"],
        "reason": clause_text(clause),
        "author": {"kind": AUTHOR},
    }]


def store_records(name, n):
    """The command correct <policy> <n>: store the feedback records of each run of round n, one loom feedback import each.

    It refuses the final batch, a round number outside 1 to ROUNDS, a round that never ran, and a
    round that is not complete, before it writes any file or calls loom. A complete round has a
    result with a run for each notice of its batch. The file of a run goes to
    passes/round-<n>.records/<run>.json of the store. The ids that the import printed go into
    the result of the run in the file of the round, as the key feedback, which is written after
    each import. The key marks the run as stored: a second call leaves such a run out.
    """
    check_name(name, "correct")
    if n == "final":
        sys.exit("policy.py correct: the final batch is no round: no run outside a teaching round gets a "
                 "feedback record")
    try:
        number = int(n)
    except (TypeError, ValueError):
        number = None
    if number is None or not 1 <= number <= ROUNDS:
        sys.exit(f"policy.py correct: the round {n} is not a number from 1 to {ROUNDS}")
    path = DATA / f"{name}.json"
    if not path.is_file():
        sys.exit(f"policy.py correct: no policy file {path}")
    home = rounds_store(name)
    kept_path = round_file(name, number)
    try:
        clauses = read_policy(path)
        notices = batch(read_notices(NOTICES), number)
        record = read_round(kept_path)
    except ValueError as e:
        sys.exit(f"policy.py correct: {e}")
    if record is None:
        sys.exit(f"policy.py correct: round {number} of the policy {name} never ran: run it first")
    results = record.get("results") or []
    by_id = {notice["id"]: notice for notice in notices}
    if unknown := sorted({str(r.get("id")) for r in results if r.get("id") not in by_id}):
        sys.exit(f"policy.py correct: the file of round {number} holds results for notices that are not in "
                 f"batch {number}: {', '.join(unknown)}")
    ran = {r["id"] for r in results if r.get("run")}
    if missing := len([id for id in by_id if id not in ran]):
        sys.exit(f"policy.py correct: round {number} of the policy {name} is not complete: "
                 f"{plural(missing, 'notice')} of the batch have no run; run the round again first")

    picked = []
    for r in results:
        if r.get("run") and "feedback" not in r:
            if records := run_records(r, by_id[r["id"]], clauses):
                picked.append((r, records))
    stored = sum(1 for r in results if "feedback" in r)
    print(f"round {number}, policy {name}: records for {plural(len(picked), 'run')}, "
          f"{plural(stored, 'run')} stored already, store {home}", flush=True)
    folder = kept_path.with_name(f"round-{number}.records")
    if picked:
        build(home)
        folder.mkdir(parents=True, exist_ok=True)
    for r, records in picked:
        file = folder / f"{r['run']}.json"
        file.write_text(json.dumps({"records": records}, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
        code, out = loom(home, ["feedback", "import", r["run"], str(file)], cwd=home)
        if code:
            sys.exit(f"policy.py correct: {r['id']}  FAILED loom feedback import {r['run']}: {out[:300]}")
        r["feedback"] = [line.strip() for line in out.splitlines() if line.strip()]
        write_round(kept_path, record)
        print(f"{r['id']}  {records[0]['kind']}  ({r['run']})", flush=True)
    no_answer = sum(1 for r in results if r.get("bin") is None)
    print(f"round {number}: records stored for {plural(len(picked), 'run')}, "
          f"{plural(no_answer, 'run')} with no answer and no record")


def lesson_words(text):
    """Return the words of the texts of all lessons of text, a draft lessons.json of the recall workflow.

    A word is a run of characters with no white space. Only the text of each lesson counts: not
    its other fields, and not the links or set_aside of the draft. Raise ValueError when text
    is not a JSON object with a list of lessons that each hold a text.
    """
    try:
        draft = json.loads(text)
    except ValueError as e:
        raise ValueError(f"the draft is not JSON: {e}") from None
    lessons = draft.get("lessons") if isinstance(draft, dict) else None
    if not isinstance(lessons, list):
        raise ValueError("the draft is not a JSON object with a list of lessons")
    count = 0
    for n, lesson in enumerate(lessons, 1):
        if not isinstance(lesson, dict) or not isinstance(lesson.get("text"), str):
            raise ValueError(f"lesson {n} of the draft holds no text")
        count += len(lesson["text"].split())
    return count


def run_drafts(home, artifact, run):
    """Return the drafts of the distiller run, oldest first: (revision, words of the lesson texts) for each.

    A draft is a revision of the project artifact that the step distill of run made: its maker
    in loom artifact list is <run>/distill. An artifact with no revision gives none. Raise
    ValueError when a draft cannot be read.
    """
    code, out = loom(home, ["artifact", "list", artifact], cwd=home)
    if code:
        return []
    maker = f"{run}/{DRAFT_STEP}"
    drafts = []
    for line in out.splitlines()[1:]:
        cells = line.split()
        if len(cells) >= 3 and cells[0].isdigit() and cells[2] == maker:
            revision = int(cells[0])
            code, text = loom(home, ["artifact", "show", f"{artifact}@{revision}"], cwd=home)
            if code:
                raise ValueError(f"the draft {artifact}@{revision} of the distiller run {run} cannot be read: "
                                 f"{text[:300]}")
            try:
                drafts.append((revision, lesson_words(text)))
            except ValueError as e:
                raise ValueError(f"the draft {artifact}@{revision} of the distiller run {run}: {e}") from None
    return drafts


def closing(status, drafts, limit):
    """Return the closed mark of a round whose distiller run has status and drafts, or None when it stays open.

    A delivered run closes the round as approved. A run that the kernel abandoned after a third
    draft over the limit, and so after a third answer revise (design A8), closes it with the
    earlier lessons. Any other end gave no draft that counts, and the round stays open.
    """
    if status == DELIVERED and drafts:
        return APPROVED
    if status == ABANDONED and len(drafts) == MAX_DRAFTS and drafts[-1][1] > limit:
        return KEPT
    return None


def last_step(home, run):
    """Return the line "last step ... ended as ..." of loom status <run>, or "" when loom names none."""
    code, out = loom(home, ["status", run], cwd=home)
    lines = [line.strip() for line in out.splitlines() if line.startswith("last step ")] if not code else []
    return lines[-1] if lines else ""


def distill(name, n):
    """The command distill <policy> <n>: start the distiller run of round n and answer its gate by the size limit.

    It refuses a round number outside 1 to ROUNDS, a round that never ran, and a round whose
    records are not stored: a round needs a result with a run for each notice of its batch, and
    each result with a bin needs the key feedback. A closed round is left as it is. A round with
    no correction gets no distiller run, and is closed with the mark no correction.

    Otherwise it starts one run of the recall workflow on the workflow of the rounds, with the
    slot of the lessons and a prompt of one sentence that names the size limit and nothing of
    the policy (design A11), and serves it. At each draft it counts the words of the lesson
    texts, and it answers approve at or under the limit, and revise with the count and the limit
    over it. The file of the round keeps the run, the count of each draft, and after an approve
    the revision of the approved draft. An approve closes the round as approved; a third draft
    over the limit, which makes the kernel abandon the run, closes it with the earlier lessons
    (design A8). A run that ends with no such draft leaves the round open and exits with an
    error. A later call goes on with the run that the file names while it can still end with a
    draft, and starts a new run otherwise. A distiller run whose status cannot be read leaves the
    round open and exits with an error that names the run: the file keeps the run, and no new run
    starts.
    """
    check_name(name, "distill")
    try:
        number = int(n)
    except (TypeError, ValueError):
        number = None
    if number is None or not 1 <= number <= ROUNDS:
        sys.exit(f"policy.py distill: the round {n} is not a number from 1 to {ROUNDS}")
    path = DATA / f"{name}.json"
    if not path.is_file():
        sys.exit(f"policy.py distill: no policy file {path}")
    home = rounds_store(name)
    kept_path = round_file(name, number)
    try:
        clauses = read_policy(path)
        notices = batch(read_notices(NOTICES), number)
        limit = size_limit([clause_text(c) for c in read_policy(DATA / f"{LARGE}.json")])
        record = read_round(kept_path)
    except ValueError as e:
        sys.exit(f"policy.py distill: {e}")
    if record is None:
        sys.exit(f"policy.py distill: round {number} of the policy {name} never ran: run it first")
    if record.get("closed"):
        print(f"round {number}, policy {name}: closed already: {record['closed']}")
        return
    results = record.get("results") or []
    by_id = {notice["id"]: notice for notice in notices}
    if unknown := sorted({str(r.get("id")) for r in results if r.get("id") not in by_id}):
        sys.exit(f"policy.py distill: the file of round {number} holds results for notices that are not in "
                 f"batch {number}: {', '.join(unknown)}")
    ran = {r["id"] for r in results if r.get("run")}
    if missing := len([id for id in by_id if id not in ran]):
        sys.exit(f"policy.py distill: round {number} of the policy {name} is not complete: "
                 f"{plural(missing, 'notice')} of the batch have no run; run the round and correct it first")
    if unstored := len([r for r in results if r.get("bin") is not None and "feedback" not in r]):
        sys.exit(f"policy.py distill: the records of round {number} of the policy {name} are not stored: "
                 f"{plural(unstored, 'run')} with an answer have no stored records; run correct {name} {number} "
                 f"first")

    kinds = [rec["kind"] for r in results for rec in run_records(r, by_id[r["id"]], clauses)]
    corrections = kinds.count("correction")
    if not corrections:
        record.update(drafts=[], revision=None, closed=NO_CORRECTION)
        write_round(kept_path, record)
        print(f"round {number}, policy {name}: no correction, so no distiller run: the round is closed")
        return

    def status_of(run):
        # A status that cannot be read keeps the run in the file of the round, so a later call
        # goes on with it, and the round stays open (spec policy-rounds).
        try:
            return run_status(home, run)
        except ValueError as e:
            sys.exit(f"policy.py distill: the distiller run {run}: {e}; round {number} stays open, and the "
                     f"file of the round keeps the run, so a later call goes on with it")

    artifact = LESSONS
    build(home)
    run = record.get("distiller")
    if run:
        status = status_of(run)
        try:
            drafts = run_drafts(home, artifact, run)
        except ValueError as e:
            sys.exit(f"policy.py distill: {e}")
        if status not in (*UNFINISHED, WAITING) and closing(status, drafts, limit) is None:
            run = None
    if not run:
        try:
            left = unfinished(home)
        except ValueError as e:
            sys.exit(f"policy.py distill: {e}")
        if left:
            sys.exit(f"policy.py distill: the store {home} has unfinished runs ({', '.join(left)}); "
                     f"end them before a distiller run starts")
        prompt = f"Keep the texts of all lessons together at or under {limit} words."
        code, out = loom(home, ["start", RECALL, WORKFLOW, "--slot", f"{SLOT}={artifact}", "--prompt", prompt],
                         cwd=REPO)
        if code or not out.strip():
            sys.exit(f"policy.py distill: loom start {RECALL} failed: {out[:300]}")
        run = out.splitlines()[-1].strip()
        record.update(distiller=run, drafts=[], revision=None)
        write_round(kept_path, record)
        print(f"round {number}, policy {name}: {plural(corrections, 'correction')}, distiller run {run}, "
              f"size limit {limit} words, store {home}", flush=True)
    else:
        print(f"round {number}, policy {name}: goes on with the distiller run {run}, size limit {limit} words, "
              f"store {home}", flush=True)

    log = kept_path.with_name(f"round-{number}.distill.log")
    while True:
        status = status_of(run)
        if status in UNFINISHED:
            loom(home, ["serve", "--drain"], cwd=home, log=log)
            status = status_of(run)
        try:
            drafts = run_drafts(home, artifact, run)
        except ValueError as e:
            sys.exit(f"policy.py distill: {e}")
        record["drafts"] = [count for _, count in drafts]
        write_round(kept_path, record)
        if status != WAITING:
            break
        if not drafts:
            sys.exit(f"policy.py distill: the distiller run {run} waits at its gate, and no draft of {artifact} "
                     f"is made by it; round {number} stays open")
        revision, count = drafts[-1]
        if count <= limit:
            args = ["answer", run, "approve"]
        else:
            args = ["answer", run, "revise", "--comment",
                    f"The lesson texts hold {count} words together, over the size limit of {limit} words. "
                    f"Shorten them to at most {limit} words."]
        code, out = loom(home, args, cwd=home)
        if code:
            sys.exit(f"policy.py distill: loom answer {run} {args[2]} failed: {out[:300]}")
        print(f"draft {len(drafts)}, {artifact}@{revision}: {count} words, {args[2]}", flush=True)

    mark = closing(status, drafts, limit)
    if mark is None:
        end = last_step(home, run)
        sys.exit(f"policy.py distill: the distiller run {run} ended as {status} with "
                 f"{plural(len(drafts), 'draft')} and no draft to close the round"
                 f"{f' ({end})' if end else ''}; round {number} stays open, and a later call starts a new run")
    record.update(revision=drafts[-1][0] if mark == APPROVED else None, closed=mark)
    write_round(kept_path, record)
    if mark == APPROVED:
        print(f"round {number}: closed, {artifact}@{drafts[-1][0]} approved with {drafts[-1][1]} words")
    else:
        print(f"round {number}: closed, {plural(MAX_DRAFTS, 'draft')} over the size limit, so the round kept "
              f"the earlier lessons")


def lessons_slot(name, last):
    """The slot of the lessons for a run after the rounds 1 to last of the policy name, or None (design A7).

    It binds the project artifact lessons only when one of those rounds closed as approved.
    The artifact is lessons in the store of each policy, a name with no policy in it. A round closed
    with the earlier lessons or with no correction leaves no revision that counts, and the kernel
    refuses a start whose name has no revision that counts. Raise ValueError when the file of a
    round cannot be read.
    """
    for n in range(1, last + 1):
        record = read_round(round_file(name, n))
        if record and record.get("closed") == APPROVED:
            return f"{SLOT}={LESSONS}"
    return None


def kind_slot(name, kind):
    """The slot of a run of kind for the policy name (design A7).

    None for base. For recall, the lessons of the policy when one of the rounds 1 to ROUNDS
    closed as approved, and None otherwise (lessons_slot). Raise ValueError when the file of a
    round cannot be read.
    """
    return lessons_slot(name, ROUNDS) if kind == "recall" else None


def read_kind(name, kind, command):
    """Check the name and the kind of a command final or probes, and return the clauses and the notices.

    Exit with an error that names command on a name, a kind, a policy or a notices file that
    the command cannot use.
    """
    check_name(name, command)
    if kind not in KINDS:
        sys.exit(f"policy.py {command}: the kind {kind!r} is not {' or '.join(KINDS)}")
    path = DATA / f"{name}.json"
    if not path.is_file():
        sys.exit(f"policy.py {command}: no policy file {path}")
    try:
        return read_policy(path), read_notices(NOTICES)
    except ValueError as e:
        sys.exit(f"policy.py {command}: {e}")


def run_final(name, kind):
    """The command final <policy> <kind>: sort the final batch with no lessons (base) or with the last lessons (recall).

    The kind base starts each run with no slot, in the store .loom/policy/<policy>/base. The kind
    recall starts each run in the store of the rounds, with the slot of the lessons when a round
    closed as approved and with no slot when none did (kind_slot), and refuses while round
    ROUNDS never ran or is not closed. It refuses a store with an unfinished run. It
    starts and serves one run for each notice of the final batch that has no result with a run
    in passes/final-<kind>.json of the store, keeps each result at once, and prints the score.
    """
    clauses, notices = read_kind(name, kind, "final")
    notices = batch(notices, "final")
    home = kind_store(name, kind)
    kept_path = pass_file(name, kind, "final")
    try:
        if kind == "recall":
            last = read_round(round_file(name, ROUNDS))
            if last is None:
                raise ValueError(f"round {ROUNDS} of the policy {name} never ran: run and close the {ROUNDS} "
                                 f"rounds before the final pass with lessons")
            if not last.get("closed"):
                raise ValueError(f"round {ROUNDS} of the policy {name} is not closed: close it before the final "
                                 f"pass with lessons")
        slot = kind_slot(name, kind)
        record = read_round(kept_path, f"the pass final {name} {kind}") or {}
    except ValueError as e:
        sys.exit(f"policy.py final: {e}")

    results = list(record.get("results") or [])
    ran = {r.get("id") for r in results if isinstance(r, dict) and r.get("run")}
    todo = [notice for notice in notices if notice["id"] not in ran]
    if todo:
        kept_path.parent.mkdir(parents=True, exist_ok=True)
        open_store(home, "final", "a final pass")

    went_on = f", {len(results)} results kept" if results else ""
    print(f"final {kind}, policy {name}: {plural(len(todo), 'run')}, "
          f"{f'--slot {slot}' if slot else 'no slot'}{went_on}, store {home}", flush=True)
    log = kept_path.with_name(f"final-{kind}.serve.log")
    record = {**record, "policy": name, "kind": kind, "slot": slot}
    results = run_each(home, kept_path, record, todo, slot, log, "final")
    print(round_score(results, notices, clauses), end="")


def whole(number):
    """Return number as an int when it is a float with no fraction, and as it is otherwise."""
    return int(number) if isinstance(number, float) and number.is_integer() else number


def median(values):
    """Return the median of values, a list that is not empty of texts and numbers.

    For numbers only it is the middle number, or the mean of the two middle numbers for an even
    count. Otherwise it is the lower middle value, in the order of numbers before texts.
    """
    if all(is_number(v) for v in values):
        return whole(statistics.median(values))
    ordered = sorted(values, key=lambda v: (isinstance(v, str), v))
    return ordered[(len(ordered) - 1) // 2]


def twin_value(condition, notices):
    """Return the value that the twin of a probe of condition gets in its field, or None when there is none.

    It follows the test of the condition, over the values of its field in notices, the whole
    notices file: for is, the most common value that is not in the list (the first in the file
    on a tie); for over, half the number; for under, twice the number; for missing, the median.
    A field with no value in the file gives None for is and for missing.
    """
    field = condition["field"]
    values = [n["fields"][field] for n in notices if n["fields"][field] is not None]
    if "is" in condition:
        common = collections.Counter(v for v in values if v not in condition["is"]).most_common(1)
        return common[0][0] if common else None
    if "over" in condition:
        return whole(condition["over"] / 2)
    if "under" in condition:
        return whole(condition["under"] * 2)
    return median(values) if values else None


def twin_id(notice, clause, condition, taken):
    """Return the id of the twin of notice for condition of clause: the id of the notice and 8 hex digits.

    The digits come from the SHA-256 of the three, so the same probe gets the same id. They name
    no clause and no condition, because the question of a run holds the id. An id in taken, an
    id of the notices file or of another twin, gets the digits of the next salt.
    """
    salt = 0
    while True:
        digits = hashlib.sha256(f"{notice} {clause} {condition} {salt}".encode()).hexdigest()[:8]
        id = f"{notice}-{digits}"
        if id not in taken:
            return id
        salt += 1


def build_probes(clauses, notices):
    """Return the probes of the policy with clauses on the notices file notices, and the twin of each (design A9).

    For each condition of each clause but the default one, a probe is a notice of the final
    batch that the clause decides, in the order of the file, and its twin: a copy with a new id
    in which only the field of the condition has the value of twin_value, so that the condition
    does not hold. A pair whose twin has the right bin of its notice is left out, and the next
    notice is tried, up to PROBES probes. A condition with no such value, or whose value does not
    break it, has no probe. The probes are in the order of the clauses, then of their conditions,
    then of the file. The same clauses and notices give the same probes with the same ids.
    """
    final = batch(notices, "final")
    taken = {n["id"] for n in notices}
    decides = [deciding(clauses, n["fields"]) for n in final]
    probes, twins = [], []
    for c, clause in enumerate(clauses):
        decided = [n for n, d in zip(final, decides) if d == c]
        for k, condition in enumerate(clause["when"]):
            field, value = condition["field"], twin_value(condition, notices)
            if value is None or holds(condition, value):
                continue
            made = 0
            for notice in decided:
                if made == PROBES:
                    break
                fields = {**notice["fields"], field: value}
                twin_bin = clauses[deciding(clauses, fields)]["bin"]
                if twin_bin == clause["bin"]:
                    continue
                id = twin_id(notice["id"], c + 1, k + 1, taken)
                taken.add(id)
                probes.append({"notice": notice["id"], "twin": id, "clause": c + 1, "condition": k + 1,
                               "field": field, "value": value, "bin": clause["bin"], "twin_bin": twin_bin})
                twins.append({"id": id, "title": notice["title"], "text": notice["text"], "fields": fields})
                made += 1
    return probes, twins


def probes_right(probes, final_results, twin_results):
    """Return the probes that count as right: the notice got its right bin in the final pass, and its twin got its right bin.

    final_results are the results of the final pass of the kind of the probes, and twin_results
    the results of their twins. Only a result with a run counts.
    """
    final_bins = {r.get("id"): r.get("bin") for r in final_results if isinstance(r, dict) and r.get("run")}
    ran = {r.get("id"): r for r in twin_results if isinstance(r, dict) and r.get("run")}
    return [p for p in probes if final_bins.get(p["notice"]) == p["bin"]
            and p["twin"] in ran and ran[p["twin"]].get("bin") == p["twin_bin"]]


def probe_score(probes, final_results, twin_results, name, kind):
    """Return the score text of the probes of kind: the probes that count as right, and the twins with no answer or no run.

    A probe counts as right when its notice got its right bin in the final pass of kind, in
    final_results, and its twin got its right bin, in twin_results (probes_right).
    """
    ran = {r.get("id"): r for r in twin_results if r.get("run")}
    right = len(probes_right(probes, final_results, twin_results))
    no_answer = sum(1 for p in probes if p["twin"] in ran and ran[p["twin"]].get("bin") is None)
    lines = [f"{right} of {len(probes)} probes have both bins right: the notice in the pass final {name} {kind} "
             f"and its twin", f"{plural(no_answer, 'twin')} with no answer"]
    if left := len([p for p in probes if p["twin"] not in ran]):
        lines.append(f"{plural(left, 'twin')} with no run yet: run the probes again to start them")
    return "\n".join(lines) + "\n"


def run_probes(name, kind):
    """The command probes <policy> <kind>: build the probes of the policy and sort their twins in the store of kind.

    It refuses while the pass final <policy> <kind> has not a result with a run for each notice
    of the final batch, and a store with an unfinished run. It builds the probes (build_probes),
    and starts and serves one run for each twin with no result with a run in
    passes/probes-<kind>.json of the store, with the slot of kind: none for base, and for recall
    the lessons of the policy when a round closed as approved and none otherwise (kind_slot).
    Only the twins run: the bin of the notice of a probe is its bin in
    the final pass of kind. It keeps each result at once, and prints how many probes count as
    right.
    """
    clauses, notices = read_kind(name, kind, "probes")
    final = batch(notices, "final")
    home = kind_store(name, kind)
    kept_path = pass_file(name, kind, "probes")
    final_name = f"the pass final {name} {kind}"
    try:
        final_record = read_round(pass_file(name, kind, "final"), final_name)
        record = read_round(kept_path, f"the probes {name} {kind}") or {}
        slot = kind_slot(name, kind)
    except ValueError as e:
        sys.exit(f"policy.py probes: {e}")
    if final_record is None:
        sys.exit(f"policy.py probes: {final_name} never ran: run final {name} {kind} first")
    final_results = final_record.get("results") or []
    ran = {r.get("id") for r in final_results if isinstance(r, dict) and r.get("run")}
    if missing := len([n for n in final if n["id"] not in ran]):
        sys.exit(f"policy.py probes: {final_name} is not complete: {plural(missing, 'notice')} of the "
                 f"{len(final)} of the final batch have no run; run final {name} {kind} again first")

    probes, twins = build_probes(clauses, notices)
    if "probes" in record and record["probes"] != probes:
        sys.exit(f"policy.py probes: {kept_path} holds other probes than the policy {name} and the notices file "
                 f"give now; it is not the file of these probes")
    results = list(record.get("results") or [])
    done = {r.get("id") for r in results if isinstance(r, dict) and r.get("run")}
    todo = [twin for twin in twins if twin["id"] not in done]
    if todo:
        open_store(home, "probes", "a probe pass")

    went_on = f", {len(results)} results kept" if results else ""
    print(f"probes {kind}, policy {name}: {plural(len(probes), 'probe')}, {plural(len(todo), 'run')}, "
          f"{f'--slot {slot}' if slot else 'no slot'}{went_on}, store {home}", flush=True)
    log = kept_path.with_name(f"probes-{kind}.serve.log")
    record = {**record, "policy": name, "kind": kind, "slot": slot, "probes": probes}
    write_round(kept_path, record)
    results = run_each(home, kept_path, record, todo, slot, log, "probes")
    print(probe_score(probes, final_results, results, name, kind), end="")


def ran_ids(results):
    """Return the ids of the results with a run."""
    return {r.get("id") for r in results if isinstance(r, dict) and r.get("run")}


def read_look(name, notices):
    """Return the closed rounds, the final passes and the probe passes of the policy name, and what is missing.

    It reads only the files of the stores (design A6). The rounds are the records of the rounds 1
    to ROUNDS, the finals the results of each kind, and the probes the record of each kind. What
    is missing is a list of errors, one for each part: a round that never ran or is not closed, a
    final pass with no file or with no result with a run for a notice of the final batch, and a
    probe pass with no file or with no result with a run for the twin of a probe.
    """
    final = batch(notices, "final")
    rounds, finals, probes, missing = [], {}, {}, []
    for n in range(1, ROUNDS + 1):
        try:
            record = read_round(round_file(name, n), f"round {n}")
        except ValueError as e:
            missing.append(str(e))
            continue
        if record is None:
            missing.append(f"round {n} of the policy {name} never ran: run round, correct and distill for "
                           f"{name} {n}")
        elif not record.get("closed"):
            missing.append(f"round {n} of the policy {name} is not closed: run distill {name} {n}")
        else:
            rounds.append(record)
    for kind in KINDS:
        label = f"final {name} {kind}"
        try:
            record = read_round(pass_file(name, kind, "final"), f"the pass {label}")
        except ValueError as e:
            missing.append(str(e))
            continue
        if record is None:
            missing.append(f"the pass {label} never ran: run {label}")
            continue
        results = record.get("results") or []
        ran = ran_ids(results)
        if left := len([n for n in final if n["id"] not in ran]):
            missing.append(f"the pass {label} is not complete: {plural(left, 'notice')} of the {len(final)} of the "
                           f"final batch have no result with a run; run {label} again")
        else:
            finals[kind] = results
    for kind in KINDS:
        label = f"probes {name} {kind}"
        try:
            record = read_round(pass_file(name, kind, "probes"), f"the {label}")
        except ValueError as e:
            missing.append(str(e))
            continue
        if record is None:
            missing.append(f"the {label} never ran: run {label}")
            continue
        made = record.get("probes")
        keys = ("notice", "twin", "clause", "bin", "twin_bin")
        if not isinstance(made, list) or not all(isinstance(p, dict) and all(k in p for k in keys) for p in made):
            missing.append(f"the file of the {label} holds no list of probes; run {label} again")
            continue
        ran = ran_ids(record.get("results") or [])
        if left := len([p for p in made if p["twin"] not in ran]):
            missing.append(f"the {label} are not complete: {left} of the {plural(len(made), 'probe')} have no result "
                           f"with a run for their twin; run {label} again")
        else:
            probes[kind] = record
    return rounds, finals, probes, missing


def look_numbers(name, clauses, notices, rounds, finals, probes):
    """Return the numbers of the report of the policy name, as one dict: the form of the JSON file of report.

    rounds, finals and probes come from read_look, all complete. A run with no answer is no
    match. The lessons of a round are the words of its approved draft. A round that kept the
    earlier lessons, or closed with no correction, ended with the lessons of the round before it:
    no words before round 1.
    """
    final = batch(notices, "final")
    curve, kept_rounds, lessons = [], [], 0
    for n, record in enumerate(rounds, 1):
        notices_n = batch(notices, n)
        right, no_answer, _ = tally(record.get("results") or [], notices_n, clauses)
        curve.append({"point": f"round {n}", "right": len(right), "notices": len(notices_n), "no_answer": no_answer})
        drafts = list(record.get("drafts") or [])
        if record["closed"] == APPROVED and drafts:
            lessons = drafts[-1]
        kept_rounds.append({"round": n, "drafts": drafts, "lessons": lessons, "kept": record["closed"] == KEPT,
                            "closed": record["closed"]})

    right_of, totals = {}, {}
    for kind in KINDS:
        right, no_answer, _ = tally(finals[kind], final, clauses)
        right_of[kind] = right
        totals[kind] = {"right": len(right), "notices": len(final), "no_answer": no_answer}
    curve.append({"point": "final recall", **totals["recall"]})

    decides = {n["id"]: deciding(clauses, n["fields"]) for n in final}
    made = {kind: probes[kind]["probes"] for kind in KINDS}
    good = {kind: probes_right(made[kind], finals[kind], probes[kind].get("results") or []) for kind in KINDS}
    by_clause = []
    for c, clause in enumerate(clauses, 1):
        ids = {id for id, d in decides.items() if d == c - 1}
        by_clause.append({
            "clause": c, "bin": clause["bin"], "text": clause_text(clause), "notices": len(ids),
            "right": {kind: len(right_of[kind] & ids) for kind in KINDS},
            "probes": {kind: {"right": len([p for p in good[kind] if p["clause"] == c]),
                              "probes": len([p for p in made[kind] if p["clause"] == c])} for kind in KINDS},
        })
    return {"policy": name, "curve": curve, "final": totals,
            "wins": len(right_of["recall"] - right_of["base"]), "losses": len(right_of["base"] - right_of["recall"]),
            "clauses": by_clause, "rounds": kept_rounds}


def report_text(numbers):
    """Return the printed report of numbers, the dict of look_numbers: one line for each number. It states no verdict."""
    final = numbers["final"]
    lines = [f"report, policy {numbers['policy']}: {len(numbers['clauses'])} clauses, {len(numbers['rounds'])} "
             f"rounds, a final batch of {final['base']['notices']} notices; a run with no answer is no match",
             f"the curve: the right bins of the rounds 1 to {len(numbers['rounds'])} and of the final pass with lessons"]
    for k, point in enumerate(numbers["curve"], 1):
        lines.append(f"curve point {k}: {point['point']}, {point['right']} of {point['notices']} notices right, "
                     f"{plural(point['no_answer'], 'run')} with no answer")
    lines.append("the final batch, with no lessons (base) and with the last lessons (recall)")
    for kind in KINDS:
        lines.append(f"final {kind}: {final[kind]['right']} of {final[kind]['notices']} notices right, "
                     f"{plural(final[kind]['no_answer'], 'run')} with no answer")
    lines.append(f"wins: {plural(numbers['wins'], 'notice')} right only in final recall")
    lines.append(f"losses: {plural(numbers['losses'], 'notice')} right only in final base")
    lines.append("the clauses: the notices of the final batch that each clause decides, and its probes")
    for c in numbers["clauses"]:
        p = c["probes"]
        lines.append(f"clause {c['clause']}: {c['notices']} notices, {c['right']['base']} right in final base, "
                     f"{c['right']['recall']} right in final recall, {p['base']['right']} of {p['base']['probes']} "
                     f"probes right in base, {p['recall']['right']} of {p['recall']['probes']} probes right in "
                     f"recall: {c['text']}")
    lines.append("the rounds: the words of each draft and of the lessons that the round ended with")
    for r in numbers["rounds"]:
        drafts = f"drafts {', '.join(str(d) for d in r['drafts'])}" if r["drafts"] else "no drafts"
        lines.append(f"round {r['round']}: {drafts}; lessons {r['lessons']} words; {r['closed']}")
    return "\n".join(lines) + "\n"


def report(name, json_file=None):
    """The command report <policy> [--json <file>]: print the numbers of a policy, and with json_file also write them there.

    It reads only the policy file, the notices file and the files of the rounds and the passes in
    the stores (design A6): it calls no loom and builds no loom. It refuses, before it prints or
    writes anything, a look that is not complete, with one error for each missing part (read_look).
    The report prints the seven points of the curve, the right bins of both final passes, the
    wins and the losses, a line for each clause and a line for each round (look_numbers). The
    JSON file holds the same numbers, and a relative file is taken from the folder in which the
    script runs. The report states no pass mark and no verdict.
    """
    check_name(name, "report")
    path = DATA / f"{name}.json"
    if not path.is_file():
        sys.exit(f"policy.py report: no policy file {path}")
    try:
        clauses = read_policy(path)
        notices = read_notices(NOTICES)
        rounds, finals, probes, missing = read_look(name, notices)
    except ValueError as e:
        sys.exit(f"policy.py report: {e}")
    if missing:
        sys.exit("\n".join(f"policy.py report: {m}" for m in missing))
    numbers = look_numbers(name, clauses, notices, rounds, finals, probes)
    if json_file:
        try:
            pathlib.Path(json_file).write_text(json.dumps(numbers, indent=2, ensure_ascii=False) + "\n",
                                               encoding="utf-8")
        except OSError as e:
            sys.exit(f"policy.py report: the file {json_file} cannot be written: {e.strerror}")
    print(report_text(numbers), end="")
    if json_file:
        print(f"wrote the numbers in {json_file}")


def search(body):
    """The request to the search API of TED: post body, a dict, and return the answer as a dict.

    It waits PAUSE seconds before each request, and it tries a request again after a network
    error, a 429 or a 5xx answer, up to TRIES times. It sends no key.
    """
    data = json.dumps(body).encode()
    for attempt in range(1, TRIES + 1):
        time.sleep(PAUSE)
        request = urllib.request.Request(SEARCH, data=data, method="POST", headers={
            "User-Agent": AGENT, "Accept": "application/json", "Content-Type": "application/json"})
        try:
            with urllib.request.urlopen(request, timeout=120) as answer:
                return json.load(answer)
        except urllib.error.HTTPError as e:
            if e.code != 429 and e.code < 500 or attempt == TRIES:
                raise ValueError(f"TED answered {e.code} {e.reason}: {e.read()[:300].decode(errors='replace')}") from None
        except (urllib.error.URLError, TimeoutError, ConnectionError) as e:
            if attempt == TRIES:
                raise ValueError(f"TED gave no answer: {e}") from None
        time.sleep(2 ** attempt)
    raise AssertionError("unreachable")


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    commands = parser.add_subparsers(dest="command", required=True, metavar="command")
    commands.add_parser("freeze", help="download the notices from TED and write the notices file once",
                        description=f"Download the calls for tenders in English that TED published from "
                                    f"{WINDOW[0]} to {WINDOW[1]} from its search API, with no key, pick "
                                    f"{SIZE} of them in the order of the SHA-256 of the id, print how many "
                                    f"notices each skip rule skipped, and write eval/policy/notices.json. It "
                                    f"stops before any request when the file exists, and it writes no file "
                                    f"when the pick is not full. It calls no model and no loom.")
    check_parser = commands.add_parser("check", help="show what a policy does with the notices, and the size limit",
                                       description=f"Read the policy file eval/policy/<policy>.json and "
                                                   f"eval/policy/notices.json, and refuse a policy that it cannot "
                                                   f"use or a notices file that holds another number of notices "
                                                   f"than {SIZE}, an id twice, a notice that lacks a key, or a "
                                                   f"notice whose fields are not the ten names. Print the count of "
                                                   f"the notices that each clause decides with its text, the count "
                                                   f"that each bin gets, and the size limit of the lessons from "
                                                   f"eval/policy/{LARGE}.json. Exit with an error when a clause "
                                                   f"decides fewer than {CLAUSE_LEAST}% of the notices or a bin "
                                                   f"gets fewer than {BIN_LEAST}% or more than {BIN_MOST}%. It "
                                                   f"calls no model and no loom.")
    check_parser.add_argument("policy", help="the name of the policy; its file is eval/policy/<policy>.json")
    round_parser = commands.add_parser("round", help="sort one teaching batch with the lessons so far, and print the score",
                                       description=f"Start and serve one run of {MODULE} for each notice of "
                                                   f"batch n, one after the other, in the store "
                                                   f".loom/policy/<policy>/rounds, and keep each result at once "
                                                   f"in passes/round-<n>.json of the store. Batch n is the notices "
                                                   f"{BATCH} * (n - 1) + 1 to {BATCH} * n of the notices file. "
                                                   f"Round 1 runs with no slot; a later round runs with --slot "
                                                   f"{SLOT}={LESSONS} when an earlier "
                                                   f"round closed as approved, and with no slot when none did. "
                                                   f"A second call "
                                                   f"runs only the notices with no run. It refuses a round "
                                                   f"outside 1 to {ROUNDS}, a round whose earlier round is not "
                                                   f"closed, and a store with an unfinished run. It prints how "
                                                   f"many bins are right and how many runs gave no answer. Each "
                                                   f"run is a real model call and costs money.")
    round_parser.add_argument("policy", help="the name of the policy; its file is eval/policy/<policy>.json")
    round_parser.add_argument("n", help=f"the number of the round, from 1 to {ROUNDS}")
    correct_parser = commands.add_parser("correct", help="store the feedback records of a complete round",
                                         description=f"Store the feedback records of each run of round n with "
                                                     f"one loom feedback import, in the store "
                                                     f".loom/policy/<policy>/rounds, with the author kind "
                                                     f"{AUTHOR}: an accept on {BIN_FILE} for a right bin, and for "
                                                     f"a wrong bin a correction of the field {FIELD} to the right "
                                                     f"bin, with the text of the clause that decides the notice as "
                                                     f"its reason. A run with no answer gets no record. It marks "
                                                     f"each stored run in passes/round-<n>.json of the store, and "
                                                     f"a second call stores only the records that are new. It "
                                                     f"refuses the final batch, a round that never ran and a round "
                                                     f"that has no run for each notice of its batch. It calls no "
                                                     f"model.")
    correct_parser.add_argument("policy", help="the name of the policy; its file is eval/policy/<policy>.json")
    correct_parser.add_argument("n", help=f"the number of the round, from 1 to {ROUNDS}")
    distill_parser = commands.add_parser("distill", help="start the distiller run of a round and answer its gate",
                                         description=f"Start one run of {RECALL} {WORKFLOW} in the store "
                                                     f".loom/policy/<policy>/rounds, with --slot "
                                                     f"{SLOT}={LESSONS} and a --prompt "
                                                     f"that names the size limit of the lessons in words, from "
                                                     f"eval/policy/{LARGE}.json, and serve it. Answer each draft "
                                                     f"approve when the words of its lesson texts are at or under "
                                                     f"the limit, and revise with the count and the limit when "
                                                     f"they are over it. Keep the count of each draft and the "
                                                     f"revision of the approved draft in passes/round-<n>.json, "
                                                     f"and close the round after an approve, after a third draft "
                                                     f"over the limit with the earlier lessons, or with no "
                                                     f"distiller run for a round with no correction. A run that "
                                                     f"ends with no draft to answer leaves the round open. It "
                                                     f"refuses a round whose records are not stored. The "
                                                     f"distiller run is a real model call and costs money.")
    distill_parser.add_argument("policy", help="the name of the policy; its file is eval/policy/<policy>.json")
    distill_parser.add_argument("n", help=f"the number of the round, from 1 to {ROUNDS}")
    final_parser = commands.add_parser("final", help="sort the final batch with no lessons or with the last lessons",
                                       description=f"Start and serve one run of {MODULE} for each notice of the "
                                                   f"final batch, the notices {ROUNDS * BATCH + 1} to {SIZE} of the "
                                                   f"notices file, one after the other, and keep each result at "
                                                   f"once in passes/final-<kind>.json of the store. The kind base "
                                                   f"runs with no slot in the store .loom/policy/<policy>/base. "
                                                   f"The kind recall runs in the store "
                                                   f".loom/policy/<policy>/rounds, with --slot "
                                                   f"{SLOT}={LESSONS} when a round "
                                                   f"closed as approved and with no slot when none did, and "
                                                   f"refuses while round "
                                                   f"{ROUNDS} is not closed. A second call runs only the notices "
                                                   f"with no run. It refuses a store with an unfinished run. It "
                                                   f"prints how many bins are right and how many runs gave no "
                                                   f"answer. Each run is a real model call and costs money.")
    final_parser.add_argument("policy", help="the name of the policy; its file is eval/policy/<policy>.json")
    final_parser.add_argument("kind", help="base for no lessons, recall for the last lessons")
    probes_parser = commands.add_parser("probes", help="sort the twins of the probes with no lessons or with the last lessons",
                                        description=f"Build up to {PROBES} probes for each condition of each "
                                                    f"clause but the default one: a notice of the final batch that "
                                                    f"the clause decides, and its twin, a copy with a new id in "
                                                    f"which only the field of the condition has a value that breaks "
                                                    f"it and whose right bin is another. Start and serve one run of "
                                                    f"{MODULE} for each twin, in the store and with the slot of the "
                                                    f"pass final <policy> <kind>, and keep the probes and each "
                                                    f"result at once in passes/probes-<kind>.json of the store. A "
                                                    f"second call runs only the twins with no run. It refuses while "
                                                    f"the pass final <policy> <kind> has no run for a notice of the "
                                                    f"final batch, and a store with an unfinished run. It prints how "
                                                    f"many probes have both bins right: the notice in the final pass "
                                                    f"and its twin. Each run is a real model call and costs money.")
    probes_parser.add_argument("policy", help="the name of the policy; its file is eval/policy/<policy>.json")
    probes_parser.add_argument("kind", help="base for no lessons, recall for the last lessons")
    report_parser = commands.add_parser("report", help="print the numbers of a policy",
                                        description=f"Read the files of the {ROUNDS} rounds, of both final passes "
                                                    f"and of both probe passes of the policy in its stores, and "
                                                    f"print the right bins of each round and of the final pass with "
                                                    f"lessons as the {ROUNDS + 1} points of the curve, the right bins "
                                                    f"of both final passes, the wins and the losses, a line for each "
                                                    f"clause and a line for each round. A run with no answer is no "
                                                    f"match. It refuses a round that is not closed and a pass that "
                                                    f"has no result with a run for each notice or twin, and names "
                                                    f"each missing part. It states no pass mark and no verdict. It "
                                                    f"calls no model and no loom.")
    report_parser.add_argument("policy", help="the name of the policy; its file is eval/policy/<policy>.json")
    report_parser.add_argument("--json", dest="json_file", metavar="file",
                               help="also write every number of the report to file")
    args = parser.parse_args()
    if args.command == "freeze":
        freeze()
    elif args.command == "check":
        check(args.policy)
    elif args.command == "round":
        run_round(args.policy, args.n)
    elif args.command == "correct":
        store_records(args.policy, args.n)
    elif args.command == "distill":
        distill(args.policy, args.n)
    elif args.command == "final":
        run_final(args.policy, args.kind)
    elif args.command == "probes":
        run_probes(args.policy, args.kind)
    elif args.command == "report":
        report(args.policy, args.json_file)


if __name__ == "__main__":
    main()
