"""AIC-038: deterministic, bounded review suggestions, not task execution."""
from collections import Counter

from knowledge import counter_mind, learning_core, links, study
from pyramid_language import commitment


# Priority, estimated human review minutes, generic local review question.
RULES = {
    "lesson_conflict": (100, 10, "Welche expliziten Bewertungen widersprechen sich?"),
    "link_conflict": (100, 10, "Welche Belege sprechen fuer oder gegen die Aussage?"),
    "blocked_inference": (95, 10, "Welche Gegenbelege oder fehlenden Praemissen blockieren die Folgerung?"),
    "invalid_context": (90, 5, "Wie muss der ungueltige Wortkontext korrigiert werden?"),
    "dna_drift": (85, 10, "Welche Wort-DNA-Version ist durch die Quelle belegt?"),
    "missing_sense": (80, 5, "Welche Bedeutung ist in diesem Kontext ausdruecklich belegt?"),
    "inference_review": (75, 10, "Welche unabhaengigen Belege pruefen diese Folgerung?"),
    "source_check": (60, 5, "Belegt die angegebene Quelle die Aussage im Kontext?"),
    "review": (50, 5, "Gilt die gelernte Zuordnung noch?"),
}
POLICY = {"kind": "inpinity-curiosity", "schema": 1,
          "rules": RULES, "selection": "priority-then-id-prefix", "execution": "none"}
MAX_TASKS = 50
MAX_MINUTES = 240


def validate_budget(limit, minutes):
    if type(limit) is not int or not 1 <= limit <= MAX_TASKS:
        raise ValueError("limit must be 1..50")
    if type(minutes) is not int or not 0 <= minutes <= MAX_MINUTES:
        raise ValueError("minutes must be 0..240")


def build(core, graph, limit=12, minutes=60):
    return _plan(core, graph, limit, minutes, {}, POLICY, {})


def _plan(core, graph, limit, minutes, extra_tasks, policy, metadata):
    validate_budget(limit, minutes)
    plan = study.plan(core, graph)
    critique = counter_mind.build(core, graph)
    candidates = dict(extra_tasks)

    def add(kind, refs, flags=()):
        priority, cost, question = RULES[kind]
        uid = commitment(["curiosity-task-v1", kind, refs])
        candidates[uid] = {
            "id": uid, "kind": kind, "priority": priority,
            "estimated_review_minutes": cost, "question": question,
            "references": refs, "flags": sorted(set(flags)),
            "requires_human_review": True,
        }

    def lesson_refs(row):
        return {"lesson_context_sha256": commitment(
            learning_core.context(row["task"], row["language"], row["word"], row["sentence"])),
                "lesson_records_sha256": commitment(sorted(row["ids"]))}

    for row in plan["conflicts"]:
        refs = (lesson_refs(row) if row["kind"] == "lesson_conflict"
                else {"link_versions": sorted(row["versions"])})
        add(row["kind"], refs)
    for version in plan["invalid_context_versions"]:
        add("invalid_context", {"link_versions": [version]})
    for row in plan["missing"]:
        add("dna_drift" if row.get("drift") else "missing_sense",
            {"link_versions": sorted(row["versions"]),
             "context_sha256": commitment(learning_core.context(
                 "sense", row["language"], row["word"], row["sentence"]))})
    for row in critique["cases"]:
        kind = "blocked_inference" if row["decision"] == "blocked" else "inference_review"
        add(kind, {"case_id": row["case_id"]}, row["flags"])
    for row in plan["source_checks"]:
        add("source_check", {"link_versions": [row["version"]]})
    for row in plan["reviews"]:
        add("review", lesson_refs(row))

    ordered = sorted(candidates.values(), key=lambda row: (-row["priority"], row["id"]))
    selected = []
    used = 0
    for task in ordered:
        if len(selected) == limit or used + task["estimated_review_minutes"] > minutes:
            break
        selected.append(task)
        used += task["estimated_review_minutes"]
    counts = Counter(task["kind"] for task in ordered)
    report = {
        "schema": 1, "kind": policy["kind"], "policy_sha256": commitment(policy), **metadata,
        "lesson_head": core.head, "link_head": graph.head,
        "study_sha256": plan["plan_sha256"], "counter_sha256": critique["report_sha256"],
        "budget": {"max_tasks": limit, "max_review_minutes": minutes,
                   "estimated_minutes_selected": used},
        "candidate_count": len(ordered), "deferred_count": len(ordered) - len(selected),
        "counts_by_kind": dict(sorted(counts.items())), "tasks": selected,
        "decision": ("review_suggestions" if selected else
                     "budget_limited" if ordered else "no_local_tasks"),
        "activated": False, "executed": False, "promoted": False,
        "privacy": "local_only; commitments_are_not_anonymization",
    }
    return dict(report, report_sha256=commitment(report))


def run(path, limit=12, minutes=60, expected=None, expected_links=None):
    validate_budget(limit, minutes)
    core = learning_core.transact(path, expected=expected)[0]
    graph = links.load(path.with_name("links.sqlite"), expected=expected_links)
    return build(core, graph, limit, minutes)


def demo(limit=12, minutes=60):
    core, graph = learning_core.Core(), links.Graph()
    statement = links.edge(language="de", subject="Bank", predicate="meaning",
                           target_language="de", value="Sitzplatz", source="fixture",
                           locator="example", sentence="Die Bank am Fluss", focus="Bank")
    graph.append(statement)
    graph.append(dict(statement, source="other", stance="denies"))
    for subject, predicate, value in (("A", "instance_of", "B"),
                                      ("B", "subclass_of", "C")):
        graph.append(links.edge(language="en", subject=subject, predicate=predicate,
                                target_language="en", value=value, source="fixture",
                                locator="example"))
    return build(core, graph, limit, minutes)
