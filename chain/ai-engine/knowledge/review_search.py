"""Find reproducible V9 queries without retaining additional local text."""
from contextlib import closing
import sqlite3

from knowledge import curiosity, learning_core, reviewed_syntax as v10
from knowledge import syntax_contrast as syntax, syntax_review as review
from pyramid_language import commitment

POLICY = dict(kind="review-search-de-v11", parent=commitment(v10.POLICY),
              probes=commitment(syntax.PROBES), max_queries=12,
              origins=["target", "probe", "active_lesson"])


def catalog(core, word, sentence):
    scope = learning_core.context("sense", "de", word, sentence)[0]
    texts = {sentence: "target"}
    for text in syntax.PROBES:
        texts.setdefault(text, "probe")
    for key in sorted(core.active):
        if key[0] == scope:
            for index in sorted(core.active[key].values()):
                texts.setdefault(core.events[index]["sentence"], "active_lesson")
    return {commitment([word, text]): (text, origin) for text, origin in texts.items()}


def search(core, conn, target, events):
    word, sentence = target["word"], target["rows"][0]["sentence"]
    known = catalog(core, word, sentence)
    tasks = review.review_tasks(target)
    wanted = {t["id"] for t in tasks}
    matches = {e["query"] for e in events if e["question"] in wanted}
    candidates = [q for q in known if q in matches]
    limit = POLICY["max_queries"]
    trace = dict(matched_queries=len(matches), unavailable=len(matches - known.keys()),
                 deferred=max(0, len(candidates)-limit), inspected=[])
    original = target["rows"][0]["syntax"]
    result, cache, chosen = original, {}, {}
    for q in candidates[:limit]:
        text, origin = known[q]
        source = target if origin == "target" else syntax.inspect_query(core, conn, word, text)
        _, detail = v10.replay(conn, source, target, events)
        trace["inspected"].append(dict(query=q, origin=origin, evidence=detail["source_evidence"],
                                       checks=detail["checks"]))
        by_id = {c["id"]: c for c in detail["checks"]}
        for task in tasks:
            check = by_id[task["id"]]
            uid = task["id"]
            if check["status"] == "no_matching_question":
                continue
            if uid in chosen and (chosen[uid]["applied"] or not check["applied"]):
                continue
            chosen[uid] = dict(check, query=q, origin=origin)
            if check["applied"]:
                if task["kind"] == "dictionary_check":
                    cache[task["refs"]["term"]] = [dict(pos=check["answer"])]
                else:
                    result = detail["conditional_replay"]
    if cache:
        result = syntax.analyze(conn, word, sentence, cache)
    checks = [chosen.get(t["id"], dict(id=t["id"], kind=t["kind"], status="no_replayable_source",
                                      applied=False)) for t in tasks]
    return v10.rebuild(target, result), dict(original=original, conditional_replay=result,
        checks=checks, search=trace, source_verified=False, requires_human_review=True)


def plan(core, graph, path, db, args):
    if not args.word or not args.sentence:
        raise ValueError("--auto-review requires --word and --sentence")
    head, events = review.ledger(path.with_name("syntax-reviews.sqlite"))
    with closing(sqlite3.connect(db.resolve().as_uri() + "?mode=ro", uri=True)) as conn:
        conn.execute("BEGIN")
        target = syntax.inspect_query(core, conn, args.word, args.sentence)
        tasks, detail = search(core, conn, target, events)
    detail.update(head=head, version=len(events))
    metadata = dict(syntax_sha256=target["report_sha256"], syntax_candidates=len(tasks),
                    mode="automatic_local_lookup", review=detail, independent_exam=False,
                    contains_local_text=True, omitted_lessons=target["omitted"])
    return curiosity._plan(core, graph, args.limit, args.minutes, tasks, POLICY, metadata)
