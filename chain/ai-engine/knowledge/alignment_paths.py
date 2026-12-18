"""Explore four pyramid path families with shared physical-slot permutations."""
import random
from functools import lru_cache

from knowledge.alignment_numbers import BATCH, ROWS, SEED, SOURCES, count, masks
from knowledge_search import paths, search
from pyramid_language import commitment, load_genesis

V1 = "4e66899c1dc23f4d76137e76bc2efdacac1aa4e721b6fc8f8bb5f575482fcd3f"
MODES = ("row", "vertical", "left", "right")
TRIALS = 29999


@lru_cache(maxsize=32)
def layout(rows, mode):
    """Pack each path contiguously, keeping offsets for boundary masks."""
    if type(rows) is not int or not 1 <= rows <= ROWS or mode not in MODES:
        raise ValueError("invalid layout")
    order, spans = [], []
    for path in paths(rows, mode):
        spans.append((len(order), len(path)))
        order.extend(path)
    if sorted(order) != list(range(rows**2)):
        raise ValueError("path partition mismatch")
    return tuple(order), tuple(spans)


def allowed(spans, width):
    return sum(((1 << max(0, length-width+1))-1) << start for start, length in spans)


def experiment(pi, phi, targets, rows=ROWS, trials=TRIALS):
    if (type(trials) is not int or not 1 <= trials <= TRIALS or type(rows) is not int
            or not 1 <= rows <= ROWS or min(len(pi), len(phi)) < rows**2):
        raise ValueError("invalid experiment budget")
    terms = sorted(set(targets))
    if not 1 <= len(terms) <= 112 or any(not t.isascii() or not t.isdigit()
                                         or len(t) > 384 for t in terms):
        raise ValueError("invalid targets")
    pairs = list(zip(map(int, pi[:rows**2]), map(int, phi[:rows**2])))
    plans, results = [], {}
    for mode in MODES:
        order, spans = layout(rows, mode)
        tables = masks(pairs[i] for i in order)
        active = []
        for term in terms:
            digits = tuple(map(int, term))
            mask = allowed(spans, len(term))
            for s, source in enumerate(SOURCES):
                hits = count(tables[s], digits, mask)
                record = [hits, 0 if hits else trials]
                results[mode, source, term] = record
                if hits:
                    active.append((s, digits, mask, record))
        plans.append((order, active))
    rng = random.Random(SEED)
    for _ in range(trials):
        sample = pairs.copy()
        rng.shuffle(sample)
        for order, active in plans:
            tables = masks(sample[i] for i in order)
            for s, digits, mask, record in active:
                record[1] += count(tables[s], digits, mask) >= record[0]
    return results


def build(base, trials=TRIALS):
    if commitment(base) != V1 or base["batch"] != BATCH:
        raise ValueError("unexpected V1 reference")
    pi, phi = load_genesis()
    if commitment([pi[:ROWS**2], phi[:ROWS**2]]) != base["input_sha256"]:
        raise ValueError("genesis prefix mismatch")
    terms = [q["target"][::-1] if q["reverse"] else q["target"] for q in base["results"]]
    stats = experiment(pi, phi, terms, trials=trials)
    size = len(MODES) * len(terms)
    results = []
    for mode in MODES:
        for index, (query, term) in enumerate(zip(base["results"], terms)):
            n, exceed = stats[mode, query["source"], term]
            if mode == "row" and n != query["hits"]:
                raise ValueError("V1 row count mismatch")
            matches = list(search(pi, phi, query["target"], rows=ROWS, mode=mode,
                                  source=query["source"], reverse=query["reverse"], limit=1000))
            if len(matches) != n:
                raise ValueError("reference search mismatch")
            results.append({"mode": mode, "v1_query": index, "hits": n, "sample": matches[:3],
                            "controls_at_least_observed": exceed,
                            "adjusted_numerator": min(trials+1, size*(exceed+1))})
    return {"schema": 2, "kind": "alignment-paths", "batch": BATCH, "parent": V1,
            "input_sha256": base["input_sha256"], "rows": ROWS, "seed": SEED,
            "trials": trials, "family_size": size, "adjusted_denominator": trials+1,
            "correction": "Bonferroni", "results": results,
            "status": "exploratory paired shuffle only; no linguistic inference"}


def summary(report):
    return {"sha256": commitment(report), "tests": report["family_size"],
            "trials": report["trials"],
            "with_hits": {m: sum(r["mode"] == m and r["hits"] > 0 for r in report["results"])
                          for m in MODES},
            "adjusted_at_or_below_005": sum(20*r["adjusted_numerator"] <= report["adjusted_denominator"]
                                             for r in report["results"])}
