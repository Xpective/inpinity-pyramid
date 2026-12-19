"""Paired German role predictions and separately pinned local grading."""
from collections import Counter
from contextlib import closing
from pathlib import Path
import sqlite3

from knowledge import holdout, immune, learning_core, role_check, role_meaning, role_review
from knowledge import syntax_contrast, syntax_review
from knowledge.evolution_dna import is_digest
from pyramid_language import commitment

DEMO = ("Der Zeichner benutzt eine Maus.", "Die Maus benutzt der Zeichner.",
        "Der Künstler benutzt eine Maus.", "Der Kater jagt eine Maus.",
        "Die Maus jagt der Kater.", "Die Maus jagt den Kater.",
        "Der Zeichner benutzt keine Maus.", "Die Hündin jagt eine Maus.")
PREVIOUS = ("Der Grafiker benutzt die Maus.", "Die Maus benutzt der Grafiker.",
            "Der Arzt benutzt eine Maus.", "Der Wolf jagt eine Maus.",
            "Der Grafiker benutzt keine Maus.")
POLICY = dict(kind="role-holdout-de-v17", parent=commitment(role_check.POLICY),
              protocol=commitment(holdout.POLICY), extra_cues=False, review_input=False,
              demo=commitment(DEMO), previous=commitment(PREVIOUS), max_cases=32)


def screen(core, questions, reviews):
    history = {learning_core.lesson_key(e)[1] for e in core.events.values() if e["language"] == "de"}
    probes = Path(__file__).resolve().parents[1] / "datasets" / "contrast_probes_de_v5.json"
    known = list(DEMO + PREVIOUS) + syntax_contrast.PROBES + [s for _, s in immune.read_candidate(probes)]
    excluded = {learning_core.context("intent", "de", "", s)[1] for s in known}
    for q in questions:
        if (q["task"], q["language"]) != ("sense", "de"):
            raise ValueError("German sense questions required")
        tokens = learning_core.context("sense", "de", q["word"], q["sentence"])[1]
        if q["id"] in core.events or tokens in history or tokens in excluded:
            raise ValueError("question overlaps lessons or development probes")
        if commitment([q["word"], q["sentence"]]) in reviews:
            raise ValueError("question overlaps a local review")


def predict(conn, core, questions):
    rows = []
    for q in questions:
        word, sentence = q["word"], q["sentence"]
        prior = role_meaning.report(core, conn, word, sentence, syntax_review.START, [])
        checked = role_check.check(core, prior, word, sentence, None)
        row = dict(id=q["id"], check_sha256=checked["report_sha256"])
        if "task" not in q:
            row["glosses"] = (prior["suggestion"] or {}).get("glosses", [])
        for name, result in (("v12", prior), ("v13", checked)):
            proposal = result["suggestion"]
            row[name] = dict(answer=proposal["label"] if proposal else None, reason=result["reason"])
        rows.append(row)
    return rows


def score(rows, labels):
    counts = {name: Counter() for name in ("v12", "v13")}
    changes = Counter()
    for row in rows:
        expected = labels[row["id"]]
        for name, totals in counts.items():
            value = row[name]["answer"]
            if value is None:
                outcome = "correct_abstention" if expected is None else "missed_answer"
            else:
                outcome = "correct_answer" if value == expected else "wrong_answer"
            totals[outcome] += 1
        first = row["v12"]["answer"]
        if first is not None and row["v13"]["answer"] is None:
            changes["correct_withheld" if first == expected else "errors_avoided"] += 1
    return dict(counts={name: {k: c[k] for k in holdout.OUTCOMES} for name, c in counts.items()},
                correct_withheld=changes["correct_withheld"], errors_avoided=changes["errors_avoided"])


def run(path, db, args, *, analyze=False, transfer=False):
    if transfer and (analyze or args.demo):
        raise ValueError("transfer requires a private exam")
    grading = (args.predictions, args.prediction_sha256, args.answers)
    if analyze and not all(grading):
        raise ValueError("analysis requires grading")
    pins = (args.questions, args.question_sha256, args.answer_sha256)
    if args.demo:
        if any(x is not None for x in pins + grading):
            raise ValueError("demo cannot use exam files or pins")
        questions = [dict(id=str(i), word="Maus", sentence=s) for i, s in enumerate(DEMO, 1)]
    else:
        if not all(pins) or not is_digest(args.expected) or not is_digest(args.answer_sha256):
            raise ValueError("require --expected, questions and both precommitted digests")
        if any(x is not None for x in grading) and not all(grading):
            raise ValueError("grading requires predictions, prediction digest and answers")
        packet = immune.read_candidate(args.questions)
        questions = holdout.questions_of(packet, args.question_sha256)
        if len(questions) > POLICY["max_cases"]:
            raise ValueError("at most 32 role cases")
    core = learning_core.transact(path, expected=args.expected)[0]
    sh, syntax = syntax_review.ledger(path.with_name("syntax-reviews.sqlite"))
    rh, roles = syntax_review.ledger(path.with_name("role-reviews.sqlite"), start=role_review.START)
    if not args.demo:
        if not transfer:
            screen(core, questions, {e["query"] for e in syntax + roles})
    if transfer:
        from knowledge import role_transfer
        folder = args.questions.parent
        role_transfer.screen(core, questions, {e["query"] for e in syntax + roles},
                             role_transfer.exclusions(folder.parent.parent, folder))
    with closing(sqlite3.connect(db.resolve().as_uri() + "?mode=ro", uri=True)) as conn:
        conn.execute("BEGIN")
        rows = predict(conn, core, questions)
        if transfer:
            role_transfer.extend(conn, core, questions, rows)
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY), lesson_head=core.head,
                syntax_head=sh, role_head=rh, question_sha256=args.question_sha256,
                answer_key_sha256=args.answer_sha256, total=len(rows), activated=False,
                automatic_learning=False, independent_exam=False, authorization="none",
                examiner_independence_verified=False, competence_attestation="not_performed",
                privacy="local_only", mode="prediction_only", rows=rows)
    if transfer:
        body.update(kind=role_transfer.POLICY["kind"], policy_sha256=commitment(role_transfer.POLICY),
                    scope="lexical_sense_only", requires_human_review=True)
    if args.demo:
        body.update(mode="development_demo", sentences=list(DEMO))
    if args.answers is not None:
        holdout.require_pin(body, args.prediction_sha256, "replayed prediction")
        submitted = immune.read_candidate(args.predictions)
        if commitment(submitted) != commitment(dict(body, report_sha256=args.prediction_sha256)):
            raise ValueError("saved predictions differ from replay")
        labels = holdout.answers_of(immune.read_candidate(args.answers), args.answer_sha256,
                                    args.question_sha256, questions, require_nonce=True)
        if any(v is not None and not is_digest(v) for v in labels.values()):
            raise ValueError("expected dictionary sense IDs or null")
        body.pop("rows")
        scores = role_transfer.score(rows, labels) if transfer else score(rows, labels)
        body.update(mode="graded", prediction_sha256=args.prediction_sha256, **scores)
    report = dict(body, report_sha256=commitment(body))
    if analyze:
        from knowledge import role_analysis
        return role_analysis.summarize(report, rows, labels)
    return report
