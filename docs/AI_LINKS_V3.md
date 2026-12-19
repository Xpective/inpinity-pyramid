# Lernkern V3 – Aussagen und Buchstabenwerte

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Im Verzeichnis `chain/ai-engine` ausführen.

```bash
python -B ai_core.py dialog --source sergej --sandbox
```

Jede Zeile einzeln eingeben. Die Nummer 1 nur bestätigen, wenn die
angezeigte Bedeutung tatsächlich passt. Die Belegstelle ist eine eigene
Quellenangabe und wird nicht automatisch nachgeschlagen.

```text
de
Jesus
Jesus Christus ist der Sohn Gottes
888
ja
satz
Johannes 3,16
ja
1
ja
```

Am nächsten Sprachfeld Enter drücken. In einem leeren Probelauf stehen
version 1 und link_version 2 für eine Wortlektion und zwei Verbindungen.
Alle drei Bestätigungen sind unabhängig. Enter überspringt die Bedeutung.
Ohne --sandbox bleiben bestätigte Einträge lokal im Klartext erhalten.
Der Dialog führt keine Shell-Befehle aus.

## Rechnen und Abfragen

```bash
python -B ai_core.py number --language grc --word Ἰησοῦς
python -B ai_core.py number --language he --word שלום
python -B ai_core.py links --word Jesus
python -B ai_core.py links --total 888
python -B ai_core.py links --history
python -B ai_core.py links --proof 1
python -B ai_core.py audit
```

Eine gültige Menünummer hat Vorrang. Mit `zahl 1` kann auch ein kleiner
Buchstabenwert geprüft werden. Der Dialog berechnet die eigene griechische
oder hebräische Form sowie passende Vorschläge aus
[script_forms.json](../chain/ai-engine/datasets/script_forms.json).
Die fünf Zuordnungen sind redaktionelle Vorschläge ohne automatische
Übersetzungsfreigabe. Die Rechnung verwendet die bestehenden GR- und
HE-Tabellen mit Großschreibung, NFD und ausgelassenen kombinierenden
Zeichen. Der Wert 888 gilt für Ἰησοῦς. Er ist kein Wert des lateinischen
Namens. Gleiche Summen erzeugen keine semantischen Kanten.

## Weitere Verbindungen

```bash
python -B ai_core.py link --subject Jesus --predicate script_form --target-language grc --value Ἰησοῦς --source sergej --locator "eigene Zuordnung"
python -B ai_core.py link --subject "Jesus Christus" --predicate ist --value "der Sohn Gottes" --source sergej --locator "Johannes 3,16"
```

Der Befehl link schreibt direkt. Der Dialog trennt nur an einem einzelnen
deutschen „ ist “ und verlangt Bestätigung. Komplexe Sätze manuell angeben.
Freie Prädikate sind Aussagen der angegebenen Quelle. Nur script_form
berechnet zusätzlich einen Wert. Über --sentence und --focus können
Satz und Suchwort mitgegeben werden. Für --stance denies oder withdraw
dieselben Felder einschließlich Quelle, Fundstelle und Satz verwenden.
Eine korrigierte Aussage mit anderem Objekt erfordert Rücknahme und Neueintrag.
Die Suche vergleicht normalisierte Endpunkte und Fokuswörter. Sie liefert
auch Verbindungen anderer Kontexte zur Einsicht. Sie ändert keine Stimmen.
Ein Widerspruch erfordert dasselbe gerichtete Tripel mit identischen
Sprachen, Schreibweisen und Satz sowie gegensätzliche aktive Bewertungen.

## Nachvollziehbarkeit und Grenzen

Die lokale Datei ~/.inpinity-ai/learning-core/links.sqlite ist unabhängig
von lessons.sqlite. Bis zu 4096 Ereignisse werden beim Öffnen nachgerechnet.
Die letzte Bewertung je Aussage, Quelle und Fundstelle gilt. Identische
Wiederholungen derselben aktiven Angabe ändern den Zustand nicht. Der
Dialog bindet den Wort-DNA-Hash ein. Belege und Quellenidentitäten bleiben
Selbstauskünfte. Ein Merkle-Beleg bezieht sich auf den Eintrag im Netz.
Gegen einen separat gesicherten Netz-Kopf prüft
`python -B ai_core.py --expected HASH links`. Eine geänderte Zahlentabelle
erfordert eine Migration vor dem Wiederaufbau. Kein automatischer Import
in Genome V3 oder die Blockchain.

Der Schritt kombiniert A01–A03/A05, A06/A08–A10, B09/B10, C03/C04 und
S04–S06/S08–S11 teilweise. Er ergänzt den Dialog um Berechnung, Rückfrage,
sprachübergreifende Kanten, Quellenkonflikte und Nachweise. Die bestehenden
Pyramidenexperimente bleiben getrennt. Bildrekonstruktion, autonome
Schlussfolgerungen, ZKML, Rarity und Governance sind nicht Bestandteil
dieser Version.
