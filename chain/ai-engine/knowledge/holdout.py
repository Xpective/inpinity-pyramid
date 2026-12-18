"""Two-stage local holdout protocol for the existing context learner.

Pinned questions and a sealed answer-key commitment precede prediction.
Grading is separate. This does not authenticate examiners or certify skills.
"""
from collections import Counter

from curriculum.evaluation import evaluate
from knowledge import immune, learning_core
from knowledge.evolution_dna import is_digest
from pyramid_language import commitment


POLICY = {"schema": 1, "kind": "inpinity-holdout",
          "prediction": "article-filter-v2", "overlap": "all-lesson-history-exact-normalized-sentence",
          "scoring": "exact-label-or-explicit-abstention", "authorization": "none"}
QUESTION_FIELDS = {"id", "task", "language", "word", "sentence"}
OUTCOMES = ("correct_answer", "wrong_answer", "missed_answer", "correct_abstention")


def require_pin(obj, expected, name):
    if not is_digest(expected) or commitment(obj) != expected:
        raise ValueError(name + " digest mismatch")


def questions_of(packet, expected):
    require_pin(packet, expected, "questions")
    if (not isinstance(packet, dict) or set(packet) != {"schema", "kind", "exam_id", "author", "questions"}
            or type(packet["schema"]) is not int or packet["schema"] != 1
            or packet["kind"] != "holdout-questions"):
        raise ValueError("invalid question packet")
    learning_core.checked(packet["exam_id"], 128)
    learning_core.checked(packet["author"], 128)
    questions = packet["questions"]
    if not isinstance(questions, list) or not 1 <= len(questions) <= 100:
        raise ValueError("expected 1 to 100 questions")
    ids, seen = set(), set()
    for q in questions:
        if not isinstance(q, dict) or set(q) != QUESTION_FIELDS:
            raise ValueError("invalid question fields; answers must be separate")
        learning_core.checked(q["id"], 128)
        scope, words = learning_core.context(q["task"], q["language"], q["word"], q["sentence"])
        k = scope[1], words
        if q["id"] in ids or k in seen:
            raise ValueError("duplicate question or normalized sentence")
        ids.add(q["id"])
        seen.add(k)
    return questions


def predict(core, packet, question_pin, answer_pin, expected_head):
    questions = questions_of(packet, question_pin)
    if not is_digest(answer_pin):
        raise ValueError("precommitted answer-key digest required")
    if not is_digest(expected_head) or core.head != expected_head:
        raise ValueError("pinned lesson head required")
    # Include historical/superseded events, not only active examples.
    history = {(s[1], w) for s, w in
               (learning_core.lesson_key(item) for item in core.events.values())}
    for q in questions:
        s, w = learning_core.context(q["task"], q["language"], q["word"], q["sentence"])
        if (s[1], w) in history or q["id"] in core.events:
            raise ValueError("holdout overlaps lesson history")
    rows = []
    for q in questions:
        p = core.predict(q["task"], q["language"], q["word"], q["sentence"])
        rows.append({"id": q["id"], "answer": p["answer"]})
    body = {"schema": 1, "kind": "holdout-predictions",
            "policy_sha256": commitment(POLICY), "question_sha256": question_pin,
            "answer_key_sha256": answer_pin, "lesson_head": core.head,
            "lesson_version": len(core.events), "lesson_root": core.tree.root(),
            "answers": rows, "mode": "prediction_only",
            "activated": False, "promoted": False, "authorization": "none"}
    return dict(body, report_sha256=commitment(body))


def answers_of(key, answer_pin, question_pin, questions, *, require_nonce=False):
    require_pin(key, answer_pin, "answer key")
    if (not isinstance(key, dict) or set(key) not in ({"schema", "kind", "question_sha256", "answers"},
                                                            {"schema", "kind", "question_sha256", "answers", "nonce"})
            or type(key["schema"]) is not int or key["schema"] != 1
            or key["kind"] != "holdout-answer-key" or key["question_sha256"] != question_pin):
        raise ValueError("invalid answer key")
    if ("nonce" in key or require_nonce) and (not is_digest(key.get("nonce")) or key.get("nonce") == "0"*64):
        raise ValueError("answer key requires a nonzero 32-byte hexadecimal nonce")
    ids = {q["id"] for q in questions}
    labels = key["answers"]
    if not isinstance(labels, dict) or set(labels) != ids:
        raise ValueError("answer key must cover exactly the questions")
    for value in labels.values():
        if value is not None:
            learning_core.checked(value, 128)
    return labels


