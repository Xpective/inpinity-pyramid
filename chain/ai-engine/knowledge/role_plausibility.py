"""Read-only review triage for reproduced V21 exercises, not a world model."""
from collections import defaultdict

from knowledge import immune, practice, role_check, role_exercises, role_meaning
from pyramid_language import commitment


QUESTIONS = {
    "review_sense": "Welche Bedeutung von Maus ist in diesem Zusammenhang gemeint?",
    "clarify_context": "Geht es um ein Eingabegerät, ein Versuchstier oder etwas anderes?",
    "compare_negation": "Was wird verneint und bleibt die Bedeutung von Maus dabei gleich?",
    "check_event": "In welcher Situation würde die Maus diesen Partner tatsächlich jagen?",
    "check_reversal": "Gibt es einen Beleg für diese Jagdrichtung oder ist sie nur ein Rollentausch?",
    "resolve_conflict": "Welche widersprüchlichen Hinweise oder Lektionen müssen geprüft werden?",
    "check_evidence": "Welche weiteren Belege fehlen für diese Rollenverteilung?",
}
CONFLICTS = ("review_conflicts", "competing_labels", "review_dictionary_drift")
POLICY = dict(kind="role-plausibility-de-v22", parent=commitment(role_exercises.POLICY),
              questions=QUESTIONS, conflicts=CONFLICTS, scope="template_and_lesson_checks")


def classify(slot, syntax, reason):
    if reason in CONFLICTS:
        return "resolve_conflict"
    if syntax["negation_markers"]:
        return "compare_negation"
    if slot == "contrast":
        return "clarify_context"
    if slot == "swap":
        return "check_reversal" if syntax["readings"][0]["focus_role"] == "object" else "check_event"
    if reason != "conditional_role_hypothesis":
        return "check_evidence"
    return "review_sense"


def report(conn, core, head, events, plan, file, items, groups, digest):
    packet = immune.read_candidate(file)
    if practice.contexts(packet) != items:
        raise ValueError("practice packet differs from V21 replay; check budget, dictionary and exam history")
    rows, buckets = [], defaultdict(list)
    for group in groups:
        for number, role in zip(group["numbers"], group["roles"], strict=True):
            item = items[number-1]
            word, text = item["word"], item["sentence"]
            prior = role_meaning.report(core, conn, word, text, head, events)
            syntax = prior["syntax"]
            if (syntax["status"] != "case_hypothesis" or len(syntax["readings"]) != 1
                    or syntax["readings"][0]["focus_role"] != role):
                raise ValueError("exercise role changed")
            check = role_check.check(core, prior, word, text, None)
            category = classify(group["slot"], syntax, prior["reason"])
            buckets[category].append(number)
            reading = syntax["readings"][0]
            rows.append(dict(number=number, sentence=text, subject=reading["subject"],
                             object=reading["object"], paired_with=[i for i in group["numbers"] if i != number],
                             negation=syntax["negation_markers"], review=category,
                             v12_reason=prior["reason"], v13_reason=check["reason"],
                             check_sha256=check["report_sha256"]))
    if [r["number"] for r in rows] != list(range(1, len(items)+1)):
        raise ValueError("incomplete group coverage")
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                lesson_head=core.head, plan_sha256=plan["report_sha256"],
                packet_sha256=commitment(packet), dictionary_sha256=digest, total=len(rows),
                reviews=[dict(kind=k, numbers=v, question=QUESTIONS[k]) for k,v in sorted(buckets.items())],
                rows=rows, decision="human_review_required", plausibility_verified=False,
                automatic_learning=False, activated=False, independent_exam=False,
                requires_human_review=True, privacy="local_only")
    return dict(body, report_sha256=commitment(body))
