"""Guided local word-sense feedback, using stable sense IDs instead of menu indices."""
from pathlib import Path
from tempfile import TemporaryDirectory

from knowledge.learning_core import ARTICLES, checked, transact
from pyramid_language import commitment


def suggestion(language, candidates):
    blocked = ARTICLES.get(language, ())
    scores = [(len(set(c["overlap"]) - set(blocked)), c["sense"]) for c in candidates]
    best = max((score for score, _ in scores), default=0)
    winners = [sid for score, sid in scores if score == best and score]
    return winners[0] if len(winners) == 1 else None


def display(value):
    return "".join(ch if ch.isprintable() else " " for ch in str(value))


def describe(c):
    return display(f'{c["pos"]} · {" / ".join(c["glosses"])} · Zeile {c["origin"]["line"]}')


def turn(path, lookup, source, language, word, sentence, read, write):
    core, _ = transact(path)
    pred = core.predict("sense", language, word, sentence)
    report = lookup(language, word, sentence)
    options = report["candidates"]
    if not options:
        write("Keine Bedeutungen zur Auswahl.")
        return
    write(f'{word} · {language} · {len(options)} Bedeutungen')
    if pred["reason"] == "conflict":
        write("Quellen widersprechen sich. Deine Auswahl ändert nur deine eigene Bewertung.")
    elif pred["answer"] is None:
        write("Keine eindeutige gelernte Antwort.")
    elif not any(c["sense"] == pred["answer"] for c in options):
        write("Gelernte Angabe ohne aktuelle Zuordnung: " + display(pred["answer"]))
    for i, c in enumerate(options, 1):
        flags = []
        if c["sense"] == pred["answer"]:
            flags.append("gelernt" if pred["reason"] == "recall" else "aus Kontext")
        if c["sense"] == report["example_suggestion"]:
            flags.append("Beispielhinweis")
        write(f'{i}. {describe(c)}' + (" [" + ", ".join(flags) + "]" if flags else ""))
    if report["raw_example_suggestion"] and not report["example_suggestion"]:
        write("Nach dem Artikelfilter bleibt kein eindeutiger Beispielhinweis.")
    while True:
        answer = read("Welche Bedeutung passt? Nummer oder Enter zum Überspringen > ").strip()
        if not answer:
            return
        if answer.isascii() and answer.isdecimal() and len(answer) <= 6 and 1 <= int(answer) <= len(options):
            break
        write("Bitte eine angezeigte Nummer wählen.")
    selected = options[int(answer)-1]
    write(f'{sentence} → {describe(selected)}')
    if read("Als Lektion speichern? [ja/N] > ").strip().casefold() != "ja":
        return
    fresh = lookup(language, word, sentence)
    if fresh["dna_sha256"] != report["dna_sha256"] or selected not in fresh["candidates"]:
        raise ValueError("Wörterbuch geändert, bitte erneut auswählen")
    item = dict(task="sense", language=language, word=word, sentence=sentence,
                label=selected["sense"], source=source)
    item["id"] = "dialog-" + commitment([core.head, item])
    updated, changes = transact(path, [item], expected=core.head)
    write(f'Gespeichert · Version {len(updated.events)} · ID {item["id"]}')
    if changes[0]["supersedes"]:
        write("Ersetzt eigene Bewertung " + changes[0]["supersedes"])
    if updated.predict("sense", language, word, sentence)["reason"] == "conflict":
        write("Der Quellenkonflikt bleibt offen.")


def session(path, lookup, source, read=input, write=print):
    checked(source, 128)
    try:
        while True:
            language = read("Sprache [de/grc/he/…] oder Enter zum Beenden > ").strip()
            if not language:
                break
            word = read("Wort > ").strip()
            sentence = read("Satz > ").strip()
            try:
                turn(path, lookup, source, language, word, sentence, read, write)
            except ValueError as exc:
                write("Eingabe nicht gespeichert · " + display(exc))
    except (EOFError, KeyboardInterrupt):
        write("Dialog beendet.")
    return transact(path)[0].state()


def start(path, lookup, source, sandbox):
    if sandbox:
        print("Probelauf · Alle Lektionen dieser Sitzung sind temporär.")
        with TemporaryDirectory() as folder:
            return {"sandbox": True, "final_state": session(Path(folder) / "trial.sqlite", lookup, source)}
    print("Lokaler Lernspeicher · Bestätigte Sätze bleiben im Klartext gespeichert.")
    return {"sandbox": False, "final_state": session(path, lookup, source)}
