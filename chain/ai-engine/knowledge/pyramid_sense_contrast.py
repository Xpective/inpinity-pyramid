"""Fixed, non-persistent Hebrew contrast regression; not an independent exam."""
from pathlib import Path
from knowledge import learning_core as lc, pyramid_word_senses as ws
from knowledge.pyramid_archive import checked, hash_id
from pyramid_language import commitment

WORD = "קשה"
LANGUAGE = "he"
GLOSSES = ("hard (resistant to pressure)", "hard (difficult)")
DEMO = (("האבן קשה מאוד.", 0), ("המבחן קשה מאוד.", 1))
# These are authored diagnostic cases, not a held-out corpus.
GROUPS = (
    ("near_context", (("האבן קשה.", 0), ("המבחן קשה.", 1))),
    ("unseen_neighbor", (("היהלום קשה.", 0), ("השאלה קשה.", 1),
                         ("הברזל קשה.", 0), ("התרגיל קשה.", 1))),
    ("contrast_control", (("האבן קשה להרמה.", 1),)),
)
AMBIGUOUS = "זה קשה מאוד."


def lesson(uid, sentence, label):
    return dict(id="draft-he-contrast-v1:"+uid, task="sense", language=LANGUAGE,
                word=WORD, sentence=sentence, label=label, source="local-draft-contrast-v1")


def build(core, report):
    checked(report, "report_sha256")
    if (report.get("kind") != "inpinity-pyramid-word-senses"
            or report.get("schema") != 1 or report.get("word") != WORD
            or report.get("language") != LANGUAGE or report.get("code") != "1003005"
            or report.get("lesson_head") != core.head or report.get("sentence") is not None
            or report.get("local_only") is not True
            or any(report.get(k) is not False for k in ("learning_mutated", "consensus_mutated",
                   "semantic_admitted", "source_verified", "real_payment", "reward_reserved"))):
        raise ValueError("current Hebrew sense inventory required")
    labels = []
    for gloss in GLOSSES:
        candidates = [s for s in report["candidates"] if s.get("pos") == "adj"
                      and s.get("glosses") == [gloss] and s.get("excerpt_truncated") is False]
        if len(candidates) != 1:
            raise ValueError("draft sense mapping missing or ambiguous")
        sid = candidates[0]["sense_id"]
        hash_id(sid)
        labels.append(sid)
    if len(set(labels)) != 2:
        raise ValueError("distinct sense identities required")
    before = core.state()
    # Do not let existing examples influence this fixed regression.
    seen = {(lc.lesson_key(item)[0][1], lc.lesson_key(item)[1])
            for item in core.events.values()}
    cases = []
    group_names = []
    demo = [lesson("demo-"+str(i), s, labels[k]) for i,(s,k) in enumerate(DEMO)]
    for name, rows in GROUPS:
        for i,(sentence,k) in enumerate(rows):
            cases.append(lesson(name+"-"+str(i), sentence, labels[k]))
            group_names.append(name)
    for item in demo+cases+[lesson("ambiguous", AMBIGUOUS, labels[0])]:
        scope, tokens = lc.validate(item)
        key = (scope[1], tokens)
        if key in seen or item["id"] in core.events:
            raise ValueError("draft regression overlaps existing lesson or repeats a case")
        seen.add(key)
    baseline = core.exam(cases)
    sandbox = lc.Core()
    for item in core.events.values():
        sandbox.apply(item)
    if sandbox.state() != before:
        raise ValueError("sandbox replay mismatch")
    for item in demo:
        sandbox.apply(item)
    result = sandbox.exam(cases)
    groups = []
    for name,_ in GROUPS:
        rows = []
        for i,g in enumerate(group_names):
            if g != name:
                continue
            rows.append(dict(sentence=cases[i]["sentence"], expected=cases[i]["label"],
                             baseline=baseline["results"][i], temporary=result["results"][i]))
        def counts(which):
            predictions = [r[which] for r in rows]
            correct = sum(p["correct"] for p in predictions)
            abstained = sum(p["answer"] is None for p in predictions)
            return dict(correct=correct, wrong=len(rows)-correct-abstained, abstained=abstained)
        groups.append(dict(name=name, cases=rows, baseline=counts("baseline"), temporary=counts("temporary")))
    ambiguous = sandbox.predict("sense", LANGUAGE, WORD, AMBIGUOUS)
    if core.state() != before:
        raise ValueError("original memory changed")
    r = dict(schema=1, kind="inpinity-pyramid-sense-contrast",
             scope="fixed authored diagnostic; not an independent benchmark",
             word=WORD, language=LANGUAGE, code=report["code"],
             sense_report_sha256=report["report_sha256"], senses=dict(zip(GLOSSES,labels)),
             original=before, temporary_lesson_count=len(sandbox.events),
             temporary_demo=demo, groups=groups,
             ambiguous=dict(sentence=AMBIGUOUS,answer=ambiguous["answer"],
                            reason=ambiguous["reason"],votes=ambiguous["votes"]),
             local_only=True, temporary_demo_only=True, learning_mutated=False,
             consensus_mutated=False, source_verified=False, real_payment=False,
             reward_reserved=False, independent_evaluation=False)
    return dict(r, report_sha256=commitment(r))


def run(home):
    home = Path(home)
    path = home/"learning-core"/"lessons.sqlite"
    core = lc.transact(path)[0]
    result = build(core, ws.run(home, LANGUAGE, WORD))
    if lc.transact(path)[0].state() != result["original"]:
        raise ValueError("persistent memory changed during diagnostic")
    return result
