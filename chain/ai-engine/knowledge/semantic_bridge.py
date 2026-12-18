"""Source-linked lexical evidence, not inferred equivalence."""
import json
from dictionaries.normalization import normalize

def lookup(db,word,language=None,limit=20, *, lexical_links=False):
    if not normalize(word) or not 1<=limit<=100:
        raise ValueError("invalid lookup")
    sql="SELECT e.source,e.line,e.payload,s.language,s.digest,s.attribution FROM dictionary_entries e JOIN dictionary_sources s ON s.id=e.source WHERE e.normalized=?"
    args=[normalize(word)]
    if language:
        sql+=" AND s.language=?"
        args.append(language)
    rows=db.execute(sql+" ORDER BY e.source,e.line LIMIT ?",(*args,limit))
    out=[]
    for source,line,payload,lang,digest,attribution in rows:
        entry=json.loads(payload)
        out.append({"source":source,"line":line,"language":lang,"source_sha256":digest,"attribution":attribution,"word":entry["word"],"pos":entry.get("pos"),"senses":entry.get("senses",[]),"translations":entry.get("translations",[]),"etymology_text":entry.get("etymology_text"),"sounds":entry.get("sounds",[]),"forms":entry.get("forms",[]),"status":"source assertion"})
        if lexical_links:
            for field in ("synonyms", "hypernyms", "hyponyms"):
                out[-1][field] = entry.get(field, [])
    return out

def bridge(db,word,language,target,limit=20):
    results=[]
    for entry in lookup(db,word,language,limit):
        for translation in entry["translations"]:
            if translation.get("code")==target and isinstance(translation.get("word"),str) and translation["word"].strip():
                results.append({"origin":{"source":entry["source"],"line":entry["line"],"word":entry["word"]},"translation":translation,"target_entries":lookup(db,translation["word"],target,limit=3),"status":"source-listed translation; sense alignment unverified"})
                if len(results)>=limit:
                    return results
    return results
