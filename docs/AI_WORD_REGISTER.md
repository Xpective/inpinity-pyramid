# Wortregister im Explorer

Das lokale Wortregister verbindet den Lerndialog mit der Wortforschung. Es erweitert die Arbeit an L04/L05 und P05 sowie den Lernideen 5 und 8 zu Quellen, Versionierung und offenen Fragen. Die Trennung von Genesis-Identität und veränderlichen Daten folgt den Leitlinien 385–391. Ein gespeicherter Eintrag erzeugt weder einen Besitzanspruch noch eine Vergütung.

## Beispiel Zug

1. Im [Lerndialog](http://127.0.0.1:8001/explorer/ai.html#word-coach) Deutsch wählen, Zug eingeben und „Nur Wort nachschlagen“ drücken. Für eine konkrete Lesart einen Satz wie „Der Zug fährt ab.“ oder „Du bist am Zug.“ verwenden und „Wort erklären“ drücken.
2. Unter „Wortstamm, Herkunft und Beziehungen“ die Quellen prüfen. Einzelne Wortformen und verknüpfte Begriffe lassen sich direkt im Lerndialog öffnen. Bei Bedarf zuvor die aktuelle Auswahl speichern.
3. „Ins Wortregister aufnehmen“ wählen und den lokalen Eintrag bestätigen. Unveränderte Stände werden nur einmal gespeichert. Ein geänderter Satz oder neue Quellen können einen neuen Stand ergeben. Bei Änderungen zwischen Anzeige und Speicherung die Abfrage wiederholen.
4. Das Register im Lerndialog oder im [Wortnetz](http://127.0.0.1:8001/explorer/ai.html#ai-word-network) öffnen. Für Zug lautet die Ziffernfolge 26217, die Summe ist 54. Ist „Züge“ als Form im gespeicherten Eintrag enthalten, findet die Suche auch darüber den Eintrag. Ein leeres Suchfeld zeigt die letzten 50 Stände. Bei einer gezielten Wortnetzsuche läuft auch die Registersuche.
5. „Mit heutigen Quellen prüfen“ erstellt eine neue Vorschau anhand des gespeicherten Wortes und Satzes. Eine persönliche Lektion erfordert weiterhin eine eigene Bestätigung.

## Quellen und Grenzen

- Der Auftrag verwendet den bisherigen Wort-Coach einschließlich Wortmessung, Buchindex, Lerngedächtnis, Wissensnetz und vorhandener Pyramidenfundstellen. Das Register kann auch ohne archivierten Genesis-Pfad gefüllt werden. Es ergänzt die numerische Suche, verändert weder deren Quelldaten noch die Reihenfolge der Entdeckungsseiten.
- Bis zu acht Wörterbucheinträge liefern Formen über den Morphologiegraphen, Grundformen über form_of, Herkunftstexte, explizite Stammangaben und strukturierte Wurzelverweise. Bei einem passenden root-Template wird die dritte Positionsangabe übernommen. Bei fehlenden Angaben bleibt die Herkunft offen. Ein möglicher Stamm aus dem Anfang einer längeren Wortform ist nur eine Schreibbeobachtung und wird nicht als belegter Stamm indexiert.
- Der optionale historische Index unter `~/.inpinity-ai/historical.sqlite` liefert bis zu vier geprüfte Textausschnitte. Wortteile und OCR-Fehler sind möglich. Eine Fundstelle belegt keine Abstammung. Ein beschädigter historischer Beleg verhindert die Aufnahme und lässt den Lerndialog verfügbar.
- Die Suche gleicht normalisierte vollständige Begriffe, Quellenrelationen, Übersetzungen und Zahlencodes ab. Sie ist keine Volltextsuche über alle historischen Bücher. Die Suche im Register zeigt bis zu 50 Treffer über alle Sprachen. Im Lerndialog sind die passenden Registereinträge sprachbezogen.
- Die Datei `~/.inpinity-ai/word-coach/profiles.sqlite` enthält persönliche Angaben, Sätze und Auszüge im Klartext. Der Server benötigt die Option `--enable-word-coach`. Die frühere Browserliste „Gemerkte Pyramidenpfade“ bleibt für den Vergleich der Wort-DNA erhalten. Bilddateien und Bildgedächtnis werden nicht kopiert. Es erfolgt kein Onlineabruf.
- Die Wortforschung bleibt quellenabhängig. Eine vollständige historische Rekonstruktion, das automatische Auflösen von Bedeutungsunterschieden und ein sprachübergreifender Stammbaum sind offen.

## Lokale Prüfung

```sh
cd ~/Desktop/inpinity-pyramid-main
python3 -B chain/ai-engine/ai_core.py coach --language de --word Zug --sentence Zug
printf '%s\n' '{"op":"search","query":"Zug"}' | python3 -B chain/ai-engine/ai_core.py coach-archive
(cd chain/ai-engine && python3 -B -m unittest test_word_index test_root_evolution)
```

Der erste Aufruf erstellt eine Vorschau und kann die übliche Zahlenmessung speichern. Erst nach der Aufnahme im Explorer ist ein Registertreffer zu erwarten.
