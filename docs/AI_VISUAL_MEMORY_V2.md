# Persönliches Bildgedächtnis im KI-Studio

Der lokale Explorer kann bestätigte Bildbeispiele über Browserprofile hinweg für den Lerndialog abrufen. Das ist beispielbasiertes Lernen. Es gibt kein allgemeines Modell für Fotos und keine automatische Übernahme von Aussagen als Fakten.

## Einschalten und testen

Im Repository auf main den bisherigen Explorer beenden und einmal neu starten.

```sh
python3 -B chain/explorer/server.py --port 8001 --enable-word-coach --enable-research-review --enable-answer-inbox --enable-visual-memory
```

1. Unter [Bildwerkstatt](http://127.0.0.1:8001/explorer/ai.html#ai-image) einen ausgefüllten Kreis auf hellem Grund mit freiem Rand öffnen. Die Beobachtung zählt einmal je TRP1-Prüfsumme. Ein erneuter Import desselben Rasters zählt kein weiteres Bild. Vollständig unsichtbare Farbraster werden ausgelassen.
2. Unter „Was erkenne ich?“ eine Beobachtung eingeben und „Stimmt“, „Teilweise“ oder „Stimmt nicht“ wählen. Die letzten beiden Antworten ziehen die aktive Zuordnung für dieses Bild zurück. Über „Eigene Bezeichnung“ und „Zuordnung lernen“ etwa „Scheibe“ mit dem Hinweis „Runde ausgefüllte Form“ speichern. Die Sprache muss zum Wort passen.
3. Einen zweiten, kleineren und versetzten Kreis laden. Die Formähnlichkeit kann „Scheibe“ nahelegen. Eine Übereinstimmung ist keine Gewissheit über den Gegenstand. Erst eine Bestätigung macht auch dieses Bild zum Lehrbeispiel. Nach Bearbeitungen „Aktuelles Bild erneut vergleichen“ wählen.
4. Im Lerndialog dasselbe Wort in derselben Sprache abfragen. Bis zu acht aktuelle Beispiele erscheinen mit ihren persönlichen Notizen. Groß- und Kleinschreibung zählen. Die Notiz wird weder als Wortdefinition noch als Trainingssatz des Sprachkerns übernommen.
5. Über „Letzte Rückmeldungen“ das Bild bei Bedarf aus dem Python-Speicher entfernen. Dafür das gleiche Raster erneut öffnen. Die Anzeige zeigt bis zu sechs Entscheidungen. Bei Konflikten zwischen Tabs erneut vergleichen.

## Speicher und Grenzen

Ohne den neuen Schalter bleibt die Python-Schnittstelle für Bilder geschlossen. Mit Schalter gehen die TRP1-Prüfsumme, 16 RGBA-Felder, gegebenenfalls eine 32 × 32-Silhouette und ein Vorlagenname an den Loopback-Server. Die Datei selbst bleibt im Browser. Merkmale, Entscheidungen, Notizen und Zeitpunkte liegen unverschlüsselt in `~/.inpinity-ai/visual-memory/examples.sqlite`. Sie können private Informationen enthalten. Kein Upload zur Chain, kein INPI-Transfer. Die Datenbank wächst mit den Beispielen und dem Verlauf. Das Entfernen ist eine logische Löschung.

Der bisherige Browserspeicher für Rekonstruktion und Bildgenerator bleibt eigenständig. Eine neue Bestätigung im bisherigen Bildformular wird bei aktiviertem Dienst auch an Python weitergegeben. Der neue Bereich schreibt nur in Python. Browser-Import, Browser-Export und Löschen im Browser betreffen nur den Browser. Bei einem Fehler im zweiten Speicher bleibt die erste Speicherung erhalten.

Der Vergleich nutzt die beste Schnittmenge geteilt durch die Vereinigungsfläche bei vier Vierteldrehungen. Mindestwert 90 %. Ohne Maske werden nur andere Beispiele ohne Maske über den mittleren absoluten Farbunterschied verglichen, Mindestähnlichkeit 96 %. Unter sechs Prozentpunkten Abstand zwischen verschiedenen Zuordnungen bleibt der Vorschlag offen. Beim Vergleich zählt nur die letzte bestätigte oder korrigierte Zuordnung je Bild. Eingaben aus dem lokalen Client sind keine unabhängigen Nachweise. Eine rückwirkende Änderung löscht keine separat bestätigten Folgebilder.

Bei neuen Konturen ergänzen Ring, Raute, Rechteck und Ellipse die Vorlagen Kreis, Quadrat und Dreieck. Für Ring und längliche Formen werden Innenfläche bzw. Seitenverhältnis am Raster ausgewertet. Perspektive, unruhige Hintergründe und mehrere Motive können die Zuordnung verhindern.

## Kontrolle

```sh
python3 -B chain/ai-engine/ai_core.py visual-status
python3 -B chain/ai-engine/ai_core.py visual-word --language de --word Scheibe
(cd chain/ai-engine && python3 -B -m unittest test_visual_memory)
node chain/explorer/test_vision.js
python3 -B -m unittest discover -s chain/explorer
# Mit Playwright und Chromium
python3 -B chain/explorer/studio_browser_check.py
```
