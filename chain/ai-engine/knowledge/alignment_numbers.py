"""M02/P: exploratory paired permutation controls for the seven S09 groups."""
import json
import random
import re
from functools import lru_cache

from knowledge_search import paths, search
from linguistics.numeral_systems import encode
from pyramid_language import commitment, load_genesis

BATCH = "4952e3923a314e3490f02a1db8caf7c5c0378864668c019d1550f2868d44b073"
SYSTEMS = {"de": "latin-ordinal", "en": "latin-ordinal", "grc": "gr", "he": "he"}
SOURCES = ("pi", "phi", "hybrid")
ROWS = 30
TRIALS = 9999
SEED = 1


def read_artifact(directory, digest):
    if not isinstance(digest, str) or not re.fullmatch("[0-9a-f]{64}", digest):
        raise ValueError("invalid digest")
    obj = json.loads((directory / (digest + ".json")).read_text(encoding="utf-8"))
    if commitment(obj) != digest:
        raise ValueError("artifact commitment mismatch")
    return obj


def verify_batch(directory, digest, groups):
    manifest = read_artifact(directory, digest)
    ids = manifest["reports"]
    if (manifest.get("schema") != 1 or manifest.get("kind") != "sense-alignment-batch"
            or not isinstance(ids, list) or len(ids) != len(groups) or len(ids) != 7):
        raise ValueError("invalid alignment batch")
    for item, group in zip(ids, groups):
        record = read_artifact(directory, item)
        if (record.get("schema") != 1 or record.get("kind") != "sense-alignment-review"
                or record["group"] != group or set(group) != set(SYSTEMS)):
            raise ValueError("unexpected group or order")


@lru_cache(maxsize=128)
def starts(rows, width):
    # One bit per permitted starting slot. Windows never wrap into the next row.
    return sum(((1 << max(0, len(path) - width + 1)) - 1) << path.start
               for path in paths(rows, "row"))


def masks(pairs):
    pi, phi = [0] * 10, [0] * 10
    for i, (a, b) in enumerate(pairs):
        bit = 1 << i
        pi[a] |= bit
        phi[b] |= bit
    return pi, phi, [a | b for a, b in zip(pi, phi)]


def count(table, digits, allowed):
    for offset, digit in enumerate(digits):
        allowed &= table[digit] >> offset
        if not allowed:
            return 0
    return allowed.bit_count()


def experiment(pi, phi, targets, rows=ROWS, trials=TRIALS):
    if not 1 <= rows <= ROWS or not 1 <= trials <= TRIALS or min(len(pi), len(phi)) < rows**2:
        raise ValueError("invalid control budget")
    pairs = list(zip(map(int, pi[:rows**2]), map(int, phi[:rows**2])))
    keys = [(s, t) for s in range(3) for t in sorted(set(targets))]
    plans = [(s, tuple(map(int, t)), starts(rows, len(t))) for s, t in keys]
    tables = masks(pairs)
    observed = [count(tables[s], digits, mask) for s, digits, mask in plans]
    active = [i for i, n in enumerate(observed) if n]
    # Nonnegative counts always meet or exceed an observed zero.
    exceed = [0 if n else trials for n in observed]
    rng = random.Random(SEED)
    for _ in range(trials):
        sample = pairs.copy()
        rng.shuffle(sample)
        tables = masks(sample)
        for i in active:
            s, digits, mask = plans[i]
            exceed[i] += count(tables[s], digits, mask) >= observed[i]
    return {(SOURCES[s], t): (n, k) for (s, t), n, k in zip(keys, observed, exceed)}


def build(groups, batch, trials=TRIALS):
    pi, phi = load_genesis()
    words = []
    queries = []
    for group in groups:
        for lang, system in SYSTEMS.items():
            value = encode(group[lang], system)
            words.append({"group": group["en"], "language": lang, "word": group[lang],
                          "system": system, "encoding": value})
            for field in ("sum", "digits"):
                target = str(value[field])
                for reverse in (False, True):
                    for source in SOURCES:
                        queries.append((len(words)-1, field, target, reverse, source))
    stats = experiment(pi, phi, [t[::-1] if rev else t for _, _, t, rev, _ in queries], trials=trials)
    results = []
    for index, field, target, reverse, source in queries:
        n, exceed = stats[source, target[::-1] if reverse else target]
        sample = list(search(pi, phi, target, rows=ROWS, mode="row", source=source,
                             reverse=reverse, limit=3)) if n else []
        if len(sample) != min(3, n):
            raise ValueError("search and control count disagree")
        results.append({"word_index": index, "field": field, "target": target,
                        "reverse": reverse, "source": source, "hits": n, "sample": sample,
                        "controls_at_least_observed": exceed,
                        "adjusted_numerator": min(trials+1, (exceed+1)*len(queries))})
    return {"schema": 1, "kind": "alignment-numbers", "batch": batch,
            "rows": ROWS, "mode": "row", "trials": trials, "seed": SEED,
            "input_sha256": commitment([pi[:ROWS**2], phi[:ROWS**2]]),
            "words": words, "results": results, "family_size": len(queries),
            "adjusted_denominator": trials+1, "correction": "Bonferroni",
            "status": "exploratory paired shuffle only; no linguistic inference"}
