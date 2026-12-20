# Vom Wort zum eigenen Projekt

20.12.2026 · Ergänzung zum [Masterplan](INPINITY_AI_MASTERPLAN.md), zum [AIC-Katalog](AI_CITIZEN_IDEAS_001-072.md) und zu den [Lernepochen](AI_LEARNING_EPOCHS.md). Die Nummerierung gilt nur auf dieser Seite. Die fünf Schritte enthalten je drei Ideen. „Lokal“ bezeichnet getestete Softwarefunktionen. „Teilweise“ benennt einen noch offenen Nachweis.

## 1. Wissen übertragen

| Idee | Prüfung und Stand |
|---|---|
| 1.1 Einzelne Hinweise entfernen | Lokal. Bei einer Vermutung bis zu drei verschiedene Kontextwörter pro Gedächtnis einzeln weglassen. Bei „Die Maus frisst Käse“ verschwindet im Test die Zuordnung ohne „frisst“. Solche Varianten sind künstlich und können den Sinn ändern. |
| 1.2 Unbekannte Formulierungen | Offen. Eine unabhängige Person verwahrt Varianten zu Tier und Gerät. Die Prüfung trennt bekannte Sätze, neue Sätze und Fälle ohne ausreichende Hinweise. Ein wiederholter Satz darf die Transferquote nicht erhöhen. |
| 1.3 Fachwechsel | Offen. „Spannung“ in Elektrizität, Mechanik und Erzählkunst mit denselben Satzmustern prüfen. Je Fach richtige, falsche und ausgelassene Antworten sowie sinnvolle Enthaltungen ausweisen. |

## 2. Wissenslücken erkennen

| Idee | Prüfung und Stand |
|---|---|
| 2.1 Buchbeispiele gegenprüfen | Lokal. Wörterbuchhinweis, Lernkern und persönliche Erfahrung vergleichen. Unterschiedliche bekannte Lesart-IDs führen zur Rückfrage. Freitext, Belegnummer und Zahlenpfad haben keine Stimme. |
| 2.2 Gezielt nachfragen | Teilweise. Der erste abweichende Ausschnitt lässt sich direkt öffnen. Als Nächstes eine unterscheidende Frage pro Lesartenpaar testen. Messen, wie oft eine Antwort die Mehrdeutigkeit auf einem neuen Satz auflöst. |
| 2.3 Fehlende Quellen bündeln | Offen. Gleichartige Lücken je Sprache zusammenfassen und mit einem Recherchebudget versehen. Ein neuer Band soll bereits geklärte Suchaufträge schließen. Keine persönliche Eingabe automatisch veröffentlichen. |

## 3. Gemeinsames Gedächtnis und Dialog

| Idee | Prüfung und Stand |
|---|---|
| 3.1 Gemeinsamer Fall | Teilweise. Eine Anfrage verbindet lokale Gedächtnisse, Lektüren und strittige Verweise. Künftig jeden Beleg bis zur Ursprungsversion verfolgen. Eine Abschrift derselben Quelle darf nicht als unabhängige Bestätigung zählen. |
| 3.2 Sprechen und unterbrechen | Lokal. Deutsche Erklärung und Frage auf Wunsch vorlesen. Ohne lokal gemeldete deutsche Stimme bleibt der Text verfügbar. Offene Aufgabe ist ein Hörtest auf dem Mac mit langer Antwort und Abbruch. |
| 3.3 Rückbezüge im Gespräch | Offen. Auf „Und bei einem Computer?“ das vorherige Wort „Maus“ als sichtbaren Vorschlag übernehmen. Sprachwechsel und „Neues Gespräch“ verwerfen den Bezug. Erst später optionale lokale Spracheingabe mit bearbeitbarem Transkript. |

## 4. InpImage mit Sprache verbinden

| Idee | Prüfung und Stand |
|---|---|
| 4.1 Bild an eine Lesart binden | Offen. Für „Maus“ getrennte Bildbeispiele an Tier und Gerät binden. Bei unbekannter Lesart beide zeigen und keine stillschweigende Zuordnung speichern. |
| 4.2 Geometrie gegen Beschreibung prüfen | Offen. Für ein beschriebenes Dreieck Ecken und Kanten aus der Bildmaske messen. Bei verdeckter Ecke nachfragen. Rotierte und andersfarbige Kontrollbilder getrennt testen. |
| 4.3 Bild aus Wissen aufbauen | Offen. Für „rote Kugel links vom blauen Würfel“ zuerst Objekte und Lage festhalten, dann rendern. Mit einer getrennten Maskenprüfung Form, RGB und Links-rechts-Beziehung prüfen. Bei vertauschter Lage den betroffenen Schritt korrigieren. |

## 5. Lernfortschritt und eigene Chain-Projekte

