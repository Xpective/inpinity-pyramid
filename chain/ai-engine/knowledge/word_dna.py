"""Rebuild lexical layers in one read snapshot and bind their commitments."""
import unicodedata

from dictionaries.normalization import normalize
from knowledge import evidence, morphology_graph, phonetic_graph, root_evolution
from knowledge import sense_graph, word_relations
from knowledge.semantic_bridge import lookup
from pyramid_language import commitment, gematria


def tokens(text):
    # Preserve combining marks, including Hebrew vowel points.
    clean = "".join(c if c.isalnum() or unicodedata.category(c).startswith("M") else " "
                    for c in normalize(text))
    return clean.split()


def context(graph, morphology, sentence, surface):
    """Baseline lexical overlap with abstention and exact example exclusion."""
    if len(sentence) > 4096 or not tokens(surface):
        raise ValueError("invalid context")
    words = tokens(sentence)
    focus = tokens(surface)
    positions = [i for i in range(len(words)) if words[i:i+len(focus)] == focus]
    if sentence and not positions:
        raise ValueError("surface absent from context")
    lemmas = {n["id"]: n for n in morphology["lemmas"]}
    forms = [f for f in morphology["forms"] if f["normalized"] == normalize(surface)]
    eligible = {f["lemma"] for f in forms}
    eligible.update(i for i, n in lemmas.items() if normalize(n["word"]) == normalize(surface))
    if not eligible:
        raise ValueError("unknown surface")
    excluded = set(focus) | {t for n in lemmas.values() for t in tokens(n["word"])}
    neighbors = set(words) - excluded
    candidates = []
    for node in graph["nodes"]:
        if node["kind"] != "sense" or commitment(node["origin"]) not in eligible:
            continue
        lemma = lemmas[commitment(node["origin"])]
        sense = node["sense"]
        vocabulary = set()
        examples = []
        for i, example in enumerate(sense.get("examples") or []):
            text = example.get("text") if isinstance(example, dict) else example
            if not isinstance(text, str) or not text.strip():
                continue
            if sentence and tokens(text) == words:
                raise ValueError("context repeats a source example")
            examples.append({"index": i, "sha256": commitment(example)})
            vocabulary.update(tokens(text))
        candidates.append({"sense": node["id"], "pos": lemma.get("pos"),
                           "tags": sense.get("tags", []), "examples": examples,
                           "overlap": sorted(neighbors & vocabulary)})
    best = max((len(c["overlap"]) for c in candidates), default=0)
    winners = [c["sense"] for c in candidates if best and len(c["overlap"]) == best]
    return {"schema": 1, "surface": surface, "sentence_sha256": commitment(sentence),
            "token_positions": positions, "form_nodes": sorted(f["node"] for f in forms),
            "candidates": candidates, "suggestion": winners[0] if len(winners) == len(positions) == 1 else None,
            "status": "example overlap only; no independent evaluation"}


def build(db, word, language, targets, claims=None, sentence="", surface=None,
          historical=None, queries=()):
    if queries and historical is None:
        raise ValueError("historical database required")
    entries = lookup(db, word, language, 20)
    if not entries:
        raise ValueError("missing lexical evidence")
    graph = sense_graph.graph(entries)
    morph = morphology_graph.build(graph)
    review = evidence.compare(word, language, [] if claims is None else claims)
    layers = {"senses": graph, "morphology": morph, "phonetics": phonetic_graph.build(graph),
              "roots": root_evolution.build(db, historical, word, language, queries, 20),
              "relations": word_relations.build(db, word, language, targets),
              "diagnostics": word_relations.diagnostics(db, word, language, targets),
              "inventory": evidence.inventory(entries), "review": review,
              "context": context(graph, morph, sentence, surface or word)}
    script = {"el": "gr", "grc": "gr", "he": "he"}.get(language)
    try:
        value = gematria(word, script) if script else None
    except KeyError:
        value = None
    layers["numeric"] = {"script": script, "additive": value, "status": "exploratory only"}
    return {"schema": 1, "kind": "word-dna", "word": word, "language": language,
            "layer_sha256": {k: commitment(v) for k, v in layers.items()}, "layers": layers}


def verify(report, *args, **kwargs):
    if commitment(report) != commitment(build(*args, **kwargs)):
        raise ValueError("DNA replay mismatch")


def evaluate(report, cases):
    """External labelled examples. Refuse known source reuse and duplicate sentences."""
    if not isinstance(cases, list) or not 1 <= len(cases) <= 100:
        raise ValueError("expected 1 to 100 cases")
    graph = report["layers"]["senses"]
    morph = report["layers"]["morphology"]
    sources = {n["source"] for n in morph["lemmas"]}
    seen = {tuple(tokens(text)) for n in graph["nodes"] if n["kind"] == "sense"
            for ex in n["sense"].get("examples") or []
            for text in [ex.get("text") if isinstance(ex, dict) else ex] if isinstance(text, str)}
    results = []
    fields = {"source", "locator", "sentence", "surface", "expected"}
    for case in cases:
        if (not isinstance(case, dict) or set(case) != fields
                or any(not isinstance(v, str) or not v.strip() or len(v) > 4096 for v in case.values())
                or case["source"].strip() in sources):
            raise ValueError("invalid or reused evaluation source")
        key = tuple(tokens(case["sentence"]))
        if key in seen:
            raise ValueError("duplicate or leaked evaluation sentence")
        seen.add(key)
        prediction = context(graph, morph, case["sentence"], case["surface"])
        if case["expected"] not in {c["sense"] for c in prediction["candidates"]}:
            raise ValueError("unknown or inapplicable sense")
        chosen = prediction["suggestion"]
        results.append({"case_sha256": commitment(case), "source": case["source"],
                        "locator": case["locator"], "expected": case["expected"],
                        "suggestion": chosen, "result": "abstain" if chosen is None else
                        "correct" if chosen == case["expected"] else "incorrect"})
    return {"schema": 1, "dna_sha256": commitment(report), "results": results,
            "counts": {k: sum(r["result"] == k for r in results)
                       for k in ("correct", "incorrect", "abstain")},
            "status": "external labels; source independence requires human review"}
