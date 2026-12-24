"""Recompute Go inventory IDs and import-summary pins, not runtime reachability."""
import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import re

COVERAGE = "inpinity.supply-coverage-review.v1"
DEPENDENCY = "inpinity.supply-package-import-review.v1"
PROJECT = "github.com/xpective/inpinity-pyramid/chain"
FLAGS = ("RuntimeCoverageVerified", "ProductionAuthorized", "ReleaseReady")
SITE = ("Package", "File", "Function", "Symbol", "Expression", "Kind", "Review", "Line")
ENTRY = ("ID", "SiteIndex", "Category", "Status")
RULE = ("Category", "RequiredControl", "RelatedTests", "Outstanding")
REGISTRY = ("Schema", "SourceSHA256", "RegistrySHA256", "Rules", "Entries", "Total", "Pending", "Unclassified", *FLAGS)
DEP = ("Schema", "SourceSHA256", "GraphSHA256", "ReviewSHA256", "DaemonRoot", "MonetaryRoots", "Packages", "Edges", "Targets", "FunctionReachabilityVerified", *FLAGS)
TARGET = ("Package", "DirectImporters", "DaemonPath", "MonetaryPath")


def require(ok, message):
    if not ok:
        raise ValueError(message)


def ordered(obj, fields):
    require(type(obj) is dict and set(obj) == set(fields), "unexpected inventory fields")
    return {k: obj[k] for k in fields}


def unique(pairs):
    out = dict(pairs)
    require(len(out) == len(pairs), "duplicate JSON key")
    return out


def go_digest(domain, obj):
    # Match encoding/json Marshal of Go structs, including HTML escaping.
    raw = json.dumps(obj, ensure_ascii=False, allow_nan=False, separators=(",", ":"))
    for char, escape in (("&", "\\u0026"), ("<", "\\u003c"), (">", "\\u003e"), ("\u2028", "\\u2028"), ("\u2029", "\\u2029")):
        raw = raw.replace(char, escape)
    return hashlib.sha256((domain + "\0" + raw).encode()).hexdigest()


def pin(value):
    require(type(value) is str and re.fullmatch(r"[0-9a-f]{64}", value), "invalid digest")
    return value


def strings(values, sorted_unique=False):
    require(type(values) is list and all(type(v) is str and v for v in values), "invalid string list")
    if sorted_unique:
        require(values == sorted(set(values)), "noncanonical sorted list")
    return values


def bounded_int(value, low, high):
    require(type(value) is int and low <= value <= high, "invalid inventory count")
    return value


def verify(report, require_dependency=True):
    require(report["Schema"] == "inpinity.supply-path-inventory.study.v1", "inventory schema")
    source = pin(report["SourceSHA256"])
    c = ordered(report["Coverage"], REGISTRY)
    require(c["Schema"] == COVERAGE and c["SourceSHA256"] == source, "registry source binding")
    require(all(x[k] is False for x in (report, c) for k in FLAGS), "unsafe authorization flag")
    sites = [ordered(s, SITE) for s in report["Sites"]]
    entries = [ordered(e, ENTRY) for e in c["Entries"]]
    total = bounded_int(c["Total"], 1, 20000)
    require(total == len(sites) == len(entries) == bounded_int(c["Pending"], 1, 20000), "registry count")
    rules = [ordered(rule, RULE) for rule in c["Rules"]]
    names = {r["Category"] for r in rules}
    require(len(names) == len(rules), "duplicate category")
    for rule in rules:
        strings([rule["Category"], rule["RequiredControl"]])
        strings(rule["RelatedTests"]); require(strings(rule["Outstanding"]), "empty review obligation")
    groups = Counter()
    for i, (site, entry) in enumerate(zip(sites, entries)):
        strings([site[k] for k in SITE[:-1]])
        bounded_int(site["Line"], 1, 2**31-1)
        require(site["Review"] in names and site["Kind"] in ("selector_reference", "selector_call", "direct_call", "declaration"), "invalid site category or kind")
        require(bounded_int(entry["SiteIndex"], 0, total-1) == i and entry["Category"] == site["Review"] and entry["Status"] == "OPEN_SITE_REVIEW", "entry binding")
        expected = go_digest(COVERAGE + "/site", {"Source": source, "Index": i, "Site": site})
        require(pin(entry["ID"]) == expected, "site digest mismatch")
        groups[site["Review"]] += 1
    require(bounded_int(c["Unclassified"], 0, total) == groups["UNCLASSIFIED_MANUAL_REVIEW"], "unclassified count")
    registry_pin = pin(c["RegistrySHA256"])
    c.update(RegistrySHA256="", Rules=rules, Entries=entries)
    require(go_digest(COVERAGE, c) == registry_pin, "registry digest mismatch")
    result = {"sites_recomputed": total, "registry_sha256": registry_pin,
              "dependency_review_sha256": None, "full_import_graph_recomputed": False,
              "function_reachability_verified": False, "runtime_coverage_verified": False,
              "production_authorized": False}
    if "DependencyReview" not in report:
        require(not require_dependency, "dependency review required")
        return result
    d = ordered(report["DependencyReview"], DEP)
    require(d["Schema"] == DEPENDENCY and d["SourceSHA256"] == source, "dependency source binding")
    require(all(d[k] is False for k in ("FunctionReachabilityVerified", *FLAGS)), "unsafe dependency flag")
    pin(d["GraphSHA256"])
    require(d["DaemonRoot"] == PROJECT + "/cmd/chaind", "daemon root")
    roots = strings(d["MonetaryRoots"], True)
    require(roots and all(p == PROJECT + "/x/monetary" or p.startswith(PROJECT + "/x/monetary/") for p in roots), "monetary roots")
    packages = bounded_int(d["Packages"], bounded_int(report["Packages"], 1, 20000), 20000)
    bounded_int(d["Edges"], 1, 200000)
    targets = [ordered(t, TARGET) for t in d["Targets"]]
    require([t["Package"] for t in targets] == sorted({s["Package"] for s in sites}), "target coverage")
    for t in targets:
        importers = strings(t["DirectImporters"], True)
        require(t["Package"] not in importers and len(importers) < packages, "invalid importers")
        require(t["DaemonPath"] or t["MonetaryPath"], "missing import path")
        for path, starts in ((t["DaemonPath"], [d["DaemonRoot"]]), (t["MonetaryPath"], roots)):
            strings(path)
            if path:
                require(path[0] in starts and path[-1] == t["Package"] and len(path) == len(set(path)) <= packages, "invalid import path")
                require(len(path) == 1 or path[-2] in importers, "path importer mismatch")
    review_pin = pin(d["ReviewSHA256"])
    d.update(ReviewSHA256="", Targets=targets)
    require(go_digest(DEPENDENCY, d) == review_pin, "dependency review digest mismatch")
    result["dependency_review_sha256"] = review_pin
    result["target_packages"] = len(targets)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("inventory", type=Path)
    args = parser.parse_args()
    with args.inventory.open("rb") as f:
        raw = f.read(32*1024*1024+1)
    require(0 < len(raw) <= 32*1024*1024, "inventory size")
    print(json.dumps(verify(json.loads(raw, object_pairs_hook=unique)), sort_keys=True))


if __name__ == "__main__":
    main()
