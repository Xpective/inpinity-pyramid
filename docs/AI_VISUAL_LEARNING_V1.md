# Geometrisches Sehen und Lernen aus Beispielen

> [Stand 20.12.2026 · Bildwerkstatt](PROJECT_STATUS_2026-12-20.md#bildwerkstatt) — Der Generator bewertet Farbmodelle über Segmentierung und Silhouetten über das Alpha-Raster. Die 36 synthetischen Konturtests messen die Übertragung zwischen Formen. Der erneute Vergleich eines eigenen Renderings ist ein separater Funktionstest.

Stand 19.12.2026 auf Basis von 479a4f2. Die Erweiterung arbeitet im
[KI-Studio](AI_STUDIO_V1.md) auf dem rekonstruierten [TRP1-Raster](AI_TRIPIXEL_V1.md).
Die Bilddatei, die Silhouetten und die Sammlung verlassen den Browser bei dieser
Prüfung nicht. Beim späteren Absenden eines Satzes im Lerndialog erhält die
lokale KI wie bisher Wort, Sprache und Satz.

## In der Bildwerkstatt ausprobieren

1. Ein PNG mit einer einzelnen ausgefüllten Form auf einfarbigem oder transparentem Hintergrund öffnen. Um das Motiv herum Platz lassen.
2. Unter „Welche Form sehe ich?“ die erkannte Fläche mit dem Bild vergleichen.
   Der Regler zeigt, wie die Rekonstruktion aus quadratischen Teilflächen genauer wird.
3. Das Wort übernehmen oder selbst eingeben, etwa „Scheibe“. Erst nach dem
   Bestätigen speichert der Browser ein Beispiel. Ein eigenes Wort kann auch
   eine unbekannte Form bezeichnen.
4. Eine andere Größe und Position ausprobieren. Das Studio trennt feste
   Geometrievorlagen und persönliche Beispiele. Bei konkurrierenden Begriffen
   bleibt die Zuordnung offen. Die Schaltfläche „Beispiele testen“ hält
   nacheinander jede Bild-ID zurück und vergleicht sie mit den übrigen.
5. „Im Lerndialog prüfen“ übernimmt ein vorgeschlagenes Wort und die Sprache.
   Bei manueller Eingabe im Lerndialog erscheint die Galerie ebenfalls.
   Dort lassen sich Einzelbeispiele als schematisches PNG speichern oder löschen.

Die Zuordnung gilt für die genaue Schreibweise (NFC) und Sprache, ohne
Unterscheidung verschiedener Bedeutungen eines Wortes. Die bestätigten
Bildbeispiele liegen wie bisher nur in localStorage pro Browser und Adresse,
unverschlüsselt, maximal 100. Neben dem bisherigen Farbraster können sie jetzt
eine binäre 32 × 32-Silhouette enthalten. Auch diese kann vertraulich sein.
Vorhandene Farbeinträge bleiben lesbar. Für ihre Kontur ist eine erneute
Bestätigung mit dem Bild nötig. Wenn zwei Fenster gleichzeitig speichern,
kann eines die Änderung des anderen überschreiben.

## Verfahren und Grenzen

- Der TRP1-Export bleibt voll aufgelöst. Nur die Formanalyse nimmt eine
  Stichprobe mit maximal 256 Pixeln Kantenlänge. Die Randmediane der mit
  Alpha gewichteten RGB-Werte sowie des Alphakanals schätzen den Hintergrund.
  Eine Abweichung von mindestens 40 in einem Kanal zählt zum Vordergrund.
- Eine vierfach zusammenhängende Fläche muss mindestens 92 Prozent des
  Vordergrunds bilden, mindestens 48 Messpunkte und 8 Pixel je Achse umfassen
  und Abstand zum Rand haben. Bei unklarer Trennung erfolgt keine Formzuordnung.
  Fotos, Strichzeichnungen, Schatten und mehrere Objekte können die Regel täuschen.
- Die dominante Fläche wird zentriert und im Seitenverhältnis erhalten.
  Für die Überdeckung zählt Schnittfläche geteilt durch Vereinigungsfläche.
  Geprüft werden vier Drehungen in 90-Grad-Schritten. Ein Vorschlag erfordert
  mindestens 0,90 Überdeckung und mindestens 0,06 Abstand zum nächstbesten
  anderen Wort oder Sprachraum. Dies sind Heuristiken, keine Wahrscheinlichkeiten.
  Spiegelsymmetrien werden separat gemessen.
- Ein Quadtree zerlegt gemischte Bereiche rekursiv in vier Quadrate.
  Auf der gewählten Tiefe bestimmt die Mehrheit den Flächenwert, Gleichstand
  zählt als gefüllt. Stufe 5 reproduziert die normalisierte Maske exakt.
  Die Originalfarben und die tatsächliche 3D-Tiefe lassen sich daraus nicht ableiten.

## Prüfstand und Katalog

[Masterplan](INPINITY_AI_MASTERPLAN.md) · A14/A15 prüfen Übertragung und
Gegenbeispiele. A17 erhält eine erste geometrische Rekonstruktion. Fraktale
Selbstähnlichkeit bleibt offen. A19 misst die Überdeckung. C04 und C05
betreffen Korrektur und die lokale Verbindung von Wort und Bild. Die
[AIC-038-Fragen](AI_CITIZEN_IDEAS_001-072.md) des zentralen Gedächtnisses
bleiben separat. Der visuelle Dialog erzeugt keine Freigabe und keine Zahlung.

Die synthetische Prüfung nutzt je ein Referenzbild für Kreis, Quadrat und
Dreieck und 36 weitere, byteweise verschiedene Raster. Größe, Lage,
Vierteldrehung und zwei Farb-Hintergrund-Kombinationen variieren. Die folgenden
Werte vergleichen die beiden Zuordnungsverfahren isoliert. Die Oberfläche
kann sich bei widersprüchlichen Hinweisen zusätzlich enthalten.

| Zuordnung aus drei Beispielen | Richtig | Falsch | Offen |
|---|---:|---:|---:|
| Farbraster V1 | 3 | 2 | 31 |
| Neue Silhouette | 36 | 0 | 0 |

Separat geprüft wurden leere, kleine, angeschnittene und mehrteilige Motive,
widersprüchliche Bezeichnungen und ein Ring. Der Ring gehört zu keiner der
drei Vorlagen. Nach einem eigenen Beispiel erkennt der Vergleich die
Bezeichnung „Reifen“ beim zweiten Ring. Dies ist ein reproduzierbarer
Entwicklungstest mit bekannten Formfamilien. Für eine Aussage über natürliche
Fotos fehlen unabhängige Daten, etwa ähnlich aussehende Gegenstände mit
unterschiedlicher Bedeutung. Wiederholte bzw. sehr ähnliche Ausschnitte können
den internen Test der Sammlung zu optimistisch ausfallen lassen.

Im Projektstamm ausführen. Die letzte Prüfung benötigt Playwright mit Chromium.

```bash
node chain/explorer/test_vision.js
python3 -B -m unittest discover -s chain/explorer
python3 -B chain/explorer/studio_browser_check.py
```

Der Browsertest verarbeitet zwei Kreisbilder, speichert nach Bestätigung
„Scheibe“, prüft den Übertrag, testet beide Einträge gegeneinander und
entfernt einen davon im Lerndialog. Das geschieht in einem isolierten Profil.


## V2 – menschlich bestätigte Bildzuordnungen und Geometriemessung

Basis 34eb100, Mac: 36/36 synthetische Formen, Farbvergleich 3 richtig,
2 falsch, 31 offen. Keine Aussage über natürliche Fotos.
Die drei besten unterschiedlichen Vorschläge aus vorhandenen Beispielen
und Vorlagen werden zur Auswahl angezeigt (Überdeckung mindestens 0,60,
keine Wahrscheinlichkeit); geeignete Farbvorschläge ergänzen freie Plätze.
Es können weniger als drei vorliegen. Eigene Bezeichnung bleibt möglich.
Auswahl füllt nur die Eingabe, Speicherung erfordert ausdrückliche
Bestätigung. Die Vorhersagepolitik match bleibt unverändert.

Optionale Beschreibung bis 240 Zeichen wird beim bestätigten Bild-Root
gespeichert und in der Wortgalerie angezeigt. Sie ist eine persönliche
Annotation, kein automatisch interpretiertes Sprachwissen. Geänderte
Zuordnung oder Beschreibung zählt als neuer Zuordnungsstand, identische
Bestätigung nicht. Pro Root bleibt eine aktive Zuordnung erhalten;
keine vollständige Revisionshistorie. Alte Einträge werden beim Lesen
mit leerer Beschreibung und einem Zuordnungsstand kompatibel dargestellt.
Die Bildsammlung wird beim nächsten Vergleich verwendet, ohne automatische
Modelländerung oder Eintrag in den Hauptlernstand.

Geometrie am normalisierten 32×32-Raster: belegte Zellen, vierfach
verbundene Komponenten und eingeschlossene Hintergrundflächen,
Randlänge in Rasterkanten, Schwerpunkt in nullbasierten Zellkoordinaten,
Seitenverhältnis des Begrenzungsrahmens, Rundheit 4πA/P² und Spiegelung.
Das sind digitale Messgrößen, keine reale Länge, 3D-Tiefe oder exakte
Kontur des Originalbildes. Die TRP1-Rückwandlung bleibt unverändert.

Sicherung als JSON und ausdrücklich bestätigter Import mit derselben
Validierung, maximal 100 unterschiedliche Roots. Identische Einträge
werden zusammengeführt, widersprüchliche Roots blockieren den gesamten
Import. Kein Upload, keine Chain- oder Reward-Veränderung. Sicherungen
enthalten private Miniaturen und Beschreibungen, keine Originalbilder,
und sind unverschlüsselt; nur vertrauenswürdige Dateien verwenden.
Browser-localStorage bleibt pro Origin; parallele Tabs sind nicht
vollständig transaktional. Bei ähnlichen Silhouetten zeigt der Vorschlag
die frühere persönliche Beschreibung des jeweils bestpassenden Beispiels,
klar als frühere Annotation gekennzeichnet. Die Beschreibung wird nicht
ungeprüft in das neue Beispiel kopiert. Ein bestätigtes Wort lässt sich
unmittelbar im vorhandenen Lerndialog vertiefen; dort bleiben Satz und
Bestätigung separate Schritte. Node- und Browserabnahme offen.
