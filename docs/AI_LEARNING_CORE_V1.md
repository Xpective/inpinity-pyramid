# Lernkern V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Der lokale Kern verbindet Wort-DNA, Kontextlernen, Wiederholung, Prüfung und
Merkle-Belege. Das Cosmos-Modul x/ai bleibt separat. Der Lernkern sendet
keine Transaktionen. Er führt auch keine erkannten Absichten aus.

## Reproduzierbarer Versuch

Im Verzeichnis `chain/ai-engine` ausführen.

```bash
python -B -m unittest
python -B ai_core.py demo
```

Die Demo verwendet eine temporäre SQLite-Datei. Sie prüft sechs neue Sätze
vor dem Lernen, nach fünf Beispielen und nach der Korrektur des ersten
Beispiels. Das absichtlich falsche Beispiel stammt aus dem Demokurs.

| Phase | Richtig | Falsch | Offen |
|---|---:|---:|---:|
| Leer | 0 | 0 | 6 |
| Erste fünf Lektionen | 4 | 1 | 1 |
| Nach Korrektur | 5 | 0 | 1 |

„Die Bank vergibt Kredit“ wechselt von Sitzplatz zu Geldinstitut. Der Satz
mit Park bleibt bei Sitzplatz. Für „Bank“ allein fehlt ein Hinweis.
Der letzte Fall zählt als Enthaltung. Die sechs konstruierten Fälle sind
ein Funktionstest. Eine belastbare Qualitätsmessung erfordert separat
erhobene und vor dem Lernen festgelegte Prüfdaten.

## Eigener Versuch in einem getrennten Verzeichnis

```bash
work=$(mktemp -d)
python -B ai_core.py --home "$work" learn --source ich --id 1 --word Bank --sentence "Kredit bei der Bank" --label Sitzplatz
python -B ai_core.py --home "$work" ask --word Bank --sentence "Die Bank vergibt Kredit"
python -B ai_core.py --home "$work" learn --source ich --id 2 --word Bank --sentence "Kredit bei der Bank" --label Geldinstitut
python -B ai_core.py --home "$work" ask --word Bank --sentence "Die Bank vergibt Kredit"
python -B ai_core.py --home "$work" history --id 1
python -B ai_core.py --home "$work" review
python -B ai_core.py --home "$work" proof --id 2
python -B ai_core.py --home "$work" audit
```

Ohne `--home` liegt der Speicher unter
`~/.inpinity-ai/learning-core/lessons.sqlite`. Die Sätze sind lokal im
Klartext gespeichert. Nur learn und train schreiben in diesen Speicher.
Keine Geheimnisse oder personenbezogenen Sätze verwenden. Eine Quellenangabe
ist eine Selbstauskunft. Wer Zugriff auf den Speicher hat, kann auch unter
fremder Quellenkennung schreiben.

## Wörterbuch und weitere Aufgaben

```bash
python -B ai_core.py ask --dictionary --word Liebe --sentence "Liebe verbindet Menschen"
python -B ai_core.py ask --task pos --word lieben --sentence "Wir lieben Musik"
python -B ai_core.py ask --task intent --sentence "Bitte übersetze Frieden"
python -B ai_core.py next --language de --sentence "Bank im"
```

Das Wörterbuch wird nur auf Anforderung schreibgeschützt geöffnet.
Die Wort-DNA enthält hier den Satzkontext. Ihr Hash kann sich deshalb vom
früheren Lauf ohne Satz unterscheiden. Ein identisches Wörterbuchbeispiel
wird vom bestehenden Kontextfilter abgewiesen. Die Ausgabe trennt den
Beispielvorschlag vom gelernten Ergebnis. Zum Bestätigen learn mit demselben
Wort und Satz, eigener ID, Quelle und `--sense-id` statt `--label` verwenden.
Die ID muss unter den aktuellen Kandidaten stehen. Eine gelernte ID ohne
passenden aktuellen Eintrag erhält keine Glosse. Freie Labels und importierte
Daten sind ungeprüfte Angaben. Ein leerer persönlicher Speicher kennt die
Demolektionen nicht.

