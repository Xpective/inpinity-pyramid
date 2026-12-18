from knowledge.provenance import evidence

def lexical_graph(entries):
    edges = []
    for e in entries:
        for relation, target in [("lemma",e["lemma"]), ("root",e.get("root"))] + [("gloss",g) for g in e["glosses"]]:
            if target:
                edges.append(evidence({"subject":e["id"],"relation":relation,"object":target},e["source"],e["status"]))
    return edges
