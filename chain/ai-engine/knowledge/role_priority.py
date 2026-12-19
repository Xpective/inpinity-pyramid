"""Opt-in joint Curiosity queue for local tasks and V32 sense reviews."""
from knowledge import curiosity, learning_core, links, role_gain
from pyramid_language import commitment


# Ordered by review urgency. Existing inference and integrity tasks come first.
RULES = {
    "role_cue_loss": (74, 10, "Warum ist der bisherige Hinweis nicht mehr eindeutig?"),
    "role_competition": (73, 10, "Bilden die Hinweise einen Ausdruck oder stützen sie verschiedene Lesarten?"),
    "role_negation": (72, 5, "Welche Aussage und welche Lesart betrifft die Verneinung?"),
    "role_overlap": (65, 5, "Passt die Lesart im vollständigen Kontext?"),
    "role_incomplete": (61, 5, "Welche fehlende Textstelle oder Lesart lässt sich gezielt nachprüfen?"),
    "role_external": (55, 10, "Welches unabhängige Beispiel trennt die Lesarten?"),
}
POLICY = dict(kind="role-priority-de-en-v33", parent=commitment(role_gain.POLICY),
              curiosity=commitment(curiosity.POLICY), rules=RULES,
              precedence=list(RULES), unit="one task per selected V32 group")


def classify(row):
    if row["lost"]:
        return "role_cue_loss"
    if row["newly_competing"] or row["after"] == "competing_cues":
        return "role_competition"
    if row["marker_locations"] or row["after"] == "check_negation":
        return "role_negation"
    if row["after"] == "review_overlap":
        return "role_overlap"
    if row["after"] == "incomplete":
        return "role_incomplete"
    return "role_external"


def build(core, graph, gain, limit=12, minutes=60):
    role_gain.check(gain, role_gain.POLICY)
    if gain["lesson_head"] != core.head or gain["link_head"] != graph.head:
        raise ValueError("review checkpoint changed")
    tasks = {}
    for row in gain["rows"]:
        refs = {k: row[k] for k in ("term", "group", "middle")}
        uid = commitment([POLICY["kind"], refs])
        if uid in tasks:
            raise ValueError("duplicate role review")
        kind = classify(row)
        priority, cost, question = RULES[kind]
        flags = [row["after"], "cue_" + row["cue_change"]]
        flags.extend("marker_" + m for m in row["marker_locations"])
        if row["newly_competing"]:
            flags.append("newly_competing")
        if row["marker_locations"] and kind != "role_negation":
            question += " " + RULES["role_negation"][2]
        tasks[uid] = dict(id=uid, kind=kind, priority=priority, estimated_review_minutes=cost,
                          question=question, references=refs, flags=sorted(flags),
                          gained=row["gained"], lost=row["lost"], limits=row["limits"],
                          requires_human_review=True)
    metadata = dict(gain_sha256=gain["report_sha256"], role_candidates=len(tasks),
                    deferred_before_gain=gain["deferred"], automatic_learning=False,
                    requires_human_review=True, authorization="none", independent_exam=False,
                    alignment_verified=False, source_verified=False, source_independence_verified=False)
    return curiosity._plan(core, graph, limit, minutes, tasks, POLICY, metadata)


def run(path, gain, limit, minutes):
    core = learning_core.transact(path, expected=gain["lesson_head"])[0]
    graph = links.load(path.with_name("links.sqlite"), expected=gain["link_head"])
    return build(core, graph, gain, limit, minutes)
