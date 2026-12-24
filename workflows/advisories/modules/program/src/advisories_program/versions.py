"""Says whether a version lies in the range of an advisory, by the rules of its ecosystem.

A range is written as GitHub writes it: clauses such as ">= 2.0.0" and
"< 2.17.1", with commas between them. The answer is yes, no or unknown. It is
unknown when a version cannot be put in order: it is missing, it is a commit
or a branch, or its ecosystem has no order that this file knows. A caller must
not read unknown as no.
"""

from __future__ import annotations

import re
from collections.abc import Callable
from itertools import zip_longest

YES, NO, UNKNOWN = "yes", "no", "unknown"

Key = object  # what a version sorts by; two keys of one ecosystem compare


class Unreadable(ValueError):
    """A version that has no place in the order of its ecosystem."""


# --- the order of each ecosystem ---------------------------------------------


def _numbers(text: str) -> tuple[int, ...]:
    """Return the numbers of a release such as 1.20.0, with no zeros at its end, so that 1.0 is 1.0.0."""
    numbers = [int(n) for n in text.split(".")]
    while numbers and numbers[-1] == 0:
        numbers.pop()
    return tuple(numbers)


_SEMVER = re.compile(r"[v=]?(\d+(?:\.\d+)*)(?:-([0-9A-Za-z.-]+))?(\+[0-9A-Za-z.-]+)?")


def _semver(text: str) -> Key:
    """Semantic versioning 2.0: a version with a part after the hyphen comes before the one without."""
    m = _SEMVER.fullmatch(text)
    if not m:
        raise Unreadable(text)
    before = tuple((0, int(p), "") if p.isdecimal() else (1, 0, p) for p in m[2].split(".")) if m[2] else ()
    return _numbers(m[1]), not before, before


def _nuget(text: str) -> Key:
    return _semver(text.lower())


def _pub(text: str) -> Key:
    # Pub sorts by the part after the plus, which semantic versioning leaves out.
    if "+" in text:
        raise Unreadable(text)
    return _semver(text)


def _actions(text: str) -> Key:
    # v4 and v4.1 are tags that move: which code they stand for is not known.
    if not re.match(r"v?\d+\.\d+\.\d+", text):
        raise Unreadable(text)
    return _semver(text)


_PEP440 = re.compile(
    r"v?(?:(\d+)!)?(\d+(?:\.\d+)*)"
    r"(?:[-_.]?(alpha|a|beta|b|preview|pre|c|rc)[-_.]?(\d*))?"
    r"(?:-(\d+)|[-_.]?(post|rev|r)[-_.]?(\d*))?"
    r"(?:[-_.]?(dev)[-_.]?(\d*))?"
    r"(?:\+[a-z0-9]+(?:[-_.][a-z0-9]+)*)?"
)
_PEP440_PRE = {"alpha": "a", "beta": "b", "c": "rc", "pre": "rc", "preview": "rc"}


def _pep440(text: str) -> Key:
    """The order of Python packages. The part after a plus names a local build and does not count."""
    m = _PEP440.fullmatch(text.lower())
    if not m:
        raise Unreadable(text)
    epoch, release, pre, pre_n, post_short, post, post_n, dev, dev_n = m.groups()
    last = float("inf")
    if pre:
        pre_key = (_PEP440_PRE.get(pre, pre), int(pre_n or 0))
    elif dev and not post and post_short is None:
        pre_key = ("", 0)  # 1.0.dev1 comes before 1.0a1
    else:
        pre_key = ("z", 0)
    post_key = int(post_short) if post_short is not None else int(post_n or 0) if post else -1
    dev_key = int(dev_n or 0) if dev else last
    return int(epoch or 0), _numbers(release), pre_key, post_key, dev_key


# The end of a gem that is built for one platform, as Gemfile.lock writes it.
_GEM_PLATFORM = re.compile(r"-(x86_64|x86|x64|aarch64|arm64|arm|universal|java|ruby)\b.*")


class _Gem:
    """RubyGems: parts of numbers and letters, and letters come before numbers."""

    def __init__(self, text: str):
        text = _GEM_PLATFORM.sub("", text)
        if not re.fullmatch(r"\d+(\.[0-9a-zA-Z]+)*(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?", text):
            raise Unreadable(text)
        parts = [int(p) if p.isdecimal() else p for p in re.findall(r"\d+|[a-zA-Z]+", text.replace("-", ".pre."))]
        # Zeros before the first letters do not count: 1.0.0.rc1 is 1.rc1.
        first = next((i for i, p in enumerate(parts) if isinstance(p, str)), len(parts))
        end = first
        while end and parts[end - 1] == 0:
            end -= 1
        self.parts = parts[:end] + parts[first:]

    def _compare(self, other: _Gem) -> int:
        for a, b in zip_longest(self.parts, other.parts, fillvalue=0):
            if a == b:
                continue
            if isinstance(a, str) != isinstance(b, str):
                return -1 if isinstance(a, str) else 1
            return -1 if a < b else 1
        return 0

    def __lt__(self, other: _Gem) -> bool:
        return self._compare(other) < 0

    def __eq__(self, other: object) -> bool:
        return isinstance(other, _Gem) and self._compare(other) == 0


_MAVEN_WORDS = {"alpha": -5, "beta": -4, "milestone": -3, "rc": -2, "cr": -2, "snapshot": -1, "": 0, "ga": 0, "final": 0, "release": 0, "sp": 1}
_MAVEN_SHORT = {"a": "alpha", "b": "beta", "m": "milestone"}


