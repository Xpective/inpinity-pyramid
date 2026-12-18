"""Bounded source-linked relations, without inferred cognacy or truth scores."""
from knowledge.semantic_bridge import lookup
from dictionaries.normalization import normalize
from pyramid_language import commitment

def build(db,word,language,targets,limit=20):
    if not language or not 1<=limit<=100 or not 1<=len(targets)<=20:
        raise ValueError("invalid bounds")
    if any(not isinstance(t,str) or not t.strip() for t in targets):
        raise ValueError("invalid target")
    targets=sorted(set(targets))
    entries=lookup(db,word,language,limit)
    relations=[]
    for e in entries:
        origin={k:e[k] for k in ("source","line","source_sha256","language","word")}
        for i,t in enumerate(e["translations"]):
            lang=t.get("code")
            surface=t.get("word")
            if lang not in targets or not isinstance(surface,str) or not surface.strip():
                continue
            candidates=lookup(db,surface,lang,3)
            reverse=[]
            for candidate in candidates:
                for j,back in enumerate(candidate["translations"]):
                    if back.get("code")==language and isinstance(back.get("word"),str) and normalize(back["word"])==normalize(word):
                        reverse.append({"source":candidate["source"],"line":candidate["line"],
                                        "source_sha256":candidate["source_sha256"],"index":j,"translation":back})
            relation={"origin":origin,"index":i,"translation":t,
                      "target_entries":[{k:x[k] for k in ("source","line","source_sha256","language","word","pos")} for x in candidates],
                      "reverse":reverse,"status":"source-listed; sense alignment unverified",
                      "evidence_level":"reciprocal_listing" if reverse else "target_attested" if candidates else "source_only"}
            relations.append(dict(relation,id=commitment(relation)))
            if len(relations)>=limit:
                break
        if len(relations)>=limit:
            break
    return {"schema":1,"word":word,"language":language,"targets":targets,
            "limit":limit,"source_entries":len(entries),"relations":relations,
            "limit_reached":len(relations)==limit,
            "status":"bounded translation evidence; not calibrated confidence or cognacy"}
