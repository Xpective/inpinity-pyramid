"""Private paired trial of a restricted German negative-object sense hypothesis."""
from collections import Counter

from knowledge import holdout, immune, learning_core, practice, role_holdout, syntax_contrast
from pyramid_language import commitment


POLICY = dict(kind="role-transfer-de-v36", parent=commitment(role_holdout.POLICY),
              variant="v12 plus unique negative object keine to eine",
              baseline="v12", max_packets=128, independent_exam=False)


def tokens(sentence):
    return learning_core.context("intent", "de", "", sentence)[1]


def exclusions(home, folder):
    blocked = set()
    packets = [p for name in ("role-exams", "role-transfer")
               for p in (home / name).glob("*") if p.is_dir() and p != folder]
    exercises = list((home / "role-practice").glob("*.json"))
    if len(packets) + len(exercises) > POLICY["max_packets"]:
        raise ValueError("too many prior packets to screen")
    def exclude(items):
        for q in items:
            if q["language"] != "de":
                continue
            blocked.add(tokens(q["sentence"]))
            if q.get("task", "sense") == "sense":
                positive = projection(q)
                if positive:
                    blocked.add(tokens(positive))

    for p in packets:
        manifest = immune.read_candidate(p / "manifest.json")
        questions = holdout.questions_of(immune.read_candidate(p / "questions.json"),
                                         manifest["question_sha256"])
        exclude(questions)
    for file in exercises:
        exclude(practice.contexts(immune.read_candidate(file)))
    return blocked


def projection(q):
    text = q["sentence"]
    words = tokens(text)
    focus = learning_core.context("sense", "de", q["word"], text)[0][2]
    if len(words) == 5 and words[3:] == ("keine", focus) and len(text.split()) == 5:
        parts = text.split()
        if parts[3].lower() == "keine":
            parts[3] = "eine"
            return " ".join(parts)


def screen(core, questions, reviews, excluded):
    for q in questions:
        positive = projection(q)
        variants = [q] + ([dict(q, sentence=positive)] if positive else [])
        role_holdout.screen(core, variants, reviews)
        if any(tokens(v["sentence"]) in excluded for v in variants):
            raise ValueError("sentence or projection overlaps another exam or practice packet")


def extend(conn, core, questions, rows):
    for q, row in zip(questions, rows):
        row["v36"] = dict(row["v12"])
        row["trial"] = "control"
        text = projection(q)
        if not text or row["v12"]["reason"] != "negation_scope":
            continue
        parsed = syntax_contrast.analyze(conn, q["word"], q["sentence"], {})
        if (parsed["status"] != "case_hypothesis" or parsed["negation_markers"] != ["keine"]
                or parsed["readings"][0]["focus_role"] != "object"):
            continue
        other = syntax_contrast.analyze(conn, q["word"], text, {})
        if other["status"] != "case_hypothesis" or other["readings"] != parsed["readings"]:
            continue
        trial = role_holdout.predict(conn, core, [dict(q, sentence=text)])[0]
        row.update(trial="negative_object", projection_sha256=commitment(trial),
                   projection_reason=trial["v12"]["reason"])
        if trial["v12"]["answer"] is not None:
            row["v36"] = dict(answer=trial["v12"]["answer"], reason="projected_sense")


def score(rows, labels):
    result = role_holdout.score(rows, labels)
    totals = Counter()
    gained, regressed, changed, new_errors = [], [], [], []
    for i, row in enumerate(rows, 1):
        expected = labels[row["id"]]
        before, after = row["v12"]["answer"], row["v36"]["answer"]
        outcome = ("correct_abstention" if expected is None else "missed_answer") if after is None else (
            "correct_answer" if after == expected else "wrong_answer")
        totals[outcome] += 1
        if before != after:
            changed.append(i)
            if after == expected:
                gained.append(i)
            if before == expected:
                regressed.append(i)
            if outcome == "wrong_answer":
                new_errors.append(i)
    result["counts"]["v36"] = {k: totals[k] for k in holdout.OUTCOMES}
    result.update(trials=dict(Counter(r["trial"] for r in rows)), changed=changed,
                  gained=gained, regressed=regressed, new_wrong_answers=new_errors,
                  decision="review_errors" if new_errors else "review_gains" if gained else "no_change")
    return result
