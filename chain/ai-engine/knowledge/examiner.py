"""Read-only examiner-side preparation; declarations are not attestations."""
from collections import Counter

from knowledge import holdout, immune, learning_core
from knowledge.evolution_dna import is_digest
from pyramid_language import commitment


POLICY = {"schema": 1, "kind": "inpinity-examiner-preflight",
          "scope": "declared-rubric-and-private-nonce-key",
          "independence": "human-review-required", "authorization": "none"}
RIGHTS = ("original", "public_domain", "licensed", "permission")


def prepare(packet, key, rubric, lesson_head):
    if not is_digest(lesson_head):
        raise ValueError("independently retained lesson head required")
    qpin, apin = commitment(packet), commitment(key)
    questions = holdout.questions_of(packet, qpin)
    holdout.answers_of(key, apin, qpin, questions, require_nonce=True)
    if (not isinstance(rubric, dict)
            or set(rubric) != {"schema", "kind", "examiner", "expertise", "sampling", "items"}
            or type(rubric["schema"]) is not int or rubric["schema"] != 1
            or rubric["kind"] != "holdout-rubric"):
        raise ValueError("invalid rubric")
    for field in ("examiner", "expertise", "sampling"):
        learning_core.checked(rubric[field], 1024)
    if rubric["examiner"] != packet["author"]:
        raise ValueError("rubric examiner must match declared question author")
    items = rubric["items"]
    if not isinstance(items, list) or len(items) != len(questions):
        raise ValueError("rubric must cover every question")
    for row in items:
        if not isinstance(row, dict) or set(row) != {"id", "rationale", "source", "rights", "rights_reference"}:
            raise ValueError("invalid rubric item")
        learning_core.checked(row["id"], 128)
        for field in ("rationale", "source", "rights_reference"):
            learning_core.checked(row[field], 1024)
        if row["rights"] not in RIGHTS:
            raise ValueError("unrecognized declared source rights")
    if [r["id"] for r in items] != [q["id"] for q in questions]:
        raise ValueError("rubric coverage or order mismatch")
    scopes = Counter((q["language"], q["task"]) for q in questions)
    report = {"schema": 1, "kind": POLICY["kind"], "policy_sha256": commitment(POLICY),
              "question_sha256": qpin, "answer_key_sha256": apin,
              "rubric_sha256": commitment(rubric), "lesson_head": lesson_head,
              "question_count": len(questions),
              "by_scope": [{"language": lang, "task": task, "count": n}
                           for (lang, task), n in sorted(scopes.items())],
              "decision": "prepared_for_human_review",
              "review_required": ["examiner_independence", "language_expertise",
                                  "source_rights", "label_correctness_and_ambiguity",
                                  "contamination_and_sampling", "nonce_randomness_and_secrecy",
                                  "independent_pin_custody_and_order"],
              "examiner_independence_verified": False, "source_rights_verified": False,
              "nonce_randomness_verified": False, "competence_attestation": "not_performed",
              "authorization": "none", "activated": False, "promoted": False,
              "privacy": "local_only; commitments_are_not_anonymization"}
    return dict(report, report_sha256=commitment(report))


def run(question_file, answer_file, rubric_file, lesson_head):
    return prepare(immune.read_candidate(question_file), immune.read_candidate(answer_file),
                   immune.read_candidate(rubric_file), lesson_head)


def fixtures():
    core, packet, key = holdout.fixtures()
    # Deterministic NON-SECRET test fixture; never use for a real exam.
    key = dict(key, nonce="ab"*32)
    rubric = {"schema": 1, "kind": "holdout-rubric", "examiner": packet["author"],
              "expertise": "synthetic, no expertise attestation", "sampling": "synthetic demonstration",
              "items": [{"id": q["id"], "rationale": "synthetic scoring fixture",
                         "source": "synthetic author", "rights": "original",
                         "rights_reference": "synthetic example"} for q in packet["questions"]]}
    return core, packet, key, rubric


def demo():
    core, packet, key, rubric = fixtures()
    prepared = prepare(packet, key, rubric, core.head)
    predicted = holdout.predict(core, packet, prepared["question_sha256"],
                                prepared["answer_key_sha256"], core.head)
    graded = holdout.grade(packet, prepared["question_sha256"], predicted, predicted["report_sha256"],
                           key, prepared["answer_key_sha256"], core.head)
    return {"mode": "synthetic", "preflight": prepared, "grade": graded}