def grade(packet, question_pin, predictions, prediction_pin, key, answer_pin, expected_head):
    questions = questions_of(packet, question_pin)
    labels = answers_of(key, answer_pin, question_pin, questions)
    if not isinstance(predictions, dict):
        raise ValueError("invalid prediction report")
    body = {k: v for k, v in predictions.items() if k != "report_sha256"}
    require_pin(body, prediction_pin, "prediction")
    fields = {"schema", "kind", "policy_sha256", "question_sha256", "answer_key_sha256",
              "lesson_head", "lesson_version", "lesson_root", "answers", "mode",
              "activated", "promoted", "authorization"}
    if (set(body) != fields or predictions.get("report_sha256") != prediction_pin
            or type(body["schema"]) is not int or body["schema"] != 1
            or body["kind"] != "holdout-predictions" or body["mode"] != "prediction_only"
            or body["policy_sha256"] != commitment(POLICY)
            or body["question_sha256"] != question_pin or body["answer_key_sha256"] != answer_pin
            or not is_digest(expected_head) or body["lesson_head"] != expected_head
            or not is_digest(body["lesson_root"]) or type(body["lesson_version"]) is not int
            or not 0 <= body["lesson_version"] <= learning_core.LIMIT
            or body["activated"] is not False or body["promoted"] is not False
            or body["authorization"] != "none"):
        raise ValueError("incompatible prediction report")
    rows = body["answers"]
    if (not isinstance(rows, list) or len(rows) != len(questions)
            or any(not isinstance(r, dict) or set(r) != {"id", "answer"} for r in rows)
            or [r["id"] for r in rows] != [q["id"] for q in questions]):
        raise ValueError("invalid prediction coverage or order")
    answers = {}
    for r in rows:
        if r["answer"] is not None:
            answers[r["id"]] = learning_core.checked(r["answer"], 128)
    # Reuse the curriculum scorer for non-null labels. Null is an explicitly
    # expected abstention, never a missed answer counted as a correct label.
    tasks = [{"id": q["id"], "answer": labels[q["id"]]} for q in questions
             if labels[q["id"]] is not None]
    correct = {r["id"] for r in evaluate(tasks, answers)["results"] if r["correct"]}
    totals = Counter()
    groups = {}
    for q in questions:
        uid = q["id"]
        if uid in correct:
            outcome = "correct_answer"
        elif uid in answers:
            outcome = "wrong_answer"
        elif labels[uid] is None:
            outcome = "correct_abstention"
        else:
            outcome = "missed_answer"
        totals[outcome] += 1
        groups.setdefault((q["language"], q["task"]), Counter())[outcome] += 1
    counts = {k: totals[k] for k in OUTCOMES}
    report = {"schema": 1, "kind": "holdout-grade", "policy_sha256": commitment(POLICY),
              "question_sha256": question_pin, "answer_key_sha256": answer_pin,
              "prediction_sha256": prediction_pin, "lesson_head": expected_head,
              "total": len(questions), "counts": counts,
              "by_scope": [{"language": lang, "task": task, "counts": {k: c[k] for k in OUTCOMES}}
                           for (lang, task), c in sorted(groups.items())],
              "decision": "independent_review_required",
              "examiner_independence_verified": False, "competence_attestation": "not_performed",
              "authorization": "none", "activated": False, "promoted": False,
              "privacy": "local_only; commitments_are_not_anonymization"}
    return dict(report, report_sha256=commitment(report))


def run(path, question_file=None, question_pin=None, answer_pin=None,
        expected=None, prediction_file=None, prediction_pin=None, answer_file=None):
    if question_file is None:
        if any(x is not None for x in (question_pin, answer_pin, prediction_file, prediction_pin, answer_file)):
            raise ValueError("question file required")
        core = learning_core.transact(path, expected=expected)[0]
        return {"schema": 1, "kind": POLICY["kind"], "lesson_head": core.head,
                "lesson_version": len(core.events), "decision": "awaiting_external_exam",
                "competence_attestation": "not_performed", "activated": False,
                "authorization": "none"}
    packet = immune.read_candidate(question_file)
    grading = (prediction_file, prediction_pin, answer_file)
    if any(x is not None for x in grading):
        if not all(x is not None for x in grading):
            raise ValueError("grading requires prediction file, pin and answer key")
        # No model or ledger access during grading.
        return grade(packet, question_pin, immune.read_candidate(prediction_file), prediction_pin,
                     immune.read_candidate(answer_file), answer_pin, expected)
    core = learning_core.transact(path, expected=expected)[0]
    return predict(core, packet, question_pin, answer_pin, expected)


def fixtures():
    core = learning_core.Core()
    core.apply(dict(id="fixture-a", task="sense", language="de", word="Bank",
                    sentence="Auf der Bank sitzen wir", label="Sitzplatz", source="fixture"))
    packet = {"schema": 1, "kind": "holdout-questions", "exam_id": "synthetic",
              "author": "synthetic fixture", "questions": [
        dict(id="q1", task="sense", language="de", word="Bank", sentence="Auf der Bank sitzen Kinder"),
        dict(id="q2", task="sense", language="de", word="Bank", sentence="Die Bank am Fluss"),
        dict(id="q3", task="sense", language="en", word="bank", sentence="A river bank"),
        dict(id="q4", task="sense", language="en", word="bank", sentence="Bank")]}
    # q2 has no non-article feature overlap; q3 is untrained; q4 explicitly
    # ambiguous. Synthetic fixture scores are not an independent exam.
    key = {"schema": 1, "kind": "holdout-answer-key", "question_sha256": commitment(packet),
           "answers": {"q1": "Sitzplatz", "q2": "Sitzplatz", "q3": "shore", "q4": None}}
    return core, packet, key


def demo():
    core, packet, key = fixtures()
    qpin, apin = commitment(packet), commitment(key)
    predictions = predict(core, packet, qpin, apin, core.head)
    report = grade(packet, qpin, predictions, predictions["report_sha256"], key, apin, core.head)
    return {"mode": "synthetic", "predictions": predictions, "grade": report}
