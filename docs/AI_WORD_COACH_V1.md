# Lerndialog im lokalen Explorer

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern) — Die Mac-Prüfung verband das Testwort Maus mit der Bildwerkstatt. Bestätigte Beispiele bleiben im jeweiligen Browserprofil. Der Wortkontext aus dem Zahlenindex hat eine eigene Abnahme.

## Arbeitsstand und Lücken

Ausgangsstand 556c907 auf main. Der Abgleich umfasste 209 Markdown-Dateien
im Repository. Die Suche nach offenen Punkten war maschinell. Die folgenden
Einträge sind die fachliche Auswahl für diesen Schritt.

| Vorhandene Funktion | Bisherige Grenze | Änderung oder offener Punkt |
|---|---|---|
| [Sinnkatalog](AI_PYRAMID_SENSE_CATALOG_V1.md) | Mehrere Bedeutungen, keine Auswahl im Dialog | Der Dialog öffnet Wörter aus dem bestehenden Archiv. |
| [Wort-DNA](AI_PYRAMID_WORD_DNA_V1.md) | Quellen und Kontext getrennt | Übergabe an den Dialog, aktuelle Wörterbuchbelege und aktive Verbindungen. |
| [Korpus](AI_CORPUS_LEARNING_V1.md) | Extrahierte Seiten ohne Dialogsuche | Privater Volltextindex, Fundstelle und Prüfsumme. |
| [Sinnlektion](AI_PYRAMID_SENSE_LESSON_V1.md) | Kontrollierte Freigabe mit Voraussetzungen | Dieser Pfad bleibt unverändert. Persönliche Beispiele liegen getrennt. |
| [Kontrasttest](AI_PYRAMID_SENSE_CONTRAST_V1.md) | Wortüberlappung kann täuschen | Der [Kontextabgleich](AI_PYRAMID_SENSE_CONTEXT_AUDIT_V1.md) nennt fehlende Wörter in der Rückfrage. Ein unabhängiger Test mit unbekannten Nachbarwörtern fehlt weiter. |
| [Simulation](AI_PYRAMID_WORD_REWARD_SIM_V1.md) | Keine echte Zahlung | Keine automatische Gutschrift für Rückfragen oder wiederholte Angaben. |

## Lokal starten

Im Explorer-Terminal den bisherigen Explorer mit Strg+C beenden. Den Node weiterlaufen lassen.
Die folgenden Befehle setzen ein sauberes Arbeitsverzeichnis auf main voraus.

```bash
cd ~/Desktop/inpinity-pyramid-main
git status --short --branch
test "$(git branch --show-current)" = main && test -z "$(git status --porcelain)" && git pull --ff-only origin main
python3 -B chain/explorer/server.py --port 8001 --enable-word-coach --enable-research-review --enable-answer-inbox
```

Öffne http://127.0.0.1:8001/explorer/ai.html#word-coach und lade die Seite neu.
Nur --enable-word-coach ist für den Lerndialog nötig. Die beiden anderen Optionen
schalten die vorhandene Forschungsprüfung und den privaten Antwortkasten hinzu.
Ohne Freigabe lehnt der Server die drei neuen POST-Endpunkte ab.

## Eigene Bücher einlesen

Im zweiten Terminal aus dem Stammverzeichnis ausführen. Pfade, Titel,
Urheber und Ausgaben durch die tatsächlichen Angaben ersetzen. Nur Quellen
verwenden, die du lokal verarbeiten darfst. SQLite mit FTS5 ist erforderlich.

```bash
cd ~/Desktop/inpinity-pyramid-main
python3 -B chain/ai-engine/ai_core.py coach-index --file "$HOME/Downloads/Band1.txt" --source "Band 1"
python3 -B chain/ai-engine/ai_core.py coach-index --file "$HOME/Downloads/Band2.txt" --source "Band 2"
```

TXT und Markdown müssen UTF-8 sein. Für Text-PDFs mit installiertem pypdf
kann der bestehende Extraktor zuerst JSONL erzeugen. Scans ohne Textschicht
brauchen vorher OCR. Leere Quellen werden abgelehnt.

```bash
cd ~/Desktop/inpinity-pyramid-main/chain/ai-engine
python3 -B -m importers.pdf_pages "$HOME/Downloads/Band1.pdf" "$HOME/.inpinity-ai/Band1.jsonl" --source "Band 1"
python3 -B ai_core.py coach-index --file "$HOME/.inpinity-ai/Band1.jsonl" --source "Band 1 · PDF"
```

Gleicher Titel und identische Datei ergeben keinen zweiten Import. Eine
neue Ausgabe braucht einen neuen Titel. Der Index speichert den Text lokal
in überlappenden Abschnitten. Keine Bücher, privaten Antworten oder SQLite-Dateien
in Git übernehmen. Die ersten acht Volltexttreffer werden nach gemeinsamen
Kontextwörtern sortiert. Fachhinweise sind deutsche Stichwortlisten. Sie
prüfen weder die Zuverlässigkeit einer Quelle noch die fachliche Richtigkeit.

## Ausprobieren und Grenzen

