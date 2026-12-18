"""S09. Test proposed groups against labelled English entries and local glosses."""
from collections import defaultdict
import unicodedata

from dictionaries.normalization import normalize
from knowledge.gloss_bridge import _origin, _terms_v2, _unmarked
from knowledge.semantic_bridge import lookup
from knowledge.sense_graph import graph
from knowledge.word_relations import _translations
from pyramid_language import commitment

LANGS = ("de", "grc", "he")
LIMIT = 20


def _surface(text):
    return unicodedata.normalize("NFC", text.strip())


def match_kind(lang, surface, expected):
    if _surface(surface) == _surface(expected):
        return "exact"
    if normalize(surface) == normalize(expected):
        return "casefold_only"
    if lang in ("grc", "he") and _unmarked(surface) == _unmarked(expected):
        return "unmarked_only"
    return None


def _local(entries, term, word):
    """Only keep sense IDs that generated this English term in the V2 parser."""
    senses = []
    for node in graph(entries)["nodes"]:
        if node["kind"] != "sense":
            continue
        sense = node["sense"]
        if sense.get("form_of") or "form-of" in (sense.get("tags") or []):
            continue
        glosses = sense.get("glosses")
        if not isinstance(glosses, list):
            continue
        for index, gloss in enumerate(glosses):
            if normalize(term) in _terms_v2(gloss):
                senses.append({"sense_id": node["id"], "origin": node["origin"],
                               "sense_index": node["index"], "gloss_index": index,
                               "gloss": gloss, "surface_match": match_kind(
                                   node["origin"]["language"], node["origin"]["word"], word)})
    return {"entries": [_origin(e) for e in entries], "gloss_hits": senses}


def _english(entry, group):
    labelled = defaultdict(list)
    unlabelled = []
    for index, item in _translations(entry):
        lang = item["code"]
        if lang not in LANGS:
            continue
        kind = match_kind(lang, item["word"], group[lang])
        if kind is None:
            continue
        link = {"index": index, "translation": item, "match": kind}
        label = item.get("sense")
        if isinstance(label, str) and label.strip():
            labelled[label].append(link)
        else:
            unlabelled.append(link)
    labels = []
    for label, links in sorted(labelled.items()):
        exact = sorted({x["translation"]["code"] for x in links if x["match"] == "exact"})
        variants = sorted({x["translation"]["code"] for x in links if x["match"] != "exact"})
        labels.append({"label": label, "exact": exact, "variants": variants, "links": links})
    return {"origin": _origin(entry), "pos": entry["pos"],
            "labels": labels, "unlabelled": unlabelled}


def build(db, group):
    if (not isinstance(group, dict) or set(group) != {"en", *LANGS}
            or any(not isinstance(w, str) or not w.strip() or len(w) > 100 for w in group.values())):
        raise ValueError("expected en, de, grc and he words")
    entries = {lang: lookup(db, group[lang], lang, LIMIT + 1) for lang in ("en", *LANGS)}
    local = {lang: _local(entries[lang][:LIMIT], group["en"], group[lang]) for lang in LANGS}
    english = [_english(e, group) for e in entries["en"][:LIMIT]]
    return {"schema": 1, "kind": "sense-alignment-review", "group": group,
            "limit": LIMIT, "truncated": [k for k, v in entries.items() if len(v) > LIMIT],
            "english": english, "local": local,
            "status": "candidate co-listings only; no verified sense equivalence or independence"}


def summary(report):
    shared = []
    unlabelled = set()
    variants = set()
    for entry in report["english"]:
        if _surface(entry["origin"]["word"]) != _surface(report["group"]["en"]):
            continue
        unlabelled.update(x["translation"]["code"] for x in entry["unlabelled"])
        for row in entry["labels"]:
            variants.update(row["variants"])
            if len(set(row["exact"] + row["variants"])) >= 2:
                shared.append({"line": entry["origin"]["line"], "pos": entry["pos"],
                               "label": row["label"][:120], "exact": row["exact"],
                               "variants": row["variants"]})
    local = report["local"]
    return {"group": report["group"], "sha256": commitment(report),
            "missing": ([] if report["english"] else ["en"]) +
                       [k for k in LANGS if not local[k]["entries"]],
            "truncated": report["truncated"],
            "local_gloss_senses": {k: len({s["sense_id"] for s in local[k]["gloss_hits"]
                                           if s["surface_match"] == "exact"}) for k in LANGS},
            "unlabelled_languages": sorted(unlabelled), "labelled_variants": sorted(variants),
            "shared_labels": len(shared), "shared_sample": shared[:5],
            "all_three_exact": sum(len(r["exact"]) == 3 for r in shared)}
