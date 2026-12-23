# INPinity AI — Masterplan, Ideenkatalog und technischer Leitfaden

[20 Lernideen und vier übergreifende Vorschläge](AI_LEARNING_EPOCHS.md) · Ziel ist messbarer Lernfortschritt bei erhaltenem Vorwissen und weniger falschen Antworten. Der 12-Block-Takt ist als Berichtsintervall vorgeschlagen. Die bestehende Freigaberegel bleibt unverändert.

> [Stand 20.12.2026 · Ideen](PROJECT_STATUS_2026-12-20.md#ideen) — [Abgleich A01–A24, B01–B12 und C01–C07](PROJECT_STATUS_2026-12-20.md#ideen). V11 ist auf dem Mac geprüft. Freie Szenen aus mehreren Motiven, unabhängige Fototests und automatische Optimierung sind offen.

- **Dokumenttyp:** Architektur- und Entwicklungsleitfaden
- **Zielrepository:** `Xpective/inpinity-pyramid`
- **Zielpfad:** `docs/INPINITY_AI_MASTERPLAN.md`
- **Zielbranch:** `main`
- **Status:** Angenommener Ideenumfang; technische Spezifikation und Umsetzung erfolgen stufenweise
- **Geltungsbereich:** INPinity Pyramid Chain, ein späterer Off-chain-AI-Worker und die zugehörigen Wissens- und Verifikationsdienste

---

## 1. Zweck und Leitbild

INPinity AI soll eine nachvollziehbare, versionierte und überprüfbare Intelligenz- und Wissensschicht für die INPinity Pyramid Chain werden. Sie soll mathematische Strukturen der Pi-/Phi-Pyramide untersuchen, Wissen aus unterschiedlichen Datenquellen verbinden, Hypothesen testen, Fehler erkennen und ihre Entwicklung dokumentieren.

Die Blockchain soll dabei **nicht** das KI-Modell trainieren und keine neuronale Inferenz im Konsens ausführen. Die eigentliche KI-Arbeit findet in kontrollierten Off-chain-Komponenten statt. Die Chain speichert nur klar definierte, deterministisch serialisierte Zustände und Nachweise: Modellregistrierungen, Hashes, Versionen, Lernereignisse, Berechtigungen und Governance-Entscheidungen.

Das Ziel ist nicht, Behauptungen über „Intelligenz“ automatisch als Wahrheit zu behandeln. Ein registriertes Lernereignis belegt zunächst, dass ein bestimmter Akteur einen bestimmten Vorgang mit bestimmten Commitments eingereicht hat. Ob der Trainingslauf korrekt, reproduzierbar oder qualitativ gut war, muss durch unabhängige Prüfungen und passende Nachweise bewertet werden.

### Leitprinzipien

1. **Pyramid-first:** Die bestehende Pi-/Phi-Pyramide bleibt die Identitäts- und Datenbasis der Chain.
2. **Off-chain Intelligence, on-chain Evidence:** Training und Inferenz außerhalb des Konsenses; prüfbare Metadaten und Commitments auf der Chain.
3. **Determinismus:** Konsensrelevante Daten müssen kanonisch und deterministisch validierbar sein.
4. **Unveränderliche Genesis-Identität:** AI-Funktionen dürfen Genesis-Ziffern, Slot-Identitäten oder den bestehenden Genesis-Root nicht verändern.
5. **Nachvollziehbarkeit:** Jede Erkenntnis, Hypothese, Korrektur und Modellversion erhält Herkunft, Version, Status und Prüfbelege.
6. **Keine stille Selbständerung:** Die AI darf Vorschläge erstellen, aber nicht eigenmächtig Konsensregeln, Berechtigungen, Dokumente oder Produktionscode verändern.
7. **Schrittweise Freigabe:** Jede Funktion benötigt Spezifikation, Tests, Sicherheitsprüfung und eine ausdrückliche Implementierungsfreigabe.

---

## 2. Systemgrenzen und Zielarchitektur

### 2.1 On-chain: Cosmos-SDK-Modul `x/ai`

Das Modul verwaltet den kanonischen, für die Chain relevanten AI-Registrierungszustand:

- registrierte Modellidentitäten und Modellversionen;
- Modell-Artefakt-Hashes und externe Speicherreferenzen;
- Modellzustands-Roots und Lineage-Beziehungen;
- Dataset- und Curriculum-Commitments;
- protokollierte Lernereignisse;
- versionierte Numeral-Map- und Pattern-Registry-Metadaten;
- Feedback-Runden und deren Status;
- Berechtigungen, Autoritäten und Governance-Freigaben;
- später: registrierte ZKML-Verifier-Versionen.

Das Modul führt keine Modellgewichte, Trainingsdaten, großen Bilddateien oder neuronalen Netze im Consensus-State. Es speichert keine beliebigen externen URLs als vertrauenswürdige Wahrheit. Referenzen sind untrusted metadata; maßgeblich sind definierte Hashes, Formate, Größenlimits und Versionen.

### 2.2 Off-chain: INPinity AI Engine

Die AI Engine übernimmt rechenintensive und datenintensive Aufgaben:

- Training, Fine-Tuning und Inferenz;
- mathematische Analyse von Pi-/Phi-Ziffern und Pyramid-Strukturen;
- Sprach-, Schrift- und Zahlensystemerkennung;
- Mustererkennung und Gegenbeispielsuche;
- Bild-/Fraktalrekonstruktion;
- Feedback-Auswertung;
- Selbstkorrektur und Regressionstests;
- Erstellung von Lern- und Provenance-Berichten;
- Erzeugung von Commitments und später geeigneten kryptografischen Beweisen.

Ein Worker darf nicht direkt beliebigen Chain-State ändern. Er erstellt signierte, versionierte Einreichungen, die durch das Modul und seine Berechtigungsregeln validiert werden.

### 2.3 Verifikation und externe Daten

Mögliche externe Komponenten:

- IPFS oder Arweave für adressierbare Modell- und Datensatzartefakte;
- SHA-256 und versionierte Merkle-Verfahren für Integritäts-Commitments;
- unabhängige Reproduktions-Worker;
- Test- und Benchmark-Runner;
- später Zero-Knowledge-Beweis- und Verifikationssysteme.

Externe Speicher sind keine Konsensautorität. Ein fehlender oder nicht erreichbarer Speicherlink darf die Chain nicht blockieren. Der Chain-State muss die nötigen Commitments und Metadaten selbst enthalten.

### 2.4 Architekturübersicht

```text
                  INPinity Pyramid Chain
                           |
                        x/ai
                           |
       +-------------------+-------------------+
       |                   |                   |
  Model Registry      Learning Log       Governance
       |                   |                   |
       +-------------------+-------------------+
                           |
                 Signed / Validated Events
                           |
                    INPinity AI Engine
                           |
       +-------------------+-------------------+
       |                   |                   |
   Training             Analysis          Self-Correction
       |                   |                   |
       +-------------------+-------------------+
                           |
               Evidence / Commitments / Reports
                           |
              Independent Verification Workers
                           |
                  IPFS / Arweave / ZKML
```

---

## 3. Ideenkatalog A — 24 Ideen aus der ursprünglichen AI-Ideenrunde

Alle 24 Ideen bleiben im Gesamtumfang enthalten. Die Einordnung als spätere Phase bedeutet keine Ablehnung, sondern eine kontrollierte Reihenfolge.

### A.1 Lernen und nachvollziehbare Entwicklung

| ID | Idee | Beschreibung | Ziel |
|---|---|---|---|
| A01 | `AI_STATE_ROOT` | Versionierter Merkle-Root des aktuellen Modell- oder Wissenszustands. | Zustand kryptografisch referenzieren. |
| A02 | `LEARN_EVENT` | Ereignis mit Modellversion, altem/neuem Root, Dataset-Commitment und Curriculum-Version. | Lernvorgänge auditierbar machen. |
| A03 | `DETERMINISTIC_SEEDS` | Festgelegte Seeds und Trainingsparameter für reproduzierbare Experimente. | Vergleichbarkeit und Reproduktion verbessern. |
| A04 | `CURRICULUM_VERSIONING` | Versionierte Lernpläne, Aufgaben, Schwierigkeitsstufen und Lernziele. | Lernentwicklung nachvollziehbar strukturieren. |
| A05 | `FEEDBACK_ORACLE` | Definierte Quelle und Methode für strukturiertes Feedback. | Bewertungen mit Herkunft und Vertrauensstufe erfassen. |

### A.2 Sprachen, Zahlen und Pyramidensystem

| ID | Idee | Beschreibung | Ziel |
|---|---|---|---|
| A06 | `NUMERAL_MAP` | Zuordnung von Zahlensystemen und Zifferndarstellungen. | Zahlenrepräsentationen vergleichbar machen. |
| A07 | `LETTER_IN_PYRAMID` | Buchstaben und Zeichen über versionierte Regeln mit Pyramid-Slots verknüpfen. | Text und Pyramid-Geometrie verknüpfen. |
| A08 | `SCRIPT_DETECTOR` | Schriftsysteme wie Lateinisch, Hebräisch und Griechisch erkennen. | Eingaben korrekt klassifizieren. |
| A09 | `GEMATRIA_MATCH` | Numerische Werte von Buchstaben und Zeichen vergleichen. | Numerische Textmuster untersuchen. |
| A10 | `CROSS_SCRIPT_EQUIVALENCE` | Entsprechungen und Unterschiede zwischen Schriftsystemen vergleichen. | Sprachübergreifende Analyse ermöglichen. |

### A.3 Mustererkennung und mathematische Analyse

| ID | Idee | Beschreibung | Ziel |
|---|---|---|---|
| A11 | `PATTERN_REGISTRY_V02` | Versioniertes Register erkannter und formal definierter Muster. | Musterregeln reproduzierbar verwalten. |
| A12 | `WINDOW_SCAN` | Ziffernfolgen in festgelegten Fenstern untersuchen. | Lokale Strukturen effizient erkennen. |
| A13 | `MULTI_ROW_PATTERN` | Muster über mehrere Pyramid-Reihen analysieren. | Reihenübergreifende Beziehungen erforschen. |
| A14 | `PATTERN_GENERALIZATION` | Musterhypothesen an unabhängigen Daten und neuen Bereichen testen. | Überanpassung erkennen und begrenzen. |
| A15 | `NEGATIVE_PATTERN` | Auch das Ausbleiben erwarteter Muster und Gegenbeispiele dokumentieren. | Falsifizierbarkeit und wissenschaftliche Qualität stärken. |

### A.4 Bilder und mathematische Rekonstruktion

[Stand 19.12.2026 · Tripolygon-Pixel im KI-Studio](AI_TRIPIXEL_V1.md).
A16, A18, A19 und C05 sind lokal teilweise umgesetzt.
[Geometrisches Sehen und Übertragungstests](AI_VISUAL_LEARNING_V1.md)
ergänzen A14/A15, die geometrische Rekonstruktion aus A17 und die
Wort-Bild-Beispiele aus C05. Fraktale Rekonstruktion ist offen.
Browserexport und Python-Prüfung sind getrennt von Chain und Lernfreigabe.
[Innere Bildebenen und Schriftpilot](AI_VISUAL_LAYERS_V1.md) erweitern A08,
A17–A19 und C03/C05 um Farbkomponenten, Kanten, exakte Ausschnitte,
bestätigte Regionsbeispiele und einen begrenzten lokalen Großbuchstabenleser.
Allgemeine OCR und unabhängige Bild-/Texttests bleiben offen.
V2 ergänzt richtungsbezogene TRP1-Höhendifferenzen (A17/A19),
explizite Schriftregion-Markierung (A08) sowie bestätigte lokale
Strukturbeispiele (C03/C05). [Word Coach V3](AI_WORD_COACH_V1.md)
zeigt lesbare Definitionen und quellengelistete Übersetzungen (A10)
und erlaubt ausdrücklich bestätigte Einzelwort-Lektionen. Audio bleibt
eine spätere getrennte Modalität.

| ID | Idee | Beschreibung | Ziel |
|---|---|---|---|
| A16 | `IMAGE_MERKLE_TREE` | Bilddaten in definierte Blöcke zerlegen und kryptografisch committen. | Bildintegrität und Herkunft nachweisen. |
| A17 | `FRACTAL_RECONSTRUCTION` | Fraktale und geometrische Strukturen aus Daten rekonstruieren. | Mathematische und visuelle Strukturen untersuchen. |
| A18 | `PIXEL_TO_NUMBER` | Pixel mit versionierter Farb-/Kanal-/Quantisierungsregel in Zahlenwerte umwandeln. | Bilddaten reproduzierbar numerisch repräsentieren. |
| A19 | `RECONSTRUCTION_SCORE` | Rekonstruktionen mit festgelegten Metriken und Testdatensätzen bewerten. | Qualität vergleichbar machen. |

### A.5 Feedback und Lernsteuerung

| ID | Idee | Beschreibung | Ziel |
|---|---|---|---|
| A20 | `YES_NO_ROUND` | Commit-Reveal-Runden für klar begrenzte Ja/Nein-Fragen. | Manipulationsresistentes Feedback ermöglichen. |
| A21 | `REWARD_SHAPING` | Trainingsziele und Feedback nach dokumentierten Regeln gewichten. | Lernziele systematisch steuern. |
| A22 | `FORGETTING_CURVE` | Wissensverlust, Abrufbarkeit und Wiederholungsbedarf modellieren. | Wiederholung und Langzeitlernen verbessern. |

### A.6 Kryptografie und Verwaltung

| ID | Idee | Beschreibung | Ziel |
|---|---|---|---|
| A23 | `ZKML_VERIFIER` | Versionierte Verifier registrieren, die später KI-Ausführungsnachweise prüfen. | Bestimmte KI-Berechnungen kryptografisch verifizierbar machen. |
| A24 | `AI_GOVERNANCE` | Regeln für Modellupdates, Freigaben, Berechtigungen, Sperren und Einsprüche. | Kontrollierte Weiterentwicklung sicherstellen. |

---

## 4. Ideenkatalog B — 12 Blockchain-Grundideen

Diese zwölf Ideen bilden die Grundlage des ersten eigenständigen `x/ai`-Moduls. Sie ergänzen die 24 Ideen und machen sie in einer Cosmos-SDK-Architektur verwaltbar.

| ID | Funktion | Technischer Inhalt | Einordnung |
|---|---|---|---|
| B01 | `AI_STATE_ROOT` | Versionierter Root, Hash-Algorithmus, Domain-Separation und kanonische Bytes. | Phase 1 |
| B02 | `MODEL_ARTIFACT_REGISTRY` | Modell-ID, Version, SHA-256, Größe, Format und externe Content-Address-Referenz. | Phase 1 |
| B03 | `MODEL_LINEAGE` | Parent-/Child-Modellbeziehungen und Upgrade-Historie. | Phase 1 |
| B04 | `DATASET_COMMITMENT` | Hash und Schema-Version eines Trainingsdatensatzes ohne Veröffentlichung der Rohdaten. | Phase 2 |
| B05 | `CURRICULUM_REGISTRY` | Versionierte Lernpläne und deren Hashes. | Phase 2 |
| B06 | `LEARN_EVENT` | Altes/neues Modell-Root, Dataset-Root, Curriculum-Version, Actor und Ereignisversion. | Phase 2 |
| B07 | `TRAINING_PROVENANCE` | Seeds, Softwareversion, Konfiguration, Hardware-/Runtime-Metadaten und Herkunft. | Phase 2 |
| B08 | `FEEDBACK_ROUND` | Commit-Reveal-Status, Fristen, Teilnehmerregeln und Ergebnis-Commitment. | Phase 3 |
| B09 | `NUMERAL_MAP_REGISTRY` | Versionierte Tabellen für Lateinisch, Hebräisch, Griechisch und weitere definierte Systeme. | Phase 3 |
| B10 | `CROSS_SCRIPT_GEMATRIA` | Versionierte Vergleichsregeln und numerische Ergebnisse. | Phase 3 |
| B11 | `PATTERN_REGISTRY` | Versionierte Musterdefinitionen für Pi, Phi, Palindrome, Fibonacci und Pyramid-Geometrie. | Phase 3 |
| B12 | `ZKML_VERIFIER` | Registrierung von Proof-System-, Circuit- und Verifier-Versionen. | Phase 6 |

### 4.1 Technische Ergänzungen zur Umsetzung

- Modell- und Dataset-Hashes müssen sich auf eindeutig definierte Bytes beziehen.
- Jede Referenz benötigt ein Schema und eine Versionskennung.
- Externe URI-Felder sind Hinweise auf Artefakte, keine Vertrauensanker.
- Ein Modell-Update muss eine bestehende Version referenzieren und die zulässige Lineage einhalten.
- Lernmetriken sind zunächst selbstberichtete Daten. Sie dürfen keine automatische Sanktion oder wirtschaftliche Belohnung auslösen.
- Keine Gleitkommazahlen in konsensrelevanten Zuständen. Falls Metriken on-chain gespeichert werden, dann nur als exakt definierte Integer-Skalierung mit Einheit, Skala und Wertebereich.
- Große Artefakte und Rohdaten bleiben off-chain.

---

## 5. Ideenkatalog C — 7 Mega-Ideen

Diese sieben Erweiterungen bilden die langfristige Innovations- und Forschungsagenda.

### C01 — `VERIFIABLE_LEARNING`

**Ziel:** Nicht nur einen Lernfortschritt behaupten, sondern überprüfbare Nachweise für den zugrunde liegenden Vorgang bereitstellen.

Bausteine:
- vorheriger und neuer Modellzustand;
- Dataset-Commitment;
- Curriculum- und Trainingskonfiguration;
- reproduzierbare Testläufe;
- unabhängige Verifikationsberichte;
- signierte Provenance.

**Grenze:** Ein Hash beweist die Identität eines Artefakts, nicht die Qualität oder Korrektheit des Trainings. Dafür sind zusätzliche Prüfungen erforderlich.

### C02 — `FEDERATED_PYRAMID_AI`

**Ziel:** Mehrere unabhängige Teilnehmer können lokal lernen und ausgewählte Updates kontrolliert austauschen.

Bausteine:
- lokale Trainingsknoten;
- signierte Update-Commitments;
- definierte Aggregationsversion;
- Teilnehmer- und Datenschutzregeln;
- Robustheitsprüfungen gegen manipulierte Updates.

**Grenze:** Federated Learning schützt nicht automatisch vor Datenlecks, Poisoning oder Sybil-Angriffen. Aggregation und Teilnehmerauthentisierung benötigen eigene Sicherheitsanalysen.

### C03 — `PYRAMID_KNOWLEDGE_GRAPH`

**Ziel:** Die Pyramid wird zu einer versionierten Wissenslandkarte aus Zahlen, Zeichen, Mustern, Hypothesen und Quellen.

Bausteine:
- typisierte Wissensknoten und Relationen;
- Referenzen auf Pyramid-Slots und Reihen;
- Quellen- und Belegverknüpfungen;
- Unsicherheits- und Vertrauensstatus;
- versionierte Graph-Snapshots und Merkle-Commitments.

**Grenze:** Eine Relation im Graphen ist zunächst eine gespeicherte Behauptung. Sie muss mit Quelle, Methode und Belegstatus gekennzeichnet sein.

### C04 — `SELF_CORRECTION_ENGINE`

**Ziel:** Die AI sucht aktiv nach Fehlern und Gegenbeispielen und prüft Korrekturen gegen unabhängige Tests.

Bausteine:
- Fehlerklassifikation;
- Hypothesen- und Gegenhypothesentests;
- Regressionstest-Sets;
- Vorher-/Nachher-Vergleich;
- nachvollziehbare Korrekturvorschläge.

**Grenze:** Selbstkorrektur darf keine Produktionsänderung automatisch freigeben. Änderungen durchlaufen Review, Tests und Freigabe.

### C05 — `MULTIMODAL_PYRAMID_ENCODING`

**Ziel:** Text, Zahlen, Bilder und später Audio über versionierte, reproduzierbare Repräsentationen mit der Pyramid-Struktur verbinden.

Bausteine:
- Text-/Zeichenkodierung;
- Bild- und Pixelkodierung;
- Audio-Feature-Extraktion;
- kanonische Metadaten und Hashes;
- gemeinsame Referenzen auf Pyramid-Wissensobjekte.

**Grenze:** Verlustbehaftete Transformationen müssen als solche gekennzeichnet werden. Originaldaten und transformierte Repräsentation dürfen nicht verwechselt werden.

### C06 — `PRIVACY_PRESERVING_AI`

**Ziel:** Bestimmte Eigenschaften und Berechnungen nachweisen, ohne vertrauliche Trainingsdaten offenlegen zu müssen.

Bausteine:
- Daten-Commitments;
- rollenbasierte Zugriffe;
- sichere Off-chain-Verarbeitung;
- Zero-Knowledge-Proofs, sofern technisch passend;
- Verifier-Versionierung und Audit-Protokolle.

**Grenze:** ZKML ist kein universeller Wahrheitsbeweis. Beweissystem, Circuit, öffentliche Eingaben, private Eingaben und Vertrauensannahmen müssen exakt spezifiziert werden.

### C07 — `AUTONOMOUS_AI_GOVERNANCE`

**Ziel:** Modell- und Wissensentwicklung kontrolliert, transparent und überprüfbar verwalten.

Bausteine:
- Vorschläge für Modellversionen;
- unabhängige Tests;
- Freigaben durch berechtigte Rollen;
- Einspruchs- und Sperrverfahren;
- Upgrade- und Migrationsregeln;
- nachvollziehbare Governance-Historie.

**Grenze:** Die AI darf Governance-Vorschläge erzeugen, aber keine eigenen Berechtigungen erteilen oder Regeln selbst ändern.

---

## 6. Die zusätzliche geheime Leitidee — `INPINITY_META_ARCHITECT`

> **Kernidee:** Eine übergeordnete, kontinuierliche Systemintelligenz, die nicht nur die Pyramid-Daten analysiert, sondern auch die Architektur, Spezifikationen, Dokumentation, Implementierung, Tests und offenen Entscheidungen der gesamten INPinity-Plattform miteinander abgleicht.

Der Meta-Architect ist kein allmächtiger autonomer Administrator. Er ist ein kontrollierter Engineering- und Wissensprüfer. Seine besondere Stärke ist ein geschlossener, nachvollziehbarer Verbesserungszyklus.

### 6.1 Die sieben Fähigkeiten des Meta-Architect

1. **SYSTEM_DISCOVERY:** Repository, Module, APIs, Protobuf-Dateien, Spezifikationen, ADRs, Entscheidungen, Tests und Build-Konfigurationen inventarisieren.
2. **KNOWLEDGE_BLOCKS:** Wissen in kleine, typisierte, versionierte Wissensblöcke zerlegen und mit Quellen, Belegen, Unsicherheit und Abhängigkeiten versehen.
3. **CROSS_LAYER_ANALYSIS:** Dokumentation, Code, Tests, API-Verträge und tatsächliches Verhalten auf Widersprüche prüfen.
4. **GAP_AND_RISK_DETECTION:** Fehlende Funktionen, Sicherheitsrisiken, ungetestete Pfade, doppelte Implementierungen und offene Entscheidungen erkennen.
5. **CORRECTION_PROPOSALS:** Konkrete Korrektur- und Ergänzungsvorschläge mit betroffenen Dateien, Begründung und erwarteten Tests erstellen.
6. **REGRESSION_GUARD:** Vorhandene Invarianten und Testvektoren vor und nach einer vorgeschlagenen Änderung prüfen.
7. **IMPROVEMENT_LEDGER:** Jede erkannte Lücke, Entscheidung, Korrektur und Verbesserung als nachvollziehbare Historie festhalten.

### 6.2 Wissensblöcke als einheitliches Wissensformat

Jeder Wissensblock soll mindestens folgende Felder besitzen:

| Feld | Bedeutung |
|---|---|
| `block_id` | Eindeutige, stabile ID. |
| `block_type` | Zum Beispiel FACT, SPEC, DECISION, HYPOTHESIS, TEST, RISK oder PROPOSAL. |
| `title` | Kurzer, eindeutiger Titel. |
| `statement` | Inhalt des Wissensblocks. |
| `source_refs` | Pfade, Commit-SHAs, ADRs, Testberichte oder externe Quellen. |
| `evidence` | Konkrete Belege und Prüfergebnisse. |
| `confidence` | Definierte Vertrauensstufe; nicht als mathematische Wahrheit ausgeben. |
| `status` | PROPOSED, REVIEWED, ACCEPTED, REJECTED, SUPERSEDED oder VERIFIED. |
| `version` | Version des Blocks und seines Schemas. |
| `dependencies` | IDs anderer Wissensblöcke, auf denen er beruht. |
| `affected_components` | Betroffene Module, Dateien, APIs oder Regeln. |
| `created_by` | Erzeuger bzw. verantwortlicher Prozess. |
| `reviewed_by` | Prüfer oder Freigabeinstanz. |
| `content_hash` | Hash der kanonisch serialisierten Blockdaten. |

Ein Wissensblock darf Fakten, Hypothesen und Vorschläge nicht vermischen. Unbestätigte KI-Ausgaben bleiben als HYPOTHESIS oder PROPOSAL markiert. Erst ein definierter Review-Prozess darf sie als ACCEPTED oder VERIFIED einstufen.

### 6.3 Kontinuierlicher Verbesserungszyklus

```text
DISCOVER
   |
   v
COLLECT SOURCES
   |
   v
BUILD KNOWLEDGE BLOCKS
   |
   v
COMPARE SPEC <-> CODE <-> TESTS <-> RUNTIME
   |
   v
DETECT GAPS / CONFLICTS / RISKS
   |
   v
CREATE PROPOSAL + IMPACT ANALYSIS
   |
   v
HUMAN REVIEW AND AUTHORIZATION
   |
   v
IMPLEMENT IN SMALL CHANGESET
   |
   v
RUN TESTS / BUILD / SECURITY CHECKS
   |
   v
VERIFY INVARIANTS AND REGRESSIONS
   |
   v
UPDATE DOCUMENTATION AND LEDGER
   |
   +------> NEXT AUDIT CYCLE
```

### 6.4 Was der Meta-Architect konkret optimieren darf

- Dokumentationslücken erkennen und Ergänzungen vorschlagen;
- veraltete Pfade, Versionen und Statusangaben markieren;
- Spezifikation und Code auf Abweichungen prüfen;
- doppelte oder widersprüchliche Funktionen identifizieren;
- fehlende Tests und Randfälle vorschlagen;
- Sicherheits- und Upgrade-Risiken priorisieren;
- Abhängigkeiten zwischen Modulen und Entscheidungen sichtbar machen;
- Wissensblöcke und Change-Impact-Berichte erzeugen;
- nach genehmigten Änderungen die Dokumentation und Traceability aktualisieren.

### 6.5 Was er niemals selbstständig tun darf

- Genesis-Daten oder Genesis-Root verändern;
- Konsensregeln oder Slot-Zuordnungen festlegen;
- Schlüssel, Berechtigungen oder Governance-Autoritäten ändern;
- Produktionscode ohne Freigabe committen;
- Tests abschwächen oder entfernen, um einen Build grün erscheinen zu lassen;
- offene Entscheidungen als beschlossen markieren;
- Hypothesen als Fakten ausgeben;
- externe Quellen ohne Provenance als verlässlich einstufen;
- sich selbst neue Berechtigungen erteilen.

### 6.6 Warum diese Idee das Gesamtsystem optimiert

Der Meta-Architect verbindet die bisher getrennten Ebenen: mathematische Daten, Chain-Module, Off-chain-AI, Spezifikationen, Dokumentation, Tests und Governance. Dadurch entsteht ein überprüfbarer Zusammenhang zwischen dem, was INPinity sein soll, dem, was tatsächlich implementiert ist, und dem, was noch fehlt.

Die wichtigste Neuerung ist nicht „AI schreibt Code“. Die Neuerung ist ein **maschinenlesbares, belegbares Systemgedächtnis mit automatischer Änderungsfolgenanalyse und menschlich kontrollierter Verbesserung**.

---

## 7. Entwicklungsplan und Freigabestufen

### Phase 0 — Repository-Audit und Spezifikation

- bestehende Architektur und Modulkonventionen prüfen;
- alle 44 Ideen plus Meta-Architect in der Traceability erfassen;
- bestehende DEC- und ADR-Nummern prüfen, bevor neue IDs vergeben werden;
- Datenmodelle, Berechtigungen, Events, Queries und Genesis-Semantik definieren;
- AI-Sicherheits- und Bedrohungsmodell erstellen;
- Abhängigkeiten und explizite Nicht-Ziele dokumentieren.

**Abnahme:** Spezifikation reviewed; keine unaufgelösten Widersprüche zu Pyramid-/Genesis-Invarianten.

### Phase 1 — Minimaler vertikaler Schnitt von `chain/x/ai`

Zunächst nur die Kernfunktionen implementieren:

- Modellregistrierung;
- Modellversion und Artefakt-Hash;
- Modell-State-Root;
- Parent-/Lineage-Referenz;
- kontrolliertes Modell-State-Update;
- Lernereignis mit Dataset- und Curriculum-Referenz;
- aktuelle Modellzustands-Query;
- Genesis-Import/Export;
- Berechtigungs- und Validierungsregeln;
- Events und vollständige Keeper-/Module-/App-Tests.

Keine leeren BeginBlock-/EndBlock-Hooks. Keine künstlich angelegten, noch funktionslosen Unterpakete. Keine On-chain-Trainingsfunktion.

### Phase 2 — Provenance und Curriculum

- Dataset-Commitments;
- Training-Provenance;
- Curriculum Registry;
- deterministische Testberichte;
- unabhängige Verifikations-Worker;
- reproduzierbare Event- und Artefakt-Testvektoren.

### Phase 3 — Pyramid-Wissensfunktionen

- Numeral Map Registry;
- Script Detector als Off-chain-Komponente;
- Cross-Script Gematria;
- Pattern Registry;
- Window Scan und Multi-Row-Analyse;
- Gegenbeispiel- und Generalisierungstests.

### Phase 4 — Feedback und Selbstkorrektur

- Feedback-Runden;
- Commit-Reveal;
- Forgetting Curve;
- Reward Shaping zunächst ausschließlich Off-chain;
- Self-Correction Engine mit Regressionstests und Review-Gate.

### Phase 5 — Multimodale Erweiterung

- Image Merkle Tree;
- Pixel-to-Number;
- Fractal Reconstruction;
- Reconstruction Score;
- Multimodal Pyramid Encoding.

### Phase 6 — Privacy und kryptografische Verifikation

- ZKML-Protokollauswahl;
- Verifier Registry;
- definierte öffentliche/private Inputs;
- Circuit- und Verifier-Versionierung;
- unabhängige Sicherheitsprüfung.

### Phase 7 — Dezentrale AI und Governance

- Federated Pyramid AI;
- sichere Update-Aggregation;
- AI Governance;
- Rollen, Freigaben, Einspruch und Sperrung;
- autonome Analyse nur innerhalb explizit genehmigter Grenzen.

### Phase 8 — INPinity Meta-Architect

- Repository- und Spezifikationsinventar;
- Wissensblock-Schema;
- Cross-Layer-Traceability;
- Änderungsfolgenanalyse;
- automatisierte Gap-/Risk-Berichte;
- Vorschlags- und Review-Workflow;
- kontinuierliche Regression gegen Systeminvarianten.

---

## 8. Erster technischer Vertrag für `x/ai`

### 8.1 Vorgeschlagene Zustandsobjekte

Die endgültigen Protobuf-Namen und Feldnummern werden erst nach Prüfung der vorhandenen Paket- und Naming-Konventionen festgelegt.

- **Model:** Modell-ID, aktuelle Version, Status, registrierender Akteur, Erstellungsmetadaten.
- **ModelVersion:** Version, Artefakt-Hash, Artefaktgröße, Format, State-Root, Parent-Version, Schema-Version.
- **DatasetCommitment:** Dataset-Hash, Schema-Version, optionale Content-Address-Referenz, Größenlimit.
- **Curriculum:** Curriculum-ID, Version, Content-Hash, Status.
- **LearningEvent:** Event-ID, Modell-ID, alte/neue Version, Dataset-Commitment, Curriculum-Version, Provenance-Hash.
- **Verifier:** Verifier-ID, Proof-System, Circuit-Version, Verifier-Artefakt-Hash und Status.

### 8.2 Vorgeschlagene Nachrichten

- `MsgRegisterModel`
- `MsgUpdateModelState`
- `MsgRecordLearningEvent`
- später: `MsgRegisterDatasetCommitment`
- später: `MsgRegisterCurriculum`
- später: `MsgSubmitFeedbackCommit`
- später: `MsgRevealFeedback`
- später: Governance- und Verifier-Nachrichten.

### 8.3 Vorgeschlagene Queries

- `Model`
- `ModelVersion`
- `ModelState`
- `LearningEvents`
- `DatasetCommitment`
- `Curriculum`
- später: `PatternDefinition`, `NumeralMap`, `Verifier`, `FeedbackRound`.

### 8.4 Autorisierung

Vor Implementierung muss entschieden und dokumentiert werden:

- wer ein Modell registrieren darf;
- wer eine neue Modellversion vorschlagen darf;
- ob ein Update durch eine Modul-Authority, Governance oder ein Mehrparteienverfahren freigegeben wird;
- wie Modellbesitzer, Prüfer und Governance-Rollen getrennt werden;
- wie kompromittierte oder fehlerhafte Modellversionen gesperrt werden;
- ob ein Update rückgängig gemacht werden darf, ohne die Historie zu löschen.

**Sicherheitsvorschlag:** Modellversionen sind append-only. Ein fehlerhaftes Modell wird als gesperrt oder superseded markiert; seine historische Registrierung wird nicht gelöscht. Der aktive Modellzeiger darf nur nach expliziter Autorisierung wechseln.

### 8.5 Integer- und Größenregeln

- keine `float32`- oder `float64`-Werte im Consensus-State;
- alle Hashes haben ein festes Algorithmus- und Formatfeld;
- alle Bytefelder haben definierte Maximalgrößen;
- IDs und Versionen werden auf gültige Wertebereiche geprüft;
- alle Serialisierungsregeln sind versionsgebunden;
- keine unbeschränkten Strings, Listen oder Events;
- keine Netzwerkzugriffe in Keeper- oder Konsenspfaden.

---

## 9. Invarianten und Sicherheitsgrenzen

Folgende Invarianten gelten für alle AI-Erweiterungen:

1. `x/ai` verändert weder Pyramid-Genesis-Ziffern noch den bestehenden `genesis_slot_root`.
2. AI-Registrierungen erzeugen keine Slot-Claims und keine Eigentumsrechte.
3. AI-Logik entscheidet nicht über Block-zu-Slot-Zuordnungen.
4. AI-Logik verändert keine Rarity-Gewichte oder deren Version.
5. Rarity bleibt vom AI-Modul getrennt.
6. Alle konsensrelevanten Eingaben werden lokal und deterministisch validiert.
7. Externe Speicher und AI-Worker sind keine Konsensautoritäten.
8. Modell- und Dataset-Hashes werden über exakt definierte Bytes berechnet.
9. Ein Lernereignis ist kein automatischer Qualitätsbeweis.
10. Selbstberichtete Metriken lösen keine automatischen Sanktionen oder Rewards aus.
11. Keine AI-Funktion darf Validator-Voting-Power oder BFT-Sicherheitsannahmen verändern.
12. Änderungen an Protobuf, State-Schema oder Modulreihenfolge benötigen Upgrade- und Migrationstests.
13. Keine automatische Änderung an `main` ohne menschliche Prüfung und freigegebenen Change-Satz.
14. Genesis-Artefakte, lokale Node-Homes, private Schlüssel und Secrets bleiben unangetastet.

---

## 10. Tests und Abnahmekriterien

Jede Phase benötigt mindestens:

### Unit- und Keeper-Tests

- gültige und ungültige Modellregistrierungen;
- doppelte IDs und Versionskonflikte;
- ungültige Hashlängen und Hash-Algorithmen;
- ungültige Parent-/Lineage-Beziehungen;
- fehlende oder unberechtigte Signer;
- zu große Felder und Listen;
- ungültige Integer-Werte;
- Event-Erzeugung und Query-Konsistenz;
- Genesis-Import-/Export-Round-Trip;
- keine unbeabsichtigte Mutation fremder Module.

### Determinismus- und Integrationstests

- identische Eingaben ergeben identische State-Übergänge;
- gleiche Genesis-Daten ergeben identischen AI-Genesis-State;
- App-Integration und Module-Registration funktionieren;
- Restart, Export/Import und Replay erhalten die Daten;
- mehrere unabhängige Testläufe liefern dieselben Ergebnisse;
- keine Netzwerk- oder Zeitabhängigkeit im Konsenspfad.

### Sicherheits- und Qualitätstests

- Berechtigungs- und Rollenprüfungen;
- Replay- und Duplicate-Submission-Schutz;
- Größenlimits und Ressourcenverbrauch;
- Upgrade-/Migrationskompatibilität;
- fuzzing für Parser und Validierung, wo sinnvoll;
- Dokumentation entspricht den tatsächlichen APIs;
- keine Secrets oder privaten Artefakte im Repository.

### Release-Gate

Ein Feature gilt erst als implementiert, wenn:
1. Spezifikation vorhanden und reviewed ist;
2. Code im vorgesehenen Modul liegt;
3. Unit- und Integrationstests bestanden sind;
4. relevante Gesamtprüfungen bestanden sind;
5. Dokumentation und Traceability aktualisiert sind;
6. Sicherheits- und Invariantenprüfung erfolgt ist;
7. der konkrete Commit auf `main` nachvollziehbar ist.

---

## 11. Repository-Dokumentation und Traceability

Vor dem ersten AI-Modul-Code sind folgende Dokumentationsarbeiten vorgesehen:

- dieses Dokument als zentraler AI-Masterplan;
- eine AI-Traceability-Matrix mit Zuordnung jeder Idee zu Status, Phase, Spezifikation, Codepfad und Tests;
- eine AI-Modulspezifikation mit Message-, Query-, State-, Genesis- und Autoritätsverträgen;
- ein AI-Bedrohungsmodell;
- ein Wissensblock-Schema für den Meta-Architect;
- ein Entscheidungsregister für offene AI-Parameter;
- ein AI-Testplan und Release-Gates.

Bestehende Nummern im Ideen- und DEC-Register dürfen nicht geraten oder überschrieben werden. Vor Vergabe neuer Katalognummern ist die aktuelle höchste Nummer zu prüfen. Die 24 + 12 + 7 Ideen werden als 43 Einträge mit Quellgruppen-IDs A01–A24, B01–B12 und C01–C07 geführt; die zusätzliche Meta-Architect-Idee erhält die Kennung M01. Damit bleiben die ursprünglichen Katalognummern unberührt, bis eine kontrollierte Katalogerweiterung erfolgt.

---

## 12. Bewusst nicht Teil des ersten Releases

- kein On-chain-Training oder On-chain-Inferenz;
- keine automatische Änderung von Chain-Regeln;
- keine AI-basierte Slot-Zuweisung;
- keine AI-basierten Claims oder Token-Rewards;
- keine Rarity- oder Genesis-Änderung;
- keine Speicherung großer Modelle, Trainingsdaten oder Bilder im Cosmos-State;
- keine ZKML-Implementierung ohne Auswahl und Review eines konkreten Protokolls;
- kein autonomes Committen oder Mergen von Code;
- keine automatische Governance-Entscheidung durch ein Modell.

---

## 13. Nächste konkrete Arbeitsschritte

1. Den aktuellen `main`-Stand und die vorhandene App-/Modularchitektur erneut lokal prüfen.
2. Die bestehende Katalog- und Entscheidungsnummerierung vollständig abgleichen.
3. AI-Traceability und AI-Modulspezifikation erstellen.
4. Das Berechtigungsmodell für Modellregistrierung und Modellupdates festlegen.
5. Den minimalen vertikalen Schnitt für `chain/x/ai` spezifizieren.
6. Vor Implementierung die Protobuf-, Keeper-, Genesis-, Query- und App-Integration gegen die bestehende `x/pyramid`-Konvention prüfen.
7. In kleinen, überprüfbaren Änderungen implementieren und jede Testausgabe abwarten.

**Arbeitsregel:** Es wird ausschließlich auf `main` gearbeitet. Vor jeder Änderung werden Branch, HEAD, Remote-Abgleich und Git-Status geprüft. Bestehende Dateien werden nicht überschrieben oder gelöscht, ohne den konkreten Änderungsumfang zu prüfen. Genesis-Artefakte und lokale Validator-Daten bleiben unangetastet.

---

## 14. Zusammenfassung

Der angenommene INPinity-AI-Gesamtumfang umfasst:

- 24 ursprüngliche AI-Ideen;
- 12 Blockchain-Grundideen;
- 7 Mega-Ideen;
- 1 zusätzliche Meta-Architect-Leitidee.

Das ergibt **44 Ideen und Architekturbausteine**. Sie bilden einen gemeinsamen Entwicklungsplan, aber keine pauschale Freigabe, alle Funktionen sofort oder ungeprüft in den Konsens aufzunehmen.

Die zentrale Vision lautet:

**INPinity AI soll Wissen nicht nur erzeugen, sondern seine Herkunft, Version, Belege, Unsicherheit, Korrekturen und Auswirkungen auf das Gesamtsystem nachvollziehbar machen.**

Die Pyramid bleibt die mathematische Grundlage. Die AI Engine erforscht und lernt off-chain. `x/ai` verwaltet die überprüfbaren Commitments. Der Meta-Architect verbindet alle Ebenen zu einem kontrollierten, kontinuierlichen Verbesserungsprozess.


## 15. Produktionsfortschritt 2026-12-18

Aktueller verifizierter Stand, Artefakte, offene Arbeiten und verbindliche Fortsetzung: [AI_PRODUCTION_HANDOVER.md](AI_PRODUCTION_HANDOVER.md). Baseline 9876745: 58 Tests bestätigt; 71ccc21: Cross-Language Word Relations V1, beide zusätzlichen Tests lokal bestätigt. Die ursprünglichen Ideen und Sicherheitsgrenzen bleiben erhalten. Die Übergabe unterscheidet implementierte Teilfunktionen von offenen Zielen.

[Word DNA V1](AI_WORD_DNA_V1.md) verbindet erste Implementierungen für S04, S05,
S02 und L01/S01. Offene Aufgaben sind die Prüfung der lokalen Übersetzungsfelder,
unabhängige Kontextdaten, Quellenreview und die spätere Integration in Genome V3.

S09/L12 – Die [englische Brückensuche](AI_WORD_RELATIONS_V1.md) prüft kurze
Bedeutungsangaben anhand englischer Einträge und speichert Vorschläge getrennt
von direkten Übersetzungen. Die sprachliche Prüfung der Bedeutungen bleibt offen.

S09 – [Gloss Bridge V2](AI_WORD_RELATIONS_V1.md) erweitert die Suche für
Klammerzusätze und Aufzählungen. Schreibvarianten ohne Akzent- oder Vokalzeichen
bleiben separate Prüfhinweise. Die drei lokalen V1-Referenzläufe sind hinterlegt.

S09 – Die [Prüfung von sieben Bedeutungsgruppen](AI_SENSE_ALIGNMENT_V1.md)
trennt gemeinsame Bedeutungsangaben innerhalb eines englischen Eintrags von
lokalen Glossen und Schreibvarianten. Eine unabhängige Prüfung bleibt offen.

M02/P – Die [numerische Auswertung der S09-Gruppen](AI_ALIGNMENT_NUMBERS_V1.md)
vergleicht Buchstabenwerte mit den ersten 30 Pyramidenzeilen und kontrolliert
336 Suchvarianten mit paarweisen Permutationen und Bonferroni-Korrektur.
Die Prüfung der Wortbedeutungen bleibt davon unabhängig.

M02/P08 – [Alignment Paths V2](AI_ALIGNMENT_PATHS_V2.md) erweitert den
Vergleich auf vertikale und diagonale Pfade mit 29.999 gemeinsamen
Zufallsanordnungen und Korrektur über alle vier Pfadrichtungen.

S09/D02/D05 – Die [Belegprüfung](AI_EVIDENCE_AUDIT_V1.md) untersucht
fehlende lokale Glossentreffer, explizite Verweise und historische Wortbelege.
Die zeitliche Einordnung und die Bedeutungsprüfung bleiben offen.

S09/D05 – Die [Variantenprüfung](AI_VARIANT_REVIEW_V1.md) trennt explizite
Schreibverweise, griechische Quantitätszeichen und zitierte Bedeutungen.
Sie prüft alt- und mittelhochdeutsche Suchkandidaten im historischen Index.

S02/S09 – Die [historische Kontextprüfung V2](AI_CONTEXT_REVIEW_V2.md)
trennt Wortarten, Bedeutungsangaben und Textumgebung. Die erzeugten
Prüfaufgaben bleiben bis zur Auswertung unbewertet.

S02/S06/S11 – [Historische Prüfaufgaben](AI_GAP_REVIEW_V1.md) gruppieren
überlappende Fundstellen, markieren mögliche Querverweise und halten
menschliche Bewertungen getrennt von den ursprünglichen Quellen fest.

D05/S11 – Der [historische Beleggraph](AI_HISTORICAL_REVISION_V1.md)
verknüpft OCR-Fundstellen mit Prüfaufgaben und Scan-Seiten. Lesefragen
und versionierte Bewertungen bleiben getrennt vom Originaltext.

E10/E11/S10 – [Knowledge Genome V3](AI_KNOWLEDGE_GENOME_V3.md) verbindet
26 ausgewählte Berichte mit einem geordneten Merkle-Baum und Einzelbeweisen
für die jeweiligen Berichtsprüfsummen. Der Abgleich mit den lokalen Dateien
steht aus. Der historische Graph enthält weiterhin eine offene Lesefrage.

E10/E11/S10 – Der Mac-Abgleich für Genome V3 bestätigte 26 Beweise.
Der [Go-Prüfer](AI_COMMITMENT_BRIDGE_V1.md) prüft das Python-Paket offline
gegen den festgelegten Root. Der Go-Testlauf steht aus. Die offene Lesefrage
auf Scan-Seite 298 und der Konsens bleiben unverändert.

E10/E11/S10 – Der Mac bestätigte die Go-Prüfung aller 26 Beweise für
Referenz und lokalen Export. Die [lokale Registry](AI_KNOWLEDGE_REGISTRY_V1.md)
verknüpft den V3-Stand mit der ersten versionierten Quittung. Die Prüfung
der Quittung auf dem Mac steht aus. Die Blockchain bleibt unverändert.

E10/E11/S10 – Der Mac bestätigte die lokale Quittung für Version 1.
Der [Knowledge Keeper](AI_KNOWLEDGE_KEEPER_V1.md) prüft intern die erste
V3-Quittung und reserviert Präfix 6. Go-Tests und gemeinsamer Dateiabgleich
stehen aus. Transaktion, Signaturprüfung, Export und Aktivierung bleiben offen.

E10/E11/S10 – Der Mac bestätigte Keeper und gemeinsamen Dateiabgleich.
Der [Protobuf-Dienst für Wissensquittungen](AI_KNOWLEDGE_TX_V1.md) liegt
als isolierter Entwurf mit SDK-Signaturtest vor. Der Test mit generierten
Go-Bindings steht aus. Die App registriert weiterhin keinen Schreibdienst.

E10/E11/S10 – Der Mac bestätigte den isolierten SDK-Signaturtest.
Der [Abfragedienst für Wissensquittungen](AI_KNOWLEDGE_QUERY_V1.md)
liest eine bestimmte Registrierungsnummer und prüft den gespeicherten
Eintrag. Der kombinierte Go-Test steht aus. Die Node bleibt unverändert.

E10/E11/S10 – Der Abfragedienst wandelt die Blattzahl beim Erstellen
der Protobuf-Antwort in uint64 um. Die neun Go-Tests mit generierten
Bindings stehen nach dem Kompilierfehler bei a95ba41 erneut aus.

E10/E11/S10 – Der Mac bestätigte alle neun Tests einschließlich Abfrage.
Der [AI-Genesis-Entwurf](AI_KNOWLEDGE_GENESIS_V1.md) erhält Modelle,
Versionen, Lernereignisse und die erste Wissensquittung. Der kombinierte
Testlauf mit 14 Haupttests steht aus. Die App verwendet das Format noch nicht.

E10/E11/S10 – Der Mac bestätigte den Genesis-Testlauf einschließlich
Wiederherstellung und anschließender Modellaktualisierung. Der
[App-Integrationstest](AI_APP_INTEGRATION_V1.md) bindet das AI-Modul
über eine temporäre Konfiguration ein. Der Go-Lauf steht aus. Die
reguläre Node-Konfiguration bleibt unverändert.

E10/E11/S10 – Der Mac bestätigte den isolierten App-Lebenszyklus und
die Kompatibilität der bestehenden Module. Der [Governance-Test](AI_GOVERNANCE_TEST_V1.md)
prüft Antrag, Einlage, Stimme, Auszählung und atomare Ausführung im
Arbeitsspeicher. Der Go-Lauf steht aus. Die Node bleibt unverändert.

S01/S02/S04–S12, E05/E06 und A01–A05 – Der [lokale Lernkern V1](AI_LEARNING_CORE_V1.md)
verbindet explizite Rückmeldungen, Kontextklassifikation, Wortfortsetzung,
Wort-DNA, Wiederholung und prüfbare Lernhistorie. Die Demo misst den Transfer
einer Korrektur auf einen neuen Satz. Unabhängige Prüfungen und Langzeitmessungen
stehen aus. Governance ist zurückgestellt. Konsens und Rarity bleiben unverändert.

S01/S02/S04/S06/S08/S11 – [Lerndialog V2](AI_DIALOG_V2.md) verbindet
Bedeutungswahl, Rückfrage und bestätigte Korrektur. Artikel allein tragen
in den erfassten Sprachen keine Bedeutungsübertragung. Der Probelauf
verwendet das vorhandene Wörterbuch und ein temporäres Gedächtnis.

A06/A08–A10, B09/B10, C03/C04 und S04–S11 – [Lernkern V3](AI_LINKS_V3.md)
speichert bestätigte Schreibweisen mit nachgerechneten Buchstabenwerten
und Aussagen mit Fundstellen. Das lokale Netz führt eine eigene Historie
mit Rücknahmen und Merkle-Belegen. Zahlentreffer beeinflussen keine
Bedeutungswahl, Rarity oder Konsensregel.

A04/A05/A22 und S04/S06/S08/S11 – [Lernplanung V4](AI_STUDY_V4.md)
vergleicht lokale Verbindungen mit expliziten Lektionen, gruppiert offene
Wortbedeutungen und erzeugt Quellenfragen. Gezielte Wiederholung und
Bestätigung bleiben beim Nutzer. Externe Quellenprüfung steht aus.

A09/A11–A15 und P-Pfadsuche – [Lernkern V5](AI_RESEARCH_V5.md) leitet
Suchfolgen aus aktiven numerischen Verbindungen ab und hält Treffer,
Nullbefunde und gepaarte Kontrollen getrennt vom Lerngedächtnis fest.
Die ersten 30 Reihen dienen der Exploration. Rarity bleibt unverändert.

C03/C04 und S04–S06/S11 – [Lokale Schlussregeln V6](AI_REASONING_V6.md)
prüfen Bezüge und Klassenzugehörigkeit anhand gespeicherter Prämissen.
Explizite Gegenangaben blockieren Schlüsse. Die interaktive Bezugsprüfung
bleibt getrennt von Zahlenexperimenten und externen Quellenprüfungen.

A04/A14/A15/A22 und E03/E12 – [Strategievergleich V7](AI_IMPROVEMENT_V7.md)
trennt Entwicklung, Abschlusstest und Prüfung früherer Aufgaben. Neue Fehler
oder verlorene richtige Antworten sperren die Empfehlung. Der Lernkern
aktiviert keine Strategie selbstständig. Governance bleibt zurückgestellt.

## 16. Erweiterung 2026-12-18 — AI Citizenship, Evolution und Federation

Angenommene Entwicklungsrichtung: [AI Citizen Masterplan](AI_CITIZEN_MASTERPLAN.md) und [72 AIC-Ideen](AI_CITIZEN_IDEAS_001-072.md), ergänzend zu allen bisherigen A/B/C/M/K/L/P/D/E/S-Ideen. Keine Umnummerierung. Die [Verfassung](AI_CONSTITUTION.md), [Proof of Wisdom](AI_PROOF_OF_WISDOM.md), [Federation](AI_FEDERATION_PROTOCOL.md), [Economy](AI_CITIZEN_ECONOMY.md) und [63/37](HUMAN_SOVEREIGNTY_63_37.md) definieren die Zielarchitektur. Externe AI gleichberechtigt; alle AI gemeinsam maximal 37 % definierter Projektkontrolle, menschlich mindestens 63 %, separate streng niedrigere BFT-Grenze; nur Menschen erweitern Rechte. Keine eigenmächtige Rechte-, Ressourcen-, Identitäts- oder Schlüsselvermehrung. Governance weiterhin pausiert; Lernkern und unabhängige Validierung zuerst. [Produktionsfolge](AI_CITIZEN_PRODUCTION_ROADMAP.md) gilt ab jetzt, DEC-024–031 offen in technischen Details. Bestehende x/ai-Integrationskandidaten bleiben isoliert. Die erwähnten 34 Lebendigkeits-/Infrastrukturideen sind vor Einzelübernahme im Original wiederzufinden, keine Rekonstruktion aus Vermutungen.

### AIC-039 — Memory Pyramid V1 candidate (2026-12-18)

[Spec](AI_MEMORY_PYRAMID_V1.md): read-only view over existing Core/Links with five layers; no new DB, no automated truth promotion, no rights. A22/C01/C03/C04 reuse; independent insight validation and genome integration remain open. Local and CI acceptance pending.

### AIC-042 — Knowledge Immune V1 (2026-12-18)

[Spec](AI_KNOWLEDGE_IMMUNE_V1.md): bounded local input, schema and commitment checks, exact conflicts, replay/revision detection, unverified provenance. Read-only recommendation, not automatic promotion or write gate. AIC-039 local/CI confirmed at a0cce41; AIC-042 acceptance pending.

### AIC-041 — Counter-Mind V1 candidate (2026-12-18)

[Spec](AI_COUNTER_MIND_V1.md): scoped counterevidence, source-dependency warnings and missing direct support, read-only V6 review. AIC-042 and V7 Mac confirmation complete at 2b76da4; AIC-041 pending.

### AIC-038 — Curiosity Engine V1 candidate (2026-12-18)

[Spec](AI_CURIOSITY_V1.md): bounded local review suggestions using Study and Counter-Mind, human review required, no autonomous execution. AIC-041 Mac/Python CI confirmed at fa7d0d2, AIC-038 pending.

### AIC-037 — Dream Engine V1 candidate (2026-12-18)

[Spec](AI_DREAM_V1.md): local retrospective of same-source revisions, withdrawal and reinstatement, binding Memory and Curiosity. No autonomous reflection scheduler, training or promotion. AIC-038 Mac/CI confirmed at 730c06b; AIC-037 pending.

### AIC-043 — Evolution DNA V1 candidate (2026-12-18)

[Spec](AI_EVOLUTION_DNA_V1.md): local checkpoint lineage and Genome V3 reference; externally pinned parent, exact ledger prefixes, no new genome or self-upgrade. AIC-037 Mac/Python CI confirmed at 3faeee8; AIC-043 pending.

### AIC-053 — Constitutional Watchdog V1 candidate (2026-12-18)

[Spec](AI_CONSTITUTIONAL_WATCHDOG_V1.md): read-only declared scenario review, integer control bounds, human-only rights, reference commitments. No live chain or constitutional enforcement. AIC-043 Mac/CI confirmed at be408cc; AIC-053 pending.

### Initial AIC V1 consolidation (2026-12-18)

AIC-053 Mac/CI accepted at 65827d3; seven partial V1 packages accepted. [Integration V1](AI_AIC_INTEGRATION_V1.md) combines the reports without admission or execution. 344 tests expected; remaining P0 and P1 gates open.

### Integration accepted / P0 CI extension (2026-12-18)

344/344 local tests and both workflows at 19b106a confirmed. [P0 CI gates](AI_P0_CI_GATES.md): isolated checks for preflight, tagged AI app and Pyramid query protobuf outputs, acceptance pending; no production wiring.

### AIC-040 — Truth Triangulation V1 candidate

[Spec](AI_TRUTH_TRIANGULATION_V1.md): Pi/Phi/Axis local advisory review, counterevidence blocks, declared sources not authenticated. Pinned Query generator and expanded CI accepted at 517d9af. AIC-040 pending.

### AIC-040 / V6 regression correction (2026-12-18)

Truth V1 acceptance failed at 0fe3285 (four failures). Correct exact first-premise identity selection in V6 rather than changing the expected source distinctions. [Details](AI_TRUTH_TRIANGULATION_V1.md). 365 tests expected; Mac/CI acceptance pending.

### Independent evaluation preparation — 2026-12-18

Truth V1 accepted at 73ea499. [Holdout V1](AI_HOLDOUT_PROTOCOL_V1.md) prepares precommitted external exams and separate grading of the existing context learner. 382 tests expected; independent authorship, actual external exams and competence remain unverified.

### Independent evaluation preparation (2026-12-18)

Holdout V1 accepted at bfe2928. [Examiner preflight V1](AI_EXAMINER_PREFLIGHT_V1.md): private per-item rubric and nonce-compatible answer key. 394 expected tests, pending acceptance. Real examiner and dataset required; no competency claim.

### AIC-047 — Skill Tree V1 candidate

Examiner accepted at 33f09a5. [Skill Tree](AI_SKILL_TREE_V1.md) separates planned competencies from declared scoped exam evidence and citizen rights. 410 tests expected, acceptance pending. No independent competence attestation or production activation.

### AIC-044 — Specialization V1 candidate

AIC-047 CI and local reports confirmed at 9e87790 (410 CI tests). [Specialization](AI_SPECIALIZATION_V1.md) derives proposed learning goals and exam designs from Skill Tree, scoped evidence only. 426 expected tests; no qualification or execution. Independent exam and non-language assessment adapters open.

### P1 actual learning preparation — 2026-12-18

Specialization local/Python CI accepted at d032c7c, 426 tests; isolated Go job failed at checkout twice, not executed. [Dictionary practice V1](AI_DICTIONARY_PRACTICE_V1.md) connects explicit context batches, existing Word DNA and human-confirmed dialog. 444 tests expected; actual personal lookup, independent exam and recovery open. No authority change.

### Dictionary Practice V1 acceptance (2026-12-18)

444/444 local tests and both GitHub workflows passed at b0a8bb0. All twelve real dictionary-backed practice contexts are ready for human review, personal lesson version remains one. Next: explicitly confirmed lessons and independent evaluation. See [practice specification](AI_DICTIONARY_PRACTICE_V1.md).

### 2026-12-18 — Contrastive German practice diagnostics

[Contrast V1](AI_CONTRAST_DE_V1.md) compares active context predictions with
authored German cue groups bound to the reviewed practice pairs. Known
development cases are excluded from competence claims. Independent tests
and external review remain open before any promotion.

### 2026-12-18 — Repeated German context evidence

[Learned contrast V2](AI_LEARNED_CONTRAST_V2.md) derives candidate cues
from corrected lessons, exposes insufficient evidence and abstains on
competing labels. Practice packet two is training material. Keep the active
policy unchanged pending independent evaluation.

### 2026-12-18 — Dictionary evidence for German contrast

[Semantic contrast V3](AI_SEMANTIC_CONTRAST_V3.md) traces one dictionary
relation to a repeated learned cue. Compare coverage, errors and abstentions
on separate cases before considering activation. The active policy is unchanged.

### 2026-12-18 — Cross-language contrast review

[Pivot contrast V4](AI_PIVOT_CONTRAST_V4.md) checks English noun relations
between German glosses and repeated cues. Review the local evidence and
test distractors on separate cases before considering a policy change.

### 2026-12-18 — Expanded English gloss candidates

[Expanded contrast V5](AI_EXPANDED_CONTRAST_V5.md) records changes in
suggestion coverage on known examples. Shared English terms require
sense review. Keep independent evaluation separate from these probes.

### 2026-12-18 — Position-sensitive German practice

[Role contrast V6](AI_ROLE_CONTRAST_V6.md) checks two distinct partner
nouns and tests reversed word order. Separate structural support from
semantic correctness. Further work includes case ambiguity and unseen tests.

### 2026-12-18 — German case diagnostics

[Syntax contrast V7](AI_SYNTAX_CONTRAST_V7.md) compares V6 positions with
possible nominative and accusative readings, including fronted objects.
Review dictionary gaps before considering broader syntax or activation.

### 2026-12-18 — Syntax questions in Curiosity

[V8](AI_SYNTAX_QUESTIONS_V8.md) combines syntax questions with existing
review tasks in one budget. Validate question relevance locally. A future
answer workflow must distinguish dictionary evidence from role judgments.

### 2026-12-18 — Local syntax review history

[V9](AI_SYNTAX_REVIEW_V9.md) separates sourced local answers from the
dictionary and active lessons. Review disagreement, evidence changes
and conditional replay before any future promotion or queue integration.

### 2026-12-19 — Conditional review transfer

[V10](AI_REVIEWED_SYNTAX_V10.md) regenerates local syntax questions with
explicitly selected V9 evidence. Validate cross-sentence transfer and
remaining questions before considering broader use or activation.

### 2026-12-19 — Review discovery

[V11](AI_REVIEW_SEARCH_V11.md) searches known local sentences by query
digest and rechecks evidence before conditional reuse. Track unavailable
texts and test role meaning separately from grammar.

### 2026-12-19 — Comparing senses across word orders

[V12](AI_ROLE_MEANING_V12.md) distinguishes unique and compatible lesson
roles. Evaluate abstentions and wrong suggestions on independent cases
before considering any change to default predictions.

### 2026-12-19 — Evidence sensitivity

[V13](AI_ROLE_CHECK_V13.md) compares V12 proposals with partner omissions
and additional cues. Measure the cost of abstention on independently
labelled sentences before considering any activation.

### 2026-12-19 — Asking about missing evidence

[V14](AI_ROLE_QUESTIONS_V14.md) distinguishes retrieved possibilities
from user observations. Assess question relevance and misleading
associations on unseen examples before integrating answer collection.

### 2026-12-19 — Processing context answers

[V15](AI_ROLE_REVIEW_V15.md) separates exact-query observations from
active lessons. Evaluate reviewer disagreement and stale evidence before
comparing answers across queries or considering promotion.

### 2026-12-19 — Cross-query review

[V16](AI_ROLE_COMPARE_V16.md) distinguishes repeated partners and reused
lesson contexts from distinct partner support. Evaluate accuracy and
abstention on independent cases before any promotion.

### 2026-12-19 — Measuring abstention

[V17](AI_ROLE_HOLDOUT_V17.md) measures errors avoided and correct answers
withheld by the partner check. Keep public demos separate from external
examiner packets and review case selection before interpreting scores.

### 2026-12-19 — Examiner-authored cases

[V18](AI_ROLE_EXAM_V18.md) supports local authoring with dictionary sense
selection and explicit abstention. Collect independent cases with separate
key custody before drawing conclusions about accuracy.

### 2026-12-19 — Role exam diagnosis

[V19](AI_ROLE_ANALYSIS_V19.md) separates filter losses from earlier
abstentions. Evaluate fresh counterexamples and paired negations before
changing partner thresholds or transferring observations into lessons.

### 2026-12-19 — Targeted practice planning

[V20](AI_ROLE_PLAN_V20.md) prioritizes follow-up questions under a review
budget. Gather fresh examples and measure effects on separate cases
before altering any decision policy.

### 2026-12-19 — Practice candidate generation

[V21](AI_ROLE_EXERCISES_V21.md) proposes new partners, polarity pairs
and role swaps for Maus. Review plausibility and preserve the baseline
before teaching. Use separate evaluation material to assess changes.

### 2026-12-19 — Exercise plausibility review

[V22](AI_ROLE_PLAUSIBILITY_V22.md) separates role predictions from manual
event review. Measure reviewer agreement and retain unusual constructions
as probes until their context is established.

### 2026-12-19 — Review of directional claims

[V23](AI_ROLE_RELATIONS_V23.md) separates dictionary senses from local
claims about events. Inspect coverage and provenance before considering
any inference or training from those claims.

### 2026-12-19 — Evidence gaps

[V24](AI_ROLE_GAPS_V24.md) identifies missing lexical relations per visible
sense and missing exact local claims per exercise. Keep negation, direction
and source review separate when gathering evidence.

### 2026-12-19 — Cross-language evidence search

[V25](AI_ROLE_PIVOTS_V25.md) uses local English noun entries to investigate
German sense gaps. Evaluate coverage and ambiguity before expanding to
further languages or proposing equivalence.

### 2026-12-19 — Compare visible sense evidence

[V26](AI_ROLE_ALIGNMENT_V26.md) checks explicit German gloss qualifiers
against English sense hypernyms. Preserve unresolved alternatives and
review coverage before extending the rule.

### 2026-12-19 — Definition candidates

[V27](AI_ROLE_DEFINITIONS_V27.md) examines English definitions beyond
explicit lexical links. Review candidate phrases against individual
German senses before considering any language expansion.

### 2026-12-19 — Bounded lexical paths

[V28](AI_ROLE_PATHS_V28.md) follows two English noun steps in a local
snapshot. Review intermediate senses before drawing conclusions from paths.

### 2026-12-19 — Compare visible English routes

[V29](AI_ROLE_CONVERGENCE_V29.md) separates shared endpoints from reused
intermediate words and retains sense alternatives for review. Check
intermediate meanings before proposing any transitive relationship.

### 2026-12-19 — Intermediate sense review

[V30](AI_ROLE_CONTINUITY_V30.md) compares visible definition words for
alternative readings and separates shared from exclusive cues. Evaluate
on fresh cases before considering downstream use.

### 2026-12-19 — Targeted dictionary review

[V31](AI_ROLE_DEEPEN_V31.md) spends a separate review allowance on
unresolved V30 groups and reports where negation markers occur.
Evaluate changes before considering integration into the shared queue.

## V32 — evidence changes within a review budget
Compare V30 and V31 per selected group. Separate additional data, exclusive
cue changes, emerging ambiguity and human review candidates. Preserve
negation safeguards and local-only review. Independent examples are still
needed to measure transfer. See AI_ROLE_GAIN_V32.md.

## V33 — prioritize sense reviews alongside local tasks
Feed selected V32 cue changes to the Curiosity planner under one queue
budget. Preserve inference and integrity priorities, human decisions and
the default integration snapshot. Independent evaluation remains open.
See AI_ROLE_PRIORITY_V33.md.

## V34 — adjacent cues in English definitions
Check selected groups for locally listed two- and three-word nouns.
Preserve competing readings and negation flags for human review.
Translation and independent evaluation remain open. See AI_ROLE_PHRASES_V34.md.

## V35 — compare phrase cues with component readings
Inspect visible lexical differences in selected English glosses.
Keep origin terms separate and preserve evidence boundaries.
Independent German transfer evaluation remains open. See AI_ROLE_COMPOSITION_V35.md.

## V36 — paired German transfer evaluation
Compare V12 against an isolated negative-object fallback on new local
examiner-authored cases. Keep V13 as reference. Independence and
generalization remain unverified. See AI_ROLE_TRANSFER_V36.md.

## Reproducible V36 demonstration
Six affirmative and negative pairs plus three ambiguity controls exercise
the private V36 protocol automatically. Keep synthetic outcomes separate
from independent examiner results. See AI_ROLE_TRANSFER_V36.md.

## 2026-12-20 — Internal polygon geometry
[Visual Layers V5/V6](AI_VISUAL_LAYERS_V1.md) adds component measurements,
convex hull triangulation and exact sampled-cell coverage via rectangular
triangle pairs (A17/A19/C05). Real facet inference and independent
photographic generalization remain open. No new learning authority.

## 2026-12-20 — Reconstruction from reviewed memory
[Visual Layers V7](AI_VISUAL_LAYERS_V1.md) adds compact colour geometry,
legacy silhouette recall, explicit shape transformations and vector/raster
exports (A17/A19/C05). Unseen views and actual facet inference remain open.

## 2026-12-20 — Perspective DNA V9
[Visual Layers V9](AI_VISUAL_LAYERS_V1.md) adds explicit object/view
associations and a bounded orthographic visual hull with OBJ export.
Calibration, actual depth, color transfer and novel-view evaluation
remain open. Baseline 4f42722 Mac browser/JS and live height 8793 passed.

## 2026-12-20 — Image generator interface
[Visual Layers V10](AI_VISUAL_LAYERS_V1.md) exposes the existing reviewed
memory construction workflow directly from the Studio menu, with an
inventory, source selection and geometric variants (A17/A19/C05).
Open-ended text-to-image generation and novel details remain open.

## 2026-12-20 — Image generation and recognition V11
[Visual Layers V11](AI_VISUAL_LAYERS_V1.md) adds horizontal mirroring
and a read-only comparison of rendered pixels against same-language
visual memory. The isolated Chromium test covers retrieval after reload,
parameter reset, mirrored silhouette recognition, PNG and unchanged memory.
The 36 synthetic shape cases evaluate geometric transfer separately.
Next evaluate independent photographs, including unknown objects and
competing labels. Track abstentions and wrong suggestions separately.
Free-form text-to-image synthesis remains open.

## Lokales Bildgedächtnis und Wortabruf

[Bedienung, Rückmeldungen und Grenzen](AI_VISUAL_MEMORY_V2.md) des optionalen Python-Speichers. Die Bildwerkstatt berücksichtigt bestätigte Beispiele, Formvorlagen und persönliche Korrekturen. Der Lerndialog zeigt zugehörige Notizen als persönliche Beispiele.

## InpImage und gemeinsame Quellen

[Import, Wortarchiv, Belegabruf und InpImage](AI_INPIMAGE_READING.md) verbinden lokale Quellen über vorhandene Indizes. Die gezielte Wortsuche kann über den Seitencursor spätere Fundstellen erreichen. Lektüren liefern Hinweise für die Illustration. Eine allgemeine Text-zu-Bild-Generierung bleibt offen.

## Lokales Wortregister

[Wortregister und Beispiel Zug](AI_WORD_REGISTER.md) verbinden L04/L05 und P05 mit dem Lerndialog. Gespeicherte Quellenstände sind über Wortformen, Beziehungen, Übersetzungen und Zahlencodes auffindbar. Die historische Abstammung und automatische semantische Freigabe bleiben offen.

Das [Wortumfeld](AI_WORD_REGISTER.md#wortumfeld-und-vergleich) verknüpft direkte und indirekte Wörterbuchverweise mit lokalen Buchstellen. Der Explorer schlägt bei Lücken eigene Beispielsätze als nächsten Arbeitsschritt vor und vergleicht die Belegauswahl mit einem bestätigten Stand. Die Freigabe einer Bedeutung bleibt eine eigene Entscheidung.

[AIC-038](AI_CITIZEN_IDEAS_001-072.md) und die [Lernideen 8 und 13](AI_LEARNING_EPOCHS.md) sind im Wort-Coach teilweise umgesetzt. [Lokale Lektürebeispiele](AI_WORD_REGISTER.md#beispiele-aus-lektüren) verbinden den Buchindex mit Wörterbuchhinweisen, Rückfragen, persönlicher Bestätigung und dem Wortregister. Als Nächstes sollen unabhängige Beispielsätze zeigen, ob die Zuordnung auch in neuem Kontext trägt.

## Zusammenarbeit, Dialog und Projektprüfung

[Je drei Ideen für fünf Schritte](AI_WORKERS_AND_PROJECTS.md) verbinden Wissenstransfer, Lücken, gemeinsames Gedächtnis, InpImage und Lernepochen. Der Wort-Coach prüft Buchbeispiele gegen beide Gedächtnisse und testet Vermutungen mit ausgelassenen Hinweisen. Die lokale Vorlesefunktion bleibt optional. Als Nächstes sollen unbekannte Formulierungen unter unabhängiger Auswertung folgen. Eigene Chain-Projekte bleiben bis zum Nachweis der Fachkompetenz und einer getrennten Freigabe offen.


## Wiederherstellbare KI-Wissensstände (Part 2)

Projektinhaber-Ziel: ein [100-Block Knowledge Continuity Passport](AI_LEARNING_EPOCHS.md#100-block-wissensstand-und-recovery-part-2)
für versionierte, austauschbare Wissensquellen, geprüfte aktive
Wissensstände und wiederherstellbare Artefakte. Die 12-Block-Berichte
bleiben separat; kein Hash ersetzt Backup, Quellenauthentizität,
inhaltliche Bewertung oder Freigabe. Keine Änderung der bestehenden
IDs oder produktiven Rechte.


## Flower of Life und Celestial Knowledge (Part 2)

[PFCS / CAF V1](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md) verbindet mathematische Slots, 360-Sektoren, Flower-Gitter, Sternkataloge und versionierte astronomische Evidenz mit dem Knowledge Passport. Modellannahmen, Beobachtung und Schlussfolgerung bleiben getrennt. Keine Konsens- oder Rechteänderung.


### Geometry Atlas Passport

[PFCS section 9](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md#9-flower-lattice-und-exakter-geometry-atlas) adds exact algebraic geometry templates and an offline atlas pin candidate for future AI evaluation and recovery. No training or checkpoint activation implied.


### Celestial Map Passport

[PFCS section 10](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md#10-celestial-registry-v1-und-sommerdreieck) adds a source-transcribed four-star catalog, immutable object identities, revision checks and a deterministic map pin candidate for future AI evidence. No semantic training, source authentication or on-chain checkpoint activation implied.


### Celestial Source & Recovery

[PFCS section 11](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md#11-celestial-source--recovery-engine) adds an offline source manifest and recoverable geometry/map receipt with explicit evidence limits. Modular normalized imports are separate from source acquisition, verification and human authorization. No on-chain or learning activation.


### Temporal Map Passport

[PFCS section 12](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md#12-wandering-stars--temporal-geometry-v1) separates astronomical time, static catalog epoch and growing pyramid resolution. Offline exact-time synthetic fixtures exercise a temporal map pin; no real ephemeris, learned prediction or checkpoint activation.


### Source Replay Capsule

[PFCS section 13](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md#13-horizons-source-archive-v1) adds a bounded provider-response archive and offline normalization candidate. Actual provider-format validation and source review remain open; the CI vectors are synthetic, not new astronomical knowledge.


### Constellation Evidence Atlas

[PFCS section 14](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md#14-constellation-engine--88-regionen-und-roman-atlas) adds an actual reference dataset and versioned rounded B1875 classification profile, separate from asterisms. Transform validation and real observations remain prerequisites for learning claims.


### AI Celestial Laboratory V1

PFCS section 18 adds an explicit-pin geometric research CLI in the existing knowledge package. Spherical distances and integer slot features are separated; fixed π/φ comparisons and alternative triples are exploratory only. No learning activation or consensus.


### Knowledge Continuity Engine V1

See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#knowledge-continuity-engine-v1--replayable-research-archive): bounded local 100-block study passports and actual source/report replay for Celestial and Flower studies. Genome V3 active-state adapter, full runtime recovery, authenticated heights, review/signing policy and on-chain integration remain open. No automatic training or publication.


### Genome V3 recovery adapter

See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#genome-v3-recovery-adapter--selected-snapshot-only). Restore the selected 26 V3 artifact contents using existing manifest, proof and registry verification, and bind to a separate study passport. No activation or claim of complete AI recovery. Real Mac artifacts not accessed; local-only archive.


### Infinite Knowledge Archive V1

See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#infinite-knowledge-archive-v1--paged-content-addressed-study-history). Immutable content-addressed pages retain original research passports and deduplicate unchanged content. Full-prefix linear verification and historical lookup are local only. Authenticated indexing, private Genome paging and on-chain integration remain open. No automatic training or publication.


### Knowledge Verification Bridge

Independent Go envelope verification of the Python study-page archive in the existing commitment package. Semantic research replay stays outside consensus; cross-language CI vectors are generated from actual Python code. Authenticated indexing, signer policy and active-state recovery remain open.


### Knowledge Merkle Index V1

Derived SQLite index from verified study pages, existing ordered-v1 tree and independent portable Go/Python membership witnesses. Explicit external manifest trust and no nonmembership/chain inclusion claim. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#knowledge-merkle-index-v1--verified-archive-membership).


### Signed Knowledge Anchor V1

Reuse portable study membership and existing CometBFT H/H+1 verification for a separately pinned historical association. No evidence of publication at H, independent chain trust or state inclusion. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#signed-knowledge-anchor-v1--historical-association-not-publication). Native keeper authority and state proof remain open.


### Native Knowledge Keeper candidate V1

Private bounded state transition and immutable history in the existing AI keeper, with separate inclusion/window heights and existing Merkle membership verification. No authenticated message service, scheduler or production wiring. Legacy genesis export refuses nonempty checkpoint state until a versioned codec exists. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#native-knowledge-keeper-v1--isolated-storage-transition).


### Versioned Knowledge Checkpoint Recovery V1

Tagged keeper candidate exports a combined, separately pinned legacy-protobuf/checkpoint archive and validates its complete lineage before exact cached roundtrip restore. The existing AppModule genesis hook stays fail-closed. No migration or signed export authority yet. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#versioned-knowledge-checkpoint-recovery-v1).


### Authenticated knowledge message candidate

Tagged SDK message/query service extensions, explicit signer field, bounded witness and provisional gas charge. DIRECT sign-byte and isolated router tests prepared; no full ante/FinalizeBlock delivery yet. Fix tagged checkpoint recovery test selection. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#authenticated-knowledge-message-candidate-v1).


### Signed Knowledge Transaction Drill V1

Separate temporary app overlay with disposable explicit account authority, real Python witness, signed ABCI transactions, rejected/accepted admission and cold DB replay tests. No production config changes or live CometBFT broadcast. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#signed-knowledge-transaction-drill-v1).


### Knowledge State Proof V1

Fixed AI-store membership verification, portable witness cross-check and actual inclusion-height successor binding. Prepared committed ABCI store-query and cold-recovery tests; positive real-network signed knowledge proof still open. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#knowledge-state-proof-v1--exact-committed-record).


### Knowledge Scheduler V1

Explicit local 100-block work planning, latest-only study capture, pending-archive priority and unsigned witness outbox with replay checks. No autonomous signing, polling or authenticated head reconciliation yet. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#knowledge-scheduler-v1--explicit-offline-work-planning).


### Proof-backed Knowledge Observation V1

Nonempty keeper head and record membership at one AppHash, bounded signed adjacent-header observation and local passport/content reconciliation gate. Explicit retained anchor, no latest-tip or absence proof, no automatic execution. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#proof-backed-knowledge-observation-v1--nonempty-keeper-head).


### Knowledge History Center V1

Local browser inspection of bounded complete public study archives and optional portable membership witnesses against explicit pins, with historical search, content statistics and review export. Semantic replay, signed state authentication and active AI remain separate. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#knowledge-history-center-v1--local-evidence-inspection).


### Authenticated Empty Keeper V1

Whole checkpoint namespace nonmembership using IAVL adjacent boundaries and the AI multistore AppHash. Explicit empty observation mode and advisory first-cycle planning; no fallback from missing evidence or unprovable empty store. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#authenticated-empty-keeper-v1--namespace-nonmembership).


### Real Network Knowledge Cycle V1

Disposable four-validator tagged AI network drill joins empty-namespace observation, scheduler, public study archive/index, actual signed SDK broadcast, successor-root transaction/state verification and reconciliation. Test-only account authority, no production deployment. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#real-network-knowledge-cycle-v1--disposable-four-validator-drill).


### Continuous Knowledge Evolution V1

First signed four-validator knowledge cycle fully CI-verified (100 included at 105). Extend the same disposable network to windows 100/200/400/500, reuse two content blobs, intentionally skip 300, reject stale predecessor, retain rolling verified headers and reverify historical records after validator restart. New multi-epoch CI required; no active learning or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#continuous-knowledge-evolution-v1--multi-epoch-network-continuity).


### Persistent Observation Journal V1

Bounded content-addressed observation evidence pairs, explicit retained policy/tail pins and full Go re-verification on recovery. Historical trust is not current freshness. Disposable network replay test and mocked filesystem tests prepared. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#persistent-observation-journal-v1--replayable-retained-horizon).


### Knowledge Evidence Vault V1

Multi-epoch network CI passed (100/200/400/500 included at 105/209/406/505). Add portable bounded public archive/journal/transaction package, exact SDK message matching to proven state, full replay and fresh-directory restore. New CI required; no active learning or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#knowledge-evidence-vault-v1--portable-verified-public-history).


### Active Lesson Core Snapshot V1

Private replayable actual lesson-core snapshot, independent head and snapshot pins, derived context/review commitments, isolated SQLite restore and continued-learning tests. Separate salted local association to the verified public Vault. No historical existence claim, full AI backup, publication or live activation. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#active-lesson-core-snapshot-v1--private-recoverable-learning).


### Active Knowledge Memory Snapshot V1

Private ordered evidence ledger recovery with original checkpoint, recall evaluation/curriculum dependency closure and reconstructed adaptive plans. Other evidence is retained but its external dependencies are unresolved. New CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#active-knowledge-memory-snapshot-v1--evidence-and-recall-continuity).


### Image Studio continuity repair

Existing advanced InpImage/Vision assets retained; direct navigation, explicit managed Python visual-memory opt-in, read-only served-asset check and focused browser regression added. Browser-origin storage remains separate; no automatic recovery of private examples or live migration. See [Explorer Live V1](EXPLORER_LIVE_V1.md#local-inpimage-access-and-image-memory-continuity).


### Active Visual Memory Snapshot V1

Private server review/descriptor state and independently selected browser export, existing Vision validator, detached snapshot pin and fresh-directory restore with retained sequence watermark. No historical review replay, original images, atomic cross-store capture or automatic activation. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#active-visual-memory-snapshot-v1--private-dual-store-recovery).


### Active Dictionary Source Recovery V1

Streaming original JSONL/gzip source package with existing Registry replay, ordered source/entry/rejection fingerprints, explicit source-ID mapping and detached manifest pin. Original search state restored in a fresh directory; upstream corpus, licensing and model dependencies remain separate. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#active-dictionary-source-recovery-v1--original-source-replay).


### Active Model Artifact Recovery V1

Existing Bigram and order-2/3/4 evolved NGram reports replay against an independently pinned dictionary source package. Original report/model pins and baseline lineage retained; no independent benchmark or model promotion. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#active-model-artifact-recovery-v1--character-model-dependency-replay).


### Unified Private Genome Manifest V1

Compose five required private recovery components and optional historical Genome V3 under a distinct ordered Merkle root, original detached component pins and explicit model-to-dictionary dependency. Full verifier replay and isolated component restore; no simultaneous capture, encryption or on-chain admission. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#unified-private-genome-manifest-v1--selected-recovery-composition).


### Coordinated Private Genome Capture V1

Four explicit SQLite writer reservations establish a stable local interval for private database copies, then the existing five-component recovery pipeline runs outside the barrier. Detached capture receipt and manifest pins; separate browser/artifact dependencies, no application transaction or independently verified capture-time claim. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#coordinated-private-genome-capture-v1--sqlite-writer-barrier).


### Encrypted Private Knowledge Vault V1

Native age v1 recipient transport for verified coordinated packages, bounded streaming inventory, detached ciphertext/capture/manifest pins and full semantic replay after authentication. Independent recovery recipients; no threshold sharing, escrow, secure deletion or live activation. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#encrypted-private-knowledge-vault-v1--native-age-transport).


### Native Private Genome Commitment candidate V1

Local verified encrypted recovery opening with private random nonce, cross-language digest, public allowlist, distinct opaque keeper namespace and 100-block admission window. Old export codecs fail closed; actual authenticated SDK admission, versioned genesis and network proofs still required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#native-private-genome-commitment-candidate-v1--opaque-admission-core).


### Phase 49A — Complete Private Genome Genesis candidate

Versioned complete keeper archive preserves existing public checkpoint archive bytes and pin, original model/receipt history and separate opaque private record lineage. Full validation and cached exact re-export before import commit; old public-only codecs remain fail-closed. No SDK registration or live migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-49a--complete-private-genome-genesis-archive-candidate).


### Phase 49B — Isolated Private Genome SDK admission

Extend existing tagged KnowledgeMsg/KnowledgeQuery services with opaque signed admission, exact record/head queries and provisional deterministic gas. Include previously omitted tagged PrivateGenome tests and paired signed ABCI replay after cold recovery. New CI required; no independent state proof, live registration or migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-49b--isolated-private-genome-sdk-admission).


### Phase 49C — Private Genome state proofs

Prefix-8 record membership, same-root head selection and full namespace nonmembership via existing IAVL/multistore verification. Offline signed successor and adjacent header proof modes; actual historical proof and cold recovery tests prepared. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-49c--private-genome-cryptographic-state-proof-candidate). No independently authenticated anchor or private opening proof.


### Phase 49D — Parallel private/public network drill

Extend existing disposable four-validator knowledge runner with real signed opaque private admissions at 100/200/400, independent private predecessor/gap history, signed successor and rolling head/empty proof verification, negative transactions and historical proof replay after validator restart. Synthetic openings only; no private archive replay or independent network trust implied. New CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-49d--four-validator-private-genome-continuity-drill).


### Phase 49E — Proof-backed private knowledge outbox

Two actual Go signed-head verifications per explicit action, conservative eligible-window planning, detached plan/work pins and exclusive per-window private opening. Reconcile from the original observation hash without changing the nonce; expired, conflicting or historically unresolved work stops. No signing or broadcast. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-49e--proof-backed-private-knowledge-outbox-candidate).


### Phase 49F — Encrypted-to-network recovery integration

The existing disposable signed network drill now prepares its first private window from a genuine encrypted synthetic five-component recovery package through the private outbox. Require exact admission reconciliation, remove generated originals, then verify the private opening and restore the encrypted replica with the separate recovery identity after validator restart. Later windows still exercise synthetic lineage. New CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-49f--encrypted-to-network-recovery-integration).


### Phase 50A — Same-root Knowledge Evolution Dashboard

Local signed public/private head replay at identical successor/AppHash, bounded linked observations, allowlisted public report and detached digest. Existing mobile Knowledge History Center displays observed distinct heads and declared gaps; browser only verifies report integrity. No active-learning or private-backup proof. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-50a--knowledge-evolution-dashboard-paired-observations).


### Phase 50B — Shared Header Collector

Two explicit loopback RPC sources supply shared signed headers and exact public/private state proofs; discover heads, require matching public index witness or whole-prefix absence, replay both namespaces at one root and publish exclusive evidence/report/receipt files. No inferred trust or unattended polling. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-50b--automatic-local-knowledge-evidence-acquisition).


### Phase 50C — Sparse Epoch Lens

Existing Knowledge Evolution explorer gains bounded exact 12-window pages, direct jumps, four evidence-relative statuses, selected record/predecessor details and cumulative distinct observed-head bars. No changed report schema, interpolated history or inferred learning progress. Node and mobile browser regression tests added; new CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-50c--exact-knowledge-evolution-timeline).


### Phase 50D — Recovery-First Health Lens

Explicit coordinated or encrypted backup replay produces a minimal private-local aggregate health projection. Existing Knowledge History Center gets separate integrity-only import for five component metrics, with no private pins, contents or keys. No live-state or learning-improvement assertion. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-50d--local-knowledge-health-center).


### Phase 51A — Stage-Sealed Knowledge Cycle

Explicit one-shot proof-backed orchestrator joins reviewed capture selection, coordinated snapshot, age sealing, two independent recipient replays, local health and immutable outbox. Exclusive stage-linked private receipts and final cycle pin; no live signing, automatic resume or production autonomy. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-51a--explicit-private-knowledge-cycle-orchestrator).


