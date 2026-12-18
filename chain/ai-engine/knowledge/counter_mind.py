"""AIC-041: bounded, read-only critical review of V6 local hypotheses.

A distinct deterministic reviewer, not an independent model or truth oracle.
No automatic corrections, training, external retrieval or permission changes.
"""
from collections import Counter, defaultdict

from knowledge import learning_core, links, reasoning
from pyramid_language import commitment


POLICY = {"kind": "inpinity-counter-mind", "schema": 1,
          "rules": "local-premise-and-source-review-v1", "promotion": "none"}


def build(core, graph, word=None):
    original = reasoning.build(core, graph, word)
    rows = graph.query()["links"]
    active = {r["version"]: r for r in rows}
    counters = defaultdict(set)
    for row in rows:
        if row["stance"] == "denies":
            counters[reasoning.statement_key(links.identity(row))].add(row["version"])
    results = []
    for case in original["cases"]:
        flags = {"source_independence_unverified"}
        claim = reasoning.key(case["language"], case["subject"], case["predicate"],
                              case["value"], case["sentence"])
        premises = defaultdict(set)
        negative = set(counters[reasoning.statement_key(claim)])
        direct_sources = set()
        for version in case["premise_versions"]:
            row = active.get(version)
            if row is None or row["stance"] != "supports":
                flags.add("missing_active_premise")
                continue
            identity = links.identity(row)
            premises[identity].add(row["source"])
            negative.update(counters[reasoning.statement_key(identity)])
        if not premises:
            flags.add("missing_active_premise")
        if negative:
            flags.add("explicit_counterevidence")
        for version in case["direct_versions"]:
            row = active.get(version)
            if row is not None and row["stance"] == "supports" and links.identity(row) == claim:
                direct_sources.add(row["source"])
                if row["locator"].startswith("reason/"):
                    flags.add("internal_review_not_external_evidence")
            else:
                flags.add("invalid_direct_reference")
        if not direct_sources:
            flags.add("no_direct_support")
        elif len(direct_sources) == 1:
            flags.add("single_declared_direct_source")
        # A source is critical when removing its declared name empties any
        # premise group. V6 merges alternative derivations, so this is a
        # conservative warning, not a proof of logical necessity.
        critical = {next(iter(sources)) for sources in premises.values() if len(sources) == 1}
        lesson_groups = defaultdict(set)
        for uid in case["lesson_ids"]:
            item = core.events.get(uid)
            if item is None:
                flags.add("missing_active_lesson")
                continue
            key = learning_core.lesson_key(item)
            if core.active.get(key, {}).get(item["source"]) != uid or len(core.labels(key)) != 1:
                flags.add("missing_active_lesson")
                continue
            lesson_groups[key].add(item["source"])
        critical.update(next(iter(sources)) for sources in lesson_groups.values()
                        if len(sources) == 1)
        if critical:
            flags.add("single_declared_source_dependency")
        if case["rule"] == "focus_reference":
            flags.add("word_dna_not_reverified")
        if case["rule"] == "class_membership" and not case["sentence"]:
            flags.add("unscoped_class_context")
        blockers = {"explicit_counterevidence", "missing_active_premise",
                    "missing_active_lesson", "invalid_direct_reference"}
        decision = "blocked" if flags & blockers or case["status"] == "blocked" else "needs_review"
        results.append({
            "case_id": case["id"], "rule": case["rule"], "original_status": case["status"],
            "decision": decision, "flags": sorted(flags), "counter_count": len(negative),
            "premise_groups": len(premises), "direct_source_count": len(direct_sources),
            "critical_declared_source_count": len(critical),
        })
    results.sort(key=lambda row: row["case_id"])
    counts = Counter(row["decision"] for row in results)
    report = {
        "schema": 1, "kind": POLICY["kind"], "policy_sha256": commitment(POLICY),
        "lesson_head": core.head, "link_head": graph.head,
        "reasoning_sha256": commitment(original), "cases": results,
        "counts": {k: counts[k] for k in ("blocked", "needs_review")},
        "decision": "review_required" if results else "no_local_hypotheses",
        "activated": False, "promoted": False,
        "privacy": "local_only; commitments_are_not_anonymization",
    }
    return dict(report, report_sha256=commitment(report))


def run(path, word=None, expected=None, expected_links=None):
    core = learning_core.transact(path, expected=expected)[0]
    graph = links.load(path.with_name("links.sqlite"), expected=expected_links)
    return build(core, graph, word)


def demo():
    core, graph = learning_core.Core(), links.Graph()
    for subject, predicate, value in (("A", "instance_of", "B"),
                                      ("B", "subclass_of", "C")):
        graph.append(links.edge("en", subject, predicate, "en", value, "fixture", "example"))
    graph.append(links.edge(language="en", subject="A", predicate="instance_of",
                            target_language="en", value="C", source="reviewer",
                            locator="counter", stance="denies"))
    return build(core, graph)
