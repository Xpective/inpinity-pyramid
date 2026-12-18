"""AIC-040 V1: scoped local logic/evidence/reconciliation, not a truth oracle."""
from collections import Counter

from knowledge import counter_mind, learning_core, links, reasoning
from pyramid_language import commitment


POLICY = {
    "schema": 1, "kind": "inpinity-truth-triangulation",
    "pi": "existing-v6-rule-and-counter-mind",
    "phi": "exact-active-direct-support-with-declared-source-overlap",
    "axis": "block-before-evidence; no-verified-truth",
    "promotion": "none",
}
STATES = ("blocked", "hypothesis_only", "internal_review_only",
          "premise_source_only", "external_evidence_review")
INTEGRITY_FLAGS = {"missing_active_premise", "missing_active_lesson",
                   "invalid_direct_reference"}


def build(core, graph, word=None):
    original = reasoning.build(core, graph, word)
    critique = counter_mind.build(core, graph, word)
    if (critique["reasoning_sha256"] != commitment(original)
            or (critique["lesson_head"], critique["link_head"]) != (core.head, graph.head)
            or critique["report_sha256"] != commitment(
                {k: v for k, v in critique.items() if k != "report_sha256"})
            or critique["activated"] is not False or critique["promoted"] is not False):
        raise ValueError("counter-mind binding mismatch")
    reviewed = {r["case_id"]: r for r in critique["cases"]}
    if (len(reviewed) != len(critique["cases"])
            or set(reviewed) != {r["id"] for r in original["cases"]}):
        raise ValueError("counter-mind case mismatch")
    active = {r["version"]: r for r in graph.query()["links"]}
    results = []
    for case in original["cases"]:
        review = reviewed[case["id"]]
        flags = set(review["flags"])
        claim = reasoning.key(case["language"], case["subject"], case["predicate"],
                              case["value"], case["sentence"])
        premise_sources = {active[v]["source"] for v in case["premise_versions"]
                           if v in active and active[v]["stance"] == "supports"}
        premise_sources.update(core.events[uid]["source"] for uid in case["lesson_ids"]
                               if uid in core.events)
        direct = []
        for version in case["direct_versions"]:
            row = active.get(version)
            if row is None or row["stance"] != "supports" or links.identity(row) != claim:
                flags.add("invalid_direct_reference")
                continue
            direct.append(row)
        internal = [r for r in direct if r["locator"].startswith("reason/")]
        other = [r for r in direct if not r["locator"].startswith("reason/")]
        outside = {r["source"] for r in other} - premise_sources
        if other and not outside:
            flags.add("direct_sources_overlap_premises")
        if outside:
            flags.add("distinct_declared_source_not_authenticated")
        if flags & INTEGRITY_FLAGS:
            pi = "premise_integrity_issue"
        elif review["decision"] == "blocked" or case["status"] == "blocked":
            pi = "counterevidence_present"
        else:
            pi = "local_rule_derived"
        if not direct:
            phi = "no_direct_support"
        elif not other:
            phi = "internal_review_only"
        elif not outside:
            phi = "premise_source_only"
        else:
            phi = "distinct_declared_source"
        if pi != "local_rule_derived":
            axis = "blocked"
        else:
            axis = {"no_direct_support": "hypothesis_only",
                    "internal_review_only": "internal_review_only",
                    "premise_source_only": "premise_source_only",
                    "distinct_declared_source": "external_evidence_review"}[phi]
        results.append({
            "case_id": case["id"], "rule": case["rule"],
            "pi": {"status": pi, "premise_groups": review["premise_groups"]},
            "phi": {"status": phi, "direct_records": len(direct),
                    "internal_review_records": len(internal),
                    "other_direct_records": len(other),
                    "distinct_declared_nonpremise_sources": len(outside),
                    "independence_verified": False, "source_content_verified": False},
            "axis": {"status": axis, "counter_count": review["counter_count"],
                     "flags": sorted(flags), "requires_human_review": True},
        })
    results.sort(key=lambda r: r["case_id"])
    counts = Counter(r["axis"]["status"] for r in results)
    report = {
        "schema": 1, "kind": POLICY["kind"], "policy_sha256": commitment(POLICY),
        "lesson_head": core.head, "link_head": graph.head,
        "reasoning_sha256": commitment(original), "counter_sha256": critique["report_sha256"],
        "cases": results, "counts": {k: counts[k] for k in STATES},
        "verified_truth_count": 0,
        "decision": "review_required" if results else "no_local_hypotheses",
        "authorization": "none", "activated": False, "promoted": False, "executed": False,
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
                                      ("B", "subclass_of", "C"),
                                      ("D", "instance_of", "E"),
                                      ("E", "subclass_of", "F"),
                                      ("G", "instance_of", "H"),
                                      ("H", "subclass_of", "I")):
        graph.append(links.edge(language="en", subject=subject, predicate=predicate,
                                target_language="en", value=value, source="fixture",
                                locator="premise"))
    graph.append(links.edge(language="en", subject="D", predicate="instance_of",
                            target_language="en", value="F", source="other",
                            locator="declared-source"))
    graph.append(links.edge(language="en", subject="G", predicate="instance_of",
                            target_language="en", value="I", source="other",
                            locator="counter", stance="denies"))
    return build(core, graph)
