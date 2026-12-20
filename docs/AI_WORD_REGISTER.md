# Wortregister im Explorer

Das lokale Wortregister verbindet den Lerndialog mit der Wortforschung. Es erweitert die Arbeit an L04/L05 und P05 sowie den Lernideen 5 und 8 zu Quellen, Versionierung und offenen Fragen. Die Trennung von Genesis-Identität und veränderlichen Daten folgt den Leitlinien 385–391. Ein gespeicherter Eintrag erzeugt weder einen Besitzanspruch noch eine Vergütung.

## Beliebige Begriffe im KI-Studio

Das Register gilt für alle elf Sprachen des Lerndialogs. Ein Suchbegriff darf bis zu 64 Zeichen umfassen. Für eine Einzelabfrage bleibt der Beispielsatz leer. Auch Ausdrücke wie „Goldener Schnitt“, „E-Mail“ und „O’Neill“ lassen sich nachschlagen, als persönliche Lektion bestätigen und separat archivieren. Im Beispielsatz muss der Ausdruck genau einmal vorkommen. Für mehrteilige Ausdrücke bleiben Trennzeichen und Wortfolge relevant.

- Text in einem Ergebnis markieren, Sprache prüfen und „Auswahl erklären“ wählen. Das funktioniert auch in Buchstellen. Eine markierte Stelle löst von sich aus keine Suche aus. Escape schließt die Auswahl.
- In der Wortentdeckung, im Wortnetz, bei verlinkten Wortformen und Übersetzungen den Begriff anklicken. Der Lerndialog prüft die verfügbaren lokalen Quellen. „Ins Wortregister aufnehmen“ speichert nach Bestätigung.
- Bei mehreren Lesarten vergleicht der Lerndialog Wörter aus dem Satz mit den angezeigten Definitionen und Beispielen. Ein identischer Beispielsatz zählt nicht als Hinweis. Nur Wörter, die genau eine der betrachteten Lesarten kennzeichnen, beeinflussen deren Reihenfolge. Das ist eine Suchhilfe. Sie schreibt keine Lektion.
- Ohne numerische Kodierung bleiben Wortregister, Textsuche und persönliche Lektionen verfügbar. Fehlende Wörterbuchbelege, Wurzeln oder Pyramidenpfade werden nicht erfunden. Das Wortregister speichert nur den gewählten Begriff mit seinen Quellen. Verknüpfte Wörter lassen sich als eigene Einträge aufnehmen.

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

## Wortumfeld und Vergleich

Wähle im Wort-Coach ein Wort oder einen Ausdruck und öffne nach der Erklärung das **Wortumfeld**. Es erscheint bei passenden Wörterbuchverweisen. Über **Quellennachweis** oder **Quelle und Buchstelle** kannst du den Verweis prüfen. Ein Klick auf einen verfügbaren Begriff startet eine neue Suche. **Offene Fragen** führt bei fehlenden Belegen oder Widersprüchen zu höchstens drei Vorschlägen für eigene Beispiele.

Die Suche folgt ausdrücklich genannten Grundformen, Ableitungen und verwandten Einträgen einen weiteren Schritt. Pro Suche erscheinen bis zu acht direkte und insgesamt zwölf verschiedene Nachbarn. Gleiche normalisierte Schreibweisen erscheinen nur auf dem ersten gefundenen Weg. Die erste verfügbare Definition und eine lokale Buchstelle bieten Kontext. Sie können eine andere Lesart betreffen. Ein Verweis belegt keine historische Abstammung. Ohne lokales Wörterbuch liefern Bücher weiterhin Textstellen, aber kein solches Verweisnetz.

Erst die bestätigte Aufnahme macht indirekte Verweise im Register rückwärts durchsuchbar. **Mit heutigen Quellen prüfen** vergleicht Lesarten, Buchstellen, historische Treffer und Verweise mit dem jüngsten passenden Stand unter den letzten 50 Registertreffern für das Suchwort. Wort, Sprache und Satz müssen übereinstimmen. Geänderte Belege zählen als entfallen und neu. Je Gruppe zeigt der Explorer bis zu sechs Beispiele. Alte Profile bleiben unverändert lesbar. In Version 1 fehlte das Wortumfeld, deshalb können beim ersten Vergleich bereits vorhandene Verweise als neu erscheinen.

## Beispiele aus Lektüren

1. Suche im Wort-Coach nach einem Begriff aus einem indexierten Text, etwa „Kreis“. Auch Ausdrücke wie „Goldener Schnitt“ sind möglich.
2. Öffne **Beispiele aus Lektüren**. Der Bereich erscheint bei Buchtreffern. Prüfe Quelle, Zeile oder Scanseite und die vorgeschlagene Frage.
3. **Im Satz prüfen** startet eine frische Suche mit dem Ausschnitt. Bei einem älteren Registereintrag können inzwischen andere Quellen vorliegen.
4. Öffne **Buchstellen** und prüfe die Quelle. **Diese Stelle als Beleg merken** erfordert deine Bestätigung und speichert eine persönliche Zuordnung. **Ins Wortregister aufnehmen** archiviert dagegen die Vorschau mit den Beispielen. Das funktioniert unabhängig von einer Lektion.

Der Wort-Coach prüft bis zu 128 Volltexttreffer. Bei vorhandenem Kontext bevorzugt er den wörtlichen Satz, danach gemeinsame Wörter. Bei Gleichstand wechseln sich die Quellen ab. Aus acht sichtbaren Stellen entstehen höchstens drei verschiedene Ausschnitte mit genau einem Vorkommen des Suchbegriffs. Ein Ausschnitt kann an der Grenze einer Textstelle enden. Bei mehreren passenden Lesarten bleibt die Frage offen. Die Wortüberschneidung prüft weder die Aussage noch die Sprache des Buchs.

Profilversion 3 enthält diese Auswahl. Frühere Profile bleiben lesbar. Der Vergleich zählt weiterhin die Belege, ein neuer Fragevorschlag allein zählt nicht als neuer Beleg. Die Suche läuft lokal und erzeugt keine automatische Lektion. Wie bisher kann der Coach eine Zahlenmessung protokollieren.
