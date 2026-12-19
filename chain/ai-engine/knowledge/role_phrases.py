"""Look up ordered word groups in the selected V33 origin glosses."""
import re

from knowledge import role_deepen, role_gain, role_priority, semantic_bridge
from pyramid_language import commitment


POLICY = dict(kind="role-phrases-de-en-v34", parent=commitment(role_priority.POLICY),
              lengths=[2, 3], per_task=12, entries=8, order="cross-reading then cues then shortest cue span then position")


def windows(context, candidates):
    owners = {w: role_gain.ref(a) for a in candidates for w in a["exclusive"]}
    words = list(re.finditer(r"\w+(?:[-'’]\w+)*", context))
    found = {}
    for i, first in enumerate(words):
        for size in POLICY["lengths"]:
            span = words[i:i+size]
            if len(span) != size:
                continue
            if any(not context[a.end():b.start()].isspace() for a,b in zip(span, span[1:])):
                continue
            tokens = [m.group().lower() for m in span]
            if not all(re.fullmatch("[a-z]+", w) for w in tokens):
                continue
            phrase = " ".join(tokens)
            cues = sorted(set(tokens) & owners.keys())
            cross = len({owners[w] for w in cues}) > 1
            found.setdefault(phrase, dict(phrase=phrase, start=first.start(), end=span[-1].end(),
                                          cues=cues, cross_reading=cross))
    return sorted(found.values(), key=lambda w: (not w["cross_reading"], -len(w["cues"]),
                                                 w["phrase"].count(" ") if w["cues"] else 0,
                                                 w["start"], w["end"]))


def inspect(db, context, candidates, cache):
    options = windows(context, candidates)
    checked = []
    for window in options[:POLICY["per_task"]]:
        phrase = window["phrase"]
        cap = POLICY["entries"]
        if phrase not in cache:
            cache[phrase] = semantic_bridge.lookup(db, phrase, "en", cap+1)
        entries = cache[phrase]
        hits = [dict(source=e["source"], line=e["line"]) for e in entries[:cap]
                if e["word"] == phrase and e["pos"] == "noun"]
        if hits or window["cross_reading"] or len(entries) > cap:
            checked.append(dict(window, noun_entries=hits, truncated=len(entries) > cap))
    return dict(checked=min(len(options), POLICY["per_task"]),
                skipped=max(0, len(options)-POLICY["per_task"]), findings=checked)


def build(db, queue, expanded, gain, contexts, *, cache=None):
    role_gain.check(queue, role_priority.POLICY)
    role_gain.check(expanded, role_deepen.POLICY)
    role_gain.check(gain, role_gain.POLICY)
    if (queue["gain_sha256"] != gain["report_sha256"]
            or gain["deepen_sha256"] != expanded["report_sha256"]):
        raise ValueError("different phrase review inputs")
    groups = {(r["term"], r["group"], r["middle"]):r for r in expanded["rows"]}
    if cache is None:
        cache = {}
    elif cache:
        raise ValueError("expected fresh phrase cache")
    rows = []
    for task in queue["tasks"]:
        if task["kind"] not in role_priority.RULES:
            continue
        refs = task["references"]
        key = refs["term"], refs["group"], refs["middle"]
        if key not in groups or key not in contexts:
            raise ValueError("missing phrase context")
        context = contexts[key]
        result = inspect(db, context, groups[key]["cue_candidates"], cache)
        rows.append(dict(**refs, task_id=task["id"], flags=task["flags"], limits=task["limits"],
                         context_sha256=commitment(context), **result))
    findings = [f for row in rows for f in row["findings"]]
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                priority_sha256=queue["report_sha256"], lookup_sha256=commitment(cache),
                lesson_head=queue["lesson_head"], link_head=queue["link_head"],
                budget=queue["budget"], selected_role_tasks=len(rows), lookups=len(cache),
                noun_matches=sum(bool(f["noun_entries"]) for f in findings),
                cross_reading_matches=sum(bool(f["noun_entries"]) and f["cross_reading"] for f in findings),
                rows=rows, scope="selected_english_origin_glosses", decision="human_review_required",
                requires_human_review=True, alignment_verified=False, source_verified=False,
                source_independence_verified=False, independent_exam=False, authorization="none",
                automatic_learning=False, activated=False, executed=False, privacy="local_only")
    return dict(body, report_sha256=commitment(body))