### Phase 51B — Immutable Recovery Frontier

Explicit stage-chain inspection and pin-gated continuation from captured, sealed, recovered or prepared state. Recheck actual package, both age recipients, health and retained opaque outbox; shared local writer lock and fail-closed orphan boundary. Never recapture or replace a prepared nonce. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-51b--persistent-cycle-recovery).


### Phase 51C — Sealed Continuity Replica

Explicit completed-cycle export copies exact Genome ciphertext and encrypts the original work/opening/completion metadata separately with age. Both recipients replay the copy; independent retained replica/cycle pins and a recovery identity suffice for isolated restoration after source loss. Different filesystem device required by default, not proof of independent hardware. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-51c--independent-recovery-replicas-candidate).


### Phase 51D — Two-Step Recovery-Gated Admission Review

Original cycle plus selected replica replay, distinct recovery identities, fresh original-anchor-linked signed head observation and conservative admission margin. First review pin, then repeat all checks before revealing the identical unsigned message. No signer, fee or account sequence verification, broadcast or execution authorization. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-51d--controlled-unsigned-admission-review-candidate).


### Phase 51E — Evolving Ledger Recovery Drill

Every admitted private window 100/200/400/500 now uses the actual orchestrator, encrypted replica and two-step admission review against real signed evidence in the existing guarded four-validator drill. The synthetic lesson ledger advances 1–4; after source-cycle loss, restore each exact original opening/work and selected state. Same-device fixture, provisional 1s test interval, no production daemon. New CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-51e--multi-epoch-recovery-gated-signed-knowledge-drill).


