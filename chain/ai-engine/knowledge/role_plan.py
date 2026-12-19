"""Plan fresh practice from a replayed V19 analysis without consuming exam text."""
from knowledge import curiosity, role_analysis
from pyramid_language import commitment


EXERCISES = {
    "partner_sensitive": (15, "Prüfe zwei neue eindeutige Satzpartner und ein Gegenbeispiel. "
                          "Vergleiche richtige und falsche Vorschläge vor und nach der Selbstprüfung."),
    "negation_scope": (10, "Bilde zwei Satzpaare. Ändere jeweils nur die Verneinung und bewerte "
                       "Wortbedeutung und Aussage über die Handlung getrennt."),
    "need_distinct_partners": (10, "Wähle zwei neue Satzpartner für dieselbe Rolle. "
                              "Tausche danach Subjekt und Objekt mit eindeutigem Kasus."),
    "need_unambiguous_role": (10, "Vergleiche eindeutige Nominativ- und Akkusativformen "
                              "bei normaler und umgekehrter Wortstellung."),
    "ambiguous_case": (10, "Vergleiche einen mehrdeutigen Satz mit zwei eindeutigen Varianten. "
                       "Prüfe, wann eine Rückfrage nötig bleibt."),
    "check_dictionary": (5, "Prüfe den fehlenden Eintrag mit einer zweiten Quelle "
                         "und teste die Wortart an einem neuen Satz."),
}
DEFAULT = (10, "Prüfe den Bewertungsmaßstab und erstelle einen neuen Kontrastfall.")
POLICY = dict(kind="role-plan-de-v20", parent=commitment(role_analysis.POLICY),
              exercises=EXERCISES, fallback=DEFAULT, order="wrong_first_then_count_then_reason",
              controls=["correct_abstention", "errors_avoided", "correct_answer"])


def build(analysis, limit=12, minutes=60):
    curiosity.validate_budget(limit, minutes)
    tasks, controls = [], []
    for finding in analysis["findings"]:
        reason, outcome = finding["reason"], finding["outcome"]
        if outcome in POLICY["controls"]:
            controls.append(dict(outcome=outcome, reason=reason, cases=finding["cases"]))
            continue
        cost, exercise = EXERCISES.get(reason, DEFAULT)
        tasks.append(dict(outcome=outcome, reason=reason, affected_cases=finding["count"],
                          cases=finding["cases"], question=finding["question"], exercise=exercise,
                          estimated_review_minutes=cost))
    tasks.sort(key=lambda t: (t["outcome"] != "wrong_answer", -t["affected_cases"],
                              t["reason"], t["outcome"]))
    selected, deferred = [], []
    used = 0
    for rank, task in enumerate(tasks, 1):
        task["rank"] = rank
        cost = task["estimated_review_minutes"]
        if len(selected) >= limit or used + cost > minutes:
            deferred.append(rank)
            continue
        selected.append(task)
        used += cost
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                analysis_sha256=analysis["report_sha256"], lesson_head=analysis["lesson_head"],
                total=analysis["total"], candidate_count=len(tasks), deferred_ranks=deferred,
                tasks=selected, controls=controls,
                budget=dict(max_tasks=limit, max_review_minutes=minutes, estimated_minutes_selected=used),
                decision="review_plan" if selected else "budget_limited" if tasks else "no_gaps_observed",
                scope="selected_exam_only", fresh_examples_required=True,
                independent_exam=False, requires_human_review=True, authorization="none",
                automatic_learning=False, activated=False, executed=False, privacy="local_only")
    return dict(body, report_sha256=commitment(body))
