"""Exploratory V5 trials over active numeric links. Never write into either ledger."""
from knowledge import links
from knowledge.alignment_numbers import ROWS, SEED, SOURCES, TRIALS
from knowledge.alignment_paths import MODES, experiment, layout
from knowledge_search import search
from learning_cycle import persist
from pyramid_language import commitment, load_genesis

PREFIX = "661063f2dd17a638e5e5698f29f096aa9b263bd21503dc0fc48a732fe6aa5aaf"


def prepare(graph, word=None):
    if word is not None and not word.strip():
        raise ValueError("Leeres Suchwort")
    origins = {}
    excluded = []
    for row in graph.query(word=word)["links"]:
        calc = row["calculation"]
        if calc is None:
            continue
        if row["contested"] or row["stance"] != "supports":
            excluded.append(row["version"])
            continue
        for kind, digits in (("sum", str(calc["total"])),
                             ("letters", "".join(str(v) for _, v in calc["letters"]))):
            for reverse in (False, True):
                term = digits[::-1] if reverse else digits
                origins.setdefault(term, []).append({"version": row["version"], "kind": kind,
                                                      "reverse": reverse, "map_sha256": calc["map_sha256"]})
        if len(origins) > 112:
            raise ValueError("Mehr als 112 Ziffernfolgen. Bitte mit --word begrenzen.")
    return origins, excluded


def build(graph, word=None, trials=TRIALS):
    origins, excluded = prepare(graph, word)
    if not origins:
        raise ValueError("Keine aktive, unbestrittene und unterstützte Schreibweise gefunden")
    pi, phi = load_genesis()
    if commitment([pi[:ROWS**2], phi[:ROWS**2]]) != PREFIX:
        raise ValueError("Genesis-Präfix weicht ab")
    stats = experiment(pi, phi, origins, rows=ROWS, trials=trials)
    size = len(stats)
    results = []
    for mode in MODES:
        _, spans = layout(ROWS, mode)
        for term in sorted(origins):
            windows = sum(max(0, length-len(term)+1) for _, length in spans)
            for source in SOURCES:
                hits, exceed = stats[mode, source, term]
                matches = list(search(pi, phi, term, rows=ROWS, mode=mode, source=source, limit=1000))
                if len(matches) != hits or hits > windows:
                    raise ValueError("Pfadzählungen weichen ab")
                results.append(dict(mode=mode, source=source, term=term, windows=windows,
                                    hits=hits, sample=matches[:3], controls_at_least_observed=exceed,
                                    adjusted_numerator=min(trials+1, size*(exceed+1))))
    return dict(schema=1, kind="local-path-research-v5", network_head=graph.head,
                word=word, origins=origins, excluded_versions=excluded, input_sha256=PREFIX,
                rows=ROWS, seed=SEED, trials=trials, family_size=size, correction="Bonferroni",
                adjusted_denominator=trials+1, results=results, status="exploratory only")


def summary(report):
    results = report["results"]
    return dict(sha256=commitment(report), network_head=report["network_head"], rows=report["rows"],
                trials=report["trials"], tests=len(results), excluded_versions=report["excluded_versions"],
                zero_hits=sum(r["windows"] > 0 and not r["hits"] for r in results),
                no_window=sum(not r["windows"] for r in results),
                adjusted_at_or_below_005=sum(20*r["adjusted_numerator"] <= report["adjusted_denominator"]
                                              for r in results),
                hits={t: {mode: {r["source"]: r["hits"] for r in results
                                 if r["mode"] == mode and r["term"] == t}
                          for mode in MODES} for t in sorted(report["origins"])})


def run(network, word, expected):
    graph = links.load(network, expected=expected)
    report = build(graph, word)
    result = summary(report)
    links.load(network, expected=graph.head)
    folder = network.parent / "research-v5"
    folder.mkdir(mode=0o700, exist_ok=True)
    result["matched_existing"] = (folder / (result["sha256"] + ".json")).exists()
    persist(folder, report)
    return result
