"""Diagnostic case assignments under a German active transitive clause assumption."""
from contextlib import closing
import re
import sqlite3

from knowledge import learning_core, role_contrast as v6
from knowledge.semantic_bridge import lookup
from pyramid_language import commitment

POLICY = dict(kind="syntax-contrast-de-v7", parent=commitment(v6.POLICY),
              assumption="singular_active_nominative_accusative",
              nominative="der die das ein eine kein keine".split(),
              accusative="den die das einen eine keinen keine".split(),
              negatives="kein keine keinen nicht".split(), max_entries=20)
PROBES = v6.PROBES + ["Der Hund jagt die Maus.", "Die Maus jagt der Hund.",
                      "Die Maus jagt den Hund.", "Der Lehrer benutzt eine Maus."]


def analyze(db, word, sentence, cache):
    (_, _, focus), tokens = learning_core.context("sense", "de", word, sentence)
    neg = [t for t in tokens if t in POLICY["negatives"]]
    result = dict(negation_markers=neg, readings=[], issues=[])
    if len(tokens) == 6 and tokens[3] == "nicht":
        tokens = tokens[:3] + tokens[4:]
    if (len(tokens) != 5 or focus not in (tokens[1], tokens[4])
            or not re.fullmatch(r"[^\W\d_]+(?: +[^\W\d_]+){4,5}\.?", sentence)):
        return dict(result, status="unsupported_shape")
    a, left, verb, b, right = tokens
    result.update(verb=verb, position="before" if focus == left else "after")
    for term, pos in ((left, "noun"), (verb, "verb"), (right, "noun")):
        if term not in cache:
            cache[term] = lookup(db, term, "de", POLICY["max_entries"] + 1)
        rows = cache[term]
        found = sorted({e["pos"] for e in rows if isinstance(e["pos"], str)})
        if len(rows) > POLICY["max_entries"] or pos not in found:
            reason = "entry_limit" if len(rows) > POLICY["max_entries"] else (
                "missing_pos" if rows else "missing_entry")
            result["issues"].append(dict(term=term, expected=pos, found=found, reason=reason))
    if result["issues"]:
        return dict(result, status="check_dictionary")
    articles = set(POLICY["nominative"] + POLICY["accusative"])
    if a not in articles or b not in articles:
        return dict(result, status="unsupported_determiner")
    for subject, nom, obj, acc in ((left, a, right, b), (right, b, left, a)):
        if nom in POLICY["nominative"] and acc in POLICY["accusative"]:
            result["readings"].append(dict(subject=subject, object=obj,
                                            focus_role="subject" if focus == subject else "object"))
    status = ("case_mismatch", "case_hypothesis", "ambiguous_case")[len(result["readings"])]
    return dict(result, status=status)


def run(core, path, word, sentence):
    with closing(sqlite3.connect(path.resolve().as_uri() + "?mode=ro", uri=True)) as db:
        db.execute("BEGIN")
        return inspect_query(core, db, word, sentence)


def inspect_query(core, db, word, sentence):
    if (word is None) != (sentence is None):
        raise ValueError("--syntax requires both --word and --sentence or neither")
    batch = word is None
    if batch:
        word = "Maus"
    cache, rows, practice = {}, [], []
    for text in PROBES if batch else [sentence]:
        syntax = analyze(db, word, text, cache)
        prior = v6.report(core, db, word, text)
        rows.append(dict(sentence=text, syntax=syntax, v6_reason=prior["reason"],
                         v6_glosses=prior["suggestion"] and prior["suggestion"]["glosses"],
                         v6_sha256=prior["report_sha256"]))
    scope = learning_core.context("sense", "de", word, word)[0]
    verbs = {r["syntax"].get("verb") for r in rows}
    keys = sorted(k for k in core.active if k[0] == scope and len(k[1]) == 5 and k[1][2] in verbs)
    limit = v6.POLICY["max_contexts"]
    for key in keys[:limit]:
        texts = sorted({core.events[i]["sentence"] for i in core.active[key].values()})
        checks = [analyze(db, word, text, cache) for text in texts]
        practice.append(dict(verb=key[1][2], partner=key[1][1] if key[1][4] == scope[2] else key[1][4],
                             statuses=sorted({c["status"] for c in checks}),
                             issues=[issue for c in checks for issue in c["issues"]]))
    body = dict(kind=POLICY["kind"], assumption=POLICY["assumption"], policy_sha256=commitment(POLICY),
                lesson_head=core.head, dictionary_sha256=commitment(cache), word=word, rows=rows,
                lesson_checks=practice, omitted=max(0, len(keys)-limit), activated=False,
                independent_exam=False, requires_human_review=True)
    return dict(body, report_sha256=commitment(body))
