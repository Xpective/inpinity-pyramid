"""AIC-039: local read-only inventory over replayed lesson and link ledgers.

No learning, truth promotion, new persistence, external I/O or rights changes.
The five layers are a view, not a new ledger or the consensus pyramid.
"""
from collections import Counter

from knowledge import learning_core, links
from knowledge.merkle import Accumulator
from pyramid_language import commitment


POLICY = {
    "kind": "inpinity-memory-pyramid",
    "schema": 1,
    "scope": "local-lesson-and-link-ledgers",
    "promotion": "none",
}


def summarize(records):
    tree = Accumulator()
    for record in records:
        tree.append(record)
    return {"count": tree.count, "root": tree.root()}


def build(core, graph):
    """Derive bounded aggregate metadata, never copy private text into a report.

    Sources are declarations, not verified independent attestations.
    Active lessons represent explicit local feedback, not verified knowledge.
    Links are assertions, not classifier labels. Keep counterevidence distinct.
    """
    raw = set()
    experiences = []
    memories = []
    lesson_counts = Counter()
    link_counts = Counter()
    dna = set()
    for uid, item in core.events.items():
        key = learning_core.lesson_key(item)
        active = core.active[key][item["source"]] == uid
        if not active:
            status = "superseded"
        elif len(core.labels(key)) != 1:
            status = "contested"
        else:
            status = "explicit_uncontested"
        lesson_counts[status] += 1
        raw.add(("lesson_source", item["source"]))
        record = ["lesson", uid, commitment(item), status]
        experiences.append(record)
        if active:
            memories.append(record)

    network = graph.query(history=True)
    for row in network["links"]:
        version = row["version"]
        item = graph.events[version - 1]
        if row["stance"] == "withdraw":
            status = "withdrawal"
        elif not row["active"]:
            status = "superseded"
        elif row["contested"]:
            status = "contested"
        elif row["stance"] == "denies":
            status = "counterevidence"
        else:
            status = "assertion"
        link_counts[status] += 1
        raw.add(("link_source", row["source"], row["locator"]))
        record = ["link", version, commitment(item), status]
        experiences.append(record)
        if row["active"]:
            memories.append(record)
        if row["active"] and row["dna"]:
            dna.add(row["dna"])

    layers = {
        "raw_sources": dict(summarize(sorted(raw)), status="declared_references_only"),
        "experiences": dict(summarize(experiences), status="replayed_ledger_history"),
        "long_term_memory": dict(
            summarize(memories), status="active_local_records_not_truth",
            lesson_status={k: lesson_counts[k] for k in
                           ("explicit_uncontested", "contested", "superseded")},
            link_status={k: link_counts[k] for k in
                         ("assertion", "counterevidence", "contested", "superseded", "withdrawal")},
            lesson_context_conflicts=core.conflicts, link_claim_conflicts=network["conflicts"],
        ),
        "insights": dict(summarize([]), status="no_independent_review_registry"),
        "dna": dict(summarize([]), status="genome_not_verified_by_this_view",
                    declared_active_word_dna_references=len(dna)),
    }
    report = {
        "schema": 1,
        "kind": POLICY["kind"],
        "policy_sha256": commitment(POLICY),
        "lesson_head": core.head,
        "link_head": graph.head,
        "lesson_version": len(core.events),
        "link_version": len(graph.events),
        "layers": layers,
        "activated": False,
        "privacy": "local_only; commitments_are_not_anonymization",
    }
    return dict(report, report_sha256=commitment(report))


def run(path, expected=None, expected_links=None):
    """Read each validated ledger snapshot independently; not an atomic pair."""
    core = learning_core.transact(path, expected=expected)[0]
    graph = links.load(path.with_name("links.sqlite"), expected=expected_links)
    return build(core, graph)
