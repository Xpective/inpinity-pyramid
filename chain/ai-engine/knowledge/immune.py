"""AIC-042 V1: read-only preflight for one proposed local lesson or link.

Not an ingestion gate, authenticity proof or automatic truth classifier.
No ledger mutation, external calls or persistent quarantine.
"""
import json
import re

from knowledge import learning_core, links, provenance
from pyramid_language import commitment


MAX_BYTES = 65536
POLICY = {"kind": "inpinity-knowledge-immune", "schema": 1,
          "scope": "single-proposal-preflight", "admission": "none"}


def _unique_pairs(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError("duplicate JSON field")
        result[key] = value
    return result


def _invalid_constant(value):
    raise ValueError("nonfinite JSON value")


def read_candidate(path):
    with path.open("rb") as stream:
        raw = stream.read(MAX_BYTES + 1)
    if len(raw) > MAX_BYTES:
        raise ValueError("candidate file too large")
    try:
        return json.loads(raw.decode("utf-8"), object_pairs_hook=_unique_pairs,
                          parse_constant=_invalid_constant)
    except (UnicodeError, RecursionError) as exc:
        raise ValueError("invalid candidate encoding or depth") from exc


def digest(kind, payload):
    return commitment(["immune-candidate-v1", kind, payload])


def envelope(kind, payload):
    return {"kind": kind, "payload": payload, "sha256": digest(kind, payload)}


def assess(core, graph, candidate, expected_digest=None):
    """Report facts about this snapshot; never authorize acceptance."""
    if expected_digest is not None and (not isinstance(expected_digest, str)
            or not re.fullmatch("[0-9a-f]{64}", expected_digest)):
        raise ValueError("invalid expected candidate digest")
    flags = set()
    related = set()
    digest_value = None
    provenance_hash = None
    kind = None
    decision = "reject"
    if (isinstance(candidate, dict) and set(candidate) == {"kind", "payload", "sha256"}
            and candidate["kind"] in ("lesson", "link")
            and isinstance(candidate["payload"], dict)
            and isinstance(candidate["sha256"], str)
            and re.fullmatch("[0-9a-f]{64}", candidate["sha256"])):
        kind, payload = candidate["kind"], candidate["payload"]
        try:
            # Reuse the production-local schema validators, without applying an event.
            if kind == "lesson":
                key = learning_core.validate(payload)
            else:
                edge_fields = {k: v for k, v in payload.items() if k != "calculation"}
                if links.edge(**edge_fields) != payload:
                    raise ValueError("invalid link")
                key = links.identity(payload)
            digest_value = digest(kind, payload)
            if digest_value != candidate["sha256"]:
                flags.add("digest_mismatch")
            elif expected_digest is not None and expected_digest != digest_value:
                flags.add("expected_digest_mismatch")
            else:
                provenance_hash = provenance.evidence(payload, payload["source"])["sha256"]
                if expected_digest is None:
                    flags.add("no_external_digest_pin")
                flags.add("source_unverified")
                if kind == "lesson":
                    old = core.events.get(payload["id"])
                    active = core.active.get(key, {})
                    related.update(active.values())
                    if old is not None:
                        if old == payload:
                            decision = "duplicate"
                            flags.add("existing_event")
                        else:
                            flags.add("lesson_id_collision")
                    else:
                        decision = "quarantine_for_review"
                        previous = active.get(payload["source"])
                        if previous is not None:
                            flags.add("same_source_revision")
                        others = {core.events[i]["label"] for source, i in active.items()
                                  if source != payload["source"]}
                        if others - {payload["label"]}:
                            flags.add("prospective_conflict")
                        if len(core.events) >= learning_core.LIMIT:
                            decision = "reject"
                            flags.add("ledger_limit")
                else:
                    previous = graph.latest.get(key + (payload["source"], payload["locator"]))
                    rows = [r for r in graph.query()["links"] if links.identity(r) == key]
                    related.update(r["version"] for r in rows)
                    old = graph.events[previous] if previous is not None else None
                    if old == payload:
                        decision = "duplicate"
                        flags.add("existing_event")
                    elif payload["stance"] == "withdraw" and (old is None or old["stance"] == "withdraw"):
                        flags.add("withdrawal_without_active_record")
                    else:
                        decision = "quarantine_for_review"
                        if old is not None:
                            flags.add("same_source_revision")
                        if payload["stance"] == "withdraw":
                            flags.add("withdrawal_review")
                        else:
                            other_stances = {r["stance"] for r in rows
                                             if r["version"] != (previous + 1 if previous is not None else 0)}
                            if other_stances - {payload["stance"]}:
                                flags.add("prospective_conflict")
                        if len(graph.events) >= learning_core.LIMIT:
                            decision = "reject"
                            flags.add("ledger_limit")
        except (ValueError, TypeError, KeyError, OverflowError, UnicodeError, RecursionError):
            decision = "reject"
            flags = {"invalid_payload"}
            related.clear()
            digest_value = provenance_hash = None
    else:
        flags.add("invalid_envelope")

    report = {
        "schema": 1, "kind": POLICY["kind"], "candidate_kind": kind,
        "policy_sha256": commitment(POLICY), "candidate_sha256": digest_value,
        "provenance_sha256": provenance_hash, "lesson_head": core.head,
        "link_head": graph.head, "decision": decision, "flags": sorted(flags),
        "related_count": len(related), "admitted": False, "activated": False,
        "privacy": "local_only; commitments_are_not_anonymization",
    }
    return dict(report, report_sha256=commitment(report))


def run(path, candidate_file, expected=None, expected_links=None, expected_digest=None):
    candidate = read_candidate(candidate_file)
    core = learning_core.transact(path, expected=expected)[0]
    graph = links.load(path.with_name("links.sqlite"), expected=expected_links)
    return assess(core, graph, candidate, expected_digest)


def demo():
    core, graph = learning_core.Core(), links.Graph()
    item = dict(id="fixture-a", task="sense", language="de", word="Bank",
                sentence="Die Bank am Fluss", label="Sitzplatz", source="fixture-a")
    core.apply(item)
    conflict = dict(item, id="fixture-b", label="Geldinstitut", source="fixture-b")
    candidate = envelope("lesson", conflict)
    return assess(core, graph, candidate, candidate["sha256"])
