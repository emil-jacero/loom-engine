"""Count, for CVEs published from a cut date on, how many got a Debian advisory and how many a minor mark for one release."""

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
package_re = re.compile(r"^\t(?:\[[a-z]+\] )?- (\S+) ")

classes = collections.Counter()
by_month = collections.defaultdict(collections.Counter)
minor_packages = collections.Counter()
advisory_packages = collections.Counter()

current = None
keep = False
state = {}


def close():
    if current is None or not keep:
        return
    month = published[current][:7]
    if state["not_for_us"] and not state["packages"]:
        kind = "not in Debian"
    elif not state["packages"]:
        kind = "no package line yet"
    elif state["dsa"]:
        kind = "advisory (DSA)"
        advisory_packages.update(state["packages"])
    elif state["minor"]:
        kind = "minor mark for the release, no advisory"
        minor_packages.update(state["minor"])
    else:
        kind = "in Debian, no advisory and no minor mark"
    classes[kind] += 1
    by_month[month][kind] += 1


with open(list_path, encoding="utf-8", errors="replace") as f:
    for raw in f:
        line = raw.rstrip("\n")
        if line and not line[0].isspace():
            close()
            current = line.split(" ", 1)[0]
            date = published.get(current)
            keep = current.startswith("CVE-2026-") and date is not None and date >= cut
            state = {"dsa": False, "minor": set(), "packages": set(), "not_for_us": False}
            continue
        if not keep:
            continue
        stripped = line.strip()
        if stripped.startswith("{") and "DSA-" in stripped:
            state["dsa"] = True
        if stripped.startswith("NOT-FOR-US"):
            state["not_for_us"] = True
        m = minor_re.match(line)
        if m:
            state["minor"].add(m.group(1))
        p = package_re.match(line)
        if p:
            state["packages"].add(p.group(1))
close()

print(f"CVEs published from {cut} on, release {release}:")
for kind, count in classes.most_common():
    print(f"  {count:6d}  {kind}")
print("by month:")
for month in sorted(by_month):
    row = by_month[month]
    print(f"  {month}: advisory {row['advisory (DSA)']}, minor {row['minor mark for the release, no advisory']}")
print("packages with an advisory:", len(advisory_packages), "; with a minor mark:", len(minor_packages),
      "; with both kinds:", len(set(advisory_packages) & set(minor_packages)))
print("most advisories:", advisory_packages.most_common(8))
print("most minor marks:", minor_packages.most_common(8))
