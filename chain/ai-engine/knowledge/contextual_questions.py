"""Local-only context resolution for the existing Curiosity queue.

Keep the original report/commitments unchanged. No writes or external lookups.
"""
import re
from knowledge import curiosity, learning_core, links, reasoning, study
from pyramid_language import commitment


def link_view(row):
    return {k: row[k] for k in ("version", "language", "subject", "predicate",
                               "value", "target_language", "sentence", "source",
                               "locator", "stance")}


def lesson_refs(row):
    return {"lesson_context_sha256": commitment(learning_core.context(
                row["task"], row["language"], row["word"], row["sentence"])),
            "lesson_records_sha256": commitment(sorted(row["ids"]))}


def build(core, graph, lookup=None):
    queue = curiosity.build(core, graph, limit=10, minutes=60)
    plan = study.plan(core, graph)
    cases = {c["id"]: c for c in reasoning.build(core, graph)["cases"]}
    active = {r["version"]: r for r in graph.query()["links"]}
    due = {tuple(sorted(lesson_refs(r).items())): r for r in core.due()}
    questions = []
    for task in queue["tasks"]:
        refs, kind = task["references"], task["kind"]
        item = {"id": task["id"], "resolved": True, "context": {}, "evidence": [],
                "question": task["question"]}
        if kind in ("inference_review", "blocked_inference"):
            c = cases.get(refs["case_id"])
            if c is None:
                raise ValueError("unresolved reasoning case")
            claim = {k: c[k] for k in ("language", "subject", "predicate", "value", "sentence", "rule", "status")}
            item["context"] = claim
            item["question"] = (f'Welche Belege sprechen für oder gegen die Folgerung '
                                f'„{c["subject"]} {c["predicate"]} {c["value"]}“?')
            versions = sorted(set(c["premise_versions"] + c["direct_versions"] + c["counter_versions"]))
        elif kind in ("review", "lesson_conflict"):
            r = due.get(tuple(sorted(refs.items())))
            if r is None:
                raise ValueError("unresolved lesson context")
            item["context"] = {k: r[k] for k in ("task", "language", "word", "sentence")}
            values = sorted(core.labels(learning_core.context(
                r["task"], r["language"], r["word"], r["sentence"])))
            meanings = {}
            if lookup and r["task"] == "sense" and any(re.fullmatch("[a-f0-9]{64}", v) for v in values):
                try:
                    result = lookup(r["language"], r["word"], r["sentence"])
                    meanings = {c["sense"]: c["glosses"] for c in result["candidates"]}
                except (ValueError, OSError, KeyError):
                    pass
            labels = []
            for value in values:
                glosses = meanings.get(value)
                if glosses:
                    labels.append({"text": " / ".join(glosses), "resolved": True})
                elif re.fullmatch("[a-f0-9]{64}", value):
                    labels.append({"text": "Gespeicherte Bedeutungs-ID (nicht im Wörterbuch aufgelöst)", "resolved": False})
                else:
                    labels.append({"text": value, "resolved": True})
            item["context"]["learned_labels"] = labels
            if r["task"] == "sense":
                item["question"] = f'Welche Bedeutung hat „{r["word"]}“ im Satz „{r["sentence"]}“?'
            elif r["task"] == "pos":
                item["question"] = f'Welche Wortart hat „{r["word"]}“ im Satz „{r["sentence"]}“?'
            else:
                item["question"] = f'Welche Absicht drückt der Satz „{r["sentence"]}“ aus?'
            if kind == "lesson_conflict":
                item["question"] += " Welche der gespeicherten Bewertungen ist zu korrigieren?"
            versions = []
        else:
            versions = refs.get("link_versions", [])
            if not versions or any(v not in active for v in versions):
                raise ValueError("unresolved link reference")
            row = active[versions[0]]
            item["context"] = {k: row[k] for k in ("language", "subject", "predicate", "value", "sentence", "focus")}
            if kind == "source_check":
                match = next((x for x in plan["source_checks"] if x["version"] == row["version"]), None)
                if match is None:
                    raise ValueError("unresolved source check")
                item["question"] = match["question"]
            elif kind in ("missing_sense", "dna_drift"):
                item["question"] = f'Welche Bedeutung hat „{row["focus"]}“ im Satz „{row["sentence"]}“?'
                if kind == "dna_drift":
                    item["question"] += " Welche Quelle belegt die passende Wort-DNA?"
            elif kind == "invalid_context":
                item["question"] = f'Wie muss der Kontext „{row["sentence"]}“ für „{row["focus"]}“ korrigiert werden?'
            elif kind == "link_conflict":
                item["question"] = f'Welche Belege sprechen für oder gegen „{row["subject"]} {row["predicate"]} {row["value"]}“?'
            else:
                raise ValueError("unknown review kind")
        if any(v not in active for v in versions):
            raise ValueError("inactive evidence reference")
        item["evidence"] = [link_view(active[v]) for v in versions[:12]]
        item["evidence_total"] = len(versions)
        questions.append(item)
    return {"schema": 1, "kind": "inpinity-contextual-questions",
            "queue": queue, "questions": questions, "local_only": True,
            "learning_mutated": False, "reward_reserved": False}


def run(path, lookup=None):
    core = learning_core.transact(path)[0]
    graph = links.load(path.with_name("links.sqlite"))
    result = build(core, graph, lookup)
    # Detect updates during separate reads. This is not a cross-DB atomic snapshot.
    learning_core.transact(path, expected=core.head)
    links.load(path.with_name("links.sqlite"), expected=graph.head)
    return result
