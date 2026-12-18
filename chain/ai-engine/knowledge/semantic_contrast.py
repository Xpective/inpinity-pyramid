"""One-hop dictionary hypotheses over repeated German context cues."""
from contextlib import closing
import sqlite3

from dictionaries.normalization import normalize
from knowledge import learned_contrast as lc, learning_core, morphology_graph, sense_graph
from knowledge.semantic_bridge import lookup
from pyramid_language import commitment

POLICY = dict(kind="semantic-contrast-de-v3", parent=commitment(lc.POLICY),
              max_terms=32, max_entries=20, max_paths=64, max_links=4096,
              fields=["form_of", "synonyms", "hypernyms", "hyponyms"],
              semantics="one-hop-review-only")


def edges(entries, forward):
    """Emit only links in the permitted direction, preserving their source."""
    if not forward:
        graph = sense_graph.graph(entries)
        for form in morphology_graph.build(graph)["forms"]:
            yield form["normalized"], dict(field="forms", origin=form["origin"], node=form["node"])
    for entry in entries:
        origin = {k: entry[k] for k in ("source", "line", "source_sha256", "language", "word")}
        for number, parent in enumerate([entry] + entry["senses"], -1):
            for field in POLICY["fields"]:
                if field != "synonyms" and not (forward and field in ("form_of", "hypernyms")
                                               or not forward and field == "hyponyms"):
                    continue
                items = parent.get(field)
                if not isinstance(items, list):
                    continue
                for index, item in enumerate(items):
                    if not isinstance(item, dict) or not isinstance(item.get("word"), str):
                        continue
                    if item.get("code", "de") != "de":
                        continue
                    yield normalize(item["word"]), dict(field=field, origin=origin,
                        sense_index=None if number < 0 else number, index=index,
                        link_sha256=commitment(item))


def report(core, db, word, sentence):
    if not word or not sentence:
        raise ValueError("--semantic requires --word and --sentence")
    scope, words = learning_core.context("sense", "de", word, sentence)
    models = lc.build(core)
    v2 = lc.evaluate(core, models, word, sentence)
    model = models.get(scope[2], {})
    cues = model.get("cues", {})
    repeated = {t for t, info in cues.items() if info["contexts"] >= lc.POLICY["min_contexts"]}
    neighbors = set(words) - {scope[2]} - lc.STOP
    body = dict(kind=POLICY["kind"], policy_sha256=commitment(POLICY), lesson_head=core.head,
                model_sha256=commitment(models), query_sha256=v2["query_sha256"],
                baseline=v2["baseline"], learned=v2["answer"], learned_reason=v2["reason"],
                learned_hits=v2["hits"],
                activated=False, independent_exam=False, paths=[], suggestion=None,
                requires_human_review=True)
    evidence = {}

    def finish(reason):
        body.update(reason=reason, dictionary_sha256=commitment(evidence),
                    missing_entries=sorted(k for k, entries in evidence.items() if not entries))
        return dict(body, report_sha256=commitment(body))

    if v2["reason"] in ("recall", "conflict", "review_conflicts", "competing_labels", "need_contrast"):
        return finish(v2["reason"])
    if min(model["counts"].values()) < lc.POLICY["min_contexts"] or not repeated:
        return finish("need_more_contexts")
    terms = neighbors | repeated | {scope[2]}
    if len(terms) > POLICY["max_terms"]:
        return finish("term_limit")
    for term in sorted(terms):
        evidence[term] = lookup(db, term, "de", POLICY["max_entries"] + 1, lexical_links=True)
        if len(evidence[term]) > POLICY["max_entries"]:
            return finish("entry_limit")
    senses = {n["id"]: n for n in sense_graph.graph(evidence[scope[2]])["nodes"]
              if n["kind"] == "sense"}
    if not set(model["counts"]).issubset(senses):
        return finish("review_dictionary_drift")
    labels = {info["label"] for info in v2["hits"].values()}
    scanned = 0
    for forward, sources, targets in ((True, neighbors, repeated), (False, repeated, neighbors)):
        for term in sorted(sources):
            for other, link in edges(evidence[term], forward):
                scanned += 1
                if scanned > POLICY["max_links"]:
                    return finish("link_limit")
                if other == term or other not in targets:
                    continue
                neighbor, cue = (term, other) if forward else (other, term)
                if not evidence[cue]:
                    continue
                if len(body["paths"]) >= POLICY["max_paths"]:
                    return finish("path_limit")
                labels.add(cues[cue]["label"])
                body["paths"].append(dict(neighbor=neighbor, cue=cue, link=link,
                                          support=cues[cue]))
    if len(labels) > 1:
        return finish("competing_labels")
    if not body["paths"]:
        return finish("no_dictionary_path")
    label = next(iter(labels))
    node = senses[label]
    body["suggestion"] = dict(label=label, origin=node["origin"],
                              glosses=node["sense"].get("glosses", [])[:3])
    return finish("dictionary_hypothesis")


def run(core, path, word, sentence):
    with closing(sqlite3.connect(path.resolve().as_uri() + "?mode=ro", uri=True)) as db:
        db.execute("BEGIN")
        return report(core, db, word, sentence)
