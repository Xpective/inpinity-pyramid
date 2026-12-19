"""Ask for missing context without treating retrieved associations as observations."""
from contextlib import closing
import sqlite3

from knowledge import learned_contrast, learning_core, role_check, role_meaning
from knowledge import sense_graph, syntax_contrast, syntax_review
from pyramid_language import commitment

POLICY = dict(kind="role-questions-de-v14", parent=commitment(role_check.POLICY),
              syntax=commitment(syntax_contrast.POLICY), max_candidates=128,
              ranking="contexts_desc_then_token", max_options=2)


def options(core, conn, prior, word, sentence):
    scope, tokens = learning_core.context("sense", "de", word, sentence)
    model = learned_contrast.build(core)[scope[2]]
    if model["conflicts"]:
        return [], "review_conflicts"
    minimum = role_check.POLICY["min_extra_contexts"]
    candidates = [(term, hit) for term, hit in model["cues"].items()
                  if term not in tokens and term.isalpha() and len(term) <= 100
                  and hit["contexts"] >= minimum]
    if len(candidates) > POLICY["max_candidates"]:
        return [], "candidate_limit"
    senses = {n["id"]: n["sense"].get("glosses", [])[:3]
              for n in sense_graph.query(conn, scope[2], "de")["nodes"] if n["kind"] == "sense"}
    choices = []
    for term, hit in candidates:
        label = hit["label"]
        if not senses.get(label):
            continue
        groups = role_check.extra_groups(core, prior, word, hit)
        # Exclude V7-style verb slots and marked negatives from question examples.
        examples = []
        for ids in groups:
            _, words = learning_core.context("sense", "de", word, core.events[ids[0]]["sentence"])
            if any(w in syntax_contrast.POLICY["negatives"] for w in words):
                continue
            if len(words) == 5 and words[2] == term and scope[2] in (words[1], words[4]):
                continue
            examples.append(ids)
        if len(examples) >= minimum:
            choices.append(dict(cue=term, label=label, glosses=senses[label],
                                contexts=len(examples), example_ids=examples[:2],
                                agrees=label == prior["suggestion"]["label"]))
    choices.sort(key=lambda c: (-c["contexts"], c["cue"]))
    pair = [next((c for c in choices if c["agrees"] == side), None) for side in (True, False)]
    if not all(pair):
        return [], "need_contrasting_contexts"
    return sorted(pair, key=lambda c: c["cue"]), "ask_context"


def prepare(path, db, args):
    word, sentence = args.word, args.sentence
    if not word or not sentence:
        raise ValueError("--role-questions requires --word and --sentence")
    core = learning_core.transact(path, expected=args.expected)[0]
    head, events = syntax_review.ledger(path.with_name("syntax-reviews.sqlite"))
    with closing(sqlite3.connect(db.resolve().as_uri() + "?mode=ro", uri=True)) as conn:
        conn.execute("BEGIN")
        return inspect(core, conn, head, events, word, sentence)


def inspect(core, conn, head, events, word, sentence):
    choices, question = [], None
    prior = role_meaning.report(core, conn, word, sentence, head, events)
    baseline = role_check.check(core, prior, word, sentence, None)
    reason = baseline["reason"]
    if reason == "partner_sensitive":
        choices, reason = options(core, conn, prior, word, sentence)
        question = baseline["question"]
        if choices:
            a, b = (c["cue"] for c in choices)
            question = (f"Was ist mit „{word}“ in „{sentence}“ gemeint? "
                        f"Spielt „{a}“ oder „{b}“ im Kontext eine Rolle, "
                        "passen beide Hinweise oder keiner? Auch „unklar“ ist möglich.")
    elif reason == "v12_abstained":
        if prior["reason"] == "negation_scope":
            question = f"Was wird in „{sentence}“ verneint?"
        elif prior["reason"] == "ambiguous_case":
            question = f"Wer handelt in „{sentence}“? Ist das ohne weiteren Kontext entscheidbar?"
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY), lesson_head=core.head,
                review_head=head, v13_sha256=baseline["report_sha256"], v13_reason=baseline["reason"],
                v12_reason=prior["reason"], reason=reason, question=question, options=choices,
                suggestion=baseline["suggestion"], observed_cue=None, activated=False,
                requires_human_review=True, independent_exam=False, source_verified=False,
                contains_local_text=True)
    return core, prior, dict(body, report_sha256=commitment(body))


def run(path, db, args):
    return prepare(path, db, args)[2]
