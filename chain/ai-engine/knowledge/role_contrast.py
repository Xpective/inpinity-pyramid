"""Review positions in a restricted German clause pattern."""
from contextlib import closing
import re
import sqlite3

from knowledge import expanded_contrast as v5, learned_contrast, learning_core, sense_graph
from knowledge.semantic_bridge import lookup
from pyramid_language import commitment

POLICY = dict(kind="role-contrast-de-v6", parent=commitment(v5.POLICY),
              position="article noun verb article noun", min_partners=2,
              left="der die das ein eine".split(), right="den die das einen eine".split(),
              max_contexts=128, max_entries=20)
PROBES = ["Die Katze jagt eine Maus.", "Die Maus jagt die Katze.",
          "Der Grafiker benutzt eine Maus.", "Die Katze jagt keine Maus."]


def frame(sentence, key, entries):
    (_, _, focus), tokens = key
    if len(tokens) != 5 or not re.fullmatch(r"[^\W\d_]+(?: +[^\W\d_]+){4}\.?", sentence):
        return None
    a, left, verb, b, right = tokens
    if a not in POLICY["left"] or b not in POLICY["right"] or focus not in (left, right):
        return None
    if not all(any(e["pos"] == pos for e in entries(term))
               for term, pos in ((left, "noun"), (verb, "verb"), (right, "noun"))):
        return None
    return dict(verb=verb, position="before" if focus == left else "after",
                partner=right if focus == left else left)


def report(core, db, word, sentence):
    key = learning_core.context("sense", "de", word, sentence)
    prev = v5.compare(core, db, word, sentence)["v5"]
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY), lesson_head=core.head,
                query_sha256=prev["query_sha256"], v5_sha256=prev["report_sha256"],
                v5_reason=prev["reason"], learned=prev["learned"], frame=None, evidence=[],
                suggestion=None, activated=False, requires_human_review=True, independent_exam=False)
    cache = {}

    def entries(term):
        if term not in cache:
            cache[term] = lookup(db, term, "de", POLICY["max_entries"] + 1)
        return cache[term]

    def finish(reason):
        body.update(reason=reason, dictionary_sha256=commitment(cache))
        return dict(body, report_sha256=commitment(body))

    if prev["reason"] not in ("no_dictionary_path", "dictionary_hypothesis", "pivot_hypothesis"):
        return finish(prev["reason"])
    query = body["frame"] = frame(sentence, key, entries)
    if not query:
        return finish("unsupported_frame")
    contexts = sorted(k for k in core.active if k[0] == key[0])
    if len(contexts) > POLICY["max_contexts"]:
        return finish("context_limit")
    opposite = 0
    for other in contexts:
        if len(other[1]) != 5 or other[1][2] != query["verb"]:
            continue
        ids = sorted(core.active[other].values())
        parsed = [frame(core.events[i]["sentence"], other, entries) for i in ids]
        if not all(parsed):
            continue
        pattern = parsed[0]
        if pattern["position"] != query["position"]:
            opposite += 1
            continue
        labels = core.labels(other)
        if len(labels) != 1:
            return finish("review_conflicts")
        body["evidence"].append(dict(partner=pattern["partner"], ids=ids, label=next(iter(labels))))
    if any(len(rows) > POLICY["max_entries"] for rows in cache.values()):
        return finish("entry_limit")
    body["opposite_contexts"] = opposite
    partners = {e["partner"] for e in body["evidence"]}
    body["distinct_partners"] = len(partners)
    if not partners and opposite:
        return finish("opposite_position_only")
    labels = {e["label"] for e in body["evidence"]}
    if len(labels) > 1:
        return finish("competing_labels")
    if len(partners) < POLICY["min_partners"]:
        return finish("need_distinct_partners")
    if query["partner"] in partners:
        return finish("known_partner")
    label = next(iter(labels))
    if prev["suggestion"] and prev["suggestion"]["label"] != label:
        return finish("competing_labels")
    hits = learned_contrast.evaluate(core, learned_contrast.build(core), word, sentence)["hits"]
    if any(hit["label"] != label for hit in hits.values()):
        return finish("competing_labels")
    senses = {n["id"]: n for n in sense_graph.graph(entries(key[0][2]))["nodes"]
              if n["kind"] == "sense"}
    if label not in senses:
        return finish("review_dictionary_drift")
    body["suggestion"] = dict(label=label, glosses=senses[label]["sense"].get("glosses", [])[:3])
    return finish("position_hypothesis")


def run(core, path, word, sentence):
    with closing(sqlite3.connect(path.resolve().as_uri() + "?mode=ro", uri=True)) as db:
        db.execute("BEGIN")
        if word is None and sentence is None:
            rows = []
            for text in PROBES:
                r = report(core, db, "Maus", text)
                rows.append(dict(sentence=text, reason=r["reason"], frame=r["frame"],
                                 partners=r.get("distinct_partners"), v2_answered=r["learned"] is not None,
                                 suggestion=r["suggestion"] and r["suggestion"]["glosses"],
                                 report_sha256=r["report_sha256"]))
            return dict(kind=POLICY["kind"], mode="known_development_cases", lesson_head=core.head,
                        activated=False, independent_exam=False, rows=rows)
        if not word or not sentence:
            raise ValueError("--roles needs both --word and --sentence or neither")
        return report(core, db, word, sentence)