## Phase 52A — AI Release Boundary Inventory

Read-only source review and exact archive capacity forecast; ten blocked/open gates. Normal app wiring, complete SDK Genesis codec, historical authority compatibility and scalable archives remain production blockers. 51E isolated drill failed before validator start because 1s interval was not allowlisted; fix and regression included. No activation. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52a--production-readiness-and-release-blockers).


### Phase 52B — Budget Telemetry Without Authority

Instrument real disposable orchestration, replica, evidence, both reviews and restore, retaining actual block margins and inclusion heights; add metered candidate Go handler samples and independent local orchestrator timing. No timings claimed until CI produces them, no production fee/deadline decision. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52b--measured-admission-and-recovery-budgets).


### Phase 52C — Stable Principal / Rotating Operator

52B full CI passed including four actual encrypted test windows and recovery of lesson versions 1–4. Pure deterministic candidate policy: stable governance principal, exact one-window scoped operator grant, revision-bound rotation/revocation and pause. Test-only composition verifies unchanged historic keeper records; no authenticated/persisted SDK delegation, production routing or activation. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52c--stable-governance-and-restricted-operator-policy).


### Phase 52D.1 — Genesis Continuity Envelope

Tagged AppModule complete archive codec joins public/private checkpoint state and legacy registry with a versioned integrity envelope; legacy registry-only compatibility preserved. Actual context-bound import and exact same-height re-export regression. Bounded codec and full daemon upgrade acceptance remain open. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d1--complete-tagged-appmodule-genesis-codec).