def _maven(text: str) -> Key:
    """Maven: numbers, then words with an order of their own, such as alpha, rc and Final."""
    m = re.fullmatch(r"(\d+(?:\.\d+)*)(?:[.-]?([0-9A-Za-z][0-9A-Za-z._-]*))?", text)
    if not m:
        raise Unreadable(text)
    parts = re.findall(r"\d+|[a-z]+", (m[2] or "").lower())
    rest = []
    for i, part in enumerate(parts):
        if part.isdecimal():
            rest.append((3, int(part), ""))
            continue
        if part in _MAVEN_SHORT and i + 1 < len(parts) and parts[i + 1].isdecimal():
            part = _MAVEN_SHORT[part]
        rest.append((1, _MAVEN_WORDS[part], "") if part in _MAVEN_WORDS else (2, 0, part))
    nothing = (1, 0, "")
    while rest and rest[-1] == nothing:
        rest.pop()
    # A version with no rest is as one that says release: after rc, before sp.
    return _numbers(m[1]), (*rest, nothing)


_COMPOSER = re.compile(r"v?(\d+(?:\.\d+)*)(?:[-._]?(dev|alpha|a|beta|b|rc|patch|pl|p)[-._]?(\d*))?(?:\+.*)?")
_COMPOSER_WORDS = {"dev": 0, "alpha": 1, "a": 1, "beta": 2, "b": 2, "rc": 3, None: 4, "patch": 5, "pl": 5, "p": 5}


def _composer(text: str) -> Key:
    m = _COMPOSER.fullmatch(text.lower())
    if not m:
        raise Unreadable(text)
    return _numbers(m[1]), _COMPOSER_WORDS[m[2]], int(m[3] or 0)


# The ecosystems, by the names that GitHub gives them. "other" has no order.
ORDERS: dict[str, Callable[[str], Key] | None] = {
    "actions": _actions,
    "composer": _composer,
    "erlang": _semver,
    "go": _semver,
    "maven": _maven,
    "npm": _semver,
    "nuget": _nuget,
    "pip": _pep440,
    "pub": _pub,
    "rubygems": _Gem,
    "rust": _semver,
    "swift": _semver,
    "other": None,
}


def key(ecosystem: str, version: str) -> Key:
    """Return what the version sorts by; raise Unreadable when it has no place in the order."""
    order = ORDERS.get(ecosystem)
    if order is None:
        raise Unreadable(version)
    return order(version.strip())


# --- the range ----------------------------------------------------------------

_CLAUSE = re.compile(r"(<=|>=|<|>|=)\s*(\S+)")
# What a version looks like in every ecosystem. A sentence is none.
_VERSION = re.compile(r"[0-9A-Za-z][0-9A-Za-z.+_~!-]{0,99}")
# The version that Go makes for a commit with no tag: a date and the commit.
_PSEUDO = re.compile(r"v?(\d+)\..*[-.]\d{14}-[0-9a-f]{12}")


def shown(vulnerable: str) -> str:
    """Return the clauses of a range that have the form of one: a stranger wrote it, and a model and a person read it."""
    clauses = [m for m in map(_CLAUSE.fullmatch, map(str.strip, vulnerable.split(","))) if m and _VERSION.fullmatch(m[2])]
    return ", ".join(f"{m[1]} {m[2]}" for m in clauses)


def shown_version(version: str) -> str:
    """Return a version of an advisory when it has the form of one, and else an empty text."""
    return version if _VERSION.fullmatch(version) else ""


def _bound(ecosystem: str, ours: str, sign: str, bound: str) -> Key:
    """Return what a bound of a range sorts by; raise Unreadable when it cannot be compared with our version."""
    if ecosystem == "actions" and sign in ("<", ">="):
        return _semver(bound)  # before 41 and from 41 on are clear, and such a bound is no tag
    if ecosystem == "go" and (m := _PSEUDO.fullmatch(bound)):
        # A program such as Grafana is released as 10.4.1, and Go counts its commits as 1.9.2-0.<date>.
        major = re.match(r"v?(\d+)", ours)
        if major and int(major[1]) >= 2 and major[1] != m[1] and not ours.endswith("+incompatible"):
            raise Unreadable(bound)
    return key(ecosystem, bound)


def affected(ecosystem: str, version: str | None, vulnerable: str | None) -> str:
    """Say whether the range of an advisory holds the version: YES, NO or UNKNOWN.

    A clause that is not true makes it NO, also beside a clause that cannot
    be read. With no such clause, one that cannot be read makes it UNKNOWN.
    """
    if not version or not vulnerable or not vulnerable.strip():
        return UNKNOWN
    try:
        ours = key(ecosystem, version)
    except Unreadable:
        return UNKNOWN
    answer = YES
    for clause in vulnerable.split(","):
        m = _CLAUSE.fullmatch(clause.strip())
        if not m:
            answer = UNKNOWN
            continue
        sign, bound = m.groups()
        if sign == ">=" and re.fullmatch(r"v?0(\.0)*", bound):
            continue  # every version, also 0.0.0-2023, which sorts before 0
        try:
            theirs = _bound(ecosystem, version.strip(), sign, bound)
        except Unreadable:
            answer = UNKNOWN
            continue
        smaller, same = ours < theirs, ours == theirs
        holds = {"<": smaller, "<=": smaller or same, "=": same, ">=": not smaller, ">": not smaller and not same}[sign]
        if not holds:
            return NO
    return answer
