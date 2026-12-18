"""AIC-047 V1: competency catalog and unverified, scoped exam evidence."""
from collections import Counter

from knowledge import examiner, holdout, immune, learning_core
from knowledge.evolution_dna import is_digest
from pyramid_language import commitment


LANGUAGES = ("arc", "de", "el", "en", "gmh", "goh", "got", "grc", "he", "la", "ru")
TASKS = ("sense", "pos", "intent")
# Proposed curriculum dependencies, not authority or automatic unlock rules.
TRACKS = (
    ("architect", ("architecture_reading", "interface_design", "system_validation")),
    ("linguist", ("sense", "pos", "intent")),
    ("mathematician", ("arithmetic", "formal_logic", "proof_review")),
    ("scientist", ("evidence_appraisal", "experiment_design", "replication")),
    ("economist", ("accounting", "economic_modeling", "risk_analysis")),
    ("guardian", ("integrity_review", "threat_analysis", "constitutional_review")),
    ("historian", ("source_criticism", "chronology", "historical_synthesis")),
)
CATALOG = tuple({"id": track + "." + skill, "track": track,
                 "prerequisites": [] if i == 0 or track == "linguist"
                 else [track + "." + skills[i-1]],
                 "assessment": "holdout-v1" if track == "linguist" else "not_implemented"}
                for track, skills in TRACKS for i, skill in enumerate(skills))
POLICY = {"schema": 1, "kind": "inpinity-skill-tree",
          "catalog": CATALOG, "languages": LANGUAGES, "tasks": TASKS,
          "evidence": "single-pinned-preflight-grade-pair", "unlock": "none"}


def pinned_report(report, pin, kind, policy, decision, flags):
    if not isinstance(report, dict) or not is_digest(pin):
        raise ValueError("externally pinned report required")
    body = {k: v for k, v in report.items() if k != "report_sha256"}
    if report.get("report_sha256") != pin or commitment(body) != pin:
        raise ValueError("report digest mismatch")
    if (type(body.get("schema")) is not int or body["schema"] != 1
            or body.get("kind") != kind or body.get("policy_sha256") != commitment(policy)
            or body.get("decision") != decision
            or body.get("authorization") != "none"
            or body.get("competence_attestation") != "not_performed"
            or any(body.get(flag) is not False for flag in flags)):
        raise ValueError("incompatible evidence report")
    return body


def positive_count(value):
    if type(value) is not int or not 1 <= value <= 100:
        raise ValueError("invalid question count")
    return value


def counts_of(value):
    if (not isinstance(value, dict) or set(value) != set(holdout.OUTCOMES)
            or any(type(n) is not int or not 0 <= n <= 100 for n in value.values())):
        raise ValueError("invalid outcome counts")
    return dict(value)


def scope_of(row, fields):
    if not isinstance(row, dict) or set(row) != fields:
        raise ValueError("invalid scope row")
    scope = row["language"], row["task"]
    if scope[0] not in LANGUAGES or scope[1] not in TASKS:
        raise ValueError("unsupported skill scope")
    return scope


def scoped_evidence(preflight, preflight_pin, grade, grade_pin):
    common = ("activated", "promoted", "examiner_independence_verified")
    p = pinned_report(preflight, preflight_pin, examiner.POLICY["kind"], examiner.POLICY,
                      "prepared_for_human_review",
                      common + ("source_rights_verified", "nonce_randomness_verified"))
    g = pinned_report(grade, grade_pin, "holdout-grade", holdout.POLICY,
                      "independent_review_required", common)
    for field in ("question_sha256", "answer_key_sha256", "lesson_head"):
        if not is_digest(p.get(field)) or p[field] != g.get(field):
            raise ValueError("preflight and grade binding mismatch")
    if not is_digest(p.get("rubric_sha256")) or not is_digest(g.get("prediction_sha256")):
        raise ValueError("invalid supporting commitment")
    total = positive_count(p.get("question_count"))
    if total != positive_count(g.get("total")):
        raise ValueError("exam total mismatch")
    expected = {}
    if not isinstance(p.get("by_scope"), list) or not isinstance(g.get("by_scope"), list):
        raise ValueError("missing scope counts")
    for row in p["by_scope"]:
        k = scope_of(row, {"language", "task", "count"})
        if k in expected:
            raise ValueError("duplicate preflight scope")
        expected[k] = positive_count(row["count"])
    actual = {}
    totals = Counter()
    for row in g["by_scope"]:
        k = scope_of(row, {"language", "task", "counts"})
        if k in actual:
            raise ValueError("duplicate grade scope")
        actual[k] = counts_of(row["counts"])
        totals.update(actual[k])
    if (sum(expected.values()) != total
            or {k: sum(v.values()) for k, v in actual.items()} != expected
            or dict(totals) != counts_of(g.get("counts"))):
        raise ValueError("scope counts do not reconcile")
    return actual, p["lesson_head"]


