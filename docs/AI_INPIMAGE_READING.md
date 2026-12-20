# InpImage, Lektüren und Wortarchiv

## Installation auf dem Mac

Im Repository auf main arbeiten. Den laufenden Explorer vor einem Neustart im zugehörigen Terminal mit Ctrl+C beenden. Die Testchain kann weiterlaufen.

```sh
cd ~/Desktop/inpinity-pyramid-main
test "$(git branch --show-current)" = main &&
test -z "$(git status --porcelain)" &&
git pull --ff-only origin main &&
git rev-list --left-right --count HEAD...origin/main &&
python3 -B chain/ai-engine/reading_library.py --topics alle
```

Der Import ruft 90 ausgewählte deutsche Wikipedia-Einleitungen über die MediaWiki-API ab. Die Auswahl deckt Wortkunde, Bildgestaltung, Kunst, Mathematik, Physik, Astronomie, Chemie, Geographie und Biologie ab. Sie ist ein Einstieg. Für einzelne Themen, eigene Bücher oder zusätzliche Titel gibt es getrennte Befehle.

```sh
python3 -B chain/ai-engine/reading_library.py --topics woerter bild kunst
python3 -B chain/ai-engine/reading_library.py --title Maus --title Zitrone --title Farbperspektive
mkdir -p "$HOME/.inpinity-ai/eigene-buecher"
# Nach dem Kopieren der eigenen Dateien ausführen
python3 -B chain/ai-engine/reading_library.py --folder "$HOME/.inpinity-ai/eigene-buecher"
python3 -B chain/ai-engine/ai_core.py coach-reading --language de --word Aquarell
```

Eigene Quellen bleiben lokal. Unterstützt sind UTF-8-Texte, Markdown und das vorhandene JSONL-Seitenformat mit Textprüfsummen. Ein PDF muss zuvor extrahiert werden. Bei geänderten eigenen Inhalten einen neuen Dateinamen wählen. Der Dateiname dient als Quellenname. Der Import überschreibt keine ältere Quelle. Bereits importierte Versionen werden übersprungen. Der Import verarbeitet Quellen einzeln. Nach einem Fehler bleiben erfolgreiche Einträge erhalten.

Wikipedia-Fassungen und Quellenangaben liegen als TXT und JSON unter `~/.inpinity-ai/reading/de/`. Bei Weitergabe die zugehörigen Quellen, Versionslinks, Lizenzhinweise und Änderungen mitführen. Der gemeinsame Volltextindex liegt unter `~/.inpinity-ai/word-coach/sources.sqlite`. Beispiele und Quellen bleiben außerhalb des Git-Verzeichnisses.

**Optionaler Onlineabruf für Entdeckungen** – Nur der folgende Zusatzbefehl sendet die deutschen Wortvorschläge aus dem lokalen Entdeckungskatalog als Suchbegriffe an Wikipedia. Der Katalog verwendet die ersten beiden aktuellen Entdeckungsseiten. Einzelne Titel können fehlen oder auf eine Begriffsklärung führen.

```sh
python3 -B chain/ai-engine/reading_library.py --discovered-de
```

## Studio

```sh
python3 -B chain/explorer/server.py --port 8001 --enable-word-coach --enable-research-review --enable-answer-inbox --enable-visual-memory
```

- [Wortentdeckung](http://127.0.0.1:8001/explorer/ai.html#ai-dictionary-discovery) zeigt gespeicherte Seiten. Einen Treffer öffnen und im Wortarchiv merken. Die bestehende Datenbank des Entdeckungsregisters bleibt die Quelle.
- [Wortnetz](http://127.0.0.1:8001/explorer/ai.html#ai-word-network) ermittelt mit dem vollständigen Buchstabencode und dem exklusiven Seitencursor ein Vergleichsfenster von höchstens zwei Seiten. Die gezielte Suche erreicht dadurch auch spätere Seiten. Die Auswahl des richtigen Indexstands und der richtigen Sprache bleibt wichtig. „Mein Wortarchiv“ speichert bis zu 100 Verweise in diesem Browser. Zwei markieren und die Wort-DNA vergleichen. Bei geändertem Index erneut suchen. Beleg oder Pfad lassen sich als bearbeitbarer Entwurf übernehmen.
- [Lerndialog](http://127.0.0.1:8001/explorer/ai.html#word-coach) zeigt Buchstellen und Wörterbuchbelege. Der Abruf konfrontiert Lesartkennungen mit bis zu 100 lokalen Wörterbucheinträgen und sucht verdrängte bestätigte Buchauszüge unter bis zu 256 Treffern. Nur exakt passende Kennungen werden aufgelöst. Die Originaldaten müssen vorliegen.
- [InpImage](http://127.0.0.1:8001/explorer/ai.html#ai-generate) verwendet bestätigte Browser-Farbmodelle und bis zu acht aktuelle Python-Beispiele zum selben Wort in derselben Sprache. Das Browserarchiv und der Python-Speicher bleiben eigenständig. Für eine vollständige Entfernung beide getrennt bereinigen. Das Python-Modell enthält nur Konturen und grobe Farbfelder. Das Browsermodell enthält bis zu 32 × 32 Farbzellen. Eine Notiz wie „blaue Scheibe im Aquarell“ schlägt Farbe und Technik vor. Bis zu vier Textstellen und drei Wörterbuchlesarten liefern weitere Stichwörter. Diese Vorschläge sind änderbar. Das Modul konstruiert Relief, Aquarell, Pointillismus und Schraffur mit festen grafischen Verfahren. Die Ausgabe mit 512 × 512 Pixeln ist eine Illustration, keine Wiederherstellung verlorener Originaldetails. Ohne Beispiel entsteht kein Motiv. Keine automatische Rückführung generierter Bilder in das Gedächtnis.

## Prüfungen

```sh
(cd chain/ai-engine && python3 -B -m unittest)
python3 -B -m unittest discover -s chain/explorer
node chain/explorer/test_vision.js
python3 -B chain/explorer/studio_browser_check.py
```

Der letzte Test benötigt Playwright und Chromium und arbeitet mit einer temporären Datenbank.

## Kombinierter Abruf und macOS-Zertifikate

```sh
python3 -B chain/ai-engine/reading_library.py --topics alle --inpimage --discovered-de
```

Der Schalter `--inpimage` ergänzt die 19 Titel zu Geometrie, Grafik und Kunst. Fraktal ist bereits im Grundbestand. Gleiche Suchbegriffe werden einmal angefragt. Nur mit `--discovered-de` werden zusätzlich lokale deutsche Wortvorschläge an Wikipedia gesendet. Ohne Entdeckungskatalog diesen Schalter weglassen.

Wenn Python die ausstellende Zertifizierungsstelle nicht findet, probiert der Importer das lokale CA-Paket von certifi, sofern vorhanden. Auf macOS kann er anschließend das Systemprogramm /usr/bin/curl mit aktiver HTTPS-Prüfung verwenden. Bei abgelaufenen oder für einen anderen Host ausgestellten Zertifikaten wird kein alternativer Vertrauensspeicher gewählt. Bei weiterhin unbekanntem Aussteller endet der Onlineabruf. In diesem Fall die Zertifikate der Python-Umgebung und des Netzwerks prüfen. Der Import verändert die Systemeinstellungen nicht.
