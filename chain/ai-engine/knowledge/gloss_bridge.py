"""S09. Bounded English gloss hypotheses kept separate from direct relations."""
import re
import unicodedata
from collections import defaultdict

from dictionaries.normalization import normalize
from knowledge.semantic_bridge import lookup
from knowledge.word_relations import _translations
from pyramid_language import commitment


def _origin(entry):
    return {k: entry[k] for k in ("source", "line", "source_sha256", "word", "language")}


def _terms(gloss):
    # No bag-of-words expansion of definitions. Split only short lists.
    if not isinstance(gloss, str) or len(gloss) > 160:
        return
    parts = re.split("[,;]", gloss)
    if len(parts) > 6:
        return
    for part in parts:
        term = normalize(part)
        if re.fullmatch(r"[a-z]+(?:[ '-][a-z]+){0,2}", term):
            yield term


def _terms_v2(gloss):
    """Short lexemes, optional trailing qualifier and bounded labelled lists."""
    if not isinstance(gloss, str) or len(gloss) > 240:
        return
    text = normalize(gloss).rstrip(".")
    if re.match(r"^(?:(?:inflection|plural|singular|participle|alternative form) of |form of )", text):
        return
    text = re.sub(r"\s+\([^()]{1,120}\)$", "", text)
    if ":" in text:
        prefix, _, text = text.partition(":")
        if not prefix or ":" in text or not re.search("[,;]", text):
            return
    if "(" in text or ")" in text:
        return
    parts = re.split("[,;]", text)
    if len(parts) > 12:
        return
    for part in parts:
        term = re.sub(r"^(?:or |and )?(?:a |an |the )?", "", part.strip())
        if re.fullmatch(r"[a-z]+(?:[ '-][a-z]+){0,2}", term):
            yield term


def _unmarked(text):
    return "".join(c for c in unicodedata.normalize("NFD", normalize(text))
                   if not unicodedata.combining(c))


def _coverage(entry, language, word):
    listings = [(i, t) for i, t in _translations(entry) if t["code"] == language]
    variants = []
    if language in {"he", "el", "grc"}:
        for i, t in listings:
            if normalize(t["word"]) != normalize(word) and _unmarked(t["word"]) == _unmarked(word):
                variants.append({"index": i, "translation": t})
    return {"source_language_count": len(listings),
            "source_language_sample": [t["word"] for _, t in listings[:4]],
            "unmarked_only": variants[:5], "unmarked_count": len(variants)}


def build(db, dna, limit=20, *, version=1):
    """Call with freshly built Word DNA in the same read transaction."""
    if type(limit) is not int or not 1 <= limit <= 40:
        raise ValueError("invalid pivot limit")
    if type(version) is not int or version not in (1, 2):
        raise ValueError("invalid bridge version")
    word, language = dna["word"], dna["language"]
    if language == "en":
        raise ValueError("English gloss bridge needs a non-English source")
    layers = dna["layers"]
    targets = sorted(set(layers["relations"]["targets"]) - {"en", language})
    terms = defaultdict(list)
    senses = []
    for node in layers["senses"]["nodes"]:
        if node["kind"] != "sense":
            continue
        glosses = node["sense"].get("glosses")
        if not isinstance(glosses, list):
            glosses = []
        senses.append({"id": node["id"], "origin": node["origin"], "index": node["index"],
                       "glosses": glosses})
        for i, gloss in enumerate(glosses):
            if version == 2:
                if node["sense"].get("form_of") or "form-of" in (node["sense"].get("tags") or []):
                    continue
                candidates = dict.fromkeys(_terms_v2(gloss))
            else:
                candidates = sorted(set(_terms(gloss)))
            for term in candidates:
                terms[term].append({"sense": node["id"], "gloss_index": i})

    pivots = []
    for term in list(terms)[:limit]:
        entries = lookup(db, term, "en", 11)
        records = []
        for entry in entries[:10]:
            back = []
            proposals = defaultdict(list)
            counts = defaultdict(int)
            valid_count = sum(1 for _ in _translations(entry))
            labels = {t["sense"] for _, t in _translations(entry)
                      if t["code"] == language and normalize(t["word"]) == normalize(word)
                      and isinstance(t.get("sense"), str) and t["sense"].strip()}
            for i, t in _translations(entry):
                code = t["code"]
                link = {"index": i, "translation": t}
                if code == language and normalize(t["word"]) == normalize(word):
                    back.append(link)
                elif code in targets:
                    label = t.get("sense")
                    if labels and isinstance(label, str) and label.strip() and label not in labels:
                        continue
                    link["shared_label"] = isinstance(label, str) and label in labels
                    counts[code] += 1
                    if len(proposals[code]) < 5:
                        proposals[code].append(link)
                    elif link["shared_label"]:
                        for j, old in enumerate(proposals[code]):
                            if not old["shared_label"]:
                                proposals[code][j] = link
                                break
            records.append({"origin": _origin(entry), "pos": entry["pos"],
                            "valid_translations": valid_count,
                            "back_count": len(back), "back": back[:5],
                            "target_counts": dict(counts), "proposals": dict(proposals)})
            if version == 2:
                records[-1].update(_coverage(entry, language, word))
        pivots.append({"term": term, "from": terms[term], "entries": records,
                       "more_entries": len(entries) > 10})
    return {"schema": version, "kind": "english-gloss-bridge", "dna_sha256": commitment(dna),
            "word": word, "language": language, "targets_via_en": targets,
            "senses": senses, "pivots": pivots, "limit": limit,
            "more_terms": len(terms) > limit,
            "status": "assumed English glosses; proposals only, sense alignment unverified"}


def summary(report):
    hits = []
    for pivot in report["pivots"]:
        for entry in pivot["entries"]:
            if entry["back_count"]:
                hits.append({"term": pivot["term"], "line": entry["origin"]["line"],
                             "back": [b["translation"]["word"] for b in entry["back"]],
                             "same_label_proposals": {lang: [t["translation"]["word"] for t in items if t["shared_label"]]
                                           for lang, items in entry["proposals"].items()}})
    entries = [e for p in report["pivots"] for e in p["entries"]]
    return {"senses": len(report["senses"]),
            "english_entries": len(entries),
            "english_entries_with_translations": sum(e["valid_translations"] > 0 for e in entries),
            "gloss_sample": [g[:100] for s in report["senses"] for g in s["glosses"]
                             if isinstance(g, str)][:6],
            "english_headwords": [p["term"] for p in report["pivots"] if p["entries"]],
            "back_listings": hits[:6], "back_listing_entries": len(hits),
            "more_terms": report["more_terms"]}


def coverage_summary(report):
    """Keep mark-insensitive probes out of exact back-listings."""
    rows = [(p["term"], e) for p in report["pivots"] for e in p["entries"]]
    return {"missing_headwords": [p["term"] for p in report["pivots"] if not p["entries"]],
            "truncated_headwords": [p["term"] for p in report["pivots"] if p["more_entries"]],
            "source_language_listings": sum(e["source_language_count"] for _, e in rows),
            "source_language_samples": [
                [term, e["source_language_sample"]] for term, e in rows if e["source_language_count"]
            ][:10],
            "unmarked_only_count": sum(e["unmarked_count"] for _, e in rows),
            "unmarked_only_samples": [
                [term, t["translation"]["word"]] for term, e in rows for t in e["unmarked_only"]
            ][:6]}
