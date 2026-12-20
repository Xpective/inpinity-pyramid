"""Source-linked root research; literal matches never establish ancestry."""
import hashlib
from pyramid_language import commitment
from knowledge.semantic_bridge import lookup
from knowledge.historical_index import search
from linguistics.etymology import relationship
from knowledge.evolution_tree import descendants

def build(db, historical, word, language, queries=(), limit=20):
    if not 1 <= limit <= 100 or len(queries)>20:
        raise ValueError("invalid research bounds")
    entries = lookup(db,word,language,limit)
    records = source_records(entries)
    matches = historical_matches(historical, queries, limit)
    return {"schema":1,"kind":"root-evolution-research","word":word,
            "language":language,"limit_per_query":limit,"entries":records,
            "historical_queries":sorted(set(queries)),"historical_matches":matches,
            "status":"source evidence only; no inferred roots"}

def hypotheses(edges, root, limit=100):
    checked = [relationship(e["parent"],e["child"],e["source"],e["locator"])
               for e in edges]
    return {"schema":1,"root":root,"edges":descendants(checked,root,limit),
            "input_sha256":commitment(checked),"limit":limit,
            "status":"hypothesis traversal; not verified ancestry"}


def source_records(entries):
    records = []
    for e in entries:
        origin = {k:e[k] for k in ("source","line","source_sha256","language","word")}
        records.append({"origin":origin,"pos":e["pos"],
                        "etymology_text":e["etymology_text"],
                        "form_of":[{"sense_index":i,"target":target}
                                   for i,s in enumerate(e["senses"])
                                   for target in s.get("form_of",[])],
                        "status":"source assertion"})
    return records


def historical_matches(historical, queries, limit):
    matches = []
    for query in sorted(set(queries)):
        for page in search(historical,query,limit):
            if hashlib.sha256(page["text"].encode("utf-8")).hexdigest()!=page["text_sha256"]:
                raise ValueError("historical page digest mismatch")
            matches.append({"query":query,**page,"status":"literal page match; ancestry unverified"})
    return matches
