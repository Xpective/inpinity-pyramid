"""Offline contribution review. Input identities are assertions from a trusted fixture."""
import argparse
from collections import Counter, defaultdict
from copy import deepcopy
import hashlib
from html import escape
import json
from pathlib import Path
import re

DOMAINS = ("code", "documentation", "infrastructure", "moderation", "relayer")
RULES = {
    "version": "inpinity.contributions.v1", "domains": list(DOMAINS),
    "fresh_days": 90, "pair_threshold": 3,
    "credit": "one accepted distinct submission per domain entry, aged from submission",
    "appeal": "rejection only, independent second reviewer, one decision",
    "bounty": "ordered, separate approval, one receipt per stage, simulated units",
    "signals": ["shared_evidence", "shared_source", "repeated_reviewer"],
    "effects": "report only",
}
MAX_UNITS = (1 << 63) - 1


def require(ok, message):
    if not ok:
        raise ValueError(message)


def digest(value):
    raw = json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False)
    return hashlib.sha256(raw.encode()).hexdigest()


def fields(obj, *names):
    require(type(obj) is dict and set(obj) == set(names), "unexpected or missing fields")


def token(value):
    require(type(value) is str and re.fullmatch(r"[a-z][a-z0-9_-]{0,47}", value), "invalid identifier")
    return value


def day(value):
    require(type(value) is int and 0 <= value <= 10**9, "invalid day")
    return value


def plan(config):
    fields(config, "version", "reviewers", "approvers", "budget", "bounties")
    require(config["version"] == RULES["version"], "unsupported rules")
    for group in ("reviewers", "approvers"):
        ids = config[group]
        require(type(ids) is list and 0 < len(ids) <= 64, "invalid roster")
        require(len({token(i) for i in ids}) == len(ids), "duplicate actor")
    require(set(config["reviewers"]).isdisjoint(config["approvers"]), "overlapping roles")
    budget = config["budget"]
    require(type(budget) is int and 0 <= budget <= MAX_UNITS, "invalid budget")
    bounties = config["bounties"]
    require(type(bounties) is dict and len(bounties) <= 64, "invalid bounties")
    total = 0
    for name, stages in bounties.items():
        token(name)
        require(type(stages) is list and 0 < len(stages) <= 32, "invalid stages")
        for stage in stages:
            fields(stage, "domain", "deliverable", "units")
            token(stage["deliverable"])
            require(stage["domain"] in DOMAINS, "invalid domain")
            require(type(stage["units"]) is int and stage["units"] > 0, "invalid units")
            total += stage["units"]
    require(total <= budget, "overcommitted budget")
    return total


def replay(document):
    fields(document, "policy", "as_of", "events")
    config, today, events = document["policy"], day(document["as_of"]), document["events"]
    reserved = plan(config)
    require(type(events) is list and len(events) <= 10000, "invalid event count")
    head = digest([RULES, config])
    history, records, accepted, awards = [], {}, {}, []
    credited_commits = set()
    next_stage = Counter()
    seen, pairs, sources, evidence = set(), Counter(), defaultdict(set), defaultdict(set)
    last = 0
    for event in events:
        require(type(event) is dict, "invalid event")
        kind = token(event.get("kind"))
        key, actor = token(event.get("id")), token(event.get("actor"))
        when = day(event.get("day"))
        require(last <= when <= today, "unordered or future event")
        last = when
        common = ("kind", "id", "actor", "day")
        if kind == "submit":
            fields(event, *common, "domain", "source", "evidence", "deliverable")
            domain, source, proof = event["domain"], event["source"], event["evidence"]
            token(event["deliverable"])
            require(domain in DOMAINS and key not in records, "invalid domain or duplicate id")
            require(type(proof) is str and re.fullmatch("[0-9a-f]{64}", proof), "expected SHA-256")
            require(type(source) is str, "invalid source")
            if domain == "code":
                require(re.fullmatch(r"github:[a-zA-Z0-9_.-]+/[a-zA-Z0-9_.-]+@[0-9a-f]{40}", source),
                        "expected repository and full commit")
                source = source.lower()
            else:
                token(source)
            require((actor, proof) not in seen, "repeated submission")
            seen.add((actor, proof))
            sources[source].add(actor)
            evidence[proof].add(actor)
            records[key] = {"receipt": digest([RULES["version"], event]), "entry": event,
                            "state": "pending", "reviewers": [], "award": None}
        else:
            require(key in records, "unknown submission")
            rec = records[key]
            entry = rec["entry"]
            author = entry["actor"]
            if kind == "approve":
                fields(event, *common, "bounty", "stage")
                name = token(event["bounty"])
                stages = config["bounties"].get(name, [])
                index = next_stage[name]
                require(type(event["stage"]) is int and event["stage"] == index+1 and index < len(stages),
                        "unknown or out-of-order milestone")
                stage = stages[index]
                require(actor in config["approvers"] and actor != author and actor not in rec["reviewers"],
                        "independent approval required")
                require(rec["state"] == "accepted" and rec["award"] is None, "ineligible receipt")
                require(all(entry[f] == stage[f] for f in ("domain", "deliverable")), "wrong deliverable")
                rec["award"] = {**event, "units": stage["units"]}
                awards.append(rec["award"])
                next_stage[name] += 1
            elif kind == "appeal":
                fields(event, *common, "reason")
                token(event["reason"])
                require(actor == author and rec["state"] == "rejected", "appeal unavailable")
                rec["state"] = "appealed"
            else:
                fields(event, *common, "reason", "decision")
                token(event["reason"])
                require((kind, rec["state"]) in (("review", "pending"), ("resolve", "appealed")),
                        "invalid review transition")
                require(actor in config["reviewers"] and actor != author and actor not in rec["reviewers"],
                        "independent review required")
                decision = event["decision"]
                require(decision in ("accept", "reject"), "invalid decision")
                if decision == "accept":
                    proof = entry["evidence"]
                    require(proof not in accepted, "duplicate evidence credit")
                    if entry["domain"] == "code":
                        commit = entry["source"].split("@")[1]
                        require(commit not in credited_commits, "duplicate commit credit")
                        credited_commits.add(commit)
                    accepted[proof] = key
                    rec["state"] = "accepted"
                else:
                    rec["state"] = "rejected" if kind == "review" else "upheld"
                rec["reviewers"].append(actor)
                pairs[author, actor] += 1
        head = digest([head, event])
        history.append({"event": event, "head": head})

    profiles = {}
    for rec in records.values():
        entry = rec["entry"]
        author, domain = entry["actor"], entry["domain"]
        counts = profiles.setdefault(author, {}).setdefault(domain, {"accepted": 0, "fresh": 0, "milestones": 0})
        rec["signals"] = []
        if len(evidence[entry["evidence"]]) > 1:
            rec["signals"].append("shared_evidence")
        if len(sources[entry["source"].lower()]) > 1:
            rec["signals"].append("shared_source")
        if any(pairs[author, r] >= RULES["pair_threshold"] for r in rec["reviewers"]):
            rec["signals"].append("repeated_reviewer")
        rec["fresh"] = rec["state"] == "accepted" and today-entry["day"] < RULES["fresh_days"]
        if rec["state"] == "accepted":
            counts["accepted"] += 1
            counts["fresh"] += int(rec["fresh"])
            counts["milestones"] += int(rec["award"] is not None)
    approved = sum(a["units"] for a in awards)
    report = {"rules": RULES, "policy": config, "as_of": today, "history": history, "head": head,
              "records": records, "profiles": profiles, "simulated": {
                  "approved": approved, "reserved": reserved-approved, "unassigned": config["budget"]-reserved}}
    return deepcopy({**report, "report_sha256": digest(report)})


