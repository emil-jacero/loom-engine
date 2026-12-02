"""Show the shape of the Debian tracker data: its fields and the values of the closed ones."""

import collections
import json
import sys

tracker = json.load(open(sys.argv[1], encoding="utf-8"))

packages = len(tracker)
pairs = sum(len(cves) for cves in tracker.values())
print(f"packages: {packages}, package and CVE pairs: {pairs}")

entry_keys = collections.Counter()
release_keys = collections.Counter()
values = {key: collections.Counter() for key in ("status", "urgency", "nodsa_reason")}
releases = collections.Counter()
nodsa_texts = collections.Counter()
shown = 0
for package, cves in tracker.items():
    for cve, entry in cves.items():
        entry_keys.update(entry.keys())
        for release, state in (entry.get("releases") or {}).items():
            releases[release] += 1
            release_keys.update(state.keys())
            for key in values:
                if key in state:
                    values[key][str(state[key])] += 1
            if state.get("nodsa"):
                nodsa_texts[state["nodsa"]] += 1
        if shown < 2 and any(s.get("nodsa") for s in (entry.get("releases") or {}).values()):
            shown += 1
            print("example:", package, cve, json.dumps(entry)[:900])

print("entry keys:", dict(entry_keys))
print("release keys:", dict(release_keys))
print("releases:", dict(releases))
for key, counter in values.items():
    print(key, dict(counter.most_common(12)))
print("different nodsa texts:", len(nodsa_texts))
for text, count in nodsa_texts.most_common(25):
    print(f"  {count:6d}  {text[:110]}")
