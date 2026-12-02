"""Read the written reasons of a sample of Red Hat CVE records: how many have one, how long, and how often the same text repeats."""

import collections
import glob
import json
import re
import sys

detail_dir = sys.argv[1]

records = []
for path in sorted(glob.glob(detail_dir + "/CVE-*.json")):
    try:
        value = json.load(open(path, encoding="utf-8"))
    except ValueError:
        continue
    if isinstance(value, dict) and value.get("name"):
        records.append(value)
print(f"records read: {len(records)}")
print("keys:", sorted(collections.Counter(k for r in records for k in r).keys()))

with_statement = [r for r in records if isinstance(r.get("statement"), str) and r["statement"].strip()]
print(f"with a statement: {len(with_statement)} of {len(records)}")
lengths = sorted(len(r["statement"].split()) for r in with_statement)
if lengths:
    print(f"words in a statement: least {lengths[0]}, middle {lengths[len(lengths) // 2]}, most {lengths[-1]}")

# A statement is "about the rating" when it names the severity or says why it is rated so.
rating_re = re.compile(r"\b(rated|rates|severity|impact|important|moderate|low|critical)\b", re.I)
about = [r for r in with_statement if rating_re.search(r["statement"])]
print(f"statements that speak of the rating: {len(about)}")

# Repeats: the same first 12 words in more than one statement.
starts = collections.Counter(" ".join(r["statement"].split()[:12]).lower() for r in with_statement)
repeated = sum(c for c in starts.values() if c > 1)
print(f"statements that share their first 12 words with another one: {repeated}")
for text, count in starts.most_common(4):
    if count > 1:
        print(f"  {count}x  {text[:110]}")

by_severity = collections.defaultdict(lambda: [0, 0])
for r in records:
    sev = str(r.get("threat_severity")).lower()
    by_severity[sev][0] += 1
    if r in with_statement:
        by_severity[sev][1] += 1
print("with a statement, by severity:", {k: f"{v[1]} of {v[0]}" for k, v in by_severity.items()})

states = collections.Counter()
for r in records:
    for s in r.get("package_state") or []:
        if isinstance(s, dict):
            states[str(s.get("fix_state"))] += 1
print("fix states of the products:", dict(states.most_common(8)))
print("with a mitigation text:", sum(1 for r in records if r.get("mitigation")))

print("\nexamples:")
shown = 0
for r in with_statement[:: max(1, len(with_statement) // 7)]:
    shown += 1
    if shown > 7:
        break
    title = str((r.get("bugzilla") or {}).get("description") or "")[:90]
    print(f"- {r['name']} [{r.get('threat_severity')}] {title}\n    {' '.join(r['statement'].split())[:330]}")
