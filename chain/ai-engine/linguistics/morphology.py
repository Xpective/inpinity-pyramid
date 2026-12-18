def morphology(entry):
    return {"lemma":entry["lemma"],"pos":entry["pos"],"features":dict(entry.get("features",{})),"source":entry["source"]}
