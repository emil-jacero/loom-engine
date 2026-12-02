"""Count the verdicts of the Debian tracker for one release, before and after a publish date of the CVE."""

import collections
import gzip
import json
import sys

tracker_path, nvd_path, cut = sys.argv[1], sys.argv[2], sys.argv[3]

with gzip.open(nvd_path, "rt", encoding="utf-8") as f:
    feed = json.load(f)
published = {}
for item in feed.get("vulnerabilities", []):
    cve = item.get("cve") or {}
    if isinstance(cve.get("id"), str) and isinstance(cve.get("published"), str):
        published[cve["id"]] = cve["published"][:10]
print(f"CVEs of the 2026 feed with a publish date: {len(published)}")
by_month = collections.Counter(date[:7] for date in published.values())
print("published per month:", dict(sorted(by_month.items())))

tracker = json.load(open(tracker_path, encoding="utf-8"))


def verdict(state: dict) -> str:
    if state.get("status") == "undetermined":
        return "undetermined"
    if state.get("fixed_version") == "0":
        return "not-affected"
    if state.get("urgency") == "unimportant":
        return "unimportant"
    if state.get("urgency") == "end-of-life":
        return "end-of-life"
    if "nodsa" in state:
        return "no-dsa:" + (state.get("nodsa_reason") or "plain")
    if state.get("status") == "open":
        return "open, no mark"
    return "fixed"


for release in ("trixie", "bookworm"):
    counts = {"before": collections.Counter(), "after": collections.Counter()}
    cves = {"before": set(), "after": set()}
    no_date = 0
    for package, entries in tracker.items():
        for cve, entry in entries.items():
            if not cve.startswith("CVE-2026-"):
                continue
            state = (entry.get("releases") or {}).get(release)
            if state is None:
                continue
            date = published.get(cve)
            if date is None:
                no_date += 1
                continue
            side = "after" if date >= cut else "before"
            counts[side][verdict(state)] += 1
            cves[side].add(cve)
    print(f"\nrelease {release}: CVE-2026 pairs with no publish date in the feed: {no_date}")
    for side in ("before", "after"):
        total = sum(counts[side].values())
        print(f"  published {side} {cut}: {total} pairs, {len(cves[side])} CVEs")
        for name, count in counts[side].most_common():
            print(f"    {count:6d}  {name}")
