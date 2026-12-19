"""Conditional sense hypotheses from V11 readings and active German lessons."""
from contextlib import closing
import sqlite3

from knowledge import expanded_contrast, learned_contrast, learning_core, review_search
from knowledge import sense_graph, syntax_contrast as syntax, syntax_review
from pyramid_language import commitment

POLICY = dict(kind="role-meaning-de-v12", parent=commitment(review_search.POLICY),
              min_partners=2, min_unique_roles=1, max_contexts=128, positive_only=True)


def report(core, conn, word, sentence, head, events):
    query = learning_core.context("sense", "de", word, sentence)
    target = syntax.inspect_query(core, conn, word, sentence)
    _, review = review_search.search(core, conn, target, events)
    reading = review["conditional_replay"]
    evidence, cache = [], {}
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY), lesson_head=core.head,
                review_head=head, syntax_sha256=target["report_sha256"], review_sha256=commitment(review),
                checks=review["checks"], syntax=reading, evidence=evidence, suggestion=None,
                activated=False, source_verified=False, independent_exam=False,
                requires_human_review=True, contains_local_text=True)

    def finish(reason):
        body.update(reason=reason, lesson_dictionary_sha256=commitment(cache))
        return dict(body, report_sha256=commitment(body))

    if reading["negation_markers"]:
        return finish("negation_scope")
    if reading["status"] not in ("case_hypothesis", "declared_reading"):
        return finish(reading["status"])
    if query in core.active:
        return finish("known_context" if len(core.labels(query)) == 1 else "review_conflicts")
    if target["omitted"] or review["search"]["deferred"]:
        return finish("incomplete_search")
    role = reading["readings"][0]["focus_role"]
    other = "subject" if role == "object" else "object"
    partner = reading["readings"][0][other]
    focus = query[0][2]
    contexts = sorted(k for k in core.active if k[0] == query[0] and len(k[1]) == 5
                      and k[1][2] == reading["verb"])
    if len(contexts) > POLICY["max_contexts"]:
        return finish("context_limit")
    for key in contexts:
        ids = sorted(core.active[key].values())
        parsed = [syntax.analyze(conn, word, core.events[i]["sentence"], cache) for i in ids]
        if any(p["negation_markers"] for p in parsed):
            continue
        if any(p != parsed[0] for p in parsed) or parsed[0]["issues"]:
            return finish("check_lesson_dictionary")
        options = parsed[0]["readings"]
        if not options:
            continue
        labels = sorted(core.labels(key))
        matches = [r for r in options if r["focus_role"] == role]
        strength = ("opposite" if not matches else "unique" if len(options) == 1 else "compatible")
        evidence.append(dict(partner=key[1][4] if key[1][1] == focus else key[1][1],
                             role_match=strength, labels=labels, ids=ids))
    usable = [e for e in evidence if e["role_match"] != "opposite"]
    partners = {e["partner"] for e in usable}
    anchors = {e["partner"] for e in usable if e["role_match"] == "unique"}
    body.update(distinct_partners=len(partners), unambiguous_partners=len(anchors))
    if any(len(e["labels"]) != 1 for e in usable):
        return finish("review_conflicts")
    labels = {e["labels"][0] for e in usable}
    if len(labels) > 1:
        return finish("competing_labels")
    if partner in partners:
        return finish("known_partner")
    if len(partners) < POLICY["min_partners"]:
        return finish("need_distinct_partners")
    if len(anchors) < POLICY["min_unique_roles"]:
        return finish("need_unambiguous_role")
    label = next(iter(labels))
    prior = expanded_contrast.compare(core, conn, word, sentence)["v5"]
    body.update(v5_sha256=prior["report_sha256"], v5_reason=prior["reason"])
    if prior["reason"] not in ("no_dictionary_path", "dictionary_hypothesis", "pivot_hypothesis"):
        return finish(prior["reason"])
    hits = learned_contrast.evaluate(core, learned_contrast.build(core), word, sentence)["hits"]
    if ((prior["suggestion"] and prior["suggestion"]["label"] != label)
            or any(hit["label"] != label for hit in hits.values())):
        return finish("competing_labels")
    senses = {n["id"]: n for n in sense_graph.graph(cache[focus])["nodes"] if n["kind"] == "sense"}
    if label not in senses:
        return finish("review_dictionary_drift")
    body["suggestion"] = dict(label=label, glosses=senses[label]["sense"].get("glosses", [])[:3])
    return finish("conditional_role_hypothesis")


def run(path, db, args):
    if not args.word or not args.sentence:
        raise ValueError("--role-meaning requires --word and --sentence")
    core = learning_core.transact(path, expected=args.expected)[0]
    head, events = syntax_review.ledger(path.with_name("syntax-reviews.sqlite"))
    with closing(sqlite3.connect(db.resolve().as_uri() + "?mode=ro", uri=True)) as conn:
        conn.execute("BEGIN")
        return report(core, conn, args.word, args.sentence, head, events)