### Phase 52D.2 — Selective History Recovery

Bounded direct keeper checkpoint segment export and detached manifest verification, exact historical record lookup, protected content-addressed filesystem transport. 4096 rows/segment, 16384 combined descriptors; no legacy registry import, pruning, full genesis capacity change or production activation. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d2--segmented-checkpoint-archive-transport).


### Phase 52D.3 — Atomic History Rehydration

New offline segmented genesis envelope binds legacy registry and existing segment manifest. Validate each segment before cached restore, re-export exact envelope before publishing. Original historical hashes unchanged. SDK cache memory scales with restored state; full daemon restart and production approval remain open. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d3--segmented-knowledge-recovery).


### Phase 52D.4A — Height-Preserving Daemon Continuity

52D.3 full CI passed. Bind SDK CLI export context to Genesis chain ID, reject zero-height AI candidate export, add actual stopped-node selected AI export comparison, same-store restart and later signed test commitment proof. Fresh full-genesis daemon import remains open. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d4a--actual-ai-daemon-export-and-same-store-restart).


### Phase 52D.4B — Cold Successor Trust Boundary

Extend disposable four-validator drill with full SDK export, all source processes stopped, bounded signing-height fence, exact application state preservation, fresh databases, moved original test signing state and new consensus anchor. Verify restored nine records and private head, then later signed opaque test commitment. New CI required; not old signed history continuation or production migration. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d4b--full-sdk-genesis-cold-successor-candidate).


