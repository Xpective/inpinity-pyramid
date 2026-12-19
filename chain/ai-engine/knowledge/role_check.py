"""Read-only partner sensitivity and optional extra lexical evidence for V12."""
from contextlib import closing
import sqlite3

from knowledge import learned_contrast, learning_core, role_meaning, syntax_review
from pyramid_language import commitment

POLICY = dict(kind="role-check-de-v13", parent=commitment(role_meaning.POLICY),
              cues=commitment(learned_contrast.POLICY), min_extra_contexts=2,
              sensitivity="omit_each_partner_from_role_counts")


def omissions(evidence):
    usable = [e for e in evidence if e["role_match"] != "opposite"]
    partners = {e["partner"] for e in usable}
    anchors = {e["partner"] for e in usable if e["role_match"] == "unique"}
    rules = role_meaning.POLICY
    for partner in sorted(partners):
        total, unique = len(partners - {partner}), len(anchors - {partner})
        yield dict(removed=partner, remaining=total, unambiguous=unique,
                   sufficient=total >= rules["min_partners"] and unique >= rules["min_unique_roles"])


def extra_groups(core, prior, word, hit):
    used = {uid for e in prior["evidence"] for uid in e["ids"]}
    return [ids for ids in hit["evidence"] if not used.intersection(ids)
            and prior["syntax"]["verb"] not in learning_core.context(
                "sense", "de", word, core.events[ids[0]]["sentence"])[1]]


def check(core, prior, word, sentence, cue):
    scope, tokens = learning_core.context("sense", "de", word, sentence)
    term = None
    if cue is not None:
        term = learning_core.context("sense", "de", cue, cue)[0][2]
        if not cue.isalpha() or term in tokens or term in learned_contrast.STOP:
            raise ValueError("--cue must be a new content word outside the sentence")
    proposal = prior["suggestion"]
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                lesson_head=core.head, review_head=prior["review_head"],
                v12_sha256=prior["report_sha256"], v12_reason=prior["reason"],
                v12_suggestion=proposal, suggestion=None, omissions=[], cue=term,
                cue_evidence=None, activated=False, independent_exam=False,
                requires_human_review=True, source_verified=False, contains_local_text=True)

    def finish(reason):
        body["reason"] = reason
        return dict(body, report_sha256=commitment(body))

    if not proposal:
        return finish("v12_abstained")
    trials = body["omissions"] = list(omissions(prior["evidence"]))
    stable = body["role_counts_stable"] = bool(trials) and all(t["sufficient"] for t in trials)
    if term:
        # Keep V2 exclusions for shared or conflicted words. Count only
        # normalized contexts outside the role evidence and its verb.
        model = learned_contrast.build(core)[scope[2]]
        hit = model["cues"].get(term)
        if not hit or model["conflicts"]:
            return finish("no_exclusive_cue")
        groups = extra_groups(core, prior, word, hit)
        body["cue_evidence"] = dict(label=hit["label"], contexts=len(groups), ids=groups)
        if len(groups) < POLICY["min_extra_contexts"]:
            return finish("insufficient_extra_contexts")
        if hit["label"] != proposal["label"]:
            return finish("opposing_cue")
        body["suggestion"] = proposal
        return finish("cue_supported_hypothesis")
    if not stable:
        body["question"] = f"Welcher weitere Hinweis klärt die Bedeutung von „{word}“ in „{sentence}“?"
        return finish("partner_sensitive")
    body["suggestion"] = proposal
    return finish("role_counts_stable")


def run(path, db, args):
    if not args.word or not args.sentence:
        raise ValueError("--role-check requires --word and --sentence")
    core = learning_core.transact(path, expected=args.expected)[0]
    head, events = syntax_review.ledger(path.with_name("syntax-reviews.sqlite"))
    with closing(sqlite3.connect(db.resolve().as_uri() + "?mode=ro", uri=True)) as conn:
        conn.execute("BEGIN")
        prior = role_meaning.report(core, conn, args.word, args.sentence, head, events)
    return check(core, prior, args.word, args.sentence, args.cue)
