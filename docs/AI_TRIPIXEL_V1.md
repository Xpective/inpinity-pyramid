# Tripolygon-Pixel · Lokale Bildwerkstatt

> [Stand 20.12.2026 · Bildwerkstatt](PROJECT_STATUS_2026-12-20.md#bildwerkstatt) — Der Mac-Test bestätigt die TRP1-Rückwandlung. Die separat gespeicherten Farbmodelle sind auf höchstens 32 × 32 Zellen und vier Bit je Kanal begrenzt. Ein daraus erstelltes PNG ersetzt kein Original.

Stand 19.12.2026 auf Basis von 69fb3c4. Der [Masterplan](INPINITY_AI_MASTERPLAN.md)
beschreibt die Zielbereiche, die folgende Geometrie ist eine erste konkrete Auslegung.
Der [Explorer](AI_STUDIO_V1.md) verarbeitet das gesamte dekodierte Einzelbild.
Es gibt keinen Upload, keinen neuen Konsenszustand und keine Änderung der Genesis.

## Ausprobieren

1. Im KI-Studio die Bildwerkstatt öffnen. Für ein Lernbeispiel zuerst im Lerndialog ein Wort erklären lassen und „Mit Bild verbinden“ wählen.
2. PNG/APNG, JPEG, WebP, GIF, BMP, ICO oder AVIF öffnen. TIFF, HEIC/HEIF und JPEG XL werden erkannt, benötigen jedoch einen passenden Browserdecoder. Bei Animationen/Mehrseiten-Dateien nur ein dekodiertes Einzelbild. TRP1 bleibt unverändert. Bis 12 MiB (TRP1 bis 56.000.044 Byte), 8 Millionen Pixel und 8192 Pixel pro Seite. Größere Bilder werden abgewiesen. Keine stille Verkleinerung. Die Pixelgrenze wird nach der Browserdekodierung geprüft. Große Bilder beanspruchen mehrere hundert MB Arbeitsspeicher.
3. Rot, Grün und Blau regeln. Bei 100 Prozent, unveränderten Farben und Helligkeit 0 gilt der dekodierte Ausgangswert. Die Bearbeitung wendet zuerst Drehung, dann Farbmodus, gerundeten Kanalfaktor und absoluten Helligkeitsversatz an. Werte außerhalb 0–255 werden begrenzt.
4. Eine Position im Relief anklicken. Die Lupe zeigt die drei Flächen oder eine Umgebung von 5 × 5 bzw. 15 × 15 Pixeln. Am Rand bleiben Plätze außerhalb des Bildes frei. Die gestrichelte Kontur markiert die Bezugsebene.
5. „Dreiecksdaten speichern“ erzeugt inpinity.itri. Diese Datei lässt sich oben erneut öffnen. Sie enthält das vollständige bearbeitete Raster. Das JSON-Protokoll hält Einstellungen, optionales Wort, Dateihash, RGBA-Hash und den TRP1-Root fest. Relief und Lupe als PNG sind Darstellungen. Die .itri-Datei enthält keine Originaldatei, kein Farbprofil, keine Bearbeitungshistorie und keine Lernbeispiele.
6. Optional das angezeigte Wort als Bildbeispiel bestätigen. Für eine Korrektur dasselbe Raster mit einem neuen Wort bestätigen. „Bildbeispiele löschen“ entfernt die gesamte lokale Beispielsammlung an dieser Browseradresse nach Bestätigung.

## Mehrformat-Import (20.12.2026)

Dateiauswahl und Einzeldatei-Drag-and-drop. Die Signatur wird vor dem
Dekodieren anhand der ersten 256 Byte erkannt; MIME und Endung allein
reichen nicht aus. Browserdecoder erhält einen lokalen Blob mit passendem
MIME-Typ. SVG, Video und unbekannte Formate werden nicht als Raster
akzeptiert. Signaturerkennung ist keine vollständige Dateivalidierung.
Bildgröße wird weiterhin nach Dekodierung begrenzt. Der Originaldatei-Hash
und der Hash des dekodierten RGBA-Rasters bleiben getrennt; JPEG-Verluste,
Farbprofile und Animationen werden nicht rückgängig gemacht. Das Protokoll
enthält zusätzlich source_format. Keine neuen Netzwerkzugriffe.
Bei fehlendem Decoder auf macOS für von Vorschau unterstützte Dateien
z.B. `sips -s format png "$HOME/Downloads/Bild.heic" --out "$HOME/Downloads/Bild-konvertiert.png"`.
SVG vorher in einem vertrauenswürdigen lokalen Werkzeug rasterisieren.
Node-Signaturtests und Browser-JPEG/WebP-Importtests ergänzt.
Basis 7fd0ae5: 1001 AI + 69 Explorer, JS und Browser bestanden.
Neue vollständige Mac-Abnahme offen.

## Farb- und Höhenmodell

Ein Quellpixel hat die Eckpunkte A=(0,0), B=(1,0), C=(1,1), D=(0,1).
M=(0.5,0). Rot erhält AMD, Grün MCD, Blau MBC. Die Flächenanteile
1/4, 1/2, 1/4 beeinflussen die Farbmischung nicht. Jeder Kanal wird separat
mit z = 2 × Wert − 255 gespeichert. Die Umkehrung ist (z + 255) / 2.
Die Mitte liegt zwischen 127 und 128. Alpha bleibt ein eigenes Byte.
Die Fläche enthält keine geschätzte reale Entfernung zum dargestellten Gegenstand.

Die Lupe projiziert die drei getrennten Höhen mit Seitenwänden. Die Gesamtansicht
kombiniert die zurückgewonnenen Kanäle. Für den Kontrast nutzt sie den lokalen
Helligkeitsgradienten mit Gewichten 299/587/114 pro Tausend und Licht von links oben.
Die Reliefstärke verändert nur die Vorschau und den gerenderten Export. Bei 0
bleiben die Farbwerte unverändert. Einfarbige Flächen haben keinen Gradienten.
Die Prüfung zählt abweichende Kanäle und den maximalen absoluten Fehler
über das gesamte bearbeitete RGBA-Raster. Sie bewertet weder die JPEG-Qualität
noch die Übereinstimmung mit realer Geometrie.

## Dateiformat TRP1

Alle Ganzzahlen little-endian. 12 Byte Kopf aus ASCII TRP1, Breite und Höhe
als uint32, dann 32 Byte Merkle-Root, dann zeilenweise ab links oben je 7 Byte
(int16 R-Höhe, int16 G-Höhe, int16 B-Höhe, uint8 Alpha). Nur ungerade
Höhen von −255 bis +255 sind zulässig. Keine zusätzlichen Bytes.

Blätter enthalten maximal 16.384 vollständige Pixel. SHA-256 über 0x00,
den 12-Byte-Kopf, den nullbasierten uint32-Blockindex und die jeweiligen
Pixelbytes. Eltern verwenden SHA-256 über 0x01 und die beiden binären Kindwerte
von links nach rechts. Bei ungerader Zahl das letzte Kind doppelt verwenden.
Ein einzelnes Blatt ist selbst der Root. Die interne Prüfung erkennt
Beschädigungen. Gegen einen vollständigen Austausch muss der erwartete Root
separat vertrauenswürdig vorliegen. Daraus folgt kein Urheberschaftsnachweis.

Im Repository-Stamm ausführen. Für einen unabhängigen Vergleich zusätzlich
`--expected-root` mit dem vorher gesicherten Wert aus `tripolygon.root` angeben.

```bash
python3 -B chain/ai-engine/ai_core.py image-check --file "$HOME/Downloads/inpinity.itri"
node chain/explorer/test_tripixel.js
python3 -B chain/explorer/studio_browser_check.py
```

Der letzte Test benötigt Playwright mit Chromium. Er prüft zusätzlich den
Transport vom Browser zum Python-Prüfer. Die Python-Konsole liest die
Datei blockweise und verändert weder das Gedächtnis noch die Chain.

## Lernen mit Einwilligung

[Die Erweiterung für geometrisches Sehen](AI_VISUAL_LEARNING_V1.md) ergänzt
den folgenden Farbvergleich um Konturen, Speicherung nach Bestätigung,
Einzellöschung, Rekonstruktion und Tests mit zurückgehaltenen Beispielen.

Maximal 100 bestätigte Beispiele in localStorage pro Browserprofil und
Origin. Der gespeicherte Root bezieht sich auf das bearbeitete Raster.
Wort, Sprachkennung und 4 × 4 Raster aus gemittelten, mit Alpha gewichteten
RGB-Werten und Deckung bleiben unverschlüsselt. Diese Miniatur kann private
Informationen enthalten. Ein anderer Port oder Host hat einen eigenen Speicher.
Löschen der Browserdaten entfernt die Beispiele. Das bloße Öffnen speichert nichts.

Verglichen wird die mittlere absolute Abweichung pro Farbkanal über belegte
Felder. Je Kanal zählt mindestens die Abweichung im Alpha-Wert. Über 26 von
255 erfolgt keine Zuordnung. Bei konkurrierenden Begriffen mit weniger als
6 Punkten Abstand fragt die Oberfläche nach. Diese Schwellen sind heuristisch.
Das Verfahren vergleicht grobe Farbverteilungen, keine Objekte. Neue Wörter
gelangen nur über bewusste Auswahl in die Beispielsammlung. Die KI übernimmt
keine Bildbehauptung in den zentralen Lernkern.

## Abgleich und offene Nachweise

| Idee | Implementierter Teil | Nächster Nachweis |
|---|---|---|
| A16 | Lokaler Bild-Merkle-Baum, Browser und Python, Prüfung gegen externen Root | Einzelblockbelege und Herkunftskette |
| A18 | RGB-Höhen, α, Gesamtumwandlung und Rückweg | Zusätzliche Farbprofile und Vergleich mehrerer Browser |
| A19 | Abweichungen und Maximalfehler im RGBA-Rückweg | Unabhängige Bildsammlung für verlustbehaftete Verfahren |
| A17 | Geometrisches Dreiecksmodell | Fraktale Rekonstruktion ist offen |
| C05 | Manuell bestätigte Wort-Bild-Paare und Pixelcode im π/φ-Labor | Unbekannte Motive, Gegenbeispiele und getrennte Testdaten |
| C03/C04 | Korrektur und Rückfrage bei Mehrdeutigkeit | Herkunft, Revisionsprotokoll und geprüfte Übernahme ins Wissensnetz |

[Integration AIC-037 bis 043 und 053](AI_AIC_INTEGRATION_V1.md) und
[72 Bürgerideen](AI_CITIZEN_IDEAS_001-072.md) behalten ihre getrennten
Freigaben. Der Bildvergleich erteilt keine Lernfreigabe für diese Komponenten.
Die [Chain-Matrix](IDEA_TRACEABILITY_MATRIX.md) bleibt maßgeblich für die
Blockchain. Ein Bild-Root und der Genesis-Root haben getrennte Formate.