Für Stapel dienen `train --file` und `exam --file` mit JSON-Listen wie in
[diesen Lektionen](../chain/ai-engine/datasets/core_lessons.json) und der
[Prüfung](../chain/ai-engine/datasets/core_exam.json). Die Prüfung lehnt
bekannte IDs und wiederholte normalisierte Sätze derselben Sprache ab.
Paraphrasen oder gemeinsame Herkunft kann sie nicht ausschließen.
Prüfungen verändern den Lernstand nicht.

## Modell und Grenzen

* Der Klassifikator vergleicht nur dieselbe Aufgabe, Sprache und dasselbe
  normalisierte Fokuswort. Für Absichten entfällt das Fokuswort. Exakte
  Kontexte haben Vorrang. Sonst zählt jedes gemeinsame Kontextwort einmal
  pro Trainingskontext, direkte Nachbarn zusätzlich nach Seite. Auch ein
  häufiges Wort kann den Ausschlag geben. Stimmen sind keine Wahrscheinlichkeiten.
* Bei Gleichstand, fehlenden Hinweisen oder exakt widersprüchlichem Kontext
  bleibt die Antwort offen. Umstrittene Kontexte stimmen bei neuen Sätzen
  nicht mit. Die Ausgabe zeigt bis zu zwölf beteiligte Kontexte. Die
  Wortfortsetzung zählt unabhängig von Labels alle verschiedenen Lernsätze
  derselben Sprache mit zwei oder einem vorausgehenden Wort.
* Eine neue ID derselben Quelle ersetzt deren Bewertung für denselben
  Kontext. Gleiche ID und gleicher Inhalt sind idempotent. Abweichender
  Inhalt unter derselben ID verwirft den gesamten Stapel. Fehlversuche
  werden nach einem Lernereignis, bestätigte Treffer in wachsenden Abständen
  vorgelegt. Konflikte stehen zuerst. Es gibt keinen Hintergrunddienst.
* Maximal 4096 Ereignisse je Speicher und 500 Prüfbeispiele je Prüfung.
  SQLite serialisiert Schreibzugriffe. Der Neustart rekonstruiert den Index
  und prüft jeden Zwischenstand. Große Mengen ähnlicher Sätze können beim
  Wiederaufbau quadratischen Aufwand verursachen.
* Der Merkle-Root bindet die geordneten Lektionen einschließlich überholter
  Bewertungen. Der Kopf bindet zusätzlich Vorgänger, Version und Startregel.
  Einen unabhängig gesicherten Kopf mit `--expected HASH audit` prüfen.
  Ohne externen Vergleich bleiben vollständiger Austausch und Abschneiden
  am Ende möglich. Die Belege beweisen weder richtige Labels noch die
  Ausführung eines Trainings. Sie sind keine Genome-V3-Quittungen.

## Einordnung der Ideensammlung

| Ideen | Umsetzung und Grenze |
|---|---|
| A01–A05, B01, B03–B07, K01–K02 | Lokale Ereignisfolge, Quellen, Regel-, Lektions- und Prüfhash, Wiederaufbau. Kein vollständiges Softwaremanifest. |
| A14–A15, A22, E01–E03, E05–E06, S06–S08, S11–S12 | Transferprüfung, Gegenfälle, Wiederholung und Korrekturverlauf. Langzeitmessung steht aus. |
| S01–S02, S04–S05, S09, L01–L08, L12, D05–D06 | Kontext, Konflikte, mehrsprachige Aufgaben und Wort-DNA mit separaten Ebenen für Formen, Lautung, Herkunft und Beziehungen. Keine automatische Gleichsetzung verschiedener Sprachen. |
| C01, C03–C04, C06, E07–E08, E10–E12, S10, M01 | Lokale Belege, Wörterbuchgraph und angeleitete Korrektur. Historische Lesarten, Genome und Controller bleiben eigenständige Werkzeuge. Keine autonomen Regeländerungen. |
| A06–A10, B09–B11, P01–P10 | Zahlen bleiben explorativ und beeinflussen keine Antwort, Rarity oder Claims. |
| E04, K03, B08, B12 | Zeichenmodelle bleiben separat. Unabhängige Ausführung, Governance und ZKML sind offen. |

Nächste Messung mit eingefrorenem mehrsprachigem Testsatz, Vergleich gegen
reines Nachschlagen und erneuter Prüfung früherer Aufgaben nach jeder Korrektur.
