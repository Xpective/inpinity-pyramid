"""Advisory project requirements derived from the existing skill tree."""
from knowledge import skill_tree
from pyramid_language import commitment

PROJECTS = {
    "dialog": ("linguist.sense", "linguist.intent", "scientist.evidence_appraisal"),
    "inpimage": ("mathematician.formal_logic", "scientist.replication"),
    "chain": ("architect.system_validation", "economist.risk_analysis", "guardian.constitutional_review"),
}


def review(skills, project, language, *, demo=False):
    if project not in PROJECTS or language not in skill_tree.LANGUAGES:
        raise ValueError("unknown project or language")
    nodes = {n["id"]: n for n in skills["nodes"]}
    required = {}

    def add(key):
        if key in required:
            return
        node = nodes[key]
        for parent in node["prerequisites"]:
            add(parent)
        scope = next((s for s in skills["language_scopes"]
                      if s["language"] == language and s["skill_id"] == key), None)
        required[key] = dict(skill=key, status=(scope or node)["status"],
                             counts=scope["counts"] if scope else None,
                             prerequisites=node["prerequisites"])

    for skill in (*PROJECTS[project], "guardian.integrity_review"):
        add(skill)
    evidence = skills["evidence"]
    blockers = []
    if any(row["status"] == "assessment_not_implemented" for row in required.values()):
        blockers.append("Für Fachaufgaben fehlen Prüfverfahren.")
    if any(row["status"] == "awaiting_exam" for row in required.values()):
        blockers.append("Sprachprüfung für die gewählte Sprache fehlt.")
    if evidence and not evidence["matches_current_checkpoint"]:
        blockers.append("Prüfung gehört zu einem anderen Lernstand.")
    if any(r["counts"] and (r["counts"]["wrong_answer"] or r["counts"]["missed_answer"])
           for r in required.values()):
        blockers.append("Fehler oder ausgelassene Antworten nachprüfen.")
    blockers.extend(["Unabhängige Kompetenzbestätigung fehlt.",
                     "Menschliche Projektfreigabe und Ressourcenrahmen fehlen."])
    report = dict(kind="project-review-v1", project=project, language=language,
                  mode="synthetic" if demo else "local",
                  skill_report=skills["report_sha256"], requirements=list(required.values()),
                  blockers=blockers, decision="blocked", authorization="none",
                  executed=False, competence_attestation="not_performed")
    return dict(report, report_sha256=commitment(report))
