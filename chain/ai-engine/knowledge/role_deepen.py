"""One extra read-only pass over incomplete English sense comparisons."""
from collections import Counter
from knowledge import curiosity, role_continuity as rc, role_definitions, semantic_bridge
from pyramid_language import commitment


POLICY = dict(kind="role-deepen-de-en-v31", parent=commitment(rc.POLICY),
              entries=24, senses=64, glosses=6, chars=4096, minutes=5,
              priority=["check_negation", "incomplete", "competing_cues", "no_distinct_cue"])


def rank(row):
    cues = sum(len(a["exclusive"]) for a in row["alternatives"])
    return (POLICY["priority"].index(row["status"]), -cues, -len(row["context"]),
            row["term"], row["group"])


def inspect(row, candidate, lookup, contexts=None):
    term, middle = row["term"], row["middle"]
    origins = lookup(term)
    entry = next(e for e in origins if e["source"] == candidate["source"] and e["line"] == candidate["line"])
    i, j = candidate["references"][0]
    context = entry["senses"][i]["glosses"][j]
    if context[:role_definitions.POLICY["preview"]] != row["context"]:
        raise ValueError("definition preview changed")
    cap = POLICY["chars"]
    limits = set()
    if len(context) > cap:
        limits.add("context")
    context = context[:cap]
    if contexts is not None:
        contexts[term, row["group"], middle] = context
    records = lookup(middle)
    if len(records) > POLICY["entries"]:
        limits.add("entries")
    old = {(a["source"], a["line"], a["sense"]): a["ends"] for a in row["alternatives"]}
    readings = {}
    markers = []
    for entry in records[:POLICY["entries"]]:
        if entry["pos"] != "noun" or entry["word"] != middle:
            continue
        if len(entry["senses"]) > POLICY["senses"]:
            limits.add("senses")
        for index, sense in enumerate(entry["senses"][:POLICY["senses"]]):
            if sense.get("form_of") or sense.get("alt_of") or "form-of" in (sense.get("tags") or []):
                continue
            key = entry["source"], entry["line"], index
            texts = sense.get("glosses") or []
            if not isinstance(texts, list) or not texts:
                limits.add("missing_gloss")
                continue
            if len(texts) > POLICY["glosses"]:
                limits.add("glosses")
            selected = []
            for g, text in enumerate(texts[:POLICY["glosses"]]):
                if not isinstance(text, str) or not text.strip():
                    limits.add("missing_gloss")
                    continue
                if len(text) > cap:
                    limits.add("characters")
                selected.append(text[:cap])
                found = sorted(rc.tokens(text[:cap]) & rc.NEGATIVE)
                if found:
                    markers.append(dict(source=key[0], line=key[1], sense=index, gloss=g, words=found))
            readings[key] = selected, old.get(key, [])
    if old.keys() - readings.keys():
        limits.add("missing_reading")
    result = rc.compare(term, middle, context, readings, bool(limits), full_context=True)
    hits = [a for a in result["alternatives"] if a["exclusive"]]
    return dict(term=term, middle=middle, group=row["group"], before=row["status"],
                after=result["status"], added_senses=len(readings.keys()-old.keys()),
                added_characters=len(context)-len(row["context"]), limits=sorted(limits),
                context_markers=sorted(rc.tokens(context) & rc.NEGATIVE),
                reading_markers=markers, cue_candidates=hits,
                status_changed=row["status"] != result["status"])


def build(db, definitions, paths, baseline, limit, minutes, *, contexts=None):
    curiosity.validate_budget(limit, minutes)
    if (baseline.get("policy_sha256") != POLICY["parent"]
            or baseline.get("report_sha256") != commitment({k:v for k,v in baseline.items() if k != "report_sha256"})
            or paths["definitions_sha256"] != definitions["report_sha256"]
            or definitions["report_sha256"] != commitment({k:v for k,v in definitions.items() if k != "report_sha256"})
            or rc.role_convergence.build(paths)["report_sha256"] != baseline["convergence_sha256"]):
        raise ValueError("changed continuity inputs")
    queue = sorted((r for r in baseline["rows"] if r["status"] in POLICY["priority"]), key=rank)
    selected = queue[:min(limit, minutes // POLICY["minutes"])]
    origins = {r["term"]: r["candidates"] for r in definitions["rows"]}
    cache = {}

    def lookup(term):
        if term not in cache:
            cache[term] = semantic_bridge.lookup(db, term, "en", POLICY["entries"]+1)
        return cache[term]

    rows = [inspect(r, origins[r["term"]][r["group"]-1], lookup, contexts) for r in selected]
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                continuity_sha256=baseline["report_sha256"], lookup_sha256=commitment(cache),
                lesson_head=baseline["lesson_head"], link_head=baseline["link_head"],
                budget=dict(max_tasks=limit, max_review_minutes=minutes,
                            estimated_minutes_selected=len(rows)*POLICY["minutes"]),
                eligible=len(queue), selected=len(rows), deferred=len(queue)-len(rows),
                extra_lookups=len(cache), changed=sum(r["status_changed"] for r in rows),
                counts=dict(Counter(r["after"] for r in rows)), rows=rows,
                scope="bounded_middle_gloss_review", decision="human_review_required",
                requires_human_review=True, alignment_verified=False, source_verified=False,
                automatic_learning=False, activated=False, independent_exam=False, privacy="local_only")
    return dict(body, report_sha256=commitment(body))
