"""Opt-in conditional Curiosity plan backed by a reproducible V9 review."""
from contextlib import closing
import sqlite3

from knowledge import curiosity, syntax_contrast as syntax, syntax_questions as questions
from knowledge import syntax_review as review
from pyramid_language import commitment

POLICY = dict(kind="reviewed-syntax-de-v10", parent=commitment(questions.POLICY),
              ledger=review.START, transfer="same_missing_entry", subject="exact_query")


def replay(conn, source, target, events):
    row = target["rows"][0]
    original = row["syntax"]
    source_tasks = {t["id"]: t for t in review.review_tasks(source)}
    latest = {(e["scope"], e["source"]): e for e in events}
    cache, checks = {}, []
    result = original
    query = commitment([source["word"], source["rows"][0]["sentence"]])
    for task in review.review_tasks(target):
        uid, refs = task["id"], task["refs"]
        record = dict(id=uid, kind=task["kind"], applied=False)
        checks.append(record)
        prior = source_tasks.get(uid)
        if prior is None:
            record["status"] = "no_matching_question"
            continue
        status, answers = review.active(events, prior, source["report_sha256"])
        record["status"] = status
        if status != "recorded":
            continue
        if any(e["query"] != query or e["kind"] != task["kind"] for e in answers):
            record["status"] = "recheck"
            continue
        value = answers[0]["answer"]
        if value == "unbestimmt":
            record["status"] = "uncertain"
            continue
        if task["kind"] == "dictionary_check" and refs["reason"] == "missing_entry":
            local, _ = review.active(events, task, target["report_sha256"])
            if local not in ("open", "recorded"):
                record["status"] = local
                continue
            if value != refs["expected"] or any(
                    e["question"] == uid and e["answer"] != value for e in latest.values()):
                record["status"] = "conflicting_review"
                continue
            cache[refs["term"]] = [dict(pos=value)]
        elif (task["kind"] == "case_choice" and task["scope"] == prior["scope"]
              and value in task["options"]):
            result = dict(original, status="declared_reading",
                          readings=[r for r in original["readings"] if r["subject"] == value])
        else:
            continue  # Free text is a note, never a resolution.
        record.update(applied=True, answer=value)
    if cache:
        result = syntax.analyze(conn, target["word"], row["sentence"], cache)
    return rebuild(target, result), dict(original=original, conditional_replay=result, checks=checks,
                       source_evidence=source["report_sha256"], source_verified=False,
                       requires_human_review=True)


def rebuild(target, result):
    row = target["rows"][0]
    conditional = dict(target, rows=[dict(row, syntax=result)])
    return questions.questions(conditional)


def plan(core, graph, path, db, args):
    if not args.word or not args.sentence or not args.reviewed_from.strip():
        raise ValueError("--reviewed-from requires a source sentence, --word and --sentence")
    head, events = review.ledger(path.with_name("syntax-reviews.sqlite"))
    with closing(sqlite3.connect(db.resolve().as_uri() + "?mode=ro", uri=True)) as conn:
        conn.execute("BEGIN")
        source = syntax.inspect_query(core, conn, args.word, args.reviewed_from)
        target = source if args.reviewed_from == args.sentence else syntax.inspect_query(
            core, conn, args.word, args.sentence)
        tasks, detail = replay(conn, source, target, events)
    detail.update(head=head, version=len(events))
    metadata = dict(syntax_sha256=target["report_sha256"], syntax_candidates=len(tasks),
                    mode="conditional_local_query", review=detail, independent_exam=False,
                    contains_local_text=True, omitted_lessons=target["omitted"])
    return curiosity._plan(core, graph, args.limit, args.minutes, tasks, POLICY, metadata)
