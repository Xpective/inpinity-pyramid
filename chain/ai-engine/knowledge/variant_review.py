"""Source-linked spelling review. Never replace the original alignment words."""
import hashlib
import re
import unicodedata

from dictionaries.normalization import normalize
from knowledge.evidence_audit import inspect_senses
from knowledge.gloss_bridge import _origin
from knowledge.semantic_bridge import lookup
from knowledge.sense_alignment import LIMIT, match_kind
from knowledge.word_relations import _translations
from pyramid_language import commitment


def without_quantity(word):
    # Preserve breathing, stress and all letters. Remove only breve and macron.
    return unicodedata.normalize("NFC", "".join(
        c for c in unicodedata.normalize("NFD", word) if c not in "\u0304\u0306"))


def review_gap(db, gap):
    lang, pivot = gap["lang"], gap["pivot"]
    routes = []
    for link in gap["links"]:
        if link["kind"] != "alt_of":
            continue
        sense = next(s for s in gap["senses"] if s["sense_id"] == link["from"])
        quoted = []
        for i, gloss in enumerate(sense["glosses"]):
            if (normalize(link["word"]) in normalize(gloss)
                    and re.search(r'(?:“' + re.escape(pivot) + r'”|"' + re.escape(pivot) + r'")',
                                  gloss, re.I)):
                quoted.append({"index": i, "gloss": gloss})
        forms = [("alt_of", link["word"])]
        if lang == "grc":
            stripped = without_quantity(link["word"])
            if normalize(stripped) != normalize(link["word"]):
                forms.append(("quantity_removed", stripped))
        for rule, word in forms:
            entries = lookup(db, word, lang, LIMIT + 1)
            rows = inspect_senses(entries[:LIMIT], word, lang, pivot)
            listings = []
            for item in gap["english_candidates"]:
                raw = item["translation"]["word"]
                for part in re.split(r"\s+\\\s+", raw):
                    if match_kind(lang, part, word) == "exact":
                        listings.append({"record": item, "part": part,
                                         "split": part != raw})
            routes.append({"from": link["from"], "target": link["word"], "rule": rule,
                           "lookup": word, "quoted_mentions": quoted, "listings": listings,
                           "entries": [_origin(e) for e in entries[:LIMIT]],
                           "truncated": len(entries) > LIMIT,
                           "parser_hits": [s for s in rows if s["reason"] == "parser_hit"]})
    return {"word": gap["word"], "lang": lang, "pivot": pivot, "routes": routes,
            "source_listings": [c for c in gap["english_candidates"] if c["match"] == "exact"],
            "links_capped": gap["more_links"], "listings_capped": gap["more_candidates"]}


def historical_forms(db, group):
    # English entries provide search leads, not dates or ancestry.
    pivot = group["en"]
    entries = lookup(db, pivot, "en", LIMIT+1)
    terms = {}
    skipped = 0
    for entry in entries[:LIMIT]:
        if match_kind("en", entry["word"], pivot) != "exact":
            continue
        for index, t in _translations(entry):
            if t["code"] not in ("goh", "gmh"):
                continue
            word = t["word"].strip()
            key = (t["code"], word)
            if (len(word) > 64 or not word.isalpha()
                    or (key not in terms and len(terms) >= 20)):
                skipped += 1
                continue
            terms.setdefault(key, []).append({"origin": _origin(entry), "index": index,
                                              "translation": t})
    result = []
    for (lang, word), sources in sorted(terms.items()):
        linked = lookup(db, word, lang, LIMIT+1)
        senses = inspect_senses(linked[:LIMIT], word, lang, pivot)
        result.append({"language": lang, "word": word, "sources": sources,
                       "truncated": len(linked) > LIMIT, "entries": [_origin(e) for e in linked[:LIMIT]],
                       "parser_hits": [s for s in senses if s["reason"] == "parser_hit"]})
    return {"de": group["de"], "pivot": pivot, "forms": result, "skipped": skipped,
            "truncated": len(entries) > LIMIT}


def scan(db, words, inventory_hash, modern=()):
    terms = sorted(set(words))
    data = {w: {"occurrences": 0, "pages": 0, "examples": []} for w in terms}
    by_key = {}
    for word in terms:
        by_key.setdefault(normalize(word), []).append(word)
    modern_pattern = re.compile(r"(?<!\w)(?:" + "|".join(map(re.escape, modern)) +
                                r")(?!\w)", re.I) if modern else None
    modern_pages = 0
    inventory = []
    distinct = 0
    for pdf, page, source, text, digest in db.execute(
            "SELECT pdf,page,source,text,digest FROM historical_pages ORDER BY pdf,page"):
        if hashlib.sha256(text.encode("utf-8")).hexdigest() != digest:
            raise ValueError("invalid historical page")
        ref = {"pdf_sha256": pdf, "page": page, "source": source, "text_sha256": digest}
        inventory.append(ref)
        if modern_pattern and modern_pattern.search(text):
            modern_pages += 1
        if not terms:
            continue
        found = set()
        for match in re.finditer(r"\w+(?:[\u0300-\u036f]+\w*)*", text):
            for word in by_key.get(normalize(match.group()), ()):
                row = data[word]
                row["occurrences"] += 1
                if word not in found:
                    found.add(word)
                    row["pages"] += 1
                    if len(row["examples"]) < 3:
                        row["examples"].append({**ref, "offset": match.start(), "surface": match.group(),
                                                "context": text[max(0, match.start()-60):match.end()+60]})
        if found:
            distinct += 1
    if commitment(inventory) != inventory_hash:
        raise ValueError("historical inventory changed")
    return {"words": data, "distinct_pages": distinct, "modern_pages": modern_pages, "pages_checked": len(inventory)}


def build(db, historical, groups, audit):
    leads = [historical_forms(db, g) for g in groups]
    words = [f["word"] for g in leads for f in g["forms"]]
    history = scan(historical, words, audit["historical"]["inventory_sha256"], [g["de"] for g in groups])
    return {"schema": 1, "kind": "variant-review", "audit": commitment(audit),
            "gaps": [review_gap(db, g) for g in audit["gaps"]],
            "historical_leads": leads, "scan": history,
            "status": "review only; no automatic equivalence, dating or ancestry"}


def summary(report):
    scan_data = report["scan"]
    return {"sha256": commitment(report), "pages_checked": scan_data["pages_checked"],
            "distinct_modern_pages": scan_data["modern_pages"],
            "distinct_variant_pages": scan_data["distinct_pages"],
            "gaps": [{"word": gap["word"], "source_listings": len(gap["source_listings"]),
                      "routes": [{"rule": r["rule"], "lookup": r["lookup"],
                                  "quoted": len(r["quoted_mentions"]), "entries": len(r["entries"]),
                                  "parser_hits": len(r["parser_hits"]), "listings": len(r["listings"])}
                                 for r in gap["routes"]]} for gap in report["gaps"]],
            "historical": {g["de"]: [{"language": f["language"], "word": f["word"],
                                      "gloss_hits": len(f["parser_hits"]),
                                      "pages": scan_data["words"][f["word"]]["pages"]}
                                     for f in g["forms"]] for g in report["historical_leads"]}}
