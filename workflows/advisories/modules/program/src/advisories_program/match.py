"""The step match: it compares one advisory with what the project runs, with no model.

The question of the run is one advisory as GitHub's list gives it, cut down
to the fields that are read here (read_advisory). What the project runs is
the memory inventory, a list that a person wrote (read_inventory). The step
ends as done when a service may run an affected version, and the model then
scores it. It ends as escalate, with a sentence that says why, when there is
nothing to score. The manifest delivers the run then. Only a step that ends
as done can hand things to a later one, so done is the way on.

The text of an advisory is written by a stranger. So only the id, the
packages and the ranges are used. What the step gives names a package in the
words of the inventory, and holds a version or a range only in the form of one.
"""

from __future__ import annotations

import json
import re

# The tests import this file on its own, with no package around it.
if __package__:
    from .envelope import envelope, plain
    from .versions import NO, ORDERS, UNKNOWN, affected, shown, shown_version
else:
    from envelope import envelope, plain
    from versions import NO, ORDERS, UNKNOWN, affected, shown, shown_version

_GHSA = re.compile(r"GHSA(-[0-9a-z]{4}){3}", re.IGNORECASE)
_CVE = re.compile(r"CVE-\d{4}-\d{4,}")


def _object(text: object, what: str) -> dict:
    try:
        value = json.loads(text) if isinstance(text, str) else None
    except json.JSONDecodeError as err:
        raise ValueError(f"{what} is not JSON: {err}") from None
    if not isinstance(value, dict):
        raise ValueError(f"{what} is not a JSON object")
    return value


_text = plain  # each text is one line with no control characters


def read_advisory(question: object) -> dict:
    """Return the parts of an advisory that a program uses; raise ValueError on one that it cannot read."""
    advisory = _object(question, "the question of the run, which is one advisory in the form of GitHub,")
    ghsa = _text(advisory.get("ghsa_id"))
    if not _GHSA.fullmatch(ghsa):
        raise ValueError("the advisory has no ghsa_id of the form GHSA-xxxx-xxxx-xxxx")
    ghsa = "GHSA" + ghsa[4:].lower()
    listed = advisory.get("vulnerabilities")
    if not isinstance(listed, list):
        raise ValueError("the advisory has no list vulnerabilities")
    vulnerable = []
    for n, entry in enumerate(listed, 1):
        package = entry.get("package") if isinstance(entry, dict) else None
        if not isinstance(package, dict) or not _text(package.get("name")) or not _text(package.get("ecosystem")):
            raise ValueError(f"entry {n} of vulnerabilities names no package with an ecosystem and a name")
        vulnerable.append(
            {
                "ecosystem": _text(package["ecosystem"]).lower(),
                "name": _text(package["name"]),
                "range": _text(entry.get("vulnerable_version_range")),
                "fixed": _text(entry.get("first_patched_version")),
            }
        )
    cve = _text(advisory.get("cve_id"))
    return {
        "ghsa": ghsa,
        "id": cve if _CVE.fullmatch(cve) else ghsa,
        "withdrawn": bool(advisory.get("withdrawn_at")),
        "vulnerable": vulnerable,
    }


def read_inventory(memory: object) -> dict:
    """Return the list of what the project runs; raise ValueError when it is missing or not well formed.

    A mistake in the list is refused and not passed over: a package under a
    misspelled ecosystem would never match, and nobody would notice.
    """
    content = memory.get("content") if isinstance(memory, dict) else None
    if not content:
        raise ValueError("the run has no list of what the project runs: bind the memory inventory to one, with --memory inventory=<name>")
    inventory = _object(content, "the memory inventory")
    project, services = _text(inventory.get("project")), inventory.get("services")
    if not project or not isinstance(services, list) or not services:
        raise ValueError("the memory inventory needs a project, which is a text, and a list services that is not empty")
    names: set[str] = set()
    for n, service in enumerate(services, 1):
        name = _text(service.get("name")) if isinstance(service, dict) else ""
        if not name:
            raise ValueError(f"the memory inventory: service {n} has no name")
        if name in names:
            raise ValueError(f"the memory inventory: there are two services with the name {name}")
        names.add(name)
        if not isinstance(service.get("packages"), list):
            raise ValueError(f"the memory inventory: the service {name} has no list packages")
        for package in service["packages"]:
            where = f"the memory inventory: a package of the service {name}"
            if not isinstance(package, dict) or not _text(package.get("name")):
                raise ValueError(f"{where} has no name")
            if package.get("ecosystem") not in ORDERS:
                raise ValueError(f"{where}, {package['name']}, has no ecosystem that is known ({', '.join(sorted(ORDERS))})")
            if not isinstance(package.get("version"), str | None):
                raise ValueError(f"{where}, {package['name']}, has a version that is no text")
    return inventory


