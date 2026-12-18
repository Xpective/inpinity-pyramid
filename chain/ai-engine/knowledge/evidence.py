"""S04/S05. Exact, scoped evidence comparison without truth promotion."""
from collections import defaultdict
from pyramid_language import commitment


def _text(value):
    return isinstance(value, str) and 0 < len(value) <= 512 and value.strip() == value and bool(value)


def compare(word, language, claims):
    """Treat family, quality and reviewer metadata as supplied attestations."""
    if not isinstance(claims, list) or len(claims) > 500:
        raise ValueError("expected at most 500 claims")
    groups = defaultdict(dict)
    required = {"word", "language", "sense", "period", "pos", "predicate",
                "value", "stance", "source", "locator"}
    optional = {"family", "quality", "reviewer", "review", "historical"}
    for c in claims:
        if (not isinstance(c, dict) or not required <= c.keys() <= required | optional
                or any(not _text(v) for k, v in c.items() if k != "historical")
                or (word, language) != (c["word"], c["language"])
                or c["stance"] not in ("supports", "denies")
                or c.get("quality", "unknown") not in ("unknown", "primary", "secondary")
                or type(c.get("historical", False)) is not bool
                or ("reviewer" in c) != ("review" in c)
                or c.get("review", "pending") not in ("pending", "accepted", "disputed")):
            raise ValueError("invalid or unrelated claim")
        key = tuple(c[k] for k in ("sense", "period", "pos", "predicate", "value"))
        groups[key][commitment(c)] = c

    results = []
    alternatives = defaultdict(list)
    for key, records in sorted(groups.items()):
        evidence = [records[i] for i in sorted(records)]
        positive = [c for c in evidence if c["stance"] == "supports"]
        negative = [c for c in evidence if c["stance"] == "denies"]
        families = {c["family"] for c in positive if c.get("family")}
        reviewed = [c for c in positive if c.get("review") == "accepted"
                    and c.get("quality") in ("primary", "secondary") and c.get("family")]
        distinct = any(a["source"] != b["source"] and a["family"] != b["family"]
                       for a in reviewed for b in reviewed)
        if positive and negative:
            tier = "contested"
        elif any(c.get("review") == "disputed" for c in evidence):
            tier = "review_disputed"
        elif not positive:
            tier = "counterevidence_only"
        elif distinct:
            tier = "reviewed_multiple_declared_families"
        elif reviewed:
            tier = "reviewed_listing"
        else:
            tier = "listed"
        scope = dict(zip(("sense", "period", "pos", "predicate", "value"), key))
        results.append({**scope, "tier": tier, "explicit_conflict": bool(positive and negative),
                        "declared_support_families": sorted(families),
                        "historical_records": [i for i in sorted(records) if records[i].get("historical")],
                        "evidence": evidence})
        if positive and scope["predicate"] == "origin":
            alternatives[key[:-1]].append(scope["value"])
    return {"schema": 1, "word": word, "language": language, "claims": results,
            "alternative_origins": [{"sense": k[0], "period": k[1], "pos": k[2], "values": v}
                                    for k, v in sorted(alternatives.items()) if len(v) > 1],
            "status": "supplied attestations only; independence and reviews unverified"}


def inventory(entries):
    """Keep distinct source senses and etymology texts available for review."""
    variants = defaultdict(list)
    senses = []
    for e in entries:
        origin = {k: e[k] for k in ("source", "line", "source_sha256", "language", "word")}
        if e.get("etymology_text"):
            variants[e["etymology_text"]].append(origin)
        for i, sense in enumerate(e["senses"]):
            senses.append(commitment({"origin": origin, "index": i, "sense": sense}))
    return {"sense_ids": sorted(senses),
            "etymology_variants": [{"text": t, "origins": variants[t]} for t in sorted(variants)],
            "status": "text variants require alignment before conflict review"}
