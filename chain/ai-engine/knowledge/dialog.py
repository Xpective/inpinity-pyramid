"""Guided local word-sense feedback, using stable sense IDs instead of menu indices."""
from pathlib import Path
from tempfile import TemporaryDirectory

import re

from knowledge import links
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


def link_turn(path, lookup, source, language, word, sentence, report, answer, read, write):
    path = path.with_name("links.sqlite")
    current = links.load(path)
    if answer == "satz":
        subject, sep, value = sentence.partition(" ist ") if language == "de" else ("", "", "")
        if not sep or " ist " in value:
            write("Für andere Satzformen bitte ai_core.py link verwenden.")
            return False
        write(f'Vorschlag · {subject} → ist → {value}')
        locator = read("Belegstelle oder Enter zum Abbrechen > ").strip()
        if not locator:
            return False
        item = links.edge(language, subject, "ist", language, value, source, locator,
                          sentence=sentence, dna=report["dna_sha256"], focus=word)
    else:
        raw = answer.removeprefix("zahl ").strip()
        if not raw.isascii() or not raw.isdecimal() or len(raw) > 8:
            write("Bitte Nummer, zahl N, satz oder Enter eingeben.")
            return False
        options = links.proposals(language, word)
        matches = [c for c in options if c["total"] == int(raw)]
        if len(matches) != 1:
            write("Keine eindeutige Schreibweise für diesen Wert. " +
                  " · ".join(f'{c["form"]} = {c["total"]}' for c in options))
            return False
        c = matches[0]
        write(f'{word} → {c["form"]} ({c["language"]}) · ' +
              " + ".join(str(v) for _, v in c["letters"]) + f' = {c["total"]}')
        write("Die Rechnung gilt für diese Schreibweise. Die Zuordnung bestätigst du selbst.")
        item = links.edge(language, word, "script_form", c["language"], c["form"], source,
                          "dialog/script_form", sentence=sentence, dna=report["dna_sha256"], focus=word)
    if read("Als eigene Verbindung speichern? [ja/N] > ").strip().casefold() != "ja":
        return False
    if lookup(language, word, sentence)["dna_sha256"] != report["dna_sha256"]:
        raise ValueError("Wörterbuch geändert, bitte erneut prüfen")
    new = links.load(path, item, current.head)
    write(f'Wissensnetz · Version {len(new.events)} · ' +
          ("bereits gespeichert" if new.head == current.head else "gespeichert"))
    return True


def turn(path, lookup, source, language, word, sentence, read, write, *, lesson_only=False, expected=None):
    core, _ = transact(path, expected=expected)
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
            variant = any("alternative letter-case form" in g for g in c["glosses"])
            flags.append("Beispiel für Schreibvariante" if variant else "Beispielhinweis")
        write(f'{i}. {describe(c)}' + (" [" + ", ".join(flags) + "]" if flags else ""))
    if report["raw_example_suggestion"] and not report["example_suggestion"]:
        write("Nach dem Artikelfilter bleibt kein eindeutiger Beispielhinweis.")
    if not lesson_only:
        write("Zahlen außerhalb der Liste prüfen einen Buchstabenwert. satz prüft einen deutschen ist-Satz.")
    while True:
        prompt = "Nur die Nummer der Bedeutung oder Enter zum Überspringen > " if lesson_only else (
            "Bedeutung Nr. | zahl N | satz | Enter zurück > ")
        answer = read(prompt).strip()
        if not answer:
            return
        if answer.isascii() and answer.isdecimal() and len(answer) <= 6 and 1 <= int(answer) <= len(options):
            break
        if lesson_only or re.match(r"^[0-9]+\s+.", answer):
            write(f"Bitte nur eine Zahl von 1 bis {len(options)} eingeben. Beispiel: 1")
            continue
        if link_turn(path, lookup, source, language, word, sentence, report, answer, read, write):
            write("Die Wortbedeutung kannst du jetzt getrennt auswählen oder mit Enter offenlassen.")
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
            if not re.fullmatch("[a-z]{2,3}", language):
                write("Nur Sprachcode eingeben. Für Terminalbefehle zuerst mit Enter beenden.")
                continue
            word = read("Wort > ").strip()
            sentence = read("Satz > ").strip()
            try:
                turn(path, lookup, source, language, word, sentence, read, write)
            except ValueError as exc:
                write("Eingabe nicht gespeichert · " + display(exc))
    except (EOFError, KeyboardInterrupt):
        write("Dialog beendet.")
    state = transact(path)[0].state()
    state["link_version"] = len(links.load(path.with_name("links.sqlite")).events)
    return state


def start(path, lookup, source, sandbox):
    if sandbox:
        print("Probelauf · Alle Lektionen dieser Sitzung sind temporär.")
        with TemporaryDirectory() as folder:
            return {"sandbox": True, "final_state": session(Path(folder) / "trial.sqlite", lookup, source)}
    print("Lokaler Lernspeicher · Bestätigte Sätze bleiben im Klartext gespeichert.")
    return {"sandbox": False, "final_state": session(path, lookup, source)}
