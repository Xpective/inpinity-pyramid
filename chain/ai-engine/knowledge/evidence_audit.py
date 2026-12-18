"""Audit missing S09 gloss matches and literal historical contexts."""
import hashlib
import re
from collections import Counter

from dictionaries.normalization import normalize
from knowledge.gloss_bridge import _origin, _terms_v2
from knowledge.semantic_bridge import lookup
from knowledge.sense_alignment import LANGS, LIMIT, build as align, match_kind
from knowledge.sense_graph import graph
from knowledge.word_relations import _translations
from pyramid_language import commitment


def _strings(items):
    return [s for s in items if isinstance(s, str)] if isinstance(items, list) else []


def inspect_senses(entries, word, lang, pivot):
    pattern = re.compile(r"(?<!\w)" + re.escape(pivot) + r"(?!\w)", re.I)
    rows = []
    for node in graph(entries)["nodes"]:
        if node["kind"] != "sense":
            continue
        sense = node["sense"]
        glosses = _strings(sense.get("glosses"))
        raw = _strings(sense.get("raw_glosses"))
        terms = sorted({t for g in glosses for t in _terms_v2(g)})
        form = bool(sense.get("form_of") or "form-of" in (sense.get("tags") or []))
        if match_kind(lang, node["origin"]["word"], word) != "exact":
            reason = "surface_variant"
        elif form:
            reason = "form_excluded"
        elif normalize(pivot) in terms:
            reason = "parser_hit"
        elif any(pattern.search(g) for g in glosses):
            reason = "pivot_in_longer_gloss"
        elif any(pattern.search(g) for g in raw):
            reason = "raw_only"
        elif not glosses:
            reason = "no_gloss"
        else:
            reason = "pivot_absent"
        rows.append({"sense_id": node["id"], "origin": node["origin"], "index": node["index"],
                     "reason": reason, "glosses": glosses, "raw_glosses": raw,
                     "terms": terms, "tags": sense.get("tags"), "form_of": sense.get("form_of"),
                     "alt_of": sense.get("alt_of")})
    return rows


def inspect_gap(db, report, lang):
    group = report["group"]
    word, pivot = group[lang], group["en"]
    entries = lookup(db, word, lang, LIMIT)
    senses = inspect_senses(entries, word, lang, pivot)
    # Keep English listings on the same entry and exact label as another
    # candidate. Never rewrite a proposed spelling or recurse through links.
    candidates = []
    for entry, saved in zip(lookup(db, pivot, "en", LIMIT), report["english"]):
        if match_kind("en", entry["word"], pivot) != "exact":
            continue
        labels = {row["label"] for row in saved["labels"] if set(row["exact"]) - {lang}}
        for i, t in _translations(entry):
            if t["code"] == lang and isinstance(t.get("sense"), str) and t["sense"] in labels:
                candidates.append({"origin": _origin(entry), "index": i, "translation": t,
                                   "match": match_kind(lang, t["word"], word)})
    links = []
    seen = set()
    for row in senses:
        for kind in ("alt_of", "form_of"):
            for target in row[kind] or []:
                name = target.get("word") if isinstance(target, dict) else None
                if not isinstance(name, str) or not name.strip() or len(name) > 128:
                    continue
                key = (row["sense_id"], kind, name)
                if key in seen or normalize(name) == normalize(word):
                    continue
                seen.add(key)
                if len(links) < 10:
                    linked = lookup(db, name, lang, LIMIT+1)
                    hits = inspect_senses(linked[:LIMIT], name, lang, pivot)
                    links.append({"from": row["sense_id"], "kind": kind, "word": name,
                                  "entries": [_origin(e) for e in linked[:LIMIT]],
                                  "truncated": len(linked) > LIMIT,
                                  "parser_hits": [s for s in hits if s["reason"] == "parser_hit"]})
    return {"pivot": pivot, "lang": lang, "word": word, "senses": senses,
            "entries": [_origin(e) for e in entries], "english_candidates": candidates[:40],
            "more_candidates": len(candidates) > 40, "links": links, "more_links": len(seen) > 10}


def historical_contexts(db, words):
    patterns = {word: re.compile(r"(?<!\w)" + re.escape(word) + r"(?!\w)", re.I)
                for word in words}
    results = {word: {"pages": 0, "occurrences": 0, "examples": []} for word in patterns}
    inventory = []
    rows = db.execute("SELECT pdf,page,source,text,digest FROM historical_pages ORDER BY pdf,page")
    for pdf, page, source, text, digest in rows:
        if hashlib.sha256(text.encode("utf-8")).hexdigest() != digest:
            raise ValueError(f"historical digest mismatch on page {page}")
        ref = {"pdf_sha256": pdf, "page": page, "source": source, "text_sha256": digest}
        inventory.append(ref)
        for word, pattern in patterns.items():
            data = results[word]
            for i, match in enumerate(pattern.finditer(text)):
                data["occurrences"] += 1
                if i == 0:
                    data["pages"] += 1
                    if len(data["examples"]) < 5:
                        start = max(0, match.start()-80)
                        data["examples"].append({**ref, "start": match.start(), "end": match.end(),
                                                 "context_start": start,
                                                 "context": text[start:match.end()+80]})
    if not inventory:
        raise ValueError("empty historical index")
    return {"pages_checked": len(inventory), "inventory_sha256": commitment(inventory),
            "words": results, "status": "literal OCR matches only; no dating or ancestry inference"}


def build(db, historical, groups, batch):
    reports = [align(db, group) for group in groups]
    ids = [commitment(report) for report in reports]
    if commitment({"schema": 1, "kind": "sense-alignment-batch", "reports": ids}) != batch:
        raise ValueError("dictionary no longer reproduces the selected S09 batch")
    gaps = []
    for report in reports:
        for lang in LANGS:
            if not any(h["surface_match"] == "exact" for h in report["local"][lang]["gloss_hits"]):
                gaps.append(inspect_gap(db, report, lang))
    return {"kind": "evidence-audit", "schema": 1, "batch": batch, "gaps": gaps,
            "historical": historical_contexts(historical, [g["de"] for g in groups]),
            "status": "review candidates only; original groups unchanged"}


def summary(report):
    gaps = []
    for gap in report["gaps"]:
        gaps.append({"word": gap["word"], "pivot": gap["pivot"], "lang": gap["lang"],
                     "reasons": dict(Counter(s["reason"] for s in gap["senses"])),
                     "gloss_sample": [[s["reason"], (s["glosses"] or s["raw_glosses"] or [""])[0][:180]]
                                      for s in gap["senses"][:8]],
                     "links": [[l["kind"], l["word"], len(l["parser_hits"])] for l in gap["links"]],
                     "english_candidates": list(dict.fromkeys(
                         c["translation"]["word"] for c in gap["english_candidates"]))[:10]})
    history = report["historical"]
    return {"sha256": commitment(report), "gaps": gaps, "pages_checked": history["pages_checked"],
            "historical": {w: {"pages": d["pages"], "occurrences": d["occurrences"]}
                           for w, d in history["words"].items()}}
