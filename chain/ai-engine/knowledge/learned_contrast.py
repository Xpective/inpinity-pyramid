"""Diagnostic German sense cues from active labels only."""
from collections import defaultdict

from knowledge import learning_core
from pyramid_language import commitment

STOP = learning_core.ARTICLES["de"] | frozenset("""
auf in im an am mit unter neben aus von zu zum zur sich seiner seinen seinem seine sein ist
sind hat haben auch als für bei nach über vor hinter durch und oder aber wenn so dann dort
hier da es er sie wir ich du ihr ihre ihren ihrer ihrem mein meine meinen meiner meinem
unser unsere euer dieser diese diesen dieses diesem jeder alle war wird wurde werden hatten
nicht kein keine keinen keiner ohne noch sehr schon nur heute gestern morgen wieder
""".split())
POLICY = dict(kind="learned-contrast-de-v2", min_contexts=2, min_labels=2,
              stop=sorted(STOP), ambiguous="veto", shared="ignore")


def build(core):
    groups = defaultdict(lambda: defaultdict(list))
    for key in core.active:
        (task, lang, focus), tokens = key
        if (task, lang) != ("sense", "de"):
            continue
        labels = core.labels(key)
        # One vote per normalized sentence regardless of how many sources agreed.
        label = next(iter(labels)) if len(labels) == 1 else None
        groups[focus][label].append((set(tokens) - STOP - {focus}, sorted(core.active[key].values())))
    models = {}
    for focus, group in sorted(groups.items()):
        index = defaultdict(dict)
        for label, contexts in group.items():
            for tokens, ids in contexts:
                for token in tokens:
                    index[token].setdefault(label, []).append(ids)
        counts = {label: len(items) for label, items in sorted(
            ((k, v) for k, v in group.items() if k is not None))}
        cues = {}
        for token, votes in sorted(index.items()):
            if None in votes or len(votes) != 1:
                continue
            label, evidence = next(iter(votes.items()))
            cues[token] = dict(label=label, contexts=len(evidence), evidence=sorted(evidence))
        models[focus] = dict(counts=counts, conflicts=len(group.get(None, [])), cues=cues,
                             excluded_tokens=len(index)-len(cues))
    return models


def evaluate(core, models, word, sentence):
    key = learning_core.context("sense", "de", word, sentence)
    focus, tokens = key[0][2], key[1]
    model = models.get(focus, {})
    base = core.predict("sense", "de", word, sentence)
    hits = {t: info for t, info in model.get("cues", {}).items() if t in tokens}
    labels = {info["label"] for info in hits.values()}
    answer = None
    if base["reason"] in ("recall", "conflict"):
        answer, reason = base["answer"], base["reason"]
    elif model.get("conflicts"):
        reason = "review_conflicts"
    elif len(labels) > 1:
        reason = "competing_labels"
    elif len(model.get("counts", {})) < POLICY["min_labels"]:
        reason = "need_contrast"
    elif not hits:
        reason = "no_distinctive_cue"
    elif min(model["counts"].values()) < POLICY["min_contexts"]:
        reason = "need_more_contexts"
    elif max(hit["contexts"] for hit in hits.values()) < POLICY["min_contexts"]:
        reason = "single_context_only"
    else:
        answer, reason = next(iter(labels)), "repeated_exclusive_cue"
    return dict(baseline=base["answer"], baseline_reason=base["reason"],
                answer=answer, reason=reason, hits=hits,
                query_sha256=commitment([word, sentence]))


def report(core, word=None, sentence=None):
    if sentence is not None and word is None:
        raise ValueError("--sentence requires --word")
    models = build(core)
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY), lesson_head=core.head,
                model_sha256=commitment(models), activated=False, independent_exam=False)
    if word is not None:
        focus = learning_core.context("sense", "de", word, word)[0][2]
        body["model"] = models.get(focus)
        if sentence is not None:
            body["result"] = evaluate(core, models, word, sentence)
    else:
        body["scopes"] = {}
        for focus, model in models.items():
            counts = model["counts"]
            repeat = [t for t, hit in model["cues"].items() if hit["contexts"] >= POLICY["min_contexts"]]
            body["scopes"][focus] = dict(
                labels=len(counts), contexts=sum(counts.values()), conflicts=model["conflicts"],
                missing_for_observed_labels=sum(max(0, POLICY["min_contexts"]-n) for n in counts.values()),
                repeated_cues=repeat, excluded_tokens=model["excluded_tokens"],
                transfer_possible=bool(repeat and not model["conflicts"]
                    and len(counts) >= POLICY["min_labels"] and min(counts.values()) >= POLICY["min_contexts"]))
    return dict(body, report_sha256=commitment(body))
