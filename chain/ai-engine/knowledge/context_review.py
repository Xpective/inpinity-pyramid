"""S02 V2: separate English sense labels, grammatical categories and OCR context."""
from collections import Counter
import hashlib
import re

from dictionaries.normalization import normalize
from knowledge.gloss_bridge import _origin
from knowledge.semantic_bridge import lookup
from knowledge.sense_alignment import LIMIT, match_kind
from knowledge.word_relations import _translations
from pyramid_language import commitment


def classify(entry, index, german, linked):
    """Classify a single historical listing relative to the proposed noun."""
    translations = dict(_translations(entry))
    item = translations[index]
    label = item.get("sense")
    labelled = isinstance(label, str) and bool(label.strip())
    peers = [{"index": j, "translation": t} for j, t in translations.items()
             if labelled and t.get("sense") == label and t["code"] == "de"
             and match_kind("de", t["word"], german) == "exact"]
    pos = entry.get("pos")
    local = [{"origin": _origin(e), "pos": e["pos"]} for e in linked
             if match_kind(item["code"], e["word"], item["word"].strip()) == "exact"]
    if pos and pos != "noun":
        status = "english_pos_mismatch"
    elif not pos:
        status = "unknown_english_pos"
    elif not labelled:
        status = "missing_label"
    elif not peers:
        status = "no_same_label_german_noun"
    elif not any(e["pos"] == "noun" for e in local):
        status = "local_noun_unconfirmed"
    else:
        status = "noun_candidate_for_review"
    return {"origin": _origin(entry), "pos": pos, "index": index,
            "translation": item, "german_peers": peers, "local_entries": local, "status": status}


def routes(db, parent):
    results = []
    for group in parent["historical_leads"]:
        english = lookup(db, group["pivot"], "en", LIMIT)
        mapping = {commitment(_origin(e)): e for e in english}
        for form in group["forms"]:
            linked = lookup(db, form["word"], form["language"], LIMIT)
            if [_origin(e) for e in linked] != form["entries"]:
                raise ValueError("historical dictionary entries changed")
            for ref in form["sources"]:
                entry = mapping.get(commitment(ref["origin"]))
                if not entry or dict(_translations(entry)).get(ref["index"]) != ref["translation"]:
                    raise ValueError("English listing changed")
                results.append({"de": group["de"], "word": form["word"],
                                "language": form["language"], "pivot": group["pivot"],
                                **classify(entry, ref["index"], group["de"], linked)})
    return results


def contexts(db, modern, variants, expected_inventory):
    """Collect all historical candidate contexts and fixed-window modern co-occurrences."""
    pattern = re.compile(r"(?<!\w)(?:" + "|".join(map(re.escape, modern)) + r")(?!\w)", re.I)
    keys = {normalize(w): w for w in variants}
    inventory, tasks = [], []
    pages, counts, nearby = Counter(), Counter(), Counter()
    for pdf, page, source, text, digest in db.execute(
            "SELECT pdf,page,source,text,digest FROM historical_pages ORDER BY pdf,page"):
        if hashlib.sha256(text.encode("utf-8")).hexdigest() != digest:
            raise ValueError("page digest mismatch")
        ref = {"pdf_sha256": pdf, "page": page, "source": source, "text_sha256": digest}
        inventory.append(ref)
        modern_hits = list(pattern.finditer(text))
        seen = set()
        for match in re.finditer(r"\w+(?:[\u0300-\u036f]+\w*)*", text):
            word = keys.get(normalize(match.group()))
            if word is None:
                continue
            start, end = match.span()
            left, right = max(0, start-120), end+120
            neighbors = [{"word": m.group(), "start": m.start(), "end": m.end()}
                         for m in modern_hits if left <= m.start() and m.end() <= right
                         and (m.end() <= start or m.start() >= end)]
            record = {"word": word, "surface": match.group(), "ref": ref, "start": start,
                      "end": end, "context_start": left, "context": text[left:right],
                      "modern_neighbors": neighbors}
            tasks.append({"id": commitment(record), **record})
            seen.add(word)
            counts[word] += 1
            if neighbors:
                nearby[word] += 1
        pages.update(seen)
    if commitment(inventory) != expected_inventory:
        raise ValueError("historical inventory changed")
    return {"tasks": tasks, "pages_checked": len(inventory),
            "counts": {w: {"pages": pages[w], "occurrences": counts[w],
                           "with_modern_neighbors": nearby[w]} for w in sorted(set(variants))}}


def build(db, history, parent, audit):
    if parent["audit"] != commitment(audit):
        raise ValueError("variant review parent mismatch")
    old = parent["scan"]["words"]
    if len({normalize(w) for w in old}) != len(old):
        raise ValueError("ambiguous historical spellings")
    modern = list(audit["historical"]["words"])
    scan = contexts(history, modern, list(old), audit["historical"]["inventory_sha256"])
    for word, data in old.items():
        if any(data[k] != scan["counts"][word][k] for k in ("occurrences", "pages")):
            raise ValueError("historical counts changed")
    results = routes(db, parent)
    for route in results:
        route["nearby_task_ids"] = [
            task["id"] for task in scan["tasks"] if task["word"] == route["word"]
            and any(normalize(n["word"]) == normalize(route["de"]) for n in task["modern_neighbors"])]
    return {"schema": 2, "kind": "historical-context-review", "parent": commitment(parent),
            "audit": parent["audit"], "routes": results, "scan": scan,
            "status": "noun hypotheses and 120-character windows; manual review pending"}


def summary(report):
    scan = report["scan"]
    return {"sha256": commitment(report), "pages_checked": scan["pages_checked"],
            "counts": scan["counts"], "tasks": len(scan["tasks"]),
            "routes": [{"word": r["word"], "de": r["de"], "en_pos": r["pos"],
                        "label": r["translation"].get("sense"), "german_peers": len(r["german_peers"]),
                        "local_pos": sorted({e["pos"] or "unknown" for e in r["local_entries"]}),
                        "near_target": len(r["nearby_task_ids"]), "status": r["status"]} for r in report["routes"]],
            "samples": [{"word": t["word"], "page": t["ref"]["page"],
                         "neighbors": [m["word"] for m in t["modern_neighbors"]],
                         "excerpt": " ".join(t["context"].split())} for t in scan["tasks"][:8]]}
