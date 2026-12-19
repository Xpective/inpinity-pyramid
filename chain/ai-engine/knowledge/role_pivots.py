"""Look up English noun candidates for gaps without assigning German senses."""
from collections import defaultdict
import re

from dictionaries.normalization import normalize
from knowledge import gloss_bridge, role_gaps, semantic_bridge, word_relations
from pyramid_language import commitment


POLICY = dict(kind="role-pivots-de-en-v25", parent=commitment(role_gaps.POLICY),
              max_terms=32, entries=10, senses=12, links=5, fields=["hypernyms", "synonyms"])


def terms(node):
    for gloss in node["glosses"]:
        # V23 cuts displayed glosses at 140 characters.
        if not isinstance(gloss, str) or len(gloss) >= 140:
            continue
        gloss = re.sub(r"^agent noun of [^:]+: ", "", gloss)
        if ":" not in gloss:
            yield from gloss_bridge._terms_v2(gloss)


def targets(sense, field, term):
    values = set()
    for link in sense.get(field) or []:
        if not isinstance(link, dict) or any(link.get(k, "en") != "en" for k in ("lang_code", "code")):
            continue
        word = link.get("word")
        if isinstance(word, str) and re.fullmatch(r"[a-zA-Z][a-zA-Z '-]{0,79}", word):
            if normalize(word) != term:
                values.add(normalize(word))
    return sorted(values)


def probe(db, term, words):
    entries = semantic_bridge.lookup(db, term, "en", POLICY["entries"] + 1)
    records = []
    truncated = len(entries) > POLICY["entries"]
    for entry in entries[:POLICY["entries"]]:
        if entry["pos"] != "noun" or normalize(entry["word"]) != term:
            continue
        origin = gloss_bridge._origin(entry)
        back = sorted({normalize(t["word"]) for _, t in word_relations._translations(entry)
                       if t["code"] == "de" and normalize(t["word"]) in words})
        senses = []
        truncated |= len(entry["senses"]) > POLICY["senses"]
        for i, sense in enumerate(entry["senses"][:POLICY["senses"]]):
            if sense.get("form_of") or "form-of" in (sense.get("tags") or []):
                continue
            links = {}
            for field in POLICY["fields"]:
                found = targets(sense, field, term)
                if found:
                    links[field] = found[:POLICY["links"]]
                    truncated |= len(found) > POLICY["links"]
            if links:
                sid = commitment(dict(origin=origin, index=i, sense=sense))
                senses.append(dict(sense_id=sid, index=i, glosses=[g[:120] for g in
                                   (sense.get("glosses") or [])[:1] if isinstance(g, str)], **links))
        records.append(dict(origin=origin, entry_back_listings=back, linked_senses=senses))
    return dict(term=term, entries=records, truncated=truncated, lookup_sha256=commitment(entries))


def build(db, relations):
    gaps = role_gaps.build(relations)
    rows = []
    words = defaultdict(set)
    for item in gaps["vocabulary"]:
        word = item["word"]
        for n, node in enumerate(relations["vocabulary"][word]["senses"], 1):
            missing = [k for k in POLICY["fields"] if n in item["missing"][k]]
            if not missing:
                continue
            probes = list(dict.fromkeys(terms(node)))
            for term in probes:
                words[term].add(word)
            rows.append(dict(word=word, position=n, sense_id=node["sense_id"],
                             missing=missing, terms=probes))
    selected = list(words)[:POLICY["max_terms"]]
    results = [probe(db, t, words[t]) for t in selected]
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY),
                gaps_sha256=gaps["report_sha256"], lesson_head=gaps["lesson_head"],
                link_head=gaps["link_head"], scope="local_english_noun_candidates",
                source_gaps=rows, pivots=results, deferred_terms=list(words)[len(selected):],
                no_term_count=sum(not r["terms"] for r in rows),
                searched=len(results), noun_hits=sum(bool(r["entries"]) for r in results),
                terms_with_links=sum(any(e["linked_senses"] for e in r["entries"]) for r in results),
                decision="human_review_required", requires_human_review=True,
                alignment_verified=False, source_verified=False, automatic_learning=False,
                activated=False, independent_exam=False, privacy="local_only")
    return dict(body, report_sha256=commitment(body))
