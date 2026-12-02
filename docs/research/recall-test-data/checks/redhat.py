"""Test the Red Hat list of CVEs: is its severity a judgement on the bug, or does it follow the package, the date or the score?"""

import collections
import glob
import gzip
import json
import sys

redhat_dir, nvd_path, cut, sample_path = sys.argv[1:5]

rows = {}
for path in sorted(glob.glob(redhat_dir + "/list-*.json")):
    try:
        for row in json.load(open(path, encoding="utf-8")):
            if isinstance(row, dict) and isinstance(row.get("CVE"), str):
                rows[row["CVE"]] = row
    except ValueError:
        pass
rows = [r for r in rows.values() if isinstance(r.get("public_date"), str) and r["public_date"][:10] >= cut]
print(f"Red Hat CVEs public from {cut} on: {len(rows)}")
print("per month:", dict(sorted(collections.Counter(r["public_date"][:7] for r in rows).items())))

severity = collections.Counter(str(r.get("severity")) for r in rows)
print("severity:", dict(severity.most_common()))
rated = [r for r in rows if r.get("severity") in ("low", "moderate", "important", "critical")]


def band(score):
    try:
        s = float(score)
    except (TypeError, ValueError):
        return None
    return "critical" if s >= 9 else "important" if s >= 7 else "moderate" if s >= 4 else "low"


# 1. Does the severity only repeat the band of Red Hat's own score?
scored = [(r["severity"], band(r.get("cvss3_score"))) for r in rated if band(r.get("cvss3_score"))]
same = sum(1 for a, b in scored if a == b)
print(f"severity equals the band of Red Hat's own score: {same} of {len(scored)} ({100 * same // max(1, len(scored))}%)")

# 2. How often does Red Hat differ from the public NVD rating of the same CVE?
with gzip.open(nvd_path, "rt", encoding="utf-8") as f:
    feed = json.load(f)
nvd = {}
for item in feed.get("vulnerabilities", []):
    cve = item.get("cve") or {}
    metrics = cve.get("metrics") or {}
    best = None
    for key in ("cvssMetricV31", "cvssMetricV30", "cvssMetricV40"):
        for m in metrics.get(key) or []:
            sev = ((m.get("cvssData") or {}).get("baseSeverity") or "").lower()
            if sev and (best is None or m.get("type") == "Primary"):
                best = sev
        if best:
            break
    if best:
        nvd[cve.get("id")] = {"high": "important", "medium": "moderate"}.get(best, best)
pairs = [(r["severity"], nvd[r["CVE"]]) for r in rated if nvd.get(r["CVE"]) in ("low", "moderate", "important", "critical")]
order = ["low", "moderate", "important", "critical"]
equal = sum(1 for a, b in pairs if a == b)
lower = sum(1 for a, b in pairs if order.index(a) < order.index(b))
higher = len(pairs) - equal - lower
print(f"against the public NVD rating: {len(pairs)} CVEs with both; same {equal}, Red Hat lower {lower}, Red Hat higher {higher}")

# 3. Does the package decide? The component is the text before the first colon of the description.
by_component = collections.defaultdict(collections.Counter)
for r in rated:
    component = str(r.get("bugzilla_description") or "").split(":", 1)[0].strip().lower()
    by_component[component][r["severity"]] += 1
big = {c: v for c, v in by_component.items() if sum(v.values()) >= 5}
in_big = sum(sum(v.values()) for v in big.values())
table_right = sum(max(v.values()) for v in big.values())
overall = collections.Counter(r["severity"] for r in rated)
print(f"components: {len(by_component)}; with 5 or more CVEs: {len(big)}, holding {in_big} CVEs")
print(f"  a table of the most common severity per component is right for {table_right} of {in_big} ({100 * table_right // max(1, in_big)}%)")
print(f"  the most common severity overall is right for {100 * max(overall.values()) // len(rated)}%")
one_value = sum(1 for v in big.values() if len(v) == 1)
print(f"  components with one severity only: {one_value} of {len(big)}")
print("  largest components:", [(c, dict(v)) for c, v in sorted(big.items(), key=lambda kv: -sum(kv[1].values()))[:6]])

# 4. Does the date decide?
by_month = collections.defaultdict(collections.Counter)
for r in rated:
    by_month[r["public_date"][:7]][r["severity"]] += 1
for month in sorted(by_month):
    total = sum(by_month[month].values())
    print(f"  {month}: " + ", ".join(f"{k} {100 * by_month[month][k] // total}%" for k in order))

# A sample for the reasons: every 40th rated CVE outside the kernel, oldest first, so that the newest weeks are left out.
rest = sorted((r for r in rated if not str(r.get("bugzilla_description") or "").lower().startswith("kernel")), key=lambda r: r["public_date"])
rest = [r for r in rest if r["public_date"][:10] < "2026-11-01"]
step = max(1, len(rest) // 120)
sample = [r["CVE"] for r in rest[::step]][:120]
open(sample_path, "w", encoding="utf-8").write("\n".join(sample) + "\n")
print(f"kernel CVEs: {len(rated) - len([r for r in rated if not str(r.get('bugzilla_description') or '').lower().startswith('kernel')])}; sample written: {len(sample)}")
