# KI-Studio und lokale Bildwerkstatt

> [Stand 20.12.2026 · Bildwerkstatt](PROJECT_STATUS_2026-12-20.md#bildwerkstatt) — Unter **Bild generieren** ein bestätigtes Motiv in derselben Sprache abrufen. Zurücksetzen löscht den Vergleich, ein neuer Render prüft die Pixel. PNG und SVG bleiben bis zur Generierung gesperrt. Der Mac-Test prüfte auch den unveränderten lokalen Speicher.

Stand auf Basis von b821c29. Die vorhandene Oberfläche bleibt unter
`explorer/ai.html`. Server und Prüfungen liegen in `chain/explorer`,
die Lernlogik bleibt in `chain/ai-engine`. Kein zweiter Node, kein neues
Chain-Modul, keine Datenbankmigration und keine neuen Schreibrechte.

Aktuelle Erweiterung der Bildwerkstatt mit [TRP1 und lokalem Bildvergleich](AI_TRIPIXEL_V1.md).
Neu hinzugekommen sind [Konturen, Formgedächtnis und Rekonstruktion](AI_VISUAL_LEARNING_V1.md).
Die folgende Übersicht beschreibt weiterhin die Basisversion.

## Zuordnung der Kataloge

| Bezug | Im Studio verbunden | Grenze |
|---|---|---|
| [Chain 8–13, 30–31](IDEA_TRACEABILITY_MATRIX.md), [Gates 5/6](PROTOCOL_ROADMAP.md) | Die Kachel Testchain nutzt dieselbe Prüfung wie local_check.check_chain mit Netzwerk, Aufholstatus, Höhe, Genesis, π/φ-Präfixen und Validatoren. | Momentaufnahme bei Aufruf oder „Stand prüfen“. Kein öffentliches Testnet und keine Zuordnung von Blockhöhe zu Bildpixeln. |
| [AIC-039, 041, 038, 037, 043](AI_CITIZEN_IDEAS_001-072.md) | Gedächtnis, Gegenprüfung, Fragen, Reflexion und Entwicklung über ai_core.py integrate. Abgleich der Lektions- und Netzstände mit memory und audit. | Technische Konsistenz bestätigt keine inhaltliche Wahrheit. Die Fragenansicht hat ihr eigenes Budget und kann weniger Aufgaben anzeigen. |
| AIC-042, 053 | Status der Quellen- und Regelprüfung | Ohne Kandidat bzw. Szenario ausdrücklich ungeprüft. Keine freie Dateieingabe per HTTP. |
| [C03/C04 und A18/C05](INPINITY_AI_MASTERPLAN.md) | Sinnfragen in den [Lerndialog](AI_WORD_COACH_V1.md) übernehmen, Lernkern vergleichen, Wortnetz oder Pyramidenlabor öffnen, Wort manuell einem Bild zuordnen und Pixelcode untersuchen. | Persönliche Lektionen bleiben getrennt. Keine Ableitung von Bildbedeutung aus einer Zahlenfolge. |
| A16/A17/A19 | [TRP1](AI_TRIPIXEL_V1.md) prüft nun Bildblöcke und die exakte RGBA-Rückwandlung. | Fraktale Rekonstruktion und externe Qualitätsmessung bleiben offen. |

## Ablauf und Daten

1. Starte den Explorer wie im [Lerndialog](AI_WORD_COACH_V1.md) und öffne das KI-Studio.
2. Wähle „Wort erklären“, dann „Mit Bild verbinden“. Die manuelle Zuordnung bleibt bis zum Entfernen, Ersetzen oder Neuladen im Tab sichtbar und gilt auch bei einem Bildwechsel.
3. Öffne ein einzelnes PNG oder JPEG. Nur die im Browser dekodierte Ansicht wird bearbeitet. Bei animierten Dateien ist das ein Einzelbild. Das Limit von 12 MiB gilt vor dem Dekodieren, 8 Millionen Pixel und 8192 Pixel pro Seite werden danach geprüft.
4. Bearbeite die Ansicht und wähle einen Pixel. Die Suche sendet nur den neunstelligen RGB-Code an das lokale Pyramidenlabor. Die erste Vorschau umfasst 900 Slots, die Gesamtsuche ist separat.
5. Speichere PNG und JSON bei identischen Einstellungen. Downloads und ausdrücklich bestätigte lokale Bildbeispiele bleiben nach dem Neuladen erhalten. Das JSON enthält gegebenenfalls das Wort und ist privat. Exportierte Bilder können Metadaten oder Farbprofile verlieren.

`inpinity-image-v1` verwendet die Datei-Prüfsumme und getrennt SHA-256 der
bearbeiteten Canvas-Rohbytes in sRGB, RGBA8, zeilenweise von links oben.
Die Pixelkoordinaten beginnen bei 1. Erst Drehung im Uhrzeigersinn, dann
wahlweise Grauwert round((299R+587G+114B)/1000) oder Negativ 255−Kanal,
dann Helligkeitswert je RGB-Kanal mit Begrenzung auf 0–255. Alpha bleibt
unverändert und geht nicht in den Suchcode ein. Dekoder, Orientierung,
Transparenzrundung und Farbmanagement können browserabhängig sein.
Nur lokaler Farbvergleich, keine Speicherung von Bilddaten im
Lernkern oder auf der Chain, keine Vergütung.

## Wiederholbare Prüfung

Im Projektstamm mit Python und optional installiertem Playwright samt Chromium.

```bash
python3 -B -m unittest discover -s chain/explorer
python3 -B chain/explorer/studio_browser_check.py
```

Der Browsertest verwendet einen temporären Lernstand, einen eigenen freien
Port und ein künstliches rot-grünes Bild. Er prüft Navigation bei 1270 und
390 Pixeln, Wortübergabe, Grauwert 76 für Rot, Drehung, Rücksetzen, beide
Exporte und die Übergabe von 255000000 an das Pyramidenlabor. Für ein
alternatives Chromium kann STUDIO_CHROMIUM auf die ausführbare Datei zeigen.
Die Abnahme mit privaten Daten und laufender Mac-Testchain steht separat aus.
