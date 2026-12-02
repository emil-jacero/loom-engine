"""Test whether a minor mark is a matter of timing: per package, does the publish date alone separate the minor marks from the advisories?"""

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

# dates[package] = {"advisory": [publish dates], "minor": [publish dates]}
dates = collections.defaultdict(lambda: {"advisory": [], "minor": []})
current = None
date = None
state = {}


def close():
    if current is None or date is None:
        return
    for package in state["minor"]:
        dates[package]["minor"].append(date)
    if state["dsa"]:
        for package in state["fixed"] - state["minor"]:
            dates[package]["advisory"].append(date)


with open(list_path, encoding="utf-8", errors="replace") as f:
    for raw in f:
        line = raw.rstrip("\n")
        if line and not line[0].isspace():
            close()
            current = line.split(" ", 1)[0]
            date = published.get(current) if current.startswith("CVE-2026-") else None
            state = {"dsa": False, "minor": set(), "fixed": set()}
            continue
        if date is None:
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

mixed = {p: d for p, d in dates.items() if d["advisory"] and d["minor"]}
print(f"packages of 2026 with both kinds of verdict for {release}: {len(mixed)}")

after_last = 0      # minor marks on CVEs published after the last advisory CVE of the package
stayed = 0          # minor marks on CVEs published before the last advisory CVE: the mark outlived an advisory
stayed_after_cut = 0
stayed_packages = collections.Counter()
advisory_in_stayed_packages = 0
for package, d in mixed.items():
    last_advisory = max(d["advisory"])
    for day in d["minor"]:
        if day > last_advisory:
            after_last += 1
        else:
            stayed += 1
            stayed_packages[package] += 1
            if day >= cut:
                stayed_after_cut += 1
for package in stayed_packages:
    advisory_in_stayed_packages += len(dates[package]["advisory"])

total_minor = after_last + stayed
print(f"minor marks in those packages: {total_minor}")
print(f"  on CVEs newer than the last advisory of the package (not yet due for one): {after_last}")
print(f"  on CVEs older than the last advisory of the package (the mark outlived an advisory): {stayed}")
print(f"    of them published from {cut} on: {stayed_after_cut}")
print(f"  packages with such a lasting minor mark: {len(stayed_packages)}; advisories in the same packages: {advisory_in_stayed_packages}")
print("  most lasting minor marks:", stayed_packages.most_common(15))

only_minor = {p: d for p, d in dates.items() if d["minor"] and not d["advisory"]}
print(f"packages with minor marks and no advisory in 2026: {len(only_minor)}, with {sum(len(d['minor']) for d in only_minor.values())} minor marks")
