"""Count the written reasons in the source list of the Debian tracker, for CVEs published from a cut date on."""

import collections
import gzip
import json
import re
import sys

list_path, nvd_path, cut = sys.argv[1], sys.argv[2], sys.argv[3]

with gzip.open(nvd_path, "rt", encoding="utf-8") as f:
    feed = json.load(f)
published = {}
for item in feed.get("vulnerabilities", []):
    cve = item.get("cve") or {}
    if isinstance(cve.get("id"), str) and isinstance(cve.get("published"), str):
        published[cve["id"]] = cve["published"][:10]

# A package line: an optional [release], then "- package <mark or version>", then an optional (reason).
line_re = re.compile(r"^\t(?:\[(?P<release>[a-z]+)\] )?- (?P<package>\S+) (?P<state><[a-z-]+>|\S+)(?: \((?P<reason>.*)\))?\s*$")

marks = collections.Counter()
with_reason = collections.Counter()
reasons = collections.defaultdict(collections.Counter)
entries = 0
entries_with_text_note = 0
unimportant_entries = 0
unimportant_with_text_note = 0
samples = []

current = None
keep = False
has_text_note = False
has_unimportant = False
block = []


def close():
    global entries, entries_with_text_note, unimportant_entries, unimportant_with_text_note
    if current is None or not keep:
        return
    entries += 1
    if has_text_note:
        entries_with_text_note += 1
    if has_unimportant:
        unimportant_entries += 1
        if has_text_note:
            unimportant_with_text_note += 1
            if len(samples) < 4:
                samples.append(list(block))


with open(list_path, encoding="utf-8", errors="replace") as f:
    for raw in f:
        line = raw.rstrip("\n")
        if line and not line[0].isspace():
            close()
            current = line.split(" ", 1)[0]
            date = published.get(current)
            keep = current.startswith("CVE-2026-") and date is not None and date >= cut
            has_text_note = False
            has_unimportant = False
            block = [line[:160]]
            continue
        if not keep:
            continue
        block.append(line[:200])
        stripped = line.strip()
        if stripped.startswith("NOTE:"):
            text = stripped[5:].strip()
            if text and not re.match(r"^(Fixed by: |Introduced by: |Fixed in: )?https?://\S+$", text) and "://" not in text.split(" ")[0]:
                has_text_note = True
            continue
        m = line_re.match(line)
        if not m:
            continue
        state = m.group("state")
        if not state.startswith("<"):
            state = "version"
        marks[state] += 1
        if state == "<unimportant>":
            has_unimportant = True
        reason = m.group("reason")
        if reason and not reason.startswith("bug #"):
            with_reason[state] += 1
            reasons[state][reason] += 1
close()

print(f"CVE entries published from {cut} on: {entries}; with a NOTE that is text and no link: {entries_with_text_note}")
print(f"of them with an <unimportant> mark: {unimportant_entries}; with a text NOTE: {unimportant_with_text_note}")
print("package lines by mark:", dict(marks.most_common()))
print("package lines with a written reason:", dict(with_reason.most_common()))
for state in ("<not-affected>", "<no-dsa>", "<ignored>", "<postponed>", "<unimportant>"):
    counter = reasons.get(state)
    if not counter:
        continue
    print(f"\n{state}: {len(counter)} different reasons, {sum(counter.values())} lines")
    for text, count in counter.most_common(14):
        print(f"  {count:5d}  {text[:120]}")
print("\nsample entries with <unimportant> and a text NOTE:")
for block in samples:
    print("\n".join(block[:12]))
    print("  ...")
