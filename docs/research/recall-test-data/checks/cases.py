"""Collect the cases of some packages for one release, print how they spread over time, and write a blind sample with its key."""

import collections
import gzip
import json
import random
import re
import sys

list_path, tracker_path, nvd_path, cut, release, package_arg, out_dir = sys.argv[1:8]
packages = package_arg.split(",")

with gzip.open(nvd_path, "rt", encoding="utf-8") as f:
    feed = json.load(f)
published = {}
for item in feed.get("vulnerabilities", []):
    cve = item.get("cve") or {}
    if isinstance(cve.get("id"), str) and isinstance(cve.get("published"), str):
        published[cve["id"]] = cve["published"][:10]

tracker = json.load(open(tracker_path, encoding="utf-8"))

minor_re = re.compile(r"^\t\[" + re.escape(release) + r"\] - (\S+) <(no-dsa|postponed|ignored)>(?: \((.*)\))?")
fixed_re = re.compile(r"^\t(?:\[" + re.escape(release) + r"\] )?- (\S+) (?!<)(\S+)")
dsa_re = re.compile(r"DSA-\d+-\d+")

cases = []
current = None
keep = False
state = {}


def close():
    if current is None or not keep:
        return
    for package in packages:
        if package in state["minor"]:
            verdict, reason = "minor", state["minor"][package]
        elif state["dsa"] and package in state["fixed"]:
            verdict, reason = "advisory", ""
        else:
            continue
        description = ((tracker.get(package) or {}).get(current) or {}).get("description", "")
        cases.append({
            "cve": current, "package": package, "published": published[current], "verdict": verdict,
            "reason": reason, "dsa": sorted(state["dsa"]), "notes": state["notes"], "description": description,
        })


with open(list_path, encoding="utf-8", errors="replace") as f:
    for raw in f:
        line = raw.rstrip("\n")
        if line and not line[0].isspace():
            close()
            current = line.split(" ", 1)[0]
            date = published.get(current)
            keep = current.startswith("CVE-2026-") and date is not None and date >= cut
            state = {"dsa": set(), "minor": {}, "fixed": set(), "notes": []}
            continue
        if not keep:
            continue
        stripped = line.strip()
        if stripped.startswith("{"):
            state["dsa"].update(dsa_re.findall(stripped))
        if stripped.startswith("NOTE:"):
            text = stripped[5:].strip()
            if text and "://" not in text.split(" ")[0] and not re.match(r"^(Fixed by|Introduced by|Fixed in|Introduced with|Fixed with): ", text):
                state["notes"].append(text[:200])
            continue
        m = minor_re.match(line)
        if m:
            state["minor"][m.group(1)] = f"{m.group(2)}: {m.group(3) or ''}"
            continue
        p = fixed_re.match(line)
        if p:
            state["fixed"].add(p.group(1))
close()

for package in packages:
    mine = [c for c in cases if c["package"] == package]
    print(f"\n== {package}: {sum(c['verdict'] == 'advisory' for c in mine)} advisory, {sum(c['verdict'] == 'minor' for c in mine)} minor")
    months = collections.defaultdict(collections.Counter)
    for c in mine:
        months[c["published"][:7]][c["verdict"]] += 1
    for month in sorted(months):
        print(f"  {month}: advisory {months[month]['advisory']}, minor {months[month]['minor']}")
    by_dsa = collections.defaultdict(list)
    for c in mine:
        if c["verdict"] == "advisory":
            for dsa in c["dsa"]:
                by_dsa[dsa].append(c["published"])
    for dsa in sorted(by_dsa):
        dates = sorted(by_dsa[dsa])
        print(f"  {dsa}: {len(dates)} CVEs, published {dates[0]} to {dates[-1]}")
    minor_dates = sorted(c["published"] for c in mine if c["verdict"] == "minor")
    if minor_dates:
        print(f"  minor marks: published {minor_dates[0]} to {minor_dates[-1]}")
    print("  minor reasons:", dict(collections.Counter(c["reason"] for c in mine if c["verdict"] == "minor").most_common(6)))
    print("  cases with a text note:", sum(1 for c in mine if c["notes"]))
    print("  cases with no description:", sum(1 for c in mine if not c["description"]))

sample = []
for package in packages:
    for verdict in ("advisory", "minor"):
        group = sorted((c for c in cases if c["package"] == package and c["verdict"] == verdict and c["description"]), key=lambda c: c["cve"])
        if not group:
            continue
        step = max(1, len(group) // 5)
        sample.extend(group[i] for i in range(0, len(group), step)[:5])
random.Random(7).shuffle(sample)

with open(f"{out_dir}/blind.txt", "w", encoding="utf-8") as f:
    for n, c in enumerate(sample, 1):
        f.write(f"[{n}] package: {c['package']}\n{c['description']}\n\n")
with open(f"{out_dir}/key.json", "w", encoding="utf-8") as f:
    json.dump([{k: c[k] for k in ("cve", "package", "published", "verdict", "reason", "dsa", "notes")} for c in sample], f, indent=1)
print(f"\nwrote {len(sample)} blind cases")
