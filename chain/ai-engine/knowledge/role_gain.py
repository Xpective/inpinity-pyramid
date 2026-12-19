"""Measure changes in visible exclusive cues without selecting a sense."""
from collections import Counter

from knowledge import role_continuity, role_deepen
from pyramid_language import commitment


POLICY = dict(kind="role-gain-de-en-v32", parent=commitment(role_deepen.POLICY),
              unit="term/group/middle", cue="source/line/sense/token",
              rule="compare exclusive cues independently of review status")

QUESTIONS = {
    "check_negation": "Welche Lesart oder Aussage betrifft die Verneinung?",
    "competing_cues": "Gehören die Hinweise zu einem gemeinsamen Ausdruck?",
    "no_distinct_cue": "Welches unabhängige Beispiel trennt die Lesarten?",
    "incomplete": "Welche Lesarten oder Textstellen fehlen noch?",
    "review_overlap": "Passt die vorgeschlagene Lesart zum vollständigen Kontext?",
}


def ref(item):
    return item["source"], item["line"], item["sense"]


def cues(items):
    return {(ref(a), word) for a in items for word in a["exclusive"]}


def compare(old, new):
    before = cues(old["alternatives"])
    after = cues(new["cue_candidates"])
    previous = {r for r, _ in before}
    current = {r for r, _ in after}
    markers = {ref(m) for m in new["reading_markers"]}
    origins = []
    if new["context_markers"]:
        origins.append("context")
    if markers & current:
        origins.append("cue_reading")
    if markers - current:
        origins.append("other_reading")

    if before == after:
        change = "stable" if after else "none"
    elif previous and current and previous.isdisjoint(current):
        change = "shifted"
    elif before < after:
        change = "added"
    elif after < before:
        change = "lost"
    else:
        change = "mixed"

    return dict(term=new["term"], group=new["group"], middle=new["middle"],
                before=old["status"], after=new["after"], cue_change=change,
                added_senses=new["added_senses"], added_characters=new["added_characters"],
                gained=sorted(w for _, w in after-before), lost=sorted(w for _, w in before-after),
                newly_competing=len(current) > 1 and len(previous) <= 1,
                marker_locations=origins, limits=new["limits"], question=QUESTIONS[new["after"]])


def check(report, policy):
    body = {k:v for k,v in report.items() if k != "report_sha256"}
    if (body.get("kind") != policy["kind"] or body.get("policy_sha256") != commitment(policy)
            or report.get("report_sha256") != commitment(body)):
        raise ValueError("changed review report")


def build(baseline, expanded):
    check(baseline, role_continuity.POLICY)
    check(expanded, role_deepen.POLICY)
    if (expanded["continuity_sha256"] != baseline["report_sha256"]
            or any(expanded[k] != baseline[k] for k in ("lesson_head", "link_head"))):
        raise ValueError("different continuity replay")
    queue = sorted((r for r in baseline["rows"] if r["status"] in role_deepen.POLICY["priority"]),
                   key=role_deepen.rank)
    budget = expanded["budget"]
    n = min(len(queue), budget["max_tasks"], budget["max_review_minutes"] // role_deepen.POLICY["minutes"])
    if n != len(expanded["rows"]) or expanded["selected"] != n:
        raise ValueError("changed review selection")
    rows = []
    for old, new in zip(queue, expanded["rows"]):
        if any(old[k] != new[k] for k in ("term", "group", "middle")) or old["status"] != new["before"]:
            raise ValueError("different review group")
        rows.append(compare(old, new))
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                continuity_sha256=baseline["report_sha256"], deepen_sha256=expanded["report_sha256"],
                lesson_head=baseline["lesson_head"], link_head=baseline["link_head"],
                budget=budget, selected=n, deferred=len(queue)-n, extra_lookups=expanded["extra_lookups"],
                rows_with_more_data=sum(bool(r["added_senses"] or r["added_characters"]) for r in rows),
                status_changes=sum(r["before"] != r["after"] for r in rows),
                newly_competing=sum(r["newly_competing"] for r in rows),
                cue_changes=dict(Counter(r["cue_change"] for r in rows)),
                review_candidates=sum(r["after"] == "review_overlap" for r in rows), rows=rows,
                scope="selected_visible_cue_changes", decision="human_review_required",
                requires_human_review=True, alignment_verified=False, source_verified=False,
                source_independence_verified=False, automatic_learning=False,
                activated=False, independent_exam=False, privacy="local_only")
    return dict(body, report_sha256=commitment(body))
