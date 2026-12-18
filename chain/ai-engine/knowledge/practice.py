"""Bounded dictionary-backed practice; only an explicit dialog confirmation writes."""
from collections import Counter
from pathlib import Path
from tempfile import TemporaryDirectory

from knowledge import dialog, immune, learning_core, skill_tree
from pyramid_language import commitment


POLICY = {"schema": 1, "kind": "inpinity-dictionary-practice",
          "task": "sense", "max_contexts": 20,
          "selection": "explicit-new-context-only", "write": "existing-confirmed-dialog"}
STATES = ("ready_for_review", "already_labeled", "lesson_conflict", "no_candidates")


def contexts(packet):
    if (not isinstance(packet, dict) or set(packet) != {"schema", "kind", "contexts"}
            or type(packet["schema"]) is not int or packet["schema"] != 1
            or packet["kind"] != "dictionary-practice"):
        raise ValueError("invalid practice packet")
    items = packet["contexts"]
    if not isinstance(items, list) or not 1 <= len(items) <= POLICY["max_contexts"]:
        raise ValueError("expected 1 to 20 practice contexts")
    ids, seen = set(), set()
    for item in items:
        if not isinstance(item, dict) or set(item) != {"id", "language", "word", "sentence"}:
            raise ValueError("invalid practice context; no answer fields allowed")
        uid = learning_core.checked(item["id"], 128)
        if item["language"] not in skill_tree.LANGUAGES:
            raise ValueError("unsupported practice language")
        key = learning_core.context("sense", item["language"], item["word"], item["sentence"])
        if uid in ids or key in seen:
            raise ValueError("duplicate practice ID or normalized context")
        ids.add(uid)
        seen.add(key)
    return items


def prepare(core, packet, lookup):
    items = contexts(packet)
    rows = []
    for index, item in enumerate(items, 1):
        args = item["language"], item["word"], item["sentence"]
        key = learning_core.context("sense", *args)
        labels = core.labels(key)
        prediction = core.predict("sense", *args)
        row = dict(item, number=index, prediction_reason=prediction["reason"],
                   candidate_count=None, dictionary_sha256=None)
        if len(labels) > 1:
            row["status"] = "lesson_conflict"
        elif labels:
            row["status"] = "already_labeled"
        else:
            try:
                report = lookup(*args)
            except ValueError as exc:
                # The existing Word DNA lookup fails closed for these
                # lexical/context conditions. Other failures must propagate.
                issues = {"missing lexical evidence": "missing_lexical_evidence",
                          "unknown surface": "unknown_surface",
                          "context repeats a source example": "source_example_overlap"}
                if str(exc) not in issues:
                    raise
                row["status"] = "no_candidates"
                row["candidate_count"] = 0
                row["dictionary_issue"] = issues[str(exc)]
            else:
                row["candidate_count"] = len(report["candidates"])
                row["dictionary_sha256"] = commitment(report)
                row["status"] = "ready_for_review" if report["candidates"] else "no_candidates"
        rows.append(row)
    totals = Counter(r["status"] for r in rows)
    body = {"schema": 1, "kind": POLICY["kind"], "policy_sha256": commitment(POLICY),
            "packet_sha256": commitment(packet), "lesson_head": core.head,
            "lesson_version": len(core.events), "contexts": rows,
            "counts": {s: totals[s] for s in STATES},
            "decision": "human_selection_required", "automatic_learning": False,
            "competence_attestation": "not_performed", "authorization": "none",
            "activated": False, "promoted": False,
            "privacy": "local_only; contains_training_contexts"}
    return dict(body, plan_sha256=commitment(body))


def review(path, lookup, plan, number, plan_pin, source, read=input, write=print):
    if (plan_pin != plan["plan_sha256"]
            or commitment({k: v for k, v in plan.items() if k != "plan_sha256"}) != plan_pin):
        raise ValueError("practice plan changed; inspect a fresh plan")
    learning_core.checked(source, 128)
    if type(number) is not int or not 1 <= number <= len(plan["contexts"]):
        raise ValueError("practice context number out of range")
    task = plan["contexts"][number-1]
    if task["status"] != "ready_for_review":
        raise ValueError("context not eligible for new lesson")
    args = task["language"], task["word"], task["sentence"]
    before = learning_core.transact(path, expected=plan["lesson_head"])[0]
    if before.labels(learning_core.context("sense", *args)):
        raise ValueError("context already labeled")

    def guarded(language, word, sentence):
        if (language, word, sentence) != args:
            raise ValueError("practice context changed")
        data = lookup(language, word, sentence)
        if commitment(data) != task["dictionary_sha256"]:
            raise ValueError("dictionary changed; inspect a fresh plan")
        return data

    write("Training context (not a holdout): " + dialog.display(task["sentence"]))
    try:
        dialog.turn(path, guarded, source, *args, read, write,
                    lesson_only=True, expected=before.head)
    except (EOFError, KeyboardInterrupt):
        write("Lernrunde beendet.")
    after = learning_core.transact(path)[0]
    return {"schema": 1, "kind": "practice-review", "plan_sha256": plan_pin,
            "context_number": number, "lesson_version_before": len(before.events),
            "lesson_version_after": len(after.events), "lesson_head_before": before.head,
            "lesson_head_after": after.head, "decision": "review_finished",
            "automatic_learning": False, "competence_attestation": "not_performed",
            "authorization": "none", "activated": False, "promoted": False,
            "privacy": "local_only; commitments_are_not_anonymization"}


def run(path, lookup, packet_file, expected=None, number=None, plan_pin=None, source=None):
    if number is None and (plan_pin is not None or source is not None):
        raise ValueError("review requires context number")
    if number is not None and (plan_pin is None or source is None):
        raise ValueError("review requires plan pin and source")
    packet = immune.read_candidate(packet_file)
    plan = prepare(learning_core.transact(path, expected=expected)[0], packet, lookup)
    if number is None:
        return plan
    return review(path, lookup, plan, number, plan_pin, source)


def fixtures():
    packet = {"schema": 1, "kind": "dictionary-practice", "contexts": [
        {"id": "p1", "language": "de", "word": "Bank", "sentence": "Auf der Bank sitzen wir"},
        {"id": "p2", "language": "de", "word": "Bank", "sentence": "Die Bank vergibt Kredite"}]}
    def lookup(language, word, sentence):
        candidates = [dict(sense=sid, pos="noun", overlap=[], origin={"line": i}, glosses=[sid])
                      for i, sid in enumerate(("Sitzplatz", "Geldinstitut"), 1)]
        return dict(candidates=candidates, dna_sha256="a"*64,
                    raw_example_suggestion=None, example_suggestion=None)
    return packet, lookup


def demo():
    packet, lookup = fixtures()
    with TemporaryDirectory() as work:
        path = Path(work) / "lessons.sqlite"
        for number, answer in ((1, "1"), (2, "2")):
            plan = prepare(learning_core.transact(path)[0], packet, lookup)
            replies = iter((answer, "ja"))
            review(path, lookup, plan, number, plan["plan_sha256"], "synthetic-reviewer",
                   read=lambda _: next(replies), write=lambda _: None)
        core = learning_core.transact(path)[0]
        final = prepare(core, packet, lookup)
        predictions = [core.predict("sense", "de", "Bank", sentence)["answer"]
                       for sentence in ("Auf der Bank sitzen Kinder", "Die Bank vergibt Darlehen")]
        return {"mode": "synthetic", "lesson_version": len(core.events),
                "counts": final["counts"], "example_predictions": predictions,
                "competence_attestation": "not_performed", "authorization": "none"}