def build(core, preflight=None, preflight_pin=None, grade=None, grade_pin=None):
    inputs = (preflight, preflight_pin, grade, grade_pin)
    observed = {}
    reference = None
    if any(v is not None for v in inputs):
        if not all(v is not None for v in inputs):
            raise ValueError("preflight and grade with both pins required")
        observed, reference = scoped_evidence(*inputs)
    checkpoint_match = None if reference is None else reference == core.head
    status = "evidence_pending_review" if checkpoint_match else "different_checkpoint_pending_review"
    scopes = []
    for lang in LANGUAGES:
        for task in TASKS:
            counts = observed.get((lang, task))
            scopes.append({"language": lang, "task": task, "skill_id": "linguist." + task,
                           "status": status if counts is not None else "awaiting_exam",
                           "counts": counts, "verified": False})
    nodes = []
    for item in CATALOG:
        node = dict(item, prerequisites=list(item["prerequisites"]))
        node["verified"] = False
        node["unlocked"] = False
        node["status"] = ("awaiting_exam" if item["track"] == "linguist"
                          else "assessment_not_implemented")
        if item["track"] == "linguist":
            n = sum(task == item["id"].split(".")[1] for _, task in observed)
            node["scopes_with_evidence"] = n
            if n:
                node["status"] = status
        nodes.append(node)
    report = {"schema": 1, "kind": POLICY["kind"], "policy_sha256": commitment(POLICY),
              "lesson_head": core.head, "lesson_version": len(core.events),
              "evidence": None if reference is None else {
                  "preflight_sha256": preflight_pin, "grade_sha256": grade_pin,
                  "lesson_head": reference, "matches_current_checkpoint": checkpoint_match,
                  "provenance": "pinned_declarations_only"},
              "nodes": nodes, "language_scopes": scopes,
              "counts": {"tracks": len(TRACKS), "nodes": len(nodes),
                         "language_scopes": len(scopes), "scopes_with_evidence": len(observed),
                         "verified_skills": 0, "unlocked_skills": 0},
              "decision": "evidence_requires_human_review" if observed else "awaiting_competence_evidence",
              "examiner_independence_verified": False, "competence_attestation": "not_performed",
              "authorization": "none", "activated": False, "promoted": False,
              "privacy": "local_only; commitments_are_not_anonymization"}
    return dict(report, report_sha256=commitment(report))


def run(path, preflight_file=None, preflight_pin=None, grade_file=None, grade_pin=None, expected=None):
    inputs = (preflight_file, preflight_pin, grade_file, grade_pin)
    if any(v is not None for v in inputs) and not all(v is not None for v in inputs):
        raise ValueError("preflight and grade with both pins required")
    core = learning_core.transact(path, expected=expected)[0]
    if preflight_file is None:
        return build(core)
    return build(core, immune.read_candidate(preflight_file), preflight_pin,
                 immune.read_candidate(grade_file), grade_pin)


def demo():
    core, _, _, _ = examiner.fixtures()
    result = examiner.demo()
    p, g = result["preflight"], result["grade"]
    return {"mode": "synthetic", "skill_tree": build(core, p, p["report_sha256"], g, g["report_sha256"])}
