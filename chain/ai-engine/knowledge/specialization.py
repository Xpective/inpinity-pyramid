"""AIC-044 V1: advisory specialization plans derived from AIC-047."""
from knowledge import examiner, skill_tree
from pyramid_language import commitment


# Proposed learning goals and assessment designs, not implemented exams.
GOALS = {
    "architect.architecture_reading": ("Trace module boundaries and dependencies", "Review a frozen architecture description"),
    "architect.interface_design": ("Specify interfaces and compatibility constraints", "Independent interface contract exercise"),
    "architect.system_validation": ("Identify lifecycle and integration failure cases", "Review a reproducible integration scenario"),
    "linguist.sense": ("Distinguish meanings in new contexts", "Pinned contextual sense holdout"),
    "linguist.pos": ("Identify word classes in new contexts", "Pinned word-class holdout"),
    "linguist.intent": ("Classify sentence intent with justified abstention", "Pinned intent holdout"),
    "mathematician.arithmetic": ("Check exact arithmetic and boundary conditions", "Independent exact calculation exercise"),
    "mathematician.formal_logic": ("Distinguish valid inference from counterexample", "Independent scoped logic exercise"),
    "mathematician.proof_review": ("Check proof steps and assumptions", "Independent proof and counterproof review"),
    "scientist.evidence_appraisal": ("Distinguish observations, claims and uncertainty", "Independent evidence appraisal exercise"),
    "scientist.experiment_design": ("Specify controls, holdouts and falsifiable hypotheses", "Independent experiment design review"),
    "scientist.replication": ("Reproduce results and report deviations", "Independent frozen-artifact replication"),
    "economist.accounting": ("Reconcile balances, units and flows", "Independent synthetic ledger reconciliation"),
    "economist.economic_modeling": ("State assumptions and compare scenarios", "Independent synthetic model evaluation"),
    "economist.risk_analysis": ("Evaluate uncertainty and adverse scenarios", "Independent synthetic stress-case review"),
    "guardian.integrity_review": ("Check commitments and provenance boundaries", "Independent integrity fixture review"),
    "guardian.threat_analysis": ("Identify assets, trust boundaries and failure modes", "Independent bounded threat-model exercise"),
    "guardian.constitutional_review": ("Distinguish governance constraints from authority", "Independent hypothetical constitutional review"),
    "historian.source_criticism": ("Distinguish primary sources, claims and interpretations", "Independent source comparison"),
    "historian.chronology": ("Reconcile dates and explicit calendar assumptions", "Independent chronology exercise"),
    "historian.historical_synthesis": ("Integrate sources without hiding contradictions", "Independent historical synthesis review"),
}
TRACKS = tuple(track for track, _ in skill_tree.TRACKS)
POLICY = {"schema": 1, "kind": "inpinity-specializations", "goals": GOALS,
          "skill_policy_sha256": commitment(skill_tree.POLICY),
          "selection": "explicit-track-and-optional-linguist-language",
          "execution": "none", "authorization": "none"}


def selection(track, language):
    if track is not None and track not in TRACKS:
        raise ValueError("unknown specialization track")
    if language is not None and (track != "linguist" or language not in skill_tree.LANGUAGES):
        raise ValueError("language filter requires linguist and a supported language")


def summarize(skills, track=None, language=None):
    """Project a freshly generated local skill report, not an external credential."""
    selection(track, language)
    if set(GOALS) != {n["id"] for n in skill_tree.CATALOG}:
        raise ValueError("specialization catalog drift")
    profiles = []
    for name in TRACKS:
        if track is not None and name != track:
            continue
        nodes = [n for n in skills["nodes"] if n["track"] == name]
        plans = []
        for n in nodes:
            uid = n["id"]
            goal, assessment = GOALS[uid]
            row = {"skill_id": uid, "learning_goal": goal,
                   "proposed_assessment": assessment, "prerequisites": n["prerequisites"],
                   "assessment_available": n["assessment"] != "not_implemented",
                   "verified": False}
            if name == "linguist":
                scopes = [s for s in skills["language_scopes"] if s["skill_id"] == uid
                          and (language is None or s["language"] == language)]
                observed = [s for s in scopes if s["counts"] is not None]
                row["scope_count"] = len(scopes)
                row["evidence_scopes"] = [{"language": s["language"], "status": s["status"],
                                           "counts": s["counts"]} for s in observed]
                row["awaiting_exam_count"] = len(scopes) - len(observed)
                actions = []
                if observed:
                    actions.append("review_pinned_exam_evidence")
                if len(scopes) > len(observed):
                    actions.append("prepare_independent_holdout")
            else:
                actions = ["design_independent_assessment"]
                if n["prerequisites"]:
                    actions.append("review_prerequisite_evidence_before_advancement")
            row["suggested_actions"] = actions
            plans.append(row)
        profiles.append({"track": name, "status": "unverified_learning_profile",
                         "skills": plans, "verified_skills": 0, "credential": None})
    report = {"schema": 1, "kind": POLICY["kind"], "policy_sha256": commitment(POLICY),
              "skill_tree_sha256": skills["report_sha256"], "lesson_head": skills["lesson_head"],
              "selection": {"track": track, "language": language}, "profiles": profiles,
              "counts": {"available_tracks": len(TRACKS), "selected_tracks": len(profiles),
                         "selected_skills": sum(len(p["skills"]) for p in profiles),
                         "selected_language_scopes": sum(s.get("scope_count", 0) for p in profiles for s in p["skills"]),
                         "selected_scopes_with_evidence": sum(len(s.get("evidence_scopes", [])) for p in profiles for s in p["skills"]),
                         "verified_skills": 0, "qualified_specializations": 0},
              "decision": "human_review_of_learning_plan_required",
              "competence_attestation": "not_performed", "authorization": "none",
              "activated": False, "promoted": False, "executed": False,
              "privacy": "local_only; commitments_are_not_anonymization"}
    return dict(report, report_sha256=commitment(report))


def build(core, preflight=None, preflight_pin=None, grade=None, grade_pin=None, *, track=None, language=None):
    selection(track, language)
    return summarize(skill_tree.build(core, preflight, preflight_pin, grade, grade_pin), track, language)


def run(path, preflight_file=None, preflight_pin=None, grade_file=None, grade_pin=None,
        expected=None, *, track=None, language=None):
    selection(track, language)
    skills = skill_tree.run(path, preflight_file, preflight_pin, grade_file, grade_pin, expected)
    return summarize(skills, track, language)


def demo(track=None, language=None):
    core, _, _, _ = examiner.fixtures()
    result = examiner.demo()
    p, g = result["preflight"], result["grade"]
    return {"mode": "synthetic", "specializations": build(
        core, p, p["report_sha256"], g, g["report_sha256"], track=track, language=language)}
