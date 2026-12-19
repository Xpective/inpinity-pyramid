"""Explain verified V17 outcomes without exporting text or answer labels."""
from collections import defaultdict

from knowledge import role_holdout
from pyramid_language import commitment


QUESTIONS = {
    "partner_sensitive": "Bleibt die Zuordnung mit weiteren eindeutigen Satzpartnern stabil, auch bei Gegenbeispielen?",
    "negation_scope": "Bleibt die Wortbedeutung bei bejahter und verneinter Handlung gleich?",
    "need_distinct_partners": "Welche neuen Satzpartner belegen dieselbe grammatische Rolle eindeutig?",
    "need_unambiguous_role": "Welche Artikel machen die Rollen in weiteren Beispielen eindeutig?",
    "ambiguous_case": "Welcher zusätzliche Kontext klärt, wer handelt?",
    "check_dictionary": "Welche Wortart oder welcher Wörterbucheintrag fehlt?",
}
POLICY = dict(kind="role-analysis-de-v19", parent=commitment(role_holdout.POLICY),
              grouping="outcome_and_decision_reason", questions=QUESTIONS)


def summarize(grade, rows, labels):
    groups = defaultdict(list)
    for number, row in enumerate(rows, 1):
        first, second = row["v12"], row["v13"]
        expected = labels[row["id"]]
        reason = first["reason"]
        if first["answer"] is None:
            outcome = "correct_abstention" if expected is None else "missed_answer"
        elif second["answer"] is None:
            reason = second["reason"]
            outcome = "correct_withheld" if first["answer"] == expected else "errors_avoided"
        else:
            outcome = "correct_answer" if second["answer"] == expected else "wrong_answer"
        groups[outcome, reason].append(number)

    findings = []
    for (outcome, reason), numbers in sorted(groups.items(), key=lambda item: (-len(item[1]), item[0])):
        entry = dict(outcome=outcome, reason=reason, count=len(numbers), cases=numbers)
        if outcome in ("correct_withheld", "missed_answer", "wrong_answer"):
            entry["question"] = QUESTIONS.get(reason, "Welche unabhängigen Beispiele prüfen diese Entscheidung?")
        findings.append(entry)
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                grade_sha256=grade["report_sha256"], prediction_sha256=grade["prediction_sha256"],
                lesson_head=grade["lesson_head"], total=grade["total"], counts=grade["counts"],
                correct_withheld=grade["correct_withheld"], errors_avoided=grade["errors_avoided"],
                findings=findings, scope="selected_exam_only", independent_exam=False,
                requires_human_review=True, authorization="none", automatic_learning=False,
                activated=False, privacy="local_only")
    return dict(body, report_sha256=commitment(body))
