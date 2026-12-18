"""Source-linked inflection index; no inferred roots or grammatical analyses."""
from collections import defaultdict
from dictionaries.normalization import normalize
from pyramid_language import commitment

METADATA_TAGS = {"table-tags", "class", "inflection-template"}
PLACEHOLDERS = {"-", "—", "–", "?", ""}

def build(graph):
    lemmas = {n["id"]: n for n in graph["nodes"] if n["kind"] == "lexical_entry"}
    nodes = {n["id"]: n for n in graph["nodes"]}
    if len(nodes) != len(graph["nodes"]):
        raise ValueError("duplicate graph node")
    forms = []
    excluded = []
    index = defaultdict(list)
    for edge in graph["edges"]:
        if edge["relation"] != "has_source_form":
            continue
        lemma = lemmas[edge["from"]]
        node = nodes[edge["to"]]
        if node["kind"] != "form" or node["origin"] != {
            k: lemma[k] for k in ("source", "line", "source_sha256", "language", "word")
        }:
            raise ValueError("form provenance mismatch")
        value = node["value"]
        word = value.get("form")
        tags = value.get("tags", [])
        if not isinstance(tags, list) or not all(isinstance(t, str) for t in tags):
            raise ValueError("invalid form tags")
        if not isinstance(word, str) or word.strip() in PLACEHOLDERS or METADATA_TAGS.intersection(tags):
            excluded.append({"node": node["id"], "reason": "metadata or missing surface"})
            continue
        record = {"node": node["id"], "lemma": lemma["id"],
                  "language": lemma["language"], "word": word,
                  "normalized": normalize(word), "tags": sorted(set(tags)),
                  "pos": lemma.get("pos"), "origin": node["origin"]}
        forms.append(record)
        index[(record["language"], record["normalized"])].append(node["id"])
    return {"schema": 1, "kind": "source-morphology-graph",
            "sense_graph_sha256": commitment(graph),
            "lemmas": sorted(lemmas.values(), key=lambda n: n["id"]),
            "forms": sorted(forms, key=lambda n: n["node"]),
            "excluded": sorted(excluded, key=lambda n: n["node"]),
            "index": [{"language": lang, "normalized": word, "nodes": sorted(set(ids))}
                      for (lang, word), ids in sorted(index.items())],
            "status": "source-listed forms; no inferred roots or validated grammar"}

def analyses(report, word, language):
    return [f for f in report["forms"]
            if f["language"] == language and f["normalized"] == normalize(word)]