1. Wort „Maus“, Satz „Die Maus bewegt den Zeiger.“ eingeben.
2. Wörterbuchauswahl oder Buchstelle bestätigen oder eine kurze eigene Erklärung geben.
3. Denselben Satz erneut abfragen. Das persönliche Beispiel sollte abrufbar sein.
4. „Eine Maus bewegt deinen Zeiger.“ und „Die Maus frisst Käse.“ getrennt prüfen.
   Kontextähnlichkeit muss als Vermutung sichtbar sein. Frühere Lektionen können
   das Ergebnis beeinflussen. Bei Konflikten die Belege vergleichen.
5. „Offene Wörter aus der Pyramide“ nutzt vorhandene Suchseiten und den
   numerischen Index für die gewählte Sprache. Es werden höchstens acht
   mehrdeutige Wörter aus den ersten zwei aktuellen Archivseiten vorgeschlagen.
   Die Vorschläge werden nicht nach bereits bearbeiteten Wörtern gefiltert.

Berechnungen werden aus den geprüften Genesis-Dateien neu erstellt. Der Coach
speichert pro Kodierung und Stand die Werte und den ersten Startpunkt im
vorwärts gelesenen π- und φ-Strom über eine Million Slots, auch über
Reihengrenzen. Der Archivscanner unterstützt weitere Pfade. Ein fehlender Treffer im
Vorwärtsstrom lässt Archivtreffer auf anderen Pfaden weiterhin zu.
Eine Zahl beweist keine sprachliche Bedeutung.

Unter ~/.inpinity-ai/word-coach/ enthält sources.sqlite Buchtexte und Messwerte,
experience.sqlite die persönlichen Lernschritte. Beide Dateien sind privat und
unverschlüsselt. Die Bestätigung bindet den Satz, die sichtbaren Belege, die
Messung und die Speicherstände. Eine Korrektur ersetzt für denselben normalisierten
Kontext die aktive persönliche Zuordnung. Der Verlauf bleibt erhalten.
Für eine erneute Zuordnung muss der Beleg weiterhin in den begrenzten Treffern
stehen. Änderungen über mehrere Datenbanken sind nicht atomar.

Der Coach nutzt den vorhandenen Lernkern für Abruf und Kontextübertragung.
Die bisherigen Befehle ask, audit, integrate und der Kontrasttest lesen keine
privaten Coach-Lektionen. Keine Internetabfrage, kein Training eines Sprachmodells,
kein Konsenszugriff. Offene Arbeiten sind unabhängige Quellenprüfung,
sinnbezogene Übertragungstests und eine überprüfbare Übernahme in den Hauptspeicher.

## Archivpfade im Dialog

Mac-Abnahme 8905035: 993 AI-Tests, 66 Explorer-Tests, beide JS-Tests
und Live-Abfragen für Japan, Maus, קשה und קל erfolgreich. Hauptspeicher
36 Lektionen/31 Kontexte, Vault unverändert, Blockhöhe 7368.
Die direkte Vorwärtssuche und das aktuelle Wort-DNA-Archiv werden
getrennt angezeigt. Der Coach nutzt die bestehende Archivvalidierung
für die ersten zwei Seiten, zeigt einen exakten Schreibweisentreffer
mit Pfadlink und Buchstabenaufteilung oder einen begrenzten Status.
Keine neue Suche, kein automatisches Fortschreiben des Registers.
Fehlende Dateien erzeugen keine neuen Archivspeicher; Integritätsfehler
werden nicht als fehlende Treffer ausgegeben. Vorschau-Pin V2 bindet
den Archivbefund; alte offene Vorschauen müssen neu geladen werden.
Frühere persönliche Lektionen bleiben lesbar. In Rückfragen werden
isolierte Artikel gemäß vorhandener Sprachliste ausgefiltert; die
vollständige lexikalische Kontextprüfung bleibt unverändert.
Drei neue Unit-Tests, erwartete AI-Zahl 996; Explorer-Zahl unverändert.
Live- und Browserabnahme offen.

## V3 – lesbare Wortquellen und Einzelwort-Lektionen

Mac-Basis adad36d: 999 AI (vorher), 69 Explorer, Browser und synthetische
LEMONS-Schriftprüfung bestanden; Live-Höhe 8205, 36 Hauptlektionen.
Der Coach zeigt bis zu acht Wörterbucheinträge mit Wortformen, IPA,
Wortherkunft sowie bis zu 32 Lesarten mit Quellenbeispielen. Bis zu zwölf
explizit aufgeführte Übersetzungen erhalten bis zu drei Definitionstexte
aus dem jeweiligen lokalen Zielwörterbuch. Keine freie Übersetzung oder
vermutete Bedeutungsidentität. Fehlende Einträge werden sichtbar gemeldet.
Die bestehende Sense-ID bleibt unverändert. V3-Pin bindet alle angezeigten
Quellen; offene V2-Vorschauen neu abfragen. Ein Einzelwort darf ohne
Beispielsatz recherchiert und ausdrücklich persönlich bestätigt werden;
sein leerer Kontext liefert keine Transfermerkmale für andere Sätze.
Keine Hauptspeicher- oder Chain-Änderung. Zwei neue Tests, Abnahme offen.
