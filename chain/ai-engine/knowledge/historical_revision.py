"""Immutable historical evidence graph and append-only reading annotations."""
import hashlib
import re
from collections import Counter

from curriculum import gap_review
from pyramid_language import commitment


def _page(db, ref):
    row = db.execute("SELECT source,text,digest FROM historical_pages WHERE pdf=? AND page=?",
                     (ref["pdf_sha256"], ref["page"])).fetchone()
    if (not row or row[0] != ref["source"] or row[2] != ref["text_sha256"]
            or hashlib.sha256(row[1].encode("utf-8")).hexdigest() != row[2]):
        raise ValueError("historical page mismatch")
    return row[1]


def build(db, context, plan):
    if gap_review.build(context) != plan:
        raise ValueError("plan replay mismatch")
    nodes, edges, pages = {}, set(), {}

    def add(kind, value):
        node = {"kind": kind, "value": value}
        key = commitment(node)
        nodes[key] = node
        return key

    routes = {commitment(r): r for r in context["routes"]}
    occurrences = {o["id"]: o for o in context["scan"]["tasks"]}
    for task in plan["tasks"]:
        ref = task["ref"]
        page = add("page", ref)
        if page not in pages:
            pages[page] = _page(db, ref)
        text = pages[page]
        route = routes[task["route_id"]]
        route_id = add("route", route)
        case = add("case", {k: task[k] for k in ("id", "reason", "prompt")})
        edges.add((case, "examines", route_id))
        edges.add((route_id, "historical_form", add("form", [route.get("language"), task["word"]])))
        edges.add((route_id, "proposed_target", add("form", ["de", task["target"]])))
        for oid in task["source_ids"]:
            o = occurrences[oid]
            left, right = o["context_start"], o["context_start"] + len(o["context"])
            if (not 0 <= left <= o["start"] < o["end"] <= right <= len(text)
                    or text[left:right] != o["context"] or text[o["start"]:o["end"]] != o["surface"]):
                raise ValueError("source context mismatch")
            occurrence = add("occurrence", {k: o[k] for k in ("id", "surface", "start", "end")})
            edges.add((occurrence, "located_on", page))
            edges.add((case, "possible_reference" if oid in task["reference_flags"] else
                       "uses_occurrence", occurrence))
            # A single reported reading question, not a global spelling rule.
            if task["word"] == "ferah" and ref["page"] == 298:
                for m in re.finditer(r"\bSeele,\s+(Geiß),\s+Leben\b", text[left:right]):
                    start, end = m.span(1)
                    anchor = add("reading_question", {"page_id": page, "start": left+start,
                                 "end": left+end, "original": m[1], "hypothesis": "Geist",
                                 "status": "unverified; inspect scan"})
                    edges.add((anchor, "located_on", page))
                    edges.add((case, "requires_scan_check", anchor))
    return {"schema": 1, "kind": "historical-evidence-graph", "plan": commitment(plan),
            "context": commitment(context), "nodes": nodes,
            "edges": [list(edge) for edge in sorted(edges)]}


def revise(graph, previous, event):
    """One explicit, self-declared annotation per revision. No source updates."""
    parent = commitment(previous)
    if (not isinstance(event, dict) or set(event) != {"parent", "node", "reviewer", "decision",
                                                      "reading", "locator", "note"}
            or event["parent"] != parent or not all(isinstance(v, str) and len(v) <= 1000
                                                    for v in event.values())
            or not all(event[k].strip() for k in ("reviewer", "locator", "note"))):
        raise ValueError("invalid review or stale parent")
    node = graph["nodes"].get(event["node"])
    if not node or node["kind"] not in ("case", "reading_question"):
        raise ValueError("unknown review node")
    if node["kind"] == "case":
        if event["decision"] not in ("supports", "different_sense", "reference", "uncertain") or event["reading"]:
            raise ValueError("invalid case decision")
    else:
        decision = event["decision"]
        if (decision not in ("retain", "propose", "uncertain")
                or (decision == "propose" and (not event["reading"].strip()
                    or event["reading"].strip() == node["value"]["original"]))
                or (decision != "propose" and event["reading"])):
            raise ValueError("invalid reading decision")
    return {"kind": "historical-annotation", "schema": 1, "graph": commitment(graph),
            "parent": parent, "event": event, "status": "self-declared; no automatic promotion"}


def summary(graph):
    return {"graph": commitment(graph), "counts": dict(Counter(n["kind"] for n in graph["nodes"].values())),
            "edges": len(graph["edges"]),
            "reading_questions": [{"node": key, "scan_page": graph["nodes"][n["value"]["page_id"]]["value"]["page"],
                                   **n["value"]} for key, n in graph["nodes"].items()
                                  if n["kind"] == "reading_question"]}
