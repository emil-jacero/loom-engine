"""Count the packages that got both kinds of verdict for one release: an advisory for some CVEs, a minor mark for others."""

import collections
import gzip
import json
import re
import sys

list_path, nvd_path, cut, release = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]

with gzip.open(nvd_path, "rt", encoding="utf-8") as f:
    feed = json.load(f)
published = {}
for item in feed.get("vulnerabilities", []):
    cve = item.get("cve") or {}
    if isinstance(cve.get("id"), str) and isinstance(cve.get("published"), str):
        published[cve["id"]] = cve["published"][:10]

minor_re = re.compile(r"^\t\[" + re.escape(release) + r"\] - (\S+) <(no-dsa|postponed|ignored)>")
fixed_re = re.compile(r"^\t(?:\[" + re.escape(release) + r"\] )?- (\S+) (?!<)\S+")

# counts[side][package] = [CVEs with an advisory, CVEs with a minor mark]
counts = {"before": collections.defaultdict(lambda: [0, 0]), "after": collections.defaultdict(lambda: [0, 0])}

current = None
side = None
state = {}


def close():
    if current is None or side is None:
        return
    if state["dsa"]:
        for package in state["fixed"] - state["minor"]:
            counts[side][package][0] += 1
    for package in state["minor"]:
        counts[side][package][1] += 1


with open(list_path, encoding="utf-8", errors="replace") as f:
    for raw in f:
        line = raw.rstrip("\n")
        if line and not line[0].isspace():
            close()
            current = line.split(" ", 1)[0]
            date = published.get(current)
            side = None
            if current.startswith("CVE-2026-") and date is not None:
                side = "after" if date >= cut else "before"
            state = {"dsa": False, "minor": set(), "fixed": set()}
            continue
        if side is None:
            continue
        stripped = line.strip()
        if stripped.startswith("{") and "DSA-" in stripped:
            state["dsa"] = True
        m = minor_re.match(line)
        if m:
            state["minor"].add(m.group(1))
            continue
        p = fixed_re.match(line)
        if p:
            state["fixed"].add(p.group(1))
close()

for name in ("before", "after"):
    table = counts[name]
    mixed = {p: v for p, v in table.items() if v[0] > 0 and v[1] > 0}
    only_advisory = sum(1 for v in table.values() if v[0] > 0 and v[1] == 0)
    only_minor = sum(1 for v in table.values() if v[0] == 0 and v[1] > 0)
    adv = sum(v[0] for v in mixed.values())
    minor = sum(v[1] for v in mixed.values())
    print(f"2026 CVEs published {name} {cut}, release {release}:")
    print(f"  packages with only advisories: {only_advisory}; with only minor marks: {only_minor}; with both: {len(mixed)}")
    print(f"  in the packages with both: {adv} package and CVE pairs with an advisory, {minor} with a minor mark")
    top = sorted(mixed.items(), key=lambda kv: -(min(kv[1])))[:12]
    print("  most balanced:", [(p, v[0], v[1]) for p, v in top])

both_periods = set(p for p, v in counts["before"].items() if v[0] and v[1]) & set(p for p, v in counts["after"].items() if v[0] and v[1])
print("packages with both kinds in both periods:", len(both_periods), sorted(both_periods)[:20])