### Phase 52D.5A — Revision-Sealed Governance Ledger

Persist scoped policy revisions in an independent SDK collection with canonical hash-linked receipts and atomic internal scoped checkpoint dispatch. Existing handlers reject any configured policy namespace; complete legacy export fails closed until policy-aware recovery exists. No authenticated delegate route or automatic initialization. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d5a--persistent-admission-policy-candidate).


### Phase 52D.5B — Governance Continuity Envelope

Complete bounded v2 tagged genesis nests original registry/checkpoint archive and full policy receipt history. Replay every original revision and atomically restore exact bytes and pause state; old codecs still reject policy state. Fix untagged error reference and cold-successor log-variable collision. New CI required; authenticated SDK routes and scalable policy history remain open. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d5b--complete-governance-history-recovery-candidate).


### Phase 52D.5C — Signer-Bound Scoped Admission

Four typed staged SDK messages connect persisted policy to signer-annotated administration/scoped admission. Provisional policy gas and canonical address/scope checks; old routes denied once configured. Extend actual signed ABCI fixture and include previously omitted tagged policy tests. Full CI pending; no regular activation. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d5c--typed-sdk-scoped-admission-candidate).


### Phase 52D.5D — Same-Root Authority Observation

Corrected full cold successor isolated network passed (36 exact record comparisons, fresh start 615, later admission 703). Add read-only policy head/current/predecessor state proof and whole-prefix absence, explicit signed-header CLI anchor contract, signed ABCI proof regressions. No latest-tip, complete-history or execution authority claim. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d5d--cryptographic-authority-observations).


### Phase 52D.5E — Two-Peer Same-State Authority Witness

52D.5D integrated on main. Bounded policy evidence collection, dual Go verification, exact same-state private head binding and signed disposable policy transition drill. Manual scoped outbox authorization not yet integrated. Correct native Genesis builder fixture cwd; new CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d5e--two-peer-policy-observations-and-outbox-context-binding).


### Phase 52D.5F — Revision-Bound Outbox Seal

Manual scoped review binds dual policy proofs and private head at one state, original encrypted replica replays, delegated signer, revision, lease and exact unsigned message. Two-step review, no signing/broadcast or legacy fallback on failed scoped verification. Existing isolated 52D.5C signed ABCI and governance archive tests passed. New local fixture CI required. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d5f--revision-bound-scoped-knowledge-outbox).


### Phase 52D.5G — End-to-End Scoped Recovery Witness

Extend guarded network with a separately encrypted synthetic cycle, scoped review, signed stale/legacy rejection, actual delegated admission, four membership proofs and replica restoration. CI queued; no production authorization. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#phase-52d5g--scoped-outbox-network-admission-rehearsal).
