"""Read-only explanation of lexical coverage in the fixed Hebrew diagnostic.

Never changes Core.predict, its answer, or the persistent learning store.
Coverage is not semantic verification, and all proposed labels require review.
"""
from pathlib import Path
from knowledge import learning_core as lc
from knowledge import pyramid_sense_contrast as sc, pyramid_word_senses as ws
from pyramid_language import commitment


def inspect(core, language, word, sentence):
    scope, tokens = lc.context("sense", language, word, sentence)
    raw = core.predict("sense", language, word, sentence)
    query = set(tokens) - {scope[2]}
    # Report every non-focus token, including articles: this is a lexical audit,
    # not a replacement for the existing filtered prediction features.
    support = []
    known = set()
    for key in core.active:
        if key[0] != scope:
            continue
        labels = core.labels(key)
        if raw["answer"] is None or labels != {raw["answer"]}:
            continue
        words = set(key[1]) - {scope[2]}
        overlap = query & words
        if not overlap and key != (scope, tokens):
            continue
        known.update(overlap)
        support.append(dict(ids=sorted(core.active[key].values()),
                            matched_tokens=sorted(overlap),
                            uncovered_tokens=sorted(query-words)))
    support.sort(key=lambda s: (len(s["uncovered_tokens"]), s["ids"]))
    if raw["answer"] is None:
        status = "no_prediction"
    elif raw["reason"] == "recall":
        status = "exact_recall"
    elif query and support and not support[0]["uncovered_tokens"]:
        status = "single_context_coverage"
    else:
        status = "partial_context_review"
    return dict(sentence=sentence, original_answer=raw["answer"], original_reason=raw["reason"],
                review_status=status, uncovered_tokens=sorted(query-known),
                best_single_context_uncovered=support[0]["uncovered_tokens"] if support else sorted(query),
                supporting_context_count=len(support), supporting_contexts=support[:8],
                support_truncated=len(support)>8, human_review_required=True)


def build(core, senses):
    before = core.state()
    diagnostic = sc.build(core, senses)
    sandbox = lc.Core()
    for item in core.events.values():
        sandbox.apply(item)
    if sandbox.state() != before:
        raise ValueError("sandbox replay mismatch")
    for item in diagnostic["temporary_demo"]:
        sandbox.apply(item)
    groups = []
    for group in diagnostic["groups"]:
        cases = []
        for row in group["cases"]:
            evidence = inspect(sandbox, sc.LANGUAGE, sc.WORD, row["sentence"])
            if evidence["original_answer"] != row["temporary"]["answer"] or evidence["original_reason"] != row["temporary"]["reason"]:
                raise ValueError("diagnostic prediction mismatch")
            cases.append(dict(expected=row["expected"], original_correct=row["temporary"]["correct"], **evidence))
        groups.append(dict(name=group["name"], cases=cases))
    ambiguous = inspect(sandbox, sc.LANGUAGE, sc.WORD, sc.AMBIGUOUS)
    if core.state() != before:
        raise ValueError("original memory changed")
    result = dict(schema=1, kind="inpinity-pyramid-sense-context-audit",
                  policy="lexical-coverage-audit-v1", word=sc.WORD, language=sc.LANGUAGE,
                  diagnostic_sha256=diagnostic["report_sha256"], original=before,
                  groups=groups, ambiguous=ambiguous,
                  scope="fixed temporary examples; lexical coverage is not semantic understanding",
                  local_only=True, temporary_demo_only=True, learning_mutated=False,
                  prediction_policy_changed=False, consensus_mutated=False,
                  source_verified=False, real_payment=False, reward_reserved=False,
                  independent_evaluation=False)
    return dict(result, report_sha256=commitment(result))


def run(home):
    home = Path(home)
    path = home/"learning-core"/"lessons.sqlite"
    core = lc.transact(path)[0]
    result = build(core, ws.run(home, sc.LANGUAGE, sc.WORD))
    if lc.transact(path)[0].state() != result["original"]:
        raise ValueError("persistent memory changed during diagnostic")
    return result
