# Lernkern V7 – Strategien vergleichen

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Im Ordner `chain/ai-engine` ausführen.

```bash
python -B ai_core.py improve
python -B ai_core.py improve --demo
```

Der erste Aufruf liest den persönlichen Lernstand. Er zählt eindeutige
Beispiele je Aufgabe, Sprache und Fokuswort. Für einen Qualitätsvergleich
fehlen ohne separate Prüfdatei die Sollantworten. Die Demo arbeitet
ausschließlich im Arbeitsspeicher mit [synthetischen Fällen](../chain/ai-engine/datasets/improvement_v7.json).
Sie schreibt weder Lektionen noch Verbindungen.

## Eigene Prüfung

`python -B ai_core.py improve --file /pfad/pruefung.json` verwendet die
persönlichen Lektionen. Die JSON-Datei hat genau die drei Listen development,
test und retention der Demo, ohne lessons. Pro Liste sind 1 bis 100
vollständige Fälle im V1-Lektionsformat erforderlich. Für Wörterbuchlektionen
sind die erwarteten Labels die passenden Bedeutungs-IDs. IDs und normalisierte
Sätze derselben Sprache dürfen zwischen Training und Prüfgruppen nicht
überlappen. Das verhindert keine Paraphrasen oder abhängige Quellen.
Die Fälle vor dem Vergleich festlegen und für weitere Optimierungen einen
frischen Abschlusstest vorsehen. Der Bericht enthält Fall-IDs und Hashes im
lokalen Verzeichnis ~/.inpinity-ai/learning-core/improvement-v7.

## Auswahl

Das aktuelle Verfahren berücksichtigt Wörter und direkte Nachbarn.
words-only zählt nur gemeinsame Kontextwörter. nearest-jaccard vergleicht
die Schnittmenge der Merkmale mit ihrer Vereinigung und verwendet pro Label
den höchsten Anteil. Artikelfilter, Aufgabengrenzen und Enthaltung bei
Gleichstand bleiben erhalten. Nur die Entwicklung entscheidet über die Auswahl.
Mehr gewonnene Fälle, weniger Fehler und zuletzt der Strategiename bestimmen
die Reihenfolge. Der bestehende Evolution Controller markiert Fehler und
unbeantwortete Entwicklungsfälle zur Prüfung.

Ein Vorschlag braucht einen zusätzlichen richtigen Fall in Entwicklung und
Abschlusstest. Kein früher richtiger Fall darf verloren gehen, auch durch
Enthaltung. Neue Fehler sperren den Vorschlag. Die Wiederholungsgruppe muss
mindestens einen bereits richtig beantworteten Fall enthalten. Sie prüft
Rückschritte beim Strategiewechsel, keinen zeitlichen Gedächtnisverlust.
Nach einem Fehlschlag wird keine zweite Strategie am Abschlusstest ausgewählt.

keep_baseline behält das bisherige Verfahren. reject_candidate verwirft
die Auswahl. propose_for_review legt einen Kandidaten zur Prüfung vor.
Kein Ergebnis aktiviert ein Modell oder ändert Code. Die kleine Demo ist
ein Funktionstest und keine unabhängige Messung der Sprachqualität.
