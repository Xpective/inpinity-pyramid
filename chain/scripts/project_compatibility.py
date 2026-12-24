"""Offline project migration/dependency review; never authorizes or executes upgrades."""
from contract_event_reader import digest, require
import re

SCHEMA = "inpinity.project-compatibility.study.v1"
MAX_COMPONENTS = 1024
MAX_EDGES = 8192


def _hex(value):
    return type(value) is str and re.fullmatch(r"[a-f0-9]{64}", value) is not None and value != "0"*64


def _name(value):
    return type(value) is str and re.fullmatch(r"[a-z][a-z0-9_.-]{0,95}", value) is not None


def _manifest(doc, pin):
    require(type(doc) is dict and set(doc) == {"schema", "origin_pin", "genesis_hash", "components", "dependencies"}, "manifest fields")
    require(doc["schema"] == SCHEMA and _hex(doc["origin_pin"]) and _hex(doc["genesis_hash"]), "manifest identity")
    rows, edges = doc["components"], doc["dependencies"]
    require(type(rows) is list and 0 < len(rows) <= MAX_COMPONENTS and type(edges) is list and len(edges) <= MAX_EDGES, "manifest bounds")
    components = {}
    for row in rows:
        require(type(row) is dict and set(row) == {"id", "kind", "version", "artifact", "interface"}, "component fields")
        key = row["id"]
        require(_name(key) and key not in components and row["kind"] in ("native", "contract", "nft", "runtime", "abi"), "component identity")
        require(type(row["version"]) is str and 0 < len(row["version"]) <= 96 and re.fullmatch(r"[A-Za-z0-9._+-]+", row["version"]) is not None, "component version")
        require(_hex(row["artifact"]) and _hex(row["interface"]), "component pins")
        components[key] = row
    deps = set()
    for edge in edges:
        require(type(edge) is list and len(edge) == 2 and all(_name(x) for x in edge), "dependency fields")
        caller, target = edge
        require(caller in components and target in components and caller != target and (caller,target) not in deps, "dependency identity")
        deps.add((caller,target))
    require(_hex(pin) and digest(doc) == pin, "manifest pin")
    return components, deps


def affected_components(changed, edges):
    """Bounded reverse dependency traversal shared by v1 and v2 reviews."""
    reverse = {}
    for caller, target in edges:
        reverse.setdefault(target, set()).add(caller)
    affected = set(changed)
    todo = list(changed)
    while todo:
        for caller in reverse.get(todo.pop(), ()):
            if caller not in affected:
                affected.add(caller)
                todo.append(caller)
    return affected


def review(before, before_pin, after, after_pin):
    """Compare independently pinned observations, not live code or proof.

    Edges mean caller depends on target. Cyclic contract calls are allowed;
    affected-node traversal is bounded by the validated finite graph.
    Version or interface changes require review, never imply compatibility.
    """
    old, old_edges = _manifest(before, before_pin)
    new, new_edges = _manifest(after, after_pin)
    require(before["origin_pin"] == after["origin_pin"] and before["genesis_hash"] == after["genesis_hash"], "project identity changed")
    matrix = []
    changed = set()
    for key in sorted(old.keys() | new.keys()):
        a, b = old.get(key), new.get(key)
        if a is None:
            status = "ADDED_REVIEW"
        elif b is None:
            status = "REMOVED_REVIEW"
        elif a["kind"] != b["kind"]:
            status = "KIND_CHANGED_REVIEW"
        elif a["interface"] != b["interface"]:
            status = "INTERFACE_CHANGED_REVIEW"
        elif a != b:
            status = "ARTIFACT_OR_VERSION_CHANGED_REVIEW"
        else:
            status = "UNCHANGED_DECLARATION"
        if status != "UNCHANGED_DECLARATION":
            changed.add(key)
        matrix.append({"id": key, "status": status})
    changed_edges = old_edges ^ new_edges
    for caller, target in changed_edges:
        changed.add(caller)
        changed.add(target)
    affected = affected_components(changed, old_edges | new_edges)
    body = {"schema": SCHEMA, "before_pin": before_pin, "after_pin": after_pin,
            "matrix": matrix, "changed_dependencies": [list(e) for e in sorted(changed_edges)],
            "affected": sorted(affected), "execution_verified": False,
            "upgrade_authorized": False, "compatibility_proven": False}
    return {"body": body, "report_sha256": digest(body)}
