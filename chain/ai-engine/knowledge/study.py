"""Read-only planning across lesson and link ledgers, with one optional sense review."""
from knowledge import dialog, links
from knowledge.learning_core import checked, context, transact
from pyramid_language import commitment


def plan(core, graph):
    conflicts = {}
    gaps = {}
    checks = []
    skipped = []
    for row in graph.query()["links"]:
        version = row["version"]
        if row["contested"]:
            group = conflicts.setdefault(links.identity(row), {
                "kind": "link_conflict", "question": f'Welche Belege sprechen für oder gegen „{row["subject"]} {row["predicate"]} {row["value"]}“?',
                "versions": []})
            group["versions"].append(version)
            continue
        if row["stance"] != "supports":
            continue
        if row["predicate"] == "refers_to" and row["locator"].startswith("reason/"):
            question = (f'Welche unabhängige Quelle belegt den bestätigten Bezug von '
                        f'„{row["subject"]}“ auf „{row["value"]}“ in diesem Satz?')
        elif row["predicate"] == "script_form":
            question = (f'Welche Quelle belegt die Zuordnung von „{row["subject"]}“ zu '
                        f'„{row["value"]}“ unabhängig vom Zahlenwert {row["calculation"]["total"]}?')
        else:
            question = (f'Belegt „{row["locator"]}“ die Aussage '
                        f'„{row["subject"]} {row["predicate"]} {row["value"]}“ im Kontext?')
        checks.append({"kind": "source_check", "version": version, "question": question})
        if not row["focus"] or not row["sentence"]:
            continue
        args = row["language"], row["focus"], row["sentence"]
        try:
            key = context("sense", *args)
        except ValueError:
            skipped.append(version)
            continue
        # A transferred prediction never closes a gap. Only explicit lessons do.
        if core.labels(key):
            continue
        gap = gaps.setdefault(key, dict(kind="missing_sense", language=args[0], word=args[1],
                                        sentence=args[2], versions=[], dna=row["dna"],
                                        question=f'Welche Bedeutung hat „{args[1]}“ in „{args[2]}“?'))
        gap["versions"].append(version)
        if args == (gap["language"], gap["word"], gap["sentence"]) and row["dna"]:
            if gap["dna"] and gap["dna"] != row["dna"]:
                gap["drift"] = True
            gap["dna"] = row["dna"]
    urgent = list(conflicts.values())
    reviews = []
    for due in core.due():
        if due["conflict"]:
            urgent.append(dict(due, kind="lesson_conflict", question="Welche Bewertung ist zu korrigieren?"))
        else:
            reviews.append(dict(due, kind="review", question="Gilt die gelernte Zuordnung noch?"))
    report = dict(schema=1, lesson_head=core.head, network_head=graph.head,
                  conflicts=urgent, missing=list(gaps.values()), reviews=reviews,
                  source_checks=checks, invalid_context_versions=skipped)
    return dict(report, plan_sha256=commitment(report))


def study(path, lookup, source, expected=None, review=False, read=input, write=print, pick=1):
    checked(source, 128)
    network = path.with_name("links.sqlite")
    core = transact(path, expected=expected)[0]
    graph = links.load(network)
    report = plan(core, graph)
    queue = ([v for v in report["reviews"] if v["task"] == "sense"]
             if review else report["missing"])
    if not queue:
        return {"status": "no_due_sense" if review else "no_missing_sense",
                "conflicts": len(report["conflicts"]), "plan_sha256": report["plan_sha256"]}
    if not 1 <= pick <= len(queue):
        raise ValueError("Aufgabennummer außerhalb des Lernplans")
    task = queue[pick-1]
    write(task["question"])
    write(task["sentence"])
    if task.get("drift"):
        raise ValueError("Verschiedene Wort-DNA-Stände. Bitte Quellen prüfen.")

    def guarded(language, word, sentence):
        data = lookup(language, word, sentence)
        if task.get("dna") and task["dna"] != data["dna_sha256"]:
            raise ValueError("Wort-DNA hat sich seit der Verknüpfung geändert")
        links.load(network, expected=graph.head)
        return data

    try:
        dialog.turn(path, guarded, source, task["language"], task["word"], task["sentence"],
                    read, write, lesson_only=True, expected=core.head)
    except (EOFError, KeyboardInterrupt):
        write("Lernrunde beendet.")
    after = transact(path)[0]
    current = links.load(network)
    return {"lesson_version": len(after.events), "network_version": len(current.events),
            "remaining_missing": len(plan(after, current)["missing"]),
            "head": after.head}
