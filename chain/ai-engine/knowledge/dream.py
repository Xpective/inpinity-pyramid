"""AIC-037 V1: read-only retrospective of ledger changes and review needs."""
from collections import Counter

from knowledge import curiosity, learning_core, links, memory_pyramid
from pyramid_language import commitment


POLICY = {"kind": "inpinity-dream", "schema": 1,
          "history": "same-source-scoped-transitions-v1",
          "order": "lesson-then-link-ledger-order",
          "reflection": "most-recent-per-ledger",
          "execution": "none"}


def transitions(core, graph):
    """Compare consecutive records of the same identity and source.

    Separate ledger sequences are not a shared timeline. Changes represent
    recorded feedback, not verified correction or established truth.
    """
    lesson_changes = []
    previous = {}
    for version, (uid, item) in enumerate(core.events.items(), 1):
        context = learning_core.lesson_key(item)
        key = context, item["source"]
        old = previous.get(key)
        if old is not None:
            old_version, old_uid = old
            changed = core.events[old_uid]["label"] != item["label"]
            lesson_changes.append({
                "kind": "lesson_label_revision" if changed else "lesson_reaffirmation",
                "context_sha256": commitment(context),
                "before_version": old_version, "after_version": version,
                "before_sha256": commitment(core.events[old_uid]),
                "after_sha256": commitment(item),
                "after_active": core.active[context][item["source"]] == uid,
                "requires_human_review": changed,
            })
        previous[key] = version, uid

    link_changes = []
    previous = {}
    for version, item in enumerate(graph.events, 1):
        identity = links.identity(item)
        key = identity + (item["source"], item["locator"])
        old = previous.get(key)
        if old is not None:
            old_version, old_item = old
            before, after = old_item["stance"], item["stance"]
            if after == "withdraw":
                kind = "link_withdrawal"
            elif before == "withdraw":
                kind = "link_reinstatement"
            elif before != after:
                kind = "link_stance_revision"
            else:
                kind = "link_metadata_revision"
            link_changes.append({
                "kind": kind, "context_sha256": commitment(identity),
                "before_version": old_version, "after_version": version,
                "before_sha256": commitment(old_item), "after_sha256": commitment(item),
                "after_active": graph.latest[key] == version - 1 and after != "withdraw",
                "requires_human_review": True,
            })
        previous[key] = version, item
    return lesson_changes, link_changes


def build(core, graph, limit=12, minutes=60):
    curiosity.validate_budget(limit, minutes)
    memory = memory_pyramid.build(core, graph)
    queue = curiosity.build(core, graph, limit, minutes)
    lessons, network = transitions(core, graph)
    counts = Counter(row["kind"] for row in lessons + network)
    # Keep a separate bounded tail for each ledger; never invent chronology
    # between independent ledgers. These are findings, not scheduled tasks.
    selected_lessons, selected_links = lessons[-limit:], network[-limit:]
    report = {
        "schema": 1, "kind": POLICY["kind"], "policy_sha256": commitment(POLICY),
        "lesson_head": core.head, "link_head": graph.head,
        "memory_sha256": memory["report_sha256"],
        "curiosity_sha256": queue["report_sha256"],
        "history": {
            "lesson_events": len(core.events), "link_events": len(graph.events),
            "transition_counts": dict(sorted(counts.items())),
            "lesson_transition_count": len(lessons), "link_transition_count": len(network),
            "max_findings_per_ledger": limit,
            "lesson_findings": selected_lessons, "link_findings": selected_links,
            "omitted_lesson_findings": len(lessons) - len(selected_lessons),
            "omitted_link_findings": len(network) - len(selected_links),
        },
        "memory_counts": {k: v["count"] for k, v in memory["layers"].items()},
        "review": {
            "candidate_count": queue["candidate_count"],
            "deferred_count": queue["deferred_count"], "budget": queue["budget"],
            "tasks": queue["tasks"], "decision": queue["decision"],
        },
        "decision": ("reflection_available" if lessons or network or queue["candidate_count"]
                     else "no_local_reflection"),
        "activated": False, "executed": False, "promoted": False,
        "privacy": "local_only; commitments_are_not_anonymization",
    }
    return dict(report, report_sha256=commitment(report))


def run(path, limit=12, minutes=60, expected=None, expected_links=None):
    curiosity.validate_budget(limit, minutes)
    core = learning_core.transact(path, expected=expected)[0]
    graph = links.load(path.with_name("links.sqlite"), expected=expected_links)
    return build(core, graph, limit, minutes)


def demo(limit=12, minutes=60):
    core, graph = learning_core.Core(), links.Graph()
    lesson = dict(id="fixture-a", task="sense", language="de", word="Bank",
                  sentence="Die Bank am Fluss", label="Geldinstitut", source="fixture")
    core.apply(lesson)
    core.apply(dict(lesson, id="fixture-b", label="Sitzplatz"))
    item = links.edge(language="de", subject="Bank", predicate="meaning",
                      target_language="de", value="Sitzplatz", source="fixture",
                      locator="example", sentence=lesson["sentence"], focus="Bank")
    graph.append(item)
    graph.append(dict(item, stance="denies"))
    graph.append(dict(item, stance="withdraw"))
    return build(core, graph, limit, minutes)
