#!/usr/bin/env python3
"""Pick the notices of the policy test from TED, and check the notices file.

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
    python3 eval/policy.py check <policy>   # check the notices file and find eval/policy/<policy>.json

The command freeze asks the search API of TED, with no key, for every notice
of the window, one page at a time. It writes the notices file only when the
pick holds 1,400 notices, and it prints how many notices each skip rule
skipped. It stops before any request when the notices file exists: once
written, it is never written again. It calls no model and no loom.

The command check finds the policy file eval/policy/<policy>.json and reads
the notices file. It refuses a notices file that holds another number of
notices than 1,400, an id twice, a notice that lacks a key, or a notice whose
fields are not the ten names. It calls no model and no loom.
"""

import argparse
import datetime
import hashlib
import json
import math
import pathlib
import re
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

# The folder of the script, and the data folder of the policy test with its notices file.
EVAL = pathlib.Path(__file__).resolve().parent
DATA = EVAL / "policy"
NOTICES = DATA / "notices.json"

# The size of the notices file.
SIZE = 1400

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
# They are near the euro reference rates of the ECB in 2026; eval/policy/README.md names them.
RATES = {"EUR": 1, "NOK": 0.0855, "SEK": 0.0909, "DKK": 0.1340}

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
        try:
            datetime.date.fromisoformat(notice["published"])
        except (TypeError, ValueError):
            raise ValueError(f"{path}: the published of the notice {id} is not a date YYYY-MM-DD") from None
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
    raise NotImplementedError("size_limit: slice S6, task 6.2")


def check_name(name):
    """Exit when name is not a name of letters, digits, dots, dashes and underscores."""
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*", name):
        sys.exit(f"policy.py check: the policy {name!r} is not a name of letters, digits, dots, dashes and underscores")


def check(name):
    """Find the policy file of name and read the notices file. Exit with an error on either."""
    check_name(name)
    policy = DATA / f"{name}.json"
    if not policy.is_file():
        sys.exit(f"policy.py check: no policy file {policy}")
    try:
        notices = read_notices(NOTICES)
    except ValueError as e:
        sys.exit(f"policy.py check: {e}")
    print(f"{NOTICES}: {len(notices)} notices")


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
    check_parser = commands.add_parser("check", help="check the notices file and find the policy file",
                                       description=f"Find the policy file eval/policy/<policy>.json and read "
                                                   f"eval/policy/notices.json. Refuse a notices file that holds "
                                                   f"another number of notices than {SIZE}, an id twice, a notice "
                                                   f"that lacks a key, or a notice whose fields are not the ten "
                                                   f"names. It calls no model and no loom.")
    check_parser.add_argument("policy", help="the name of the policy; its file is eval/policy/<policy>.json")
    args = parser.parse_args()
    if args.command == "freeze":
        freeze()
    elif args.command == "check":
        check(args.policy)


if __name__ == "__main__":
    main()