def unique(pairs):
    require(len(dict(pairs)) == len(pairs), "duplicate JSON key")
    return dict(pairs)


def render(report):
    rows = []
    for key, rec in report["records"].items():
        e = rec["entry"]
        cells = [key, e["actor"], e["domain"], e["deliverable"], rec["state"],
                 "ja" if rec["fresh"] else "nein", ", ".join(rec["signals"]) or "–",
                 str((rec["award"] or {}).get("units", 0))]
        rows.append("<tr>" + "".join("<td>"+escape(c)+"</td>" for c in cells) + "</tr>")
    return """<!doctype html><html lang="de"><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Inpinity · Beitragsprüfung</title>
<style>body{font:16px system-ui;color:#142941;margin:4vw}section,pre{overflow:auto}
table{width:100%;border-collapse:collapse}th,td{text-align:left;padding:.8em;border-bottom:1px solid #cad6db}
th{background:#12384b;color:white}pre{padding:1em;background:#f0f5f7}</style>
<h1>Inpinity · Beitragsprüfung</h1><p>Offline-Simulation ohne Auszahlung oder Stimmrecht.</p>""" + (
        f'<p>Tag {report["as_of"]} · {escape(report["rules"]["version"])} · '
        f'{report["simulated"]["approved"]} Testeinheiten freigegeben</p>'
        '<section><table><thead><tr><th>ID</th><th>Konto</th><th>Bereich</th><th>Ergebnis</th>'
        '<th>Status</th><th>Aktuell</th><th>Prüfhinweise</th><th>Einheiten</th></tr></thead><tbody>'
        + "".join(rows) + "</tbody></table></section><h2>Beiträge je Bereich</h2><pre>"
        + escape(json.dumps(report["profiles"], indent=2, sort_keys=True))
        + "</pre><details><summary>Regeln, Belege und Entscheidungen</summary><pre>"
        + escape(json.dumps(report, indent=2, sort_keys=True)) + "</pre></details></html>")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("input", type=Path)
    parser.add_argument("--html", action="store_true")
    parser.add_argument("--expect-report")
    args = parser.parse_args()
    try:
        with args.input.open("rb") as stream:
            raw = stream.read(8_000_001)
        require(len(raw) <= 8_000_000, "input too large")
        result = replay(json.loads(raw, object_pairs_hook=unique))
        require(args.expect_report is None or result["report_sha256"] == args.expect_report,
                "report mismatch")
    except (ValueError, OSError, RecursionError) as error:
        parser.error(str(error))
    print(render(result) if args.html else json.dumps(result, indent=2, sort_keys=True))


if __name__ == "__main__":
    main()
