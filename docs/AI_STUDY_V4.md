# Lernplanung V4

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Im Ordner `chain/ai-engine` ausführen.

```bash
python -B ai_core.py plan
python -B ai_core.py study --source sergej
python -B ai_core.py plan
python -B ai_core.py audit
```

Der Plan liest beide lokalen Speicher ohne Änderungen. Er enthält die
beiden Köpfe und einen reproduzierbaren Hash. Er zeigt Konflikte, fehlende
Bedeutungen, fällige Wiederholungen und Fragen zur Quellenprüfung.
Die Ausgabe kann private Sätze enthalten.

Aktive, unterstützende und unbestrittene Verbindungen mit Fokus und Satz
liefern Aufgaben. Gleich normalisierte Kontexte derselben Sprache und
desselben Fokus werden wie im Lernkern gruppiert. Ein Kontextvorschlag
aus einem anderen Satz schließt die Lücke nicht. Eine explizite Lektion
einschließlich eines freien Labels zählt als Antwort. Widersprüche landen
in der Konfliktliste. Unbrauchbare Fokusangaben erscheinen separat.
Quellenfragen werden nach festen Regeln bei jedem Plan neu erzeugt.
Sie sind Denkanstöße ohne externe Prüfung oder Erledigungsstatus.

Study bietet standardmäßig die erste fehlende Bedeutung an. Die Nummer
allein eingeben und erst bei der Nachfrage mit ja bestätigen. Enter
überspringt. Nach einer Auswahl endet der Befehl. Eine Wiederholung kann
ab dem nächsten Lernzyklus erscheinen. Bei leerer Liste wird nichts angelegt.

```bash
python -B ai_core.py study --source sergej --pick 2
python -B ai_core.py study --source sergej --review
```

Die Zählung beginnt bei 1. Mit --review zählen nur fällige konfliktfreie
Wortbedeutungen. Eine erneute Bestätigung ist eine neue Lektion.
Für fehlende Bedeutungen wird die gespeicherte Wort-DNA des ersten
repräsentativen Satzes geprüft, sofern vorhanden. Abweichende Hashes
für denselben unveränderten Wortlaut blockieren die Auswahl. Änderungen
am Netz während der Abfrage werden erneut geprüft. Die Speicher haben
keine gemeinsame Transaktion. Study schreibt ausschließlich Wortlektionen.
Kein automatisches Training, keine Governance und keine Änderung am Netz.