def same_package(ecosystem: str, ours: str, theirs: str) -> bool:
    """Say whether two names stand for one package, by the rules of the ecosystem."""
    if ecosystem == "pip":
        return re.sub(r"[-_.]+", "-", ours).lower() == re.sub(r"[-_.]+", "-", theirs).lower()
    if ecosystem == "go":
        # An advisory may name a package inside a module. A part such as v2 begins another module.
        ours, theirs = ours.lower(), theirs.lower()
        inside = theirs.removeprefix(ours + "/")
        return ours == theirs or (inside != theirs and not re.match(r"v\d+(/|$)", inside))
    return ours.strip().lower() == theirs.lower()


def hits(advisory: dict, inventory: dict) -> tuple[list[dict], list[dict]]:
    """Return the packages of the services that the advisory affects or may affect, and those that it names in another version.

    An advisory can name a package more than once, each time with another
    range. One range that holds the version is enough.
    """
    found, safe = [], []
    for service in inventory["services"]:
        for package in service["packages"]:
            ecosystem, name, version = package["ecosystem"], package["name"].strip(), _text(package.get("version"))
            entries = [v for v in advisory["vulnerable"] if v["ecosystem"] == ecosystem and same_package(ecosystem, name, v["name"])]
            if not entries:
                continue
            answers = [affected(ecosystem, version, v["range"]) for v in entries]
            hit = {"service": service["name"].strip(), "ecosystem": ecosystem, "package": name, "version": version}
            told = [(a, v) for a, v in zip(answers, entries, strict=True) if a != NO]
            if not told:
                safe.append({**hit, "ranges": [shown(v["range"]) for v in entries]})
                continue
            # A range that holds the version says more than one that cannot be compared.
            answer, entry = min(told, key=lambda t: t[0] == UNKNOWN)
            found.append({**hit, "certain": answer != UNKNOWN, "range": shown(entry["range"]), "fixed": shown_version(entry["fixed"])})
    return found, safe


def _listed(words: list[str]) -> str:
    return ", ".join(dict.fromkeys(words))


def affects(found: list[dict]) -> str:
    """Name the services, once each. One of which only a version is in doubt says so."""
    certain = {h["service"] for h in found if h["certain"]}
    return _listed([h["service"] if h["service"] in certain else f"{h['service']} (version not known)" for h in found])


def nothing(advisory: dict, inventory: dict, safe: list[dict]) -> str:
    """Say why there is nothing to score, in one sentence."""
    project = _text(inventory["project"])
    if advisory["withdrawn"]:
        return f"Nothing to score: the publisher withdrew {advisory['id']}."
    if not advisory["vulnerable"]:
        return f"Nothing to score: {advisory['id']} names no package, so it cannot be compared with what {project} runs."
    if safe:
        runs = _listed([f"{h['package']} {h['version']} ({h['service']})" for h in safe])
        ranges = _listed([r for h in safe for r in h["ranges"]])
        return f"Nothing to score: {project} runs {runs}, and {advisory['id']} is about {ranges}."
    names = _listed([v["name"] for v in advisory["vulnerable"]])
    return f"Nothing to score: the list of what {project} runs names no package of {advisory['id']}: {names}."


def score_name(advisory: dict) -> str:
    """Return the name of the project artifact that holds the scores of the advisory."""
    return "score-" + advisory["ghsa"].lower()


def match(bundle: dict) -> str:
    """Return the envelope of the step match."""
    memory = bundle.get("memory") or {}
    try:
        advisory = read_advisory((bundle.get("input") or {}).get("question"))
        inventory = read_inventory(memory.get("inventory"))
        wanted, bound = score_name(advisory), (memory.get("score") or {}).get("artifact")
        if bound != wanted:
            has = f"it is bound to {bound}" if bound else "it is not bound"
            raise ValueError(f"the scores of {advisory['id']} belong in one artifact: start the run with --memory score={wanted} ({has})")
    except ValueError as err:
        return envelope("invalid", error=str(err))
    found, safe = hits(advisory, inventory)
    if advisory["withdrawn"] or not found:
        return envelope("escalate", {"says": nothing(advisory, inventory, safe)})
    services = {s["name"].strip(): s for s in inventory["services"]}
    match = {
        "advisory": advisory["id"],
        "ghsa": advisory["ghsa"],
        "package": _listed([h["package"] for h in found]),
        "affects": affects(found),
        "project": _text(inventory["project"]),
        "about": _text(inventory.get("about")),
        "hits": found,
        # What a person wrote about each service that is affected, for the model.
        "services": [{"name": name, "about": _text(services[name].get("about"))} for name in dict.fromkeys(h["service"] for h in found)],
    }
    return envelope("done", {"match": match, "says": f"{match['advisory']} is about {match['package']}, which {match['affects']} may run."})
