"""Preserve source pronunciation variants without inferring sound changes."""
import unicodedata
from collections import defaultdict
from pyramid_language import commitment

def build(graph):
    nodes = {n["id"]: n for n in graph["nodes"]}
    if len(nodes) != len(graph["nodes"]):
        raise ValueError("duplicate node")
    records, other = [], []
    index = defaultdict(list)
    for edge in graph["edges"]:
        if edge["relation"] != "has_source_pronunciation":
            continue
        lemma, node = nodes[edge["from"]], nodes[edge["to"]]
        if lemma["kind"] != "lexical_entry" or node["kind"] != "pronunciation" or node["origin"] != {
            k: lemma[k] for k in ("source","line","source_sha256","language","word")
        }:
            raise ValueError("pronunciation provenance mismatch")
        value = node["value"]
        record = {"node":node["id"], "lemma":lemma["id"],
                  "origin":node["origin"], "source_value":value}
        ipa = value.get("ipa")
        if not isinstance(ipa, str) or not ipa.strip():
            other.append(record)
            continue
        normalized = unicodedata.normalize("NFC", ipa.strip())
        record["ipa"] = normalized
        records.append(record)
        index[(lemma["language"], normalized)].append(node["id"])
    return {"schema":1,"kind":"source-phonetic-graph",
            "sense_graph_sha256":commitment(graph),
            "pronunciations":sorted(records,key=lambda r:r["node"]),
            "other_sounds":sorted(other,key=lambda r:r["node"]),
            "index":[{"language":lang,"ipa":ipa,"nodes":sorted(set(ids))}
                     for (lang,ipa),ids in sorted(index.items())],
            "status":"source-listed IPA; historical labels unreviewed; no inferred sound changes"}

def lookup(report, ipa, language):
    ipa = unicodedata.normalize("NFC", ipa.strip())
    return [r for r in report["pronunciations"]
            if r["ipa"] == ipa and r["origin"]["language"] == language]
