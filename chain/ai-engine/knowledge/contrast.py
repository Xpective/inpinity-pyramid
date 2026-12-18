"""Read-only, authored German cue comparison. No policy activation."""
from collections import defaultdict
import json

from knowledge import learning_core, practice, word_dna
from pyramid_language import commitment


def load(data):
    def read(name):
        return json.loads((data / name).read_text(encoding="utf-8"))

    packet = read("practice_de_v1.json")
    rows = {r["id"]: r for r in practice.contexts(packet)}
    cues = read("contrast_de_v1.json")
    if set(cues) != set(rows) or any(r["language"] != "de" for r in rows.values()):
        raise ValueError("practice and cue inventory differ")
    return rows, cues


WEAK = frozenset("auf in im an am mit unter neben aus von zu zum zur sich seiner seinen seinem seine sein ist sind hat haben".split())


def compare(core, rows, cues, word, sentence):
    scope, words = learning_core.context("sense", "de", word, sentence)
    base = core.predict("sense", "de", word, sentence)
    groups = {}
    hits = {}
    for uid, row in rows.items():
        key = learning_core.context("sense", "de", row["word"], row["sentence"])
        if key[0] != scope:
            continue
        labels = core.labels(key)
        groups[uid] = next(iter(labels)) if len(labels) == 1 else None
        overlap = set(words).intersection(word_dna.tokens(cues[uid])) - {scope[2]}
        if overlap:
            hits[uid] = sorted(overlap)
    # For Leiter, nominative masculine can challenge a ladder clue.
    # Case ambiguity prevents the article alone from selecting a sense.
    if (scope[2] == "leiter" and words[:2] == ("der", "leiter")
            and "leiter-tool" in hits):
        hits.setdefault("leiter-person", []).append("der Leiter (Satzanfang)")
    candidate = None
    if base["reason"] in ("recall", "conflict"):
        candidate, reason = base["answer"], base["reason"]
    elif len(groups) != 2 or None in groups.values():
        reason = "missing_or_conflicting_pair"
    elif len(set(groups.values())) != 2:
        reason = "same_label_review_pair"
    elif len(hits) > 1:
        reason = "competing_cues"
    elif not hits:
        reason = "no_content_cue"
    else:
        candidate, reason = groups[next(iter(hits))], "authored_cue"
    matches = sorted({m for s in base["support"] for m in s["matches"]})
    weak_only = bool(matches) and all(m.partition(":")[2] in WEAK for m in matches)
    return dict(baseline=base["answer"], baseline_reason=base["reason"],
                matches=matches, weak_only=weak_only,
                candidate=candidate, reason=reason, hits=hits, anchors=groups)


def report(core, data, word=None, sentence=None):
    rows, cues = load(data)
    body = dict(kind="contrast-de-v1", lesson_head=core.head, activated=False,
                policy_sha256=commitment(["contrast-de-v1", rows, cues, sorted(WEAK)]), independent_exam=False)
    if word is not None or sentence is not None:
        if not word or not sentence:
            raise ValueError("provide both --word and --sentence")
        body.update(query_sha256=commitment([word, sentence]),
                    result=compare(core, rows, cues, word, sentence))
    else:
        cases = json.loads((data / "contrast_development_v1.json").read_text(encoding="utf-8"))
        seen = {words for (task, lang, focus), words in core.active if lang == "de"}
        counts = defaultdict(lambda: dict(correct=0, wrong=0, abstained=0))
        details = []
        for number, (uid, text) in enumerate(cases, 1):
            focus = rows[uid]["word"]
            _, words = learning_core.context("sense", "de", focus, text)
            if words in seen:
                raise ValueError("development sentence already trained or duplicated")
            seen.add(words)
            result = compare(core, rows, cues, focus, text)
            if result["reason"] in ("missing_or_conflicting_pair", "same_label_review_pair"):
                raise ValueError("review both practice labels for " + focus + ": " + result["reason"])
            entry = dict(number=number, target=uid, matches=result["matches"],
                         hits=result["hits"], reason=result["reason"], weak_only=result["weak_only"])
            for policy in ("baseline", "candidate"):
                answer = result[policy]
                status = ("abstained" if answer is None else
                          "correct" if answer == result["anchors"][uid] else "wrong")
                counts[policy][status] += 1
                entry[policy] = status
            details.append(entry)
        body.update(mode="known_development_cases", cases_sha256=commitment(cases),
                    counts=dict(counts),
                    weak_only_cases=[r["number"] for r in details if r["weak_only"]],
                    competing_cases=[r["number"] for r in details if r["reason"] == "competing_cues"],
                    details=details)
    return dict(body, report_sha256=commitment(body))
