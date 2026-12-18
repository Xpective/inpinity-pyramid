def root_families(entries):
    families = {}
    for e in entries:
        if e.get("root"):
            families.setdefault((e["script"],e["root"]),[]).append(e["word"])
    return {k:sorted(set(v)) for k,v in families.items()}
