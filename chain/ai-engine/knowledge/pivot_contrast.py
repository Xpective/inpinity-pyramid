"""Review German contrast cues through English noun definitions in one snapshot."""
from contextlib import closing
import re
import sqlite3

from dictionaries.normalization import normalize
from knowledge import gloss_bridge, learned_contrast as lc, learning_core, semantic_contrast as v3, sense_graph
from knowledge.semantic_bridge import lookup
from pyramid_language import commitment

POLICY = dict(kind="pivot-contrast-de-en-v4", parent=commitment(v3.POLICY),
              max_terms=32, max_pairs=256, max_paths=32, entries=20,
              rules="single-noun-gloss-v1; directed-taxonomy-or-definition-head-v1")


def nouns(entries):
    return [e for e in entries if e["pos"] == "noun"]


def pivots(entries):
    for entry in nouns(entries):
        for i, sense in enumerate(entry["senses"]):
            for gloss in sense.get("glosses", []):
                if not isinstance(gloss, str) or not re.fullmatch(
                        r"(?:(?:a|an|the) )?[a-z]+\.?", gloss.strip()):
                    continue
                for term in gloss_bridge._terms_v2(gloss):
                    yield term, dict(origin=gloss_bridge._origin(entry), sense=i, gloss=gloss)


def relations(source, target, en):
    for term, other, field in ((source, target, "hypernyms"), (target, source, "hyponyms")):
        for entry in nouns(en[term]):
            origin = gloss_bridge._origin(entry)
            for i, parent in enumerate([entry] + entry["senses"], -1):
                for link in parent.get(field, []) or []:
                    if (isinstance(link, dict) and link.get("code", "en") == "en"
                            and isinstance(link.get("word"), str) and normalize(link["word"]) == other):
                        yield dict(field=field, origin=origin, sense=None if i < 0 else i,
                                   link_sha256=commitment(link))
                if term != source or i < 0:
                    continue
                for gloss in parent.get("glosses", []):
                    if not isinstance(gloss, str):
                        continue
                    # Restrict to a leading class noun. Incidental mentions never qualify.
                    pattern = (r"^(?:an? |any of (?:several |various |the |many )*)"
                               r"(?:(?:large|small|medium-sized|diurnal|nocturnal|predatory) )*"
                               + re.escape(other) + r"s?(?=$|[.,;:(]| (?:of |with |that |which |in |found |belonging |\())")
                    if re.match(pattern, normalize(gloss)):
                        yield dict(field="definition_head", origin=origin, sense=i,
                                   excerpt=gloss[:160], gloss_sha256=commitment(gloss))


def report(core, db, word, sentence):
    return compare(core, db, word, sentence, POLICY, pivots, relations)


def compare(core, db, word, sentence, policy, extract, connect):
    if not word or not sentence:
        raise ValueError("--pivot requires --word and --sentence")
    prev = v3.report(core, db, word, sentence)
    body = dict(kind=policy["kind"], policy_sha256=commitment(policy),
                lesson_head=core.head, query_sha256=prev["query_sha256"],
                v3_sha256=prev["report_sha256"], v3_reason=prev["reason"],
                baseline=prev["baseline"], learned=prev["learned"], activated=False,
                independent_exam=False, requires_human_review=True, suggestion=None,
                paths=[], checked={}, questions=[])
    de, en = {}, {}

    def finish(reason):
        body.update(reason=reason, evidence_sha256=commitment([de, en]),
                    missing_english=sorted(t for t in en if not nouns(en[t])))
        return dict(body, report_sha256=commitment(body))

    if prev["reason"] not in ("no_dictionary_path", "dictionary_hypothesis"):
        return finish(prev["reason"])
    scope, words = learning_core.context("sense", "de", word, sentence)
    focus = scope[2]
    cues = {k: v for k, v in lc.build(core)[focus]["cues"].items()
            if v["contexts"] >= lc.POLICY["min_contexts"]}
    neighbors = set(words) - {focus} - lc.STOP - set(cues)
    for term in sorted(neighbors | set(cues) | {focus}):
        de[term] = lookup(db, term, "de", policy["entries"])
    terms = {t: list(extract(de[t])) for t in sorted(neighbors | set(cues))}
    body["checked"] = {t: sorted({p for p, _ in items}) for t, items in terms.items()}
    keys = sorted({p for items in terms.values() for p, _ in items})
    if len(keys) > policy["max_terms"]:
        return finish("pivot_term_limit")
    for key in keys:
        en[key] = lookup(db, key, "en", policy["entries"] + 1, lexical_links=True)
        if len(en[key]) > policy["entries"]:
            return finish("pivot_entry_limit")
    body["english_samples"] = {key: [g[:140] for e in nouns(en[key]) for s in e["senses"]
                                      for g in s.get("glosses", []) if isinstance(g, str)][:2]
                               for key in keys}
    labels = {hit["label"] for hit in prev["learned_hits"].values()}
    if prev["suggestion"]:
        labels.add(prev["suggestion"]["label"])
    pairs = 0
    for neighbor in sorted(neighbors):
        for cue in sorted(cues):
            for src, start in terms[neighbor]:
                for dst, end in terms[cue]:
                    pairs += 1
                    if pairs > policy["max_pairs"]:
                        return finish("pivot_pair_limit")
                    if not nouns(en[src]) or not nouns(en[dst]):
                        continue
                    if src == dst:
                        if not policy.get("shared_gloss") or (bool(start.get("rule")) == bool(end.get("rule"))):
                            continue
                        edges = [dict(field="shared_gloss", origin=gloss_bridge._origin(nouns(en[src])[0]),
                                      sense_alignment="unverified")]
                    else:
                        edges = connect(src, dst, en)
                    for edge in edges:
                        if len(body["paths"]) >= policy["max_paths"]:
                            return finish("pivot_path_limit")
                        labels.add(cues[cue]["label"])
                        body["paths"].append(dict(neighbor=neighbor, cue=cue, start=start,
                            english=[src, dst], relation=edge, end=end, support=cues[cue]))
    if len(labels) > 1:
        body["questions"].append("Welche Hinweise beziehen sich im Satz direkt auf das Fokuswort?")
        return finish("competing_labels")
    if not body["paths"]:
        body["suggestion"] = prev["suggestion"]
        if not body["suggestion"]:
            body["questions"] = [f"Welcher belegte Bezug besteht zwischen „{n}“ und einem Hinweis für „{word}“?"
                                 for n in sorted(neighbors) if nouns(de[n])][:5]
        return finish(prev["reason"])
    label = next(iter(labels))
    node = next(n for n in sense_graph.graph(de[focus])["nodes"] if n["id"] == label)
    body["suggestion"] = dict(label=label, glosses=node["sense"].get("glosses", [])[:3],
                              origin=node["origin"])
    return finish("pivot_hypothesis")


def run(core, path, word, sentence):
    with closing(sqlite3.connect(path.resolve().as_uri() + "?mode=ro", uri=True)) as db:
        db.execute("BEGIN")
        return report(core, db, word, sentence)