| Idee | Prüfung und Stand |
|---|---|
| 5.1 Kompetenzprofil je Projekt | Teilweise. Die lokale Vorprüfung löst Voraussetzungen aus AIC-047 auf. Ein deutscher Sprachtest zählt weder als hebräischer Test noch als Beleg für Architektur oder wirtschaftliche Risiken. AIC-027 bleibt offen. |
| 5.2 Projektvorschlag im Testbetrieb | Offen. Aus wiederkehrenden Lücken einen Projektentwurf mit Nutzen, Alternativen, Aufwand, Abbruchbedingung und Rückbauplan erstellen. In einer isolierten Simulation auch Budgetüberschreitung und Widerruf prüfen. |
| 5.3 Befristetes Mandat | Offen. Nach externer Prüfung und menschlicher Entscheidung nur ausdrücklich erlaubte Aktionen, Frist und Budget zulassen. Ablauf, geänderter Lernstand oder Interessenkonflikt erfordern erneute Prüfung. Keine Eigenfreigabe. AIC-014, 023, 027, 030 und 063 sowie die [Produktionsreihenfolge](AI_CITIZEN_PRODUCTION_ROADMAP.md) beachten. |

## Wie die Module zusammenarbeiten

Der Wort-Coach liest für dieselbe Anfrage Wörterbuch, lokale Buchstellen, Lernkern, persönliche Lektionen und Wissensnetz. Die Prüfung in `chain/ai-engine/knowledge/coach_workers.py` verwendet dieselben geladenen Gedächtnisse für bis zu drei zusätzliche Ausschnitte. Sie vergleicht nur sichtbare Wörterbuch-IDs. Ein Widerspruch im aktuellen Satz hat Vorrang vor einem strittigen Netzverweis und dieser vor Abweichungen in weiteren Beispielen. Ein strittiger Verweis kann eine andere Bedeutung betreffen.

Der Explorer zeigt unter **Nächster Schritt** die Empfehlung und unter **Beispiele aus Lektüren** die Einzelbefunde. Die Prüfung läuft synchron und regelbasiert. Die Module teilen Quellen. Sie gelten nicht als unabhängige Prüfer. Die Gegenprüfung speichert keine Lektionen. Der bestehende Coach kann Zahlenmessungen speichern und nimmt persönliche Lektionen erst nach Bestätigung auf. Die Sprachfunktion spricht den deutschen Rahmentext einschließlich eingebetteter Zitate. Bei Sprachwechseln kann die Aussprache abweichen.

## Lektüren und technische Grundlagen

- [Dive into Deep Learning, Backpropagation](https://d2l.ai/chapter_multilayer-perceptrons/backprop.html) erklärt Vorwärtsrechnung und Gradienten. Für einen späteren Trainingsversuch Lernziel, Trainingsdaten und getrennte Testdaten vorab festlegen.
- [Vaswani et al., Attention Is All You Need](https://arxiv.org/abs/1706.03762) liefert die Grundlage für kontextabhängige Gewichtung im Transformer. Ein künftiger Versuch sollte gegen den heutigen Wortvergleich antreten.
- [Lewis et al., Retrieval-Augmented Generation](https://arxiv.org/abs/2005.11401) verbindet Abruf und Sprachmodell. Inpinity verwendet hier lokale Volltextsuche und vorgegebene Dialogtexte. Ein generatives Modell ist in dieser Erweiterung nicht enthalten.

Der optionale Import fragt zehn deutsche Wikipedia-Einleitungen ab. Die drei Fachquellen oben bleiben separat verlinkt. Der Import aktualisiert den Buchindex und trainiert keine Modellgewichte.

```bash
cd ~/Desktop/inpinity-pyramid-main
python3 -B chain/ai-engine/reading_library.py --topics ki
python3 -B chain/ai-engine/ai_core.py project-review --project dialog --language de --demo
python3 -B chain/ai-engine/ai_core.py project-review --project inpimage
python3 -B chain/ai-engine/ai_core.py project-review --project chain
```

Die Demo verwendet synthetische Daten. Ohne Prüfpaket werden keine früheren Prüfungen automatisch angenommen. Für ein vorhandenes Paket gelten dieselben vier Argumente wie bei `skills` mit `--preflight`, `--preflight-sha256`, `--grade` und `--grade-sha256`. Ein fremder Lernstand wird ausgewiesen. Die Zuordnung der Projektanforderungen in `chain/ai-engine/knowledge/project_review.py` ist ein erster Vorschlag. Für InpImage fehlen eigenständige Bildprüfungen im Kompetenzbaum. Die Ausgabe bleibt immer `blocked`. Die Vorprüfung erteilt keine Rechte und greift nicht in den Chain-Betrieb ein.
