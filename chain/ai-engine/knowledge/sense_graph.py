"""Source-addressed senses and morphology; no automatic equivalence."""
from pyramid_language import commitment
from knowledge.semantic_bridge import lookup

def graph(entries):
    nodes=[]
    edges=[]
    for entry in entries:
        origin={k:entry[k] for k in ("source","line","source_sha256","language","word")}
        lemma=commitment(origin)
        nodes.append({"id":lemma,"kind":"lexical_entry",**origin,"pos":entry.get("pos")})
        for i,sense in enumerate(entry.get("senses",[])):
            payload={"origin":origin,"index":i,"sense":sense}
            sid=commitment(payload)
            nodes.append({"id":sid,"kind":"sense",**payload})
            edges.append({"from":lemma,"to":sid,"relation":"has_source_sense"})
        for kind,field in (("form","forms"),("pronunciation","sounds")):
            for i,value in enumerate(entry.get(field,[])):
                payload={"origin":origin,"index":i,"kind":kind,"value":value}
                nid=commitment(payload)
                nodes.append({"id":nid,**payload})
                edges.append({"from":lemma,"to":nid,"relation":"has_source_"+kind})
    return {"schema":1,"nodes":nodes,"edges":edges,"status":"source assertions; not independently reviewed"}

def query(db,word,language):
    return graph(lookup(db,word,language))
