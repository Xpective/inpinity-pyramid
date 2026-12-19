"""Read-only comparison of selected V15 answers, grouped by verb and focus role."""
from collections import defaultdict
from contextlib import closing
import sqlite3
from types import SimpleNamespace

from knowledge import learning_core, role_questions, role_review, syntax_review
from pyramid_language import commitment

POLICY = dict(kind="role-compare-de-v16", parent=commitment(role_review.POLICY),
              max_queries=12, min_partners=2, scope="selected_queries_only")


def summarize(key, entries, unresolved):
    partners, sources, cues, labels, contexts, lessons = set(), set(), set(), set(), set(), set()
    support = opposition = uses = 0
    for number, partner, prior, review in entries:
        reason = review["reason"]
        if reason not in ("cue_supported_hypothesis", "opposing_cue"):
            continue
        labels.add(prior["suggestion"]["label"])
        sources.update(a["source"] for a in review["answers"])
        cues.add(review["answers"][0]["answer"].split(":", 1)[1])
        for group in review["cue_evidence"]["ids"]:
            contexts.add(tuple(sorted(group)))
            uses += 1
        for item in prior["evidence"]:
            if item["role_match"] != "opposite":
                lessons.update(item["ids"])
        if reason == "opposing_cue":
            opposition += 1
        else:
            support += 1
            partners.add(partner)
    blocked = any(r["status"] in ("recheck", "disagreement") for _, _, _, r in entries)
    if blocked or unresolved:
        decision = "review_required"
    elif opposition or len(labels) > 1:
        decision = "counterevidence"
    elif not support:
        decision = "no_support"
    elif len(partners) < POLICY["min_partners"]:
        decision = "need_distinct_partners"
    else:
        decision = "repeated_support"
    return dict(verb=key[0], focus_role=key[1], queries=[e[0] for e in entries],
                supporting_queries=support, opposing_queries=opposition,
                supporting_partners=sorted(partners), distinct_source_names=len(sources),
                cues=sorted(cues), role_labels=sorted(labels), distinct_role_lesson_ids=len(lessons),
                distinct_cue_contexts=len(contexts), reused_cue_contexts=uses-len(contexts),
                decision=decision)


def run(path, db, args):
    sentences = args.sentence
    if not 2 <= len(sentences) <= POLICY["max_queries"] or len(set(sentences)) != len(sentences):
        raise ValueError("provide 2–12 distinct sentences")
    core = learning_core.transact(path, expected=args.expected)[0]
    syntax_head, events = syntax_review.ledger(path.with_name("syntax-reviews.sqlite"))
    store = path.with_name("role-reviews.sqlite")
    head, records = syntax_review.ledger(store, start=role_review.START)
    rows, groups = [], defaultdict(list)
    with closing(sqlite3.connect(db.resolve().as_uri() + "?mode=ro", uri=True)) as conn:
        conn.execute("BEGIN")
        for number, sentence in enumerate(sentences, 1):
            query = SimpleNamespace(word=args.word, sentence=sentence, source=None, history=False)
            _, prior, report = role_questions.inspect(core, conn, syntax_head, events, args.word, sentence)
            result = role_review.evaluate(core, prior, report, query, head, records)
            row = dict(number=number, query=result["query"], status=result["status"],
                       reason=result["reason"], v15_sha256=result["report_sha256"])
            rows.append(row)
            if not prior["suggestion"]:
                continue
            syntax = prior["syntax"]
            reading = syntax["readings"][0]
            role = reading["focus_role"]
            partner = reading["subject" if role == "object" else "object"]
            row.update(partner=partner, verb=syntax["verb"], focus_role=role)
            groups[syntax["verb"], role].append((number, partner, prior, result))
    # A stale query can lose its parse entirely. Do not silently drop it.
    unresolved = [r["number"] for r in rows if "verb" not in r
                  and r["status"] in ("recheck", "disagreement")]
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY), scope=POLICY["scope"],
                lesson_head=core.head, syntax_head=syntax_head, role_head=head, rows=rows,
                unassigned_review_required=unresolved,
                groups=[summarize(k, groups[k], unresolved) for k in sorted(groups)],
                automatic_learning=False, activated=False, requires_human_review=True,
                source_independence_verified=False, independent_exam=False, contains_local_text=True)
    return dict(body, report_sha256=commitment(body))
