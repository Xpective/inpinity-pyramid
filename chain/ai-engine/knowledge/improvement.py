"""Offline evaluation only. Never replace a live prediction policy."""
from collections import Counter
from fractions import Fraction
import json

from curriculum.semantic import examine
from evolution_controller import develop
from knowledge.learning_core import ARTICLES, Core, features, transact, validate
from learning_cycle import persist
from pyramid_language import commitment

BASE = "article-filter-v2"
ALTERNATIVES = ("words-only", "nearest-jaccard")
PARTS = ("development", "test", "retention")


def diagnose(core):
    groups = Counter()
    for key in core.active:
        if len(core.labels(key)) == 1:
            groups[key[0]] += 1
    return dict(lesson_head=core.head, contexts=len(core.active), conflicts=core.conflicts,
                single_example_scopes=sum(n == 1 for n in groups.values()),
                repeated_scopes=sum(n > 1 for n in groups.values()),
                decision="need_external_cases", activated=False)


def cues(key, policy):
    scope, words = key
    blocked = ARTICLES.get(scope[1], ()) if scope[0] == "sense" else ()
    return {f for f in features(scope, words) if f.partition(":")[2] not in blocked
            and (policy != "words-only" or f.startswith("word:"))}


def predict(core, key, policy):
    if policy not in ALTERNATIVES:
        raise ValueError("unknown candidate")
    exact = core.labels(key)
    if exact:
        return next(iter(exact)) if len(exact) == 1 else None
    query = cues(key, policy)
    scores = Counter()
    for other in core.active:
        if other[0] != key[0]:
            continue
        labels = core.labels(other)
        if len(labels) != 1:
            continue
        known = cues(other, policy)
        hits = len(query & known)
        if not hits:
            continue
        label = next(iter(labels))
        if policy == "words-only":
            scores[label] += hits
        else:
            scores[label] = max(scores[label], Fraction(hits, len(query | known)))
    best = max(scores.values(), default=0)
    winners = [label for label, score in scores.items() if score == best]
    return winners[0] if len(winners) == 1 else None


def validate_split(core, split):
    if not isinstance(split, dict) or set(split) != set(PARTS):
        raise ValueError("expected development, test and retention")
    ids = set(core.events)
    seen = {(s[1], w) for s, w in core.active}
    for part in PARTS:
        cases = split[part]
        if not isinstance(cases, list) or not 1 <= len(cases) <= 100:
            raise ValueError("expected 1 to 100 cases per split")
        for item in cases:
            scope, words = validate(item)
            if (scope[1], words) in seen or item["id"] in ids:
                raise ValueError("overlap between lessons or evaluation splits")
            seen.add((scope[1], words))
            ids.add(item["id"])


def score(core, cases, policy):
    if policy == BASE:
        rows = core.exam(cases)["results"]
        answers = {r["id"]: r["answer"] for r in rows if r["answer"] is not None}
    else:
        answers = {}
        for case in cases:
            choice = predict(core, validate(case), policy)
            if choice is not None:
                answers[case["id"]] = choice
    curriculum = {"schema": 1, "tasks": [{"id": c["id"], "answer": c["label"]} for c in cases]}
    report = examine(curriculum, answers)
    return {r["id"]: "correct" if r["correct"] else "wrong" if r["id"] in answers else "abstained"
            for r in report["results"]}


def compare(base, candidate):
    lost = [i for i in base if base[i] == "correct" and candidate[i] != "correct"]
    errors = [i for i in base if base[i] != "wrong" and candidate[i] == "wrong"]
    gained = [i for i in base if base[i] != "correct" and candidate[i] == "correct"]
    return dict(lost=lost, new_errors=errors, gained=gained, safe=not lost and not errors)


def counts(outcomes):
    return {k: list(outcomes.values()).count(k) for k in ("correct", "wrong", "abstained")}


def build(core, split, mode):
    validate_split(core, split)
    dev = split["development"]
    baseline = score(core, dev, BASE)
    candidates = {}
    eligible = []
    for policy in ALTERNATIVES:
        outcomes = score(core, dev, policy)
        diff = compare(baseline, outcomes)
        candidates[policy] = dict(counts=counts(outcomes), **diff)
        if diff["safe"] and diff["gained"]:
            eligible.append(policy)
    selected = min(eligible, key=lambda p: (-len(candidates[p]["gained"]),
                                          candidates[p]["counts"]["wrong"], p), default=None)
    checks = {}
    # Freeze this selection. Never try the runner-up after opening the test split.
    if selected:
        for part in ("test", "retention"):
            old = score(core, split[part], BASE)
            new = score(core, split[part], selected)
            checks[part] = dict(baseline=counts(old), candidate=counts(new), **compare(old, new))
    # Use only development errors for the review queue. Never train on evaluation labels.
    blockers = []
    if not selected:
        blockers.append("no_safe_development_gain")
    else:
        for part, check in checks.items():
            if not check["safe"]:
                blockers.append(part + "_regression")
        if not checks["test"]["gained"]:
            blockers.append("no_test_gain")
        if not checks["retention"]["baseline"]["correct"]:
            blockers.append("no_retention_baseline")
    curriculum = {"schema": 1, "tasks": [{"id": c["id"], "answer": c["label"]} for c in dev]}
    answers = {r["id"]: r["answer"] for r in core.exam(dev)["results"] if r["answer"] is not None}
    controller = develop(curriculum, [("development", examine(curriculum, answers))], core.state())
    review = [a["task"]["id"] for a in controller["next_actions"] if a["reason"] != "scheduled_review"]
    decision = "keep_baseline" if not selected else "reject_candidate" if blockers else "propose_for_review"
    return dict(schema=1, mode=mode, lesson_head=core.head, baseline_policy=BASE,
                split_hashes={k: commitment(split[k]) for k in PARTS},
                development=counts(baseline), candidates=candidates, selected=selected, checks=checks,
                review_ids=review, blockers=blockers, decision=decision, activated=False)


def run(path, data, demo, file, expected):
    if demo:
        if expected is not None:
            raise ValueError("demo has its own ledger")
        core = Core()
        file = data / "improvement_v7.json"
    else:
        core = transact(path, expected=expected)[0]
        if file is None:
            return diagnose(core)
    if file.stat().st_size > 4_000_000:
        raise ValueError("oversized evaluation file")
    split = json.loads(file.read_text(encoding="utf-8"))
    if demo:
        for lesson in split.pop("lessons"):
            core.apply(lesson)
    report = build(core, split, "synthetic" if demo else "personal")
    digest = commitment(report)
    if demo:
        return dict(report, sha256=digest)
    transact(path, expected=core.head)
    folder = path.parent / "improvement-v7"
    folder.mkdir(mode=0o700, parents=True, exist_ok=True)
    matched = (folder / (digest + ".json")).exists()
    persist(folder, report)
    return dict(report, sha256=digest, matched_existing=matched)
