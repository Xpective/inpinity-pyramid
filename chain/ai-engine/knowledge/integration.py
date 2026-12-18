"""Read-only integration report for the seven initial AIC V1 packages.

One replayed pair of local ledgers; no new authority or execution path.
Optional candidate and governance scenario remain distinct advisory inputs.
"""
from knowledge import (counter_mind, curiosity, dream, evolution_dna, immune,
                       learning_core, links, memory_pyramid, watchdog)
from pyramid_language import commitment


POLICY = {"kind": "inpinity-aic-integration", "schema": 1,
          "scope": "single-replayed-ledger-pair", "execution": "none"}


def verified_digest(report):
    body = {k: v for k, v in report.items() if k != "report_sha256"}
    digest = commitment(body)
    if report.get("report_sha256") != digest:
        raise ValueError("component report digest mismatch")
    if report.get("activated") is not False:
        raise ValueError("unexpected component activation state")
    for key in ("executed", "promoted", "admitted", "approved"):
        if key in report and report[key] is not False:
            raise ValueError("unexpected component authority state")
    if report.get("authorization", "none") != "none":
        raise ValueError("unexpected component authorization")
    return digest


def build(core, graph, pins, refs, candidate=None, scenario=None,
          expected_digest=None):
    if expected_digest is not None and candidate is None:
        raise ValueError("candidate digest pin requires candidate")
    memory = memory_pyramid.build(core, graph)
    counter = counter_mind.build(core, graph)
    queue = curiosity.build(core, graph)
    reflection = dream.build(core, graph)
    evolution = evolution_dna.build(core, graph, pins)
    reports = {"memory": memory, "counter": counter, "curiosity": queue,
               "dream": reflection, "evolution": evolution}
    if candidate is not None:
        reports["immune"] = immune.assess(core, graph, candidate, expected_digest)
    if scenario is not None:
        reports["watchdog"] = watchdog.assess(scenario, refs)
    digests = {name: verified_digest(report) for name, report in reports.items()}
    for name in ("memory", "counter", "curiosity", "dream", "immune"):
        if name in reports:
            row = reports[name]
            if (row["lesson_head"], row["link_head"]) != (core.head, graph.head):
                raise ValueError("component ledger head mismatch: " + name)
    counts = {k: v["count"] for k, v in memory["layers"].items()}
    checks = {
        "curiosity_binds_counter": queue["counter_sha256"] == digests["counter"],
        "dream_binds_memory": reflection["memory_sha256"] == digests["memory"],
        "dream_binds_curiosity": reflection["curiosity_sha256"] == digests["curiosity"],
        "dream_preserves_tasks": reflection["review"]["tasks"] == queue["tasks"],
        "dream_preserves_budget": reflection["review"]["budget"] == queue["budget"],
        "dream_preserves_memory_counts": reflection["memory_counts"] == counts,
        "evolution_binds_dream": evolution["reflection_sha256"] == digests["dream"],
        "evolution_binds_memory": evolution["memory_sha256"] == digests["memory"],
        "evolution_binds_curiosity": evolution["curiosity_sha256"] == digests["curiosity"],
        "evolution_preserves_memory_counts": evolution["knowledge_counts"] == counts,
        "evolution_preserves_review_count": evolution["review_candidate_count"] == queue["candidate_count"],
        "evolution_preserves_checkpoint": evolution["checkpoint"] == evolution_dna.checkpoint(core, graph),
    }
    if scenario is not None:
        checks["watchdog_binds_reference"] = reports["watchdog"]["reference"] == refs
        checks["watchdog_binds_scenario"] = reports["watchdog"]["scenario_sha256"] == commitment(scenario)
    if not all(checks.values()):
        raise ValueError("cross-component binding mismatch: " +
                         ", ".join(k for k, v in checks.items() if not v))
    components = {name: {"status": "evaluated", "report_sha256": digest}
                  for name, digest in digests.items()}
    components.setdefault("immune", {"status": "not_evaluated_no_candidate"})
    components.setdefault("watchdog", {"status": "not_evaluated_no_scenario"})
    warnings = []
    if "immune" in reports and reports["immune"]["decision"] != "duplicate":
        warnings.append("candidate_requires_review")
    if "watchdog" in reports and reports["watchdog"]["violation_count"]:
        warnings.append("declared_constitutional_violations")
    if counter["counts"]["blocked"]:
        warnings.append("blocked_inferences")
    report = {
        "schema": 1, "kind": POLICY["kind"], "policy_sha256": commitment(POLICY),
        "checkpoint": evolution["checkpoint"], "genome_reference": evolution["genome_reference"],
        "constitution_reference": refs, "components": components,
        "binding_checks": checks, "memory_counts": counts,
        "inference_counts": counter["counts"],
        "review": {"candidate_count": queue["candidate_count"],
                   "selected_count": len(queue["tasks"]),
                   "deferred_count": queue["deferred_count"], "budget": queue["budget"]},
        "history_transition_counts": reflection["history"]["transition_counts"],
        "immune_decision": reports["immune"]["decision"] if candidate is not None else None,
        "watchdog_violation_count": reports["watchdog"]["violation_count"] if scenario is not None else None,
        "warnings": warnings, "decision": "review_required" if warnings else "snapshot_consistent",
        "scope": "local_consistency_only", "authorization": "none",
        "activated": False, "executed": False, "promoted": False, "approved": False,
        "privacy": "local_only; commitments_are_not_anonymization",
    }
    return dict(report, report_sha256=commitment(report))


def run(path, candidate_file=None, scenario_file=None, expected_digest=None,
        expected=None, expected_links=None):
    if expected_digest is not None and candidate_file is None:
        raise ValueError("candidate digest pin requires candidate file")
    candidate = immune.read_candidate(candidate_file) if candidate_file is not None else None
    scenario = immune.read_candidate(scenario_file) if scenario_file is not None else None
    if ((candidate_file is not None and candidate is None)
            or (scenario_file is not None and scenario is None)):
        raise ValueError("null input is not a scenario or candidate")
    core = learning_core.transact(path, expected=expected)[0]
    graph = links.load(path.with_name("links.sqlite"), expected=expected_links)
    return build(core, graph, evolution_dna.repository_pins(), watchdog.reference(),
                 candidate, scenario, expected_digest)


def demo():
    core, graph = learning_core.Core(), links.Graph()
    lesson = dict(id="fixture-a", task="sense", language="de", word="Bank",
                  sentence="Die Bank am Fluss", label="Sitzplatz", source="fixture")
    core.apply(lesson)
    candidate = immune.envelope("lesson", dict(lesson, id="fixture-b",
                                               source="other", label="Geldinstitut"))
    graph.append(links.edge(language="de", subject="Bank", predicate="meaning",
                            target_language="de", value="Sitzplatz", source="fixture",
                            locator="example", sentence=lesson["sentence"], focus="Bank"))
    refs = watchdog.reference()
    scenario = watchdog.example(refs)
    scenario["control"]["citizen"] = {"total": 100, "ai": 38, "human": 62, "unknown": 0}
    return build(core, graph, evolution_dna.repository_pins(), refs,
                 candidate, scenario, candidate["sha256"])
