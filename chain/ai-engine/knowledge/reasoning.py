"""One-step local inferences with explicit, sentence-scoped counterevidence."""
from collections import defaultdict

from dictionaries.normalization import normalize
from knowledge import links
from knowledge.learning_core import checked, context, transact
from knowledge.word_dna import tokens
from pyramid_language import commitment


def key(lang, subject, predicate, value, sentence):
    return lang, subject, predicate, lang, value, sentence


def statement_key(identity):
    lang, subject, predicate, target, value, sentence = identity
    # Compare sentence-final punctuation for local counterchecks only.
    if predicate in ("ist", "refers_to"):
        value = value.removesuffix(".")
        sentence = sentence.removesuffix(".")
    return lang, subject, predicate, target, value, sentence


def build(core, graph, word=None):
    if word is not None:
        checked(word, 128)
    index = defaultdict(list)
    by_subject = defaultdict(dict)
    counter_index = defaultdict(list)
    for row in graph.query()["links"]:
        identity = links.identity(row)
        index[identity].append(row)
        if row["stance"] == "denies":
            counter_index[statement_key(identity)].append(row["version"])
        if row["stance"] == "supports" and row["language"] == row["target_language"]:
            by_subject[row["language"], row["subject"], row["predicate"], row["sentence"]][identity] = row

    cases = {}
    def propose(rule, claim, premises, lessons=()):
        lang, subject, predicate, _, value, sentence = claim
        uid = commitment([rule, claim])
        if uid not in cases:
            if len(cases) >= 500:
                raise ValueError("Mehr als 500 Fälle. Suche mit --word einschränken.")
            cases[uid] = dict(id=uid, rule=rule, language=lang, subject=subject, predicate=predicate,
                              value=value, sentence=sentence, lesson_ids=sorted(lessons), premises=set())
        cases[uid]["premises"].update(links.identity(p) for p in premises)

    for identity, rows in index.items():
        lang, subject, predicate, target, value, sentence = identity
        if lang != target or predicate not in ("ist", "instance_of", "refers_to"):
            continue
        # The outer identity fixes the subject, value, and scope of this
        # premise. Iterating other identities of the same subject here
        # would mix relation targets, including the conclusion itself.
        # Only the second step uses the subject index.
        for row in rows:
            if row["stance"] != "supports":
                continue
            focus = row["focus"]
            if word and normalize(word) not in [normalize(w) for w in (subject, focus)]:
                continue
            if predicate == "ist":
                if not focus or not sentence or not row["dna"] or len(tokens(subject)) < 2:
                    continue
                try:
                    k = context("sense", lang, focus, sentence)
                except ValueError:
                    continue
                if (tokens(focus)[0] not in tokens(subject) or len(core.labels(k)) != 1
                        or not sentence.startswith(subject + " ist ") or sentence != subject + " ist " + value):
                    continue
                propose("focus_reference", key(lang, focus, "refers_to", subject, sentence),
                        [row], core.active[k].values())
            else:
                if predicate == "refers_to" and not sentence:
                    continue
                step, result = ("ist", "ist") if predicate == "refers_to" else ("subclass_of", "instance_of")
                for other in by_subject[lang, value, step, sentence].values():
                    end = other["value"]
                    if len({normalize(subject), normalize(value), normalize(end)}) != 3:
                        continue
                    propose("reference_transfer" if step == "ist" else "class_membership",
                            key(lang, subject, result, end, sentence), [row, other])

    for case in cases.values():
        claim = key(case["language"], case["subject"], case["predicate"], case["value"], case["sentence"])
        premises = sorted(case.pop("premises"))
        evidence = [r for p in premises for r in index[p]]
        direct = index.get(claim, [])
        counter = sorted({v for p in premises + [claim] for v in counter_index[statement_key(p)]})
        support = [r["version"] for r in direct if r["stance"] == "supports"]
        status = "blocked" if counter else "recorded" if support else "hypothesis"
        case.update(status=status, counter_versions=counter, direct_versions=support,
                    premise_versions=[r["version"] for r in evidence if r["stance"] == "supports"],
                    sources=sorted({r["source"] for r in evidence + direct}))
        if case["rule"] == "focus_reference":
            case["question"] = f'Bezeichnet „{case["subject"]}“ in diesem Satz „{case["value"]}“?'
    return dict(schema=1, lesson_head=core.head, network_head=graph.head, cases=list(cases.values()))


def run(network, core, word, reviewer, read=input, write=print):
    graph = links.load(network)
    report = build(core, graph, word)
    if reviewer is None:
        return dict(report, report_sha256=commitment(report))
    checked(reviewer, 128)
    pending = [c for c in report["cases"] if c["rule"] == "focus_reference" and c["status"] == "hypothesis"]
    if len(pending) != 1:
        raise ValueError("Genau eine offene Namenszuordnung erforderlich. Bitte zuerst reason prüfen.")
    case = pending[0]
    write(case["sentence"])
    write(case["question"])
    write("Nur diese Zuordnung wird im lokalen Wissensnetz gespeichert.")
    try:
        answer = read("ja / nein / Enter überspringen > ").strip().casefold()
    except (EOFError, KeyboardInterrupt):
        answer = ""
    if answer not in ("ja", "nein"):
        return {"saved": False, "network_head": graph.head}
    transact(network.with_name("lessons.sqlite"), expected=core.head)
    item = links.edge(case["language"], case["subject"], "refers_to", case["language"], case["value"],
                      reviewer, "reason/" + case["id"], "supports" if answer == "ja" else "denies",
                      sentence=case["sentence"])
    updated = links.load(network, item, expected=graph.head)
    return dict(saved=True, version=len(updated.events), network_head=updated.head, stance=item["stance"])
