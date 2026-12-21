# Architektur-Erweiterung 385–391 — Block-/Slot-Semantik und Invarianten

> [Stand 20.12.2026 · Ideen](PROJECT_STATUS_2026-12-20.md#ideen)

- **Stand:** 17.12.2026
- **Branch:** `main`
- **Status:** Sieben Architektur-Leitlinien vom Projektinhaber angenommen; keine konkrete Block-zu-Slot-Konsensregel beschlossen.
- **Bezug:** ADR-0001, ADR-0002, ADR-0003, DEC-002, Ideen 26–33, 85–99, 122–133, 157–178, 179–190, 206–213, 281–294, 303–318, 351–384.
- **Geltungsbereich:** Dokumentations- und Spezifikationsgrundlage. Keine Code- oder Upgrade-Freigabe.

> Diese Erweiterung hält die sieben angenommenen Leitlinien fest und gleicht sie mit den vorhandenen Katalogideen ab. Sie ersetzt weder den Ursprungskatalog noch die offene Entscheidung DEC-002. „Angenommen“ bedeutet hier: Architekturprinzip vom Projektinhaber bestätigt. Es bedeutet nicht, dass eine konkrete Konsensregel oder Implementierung freigegeben wurde.

## 1. Verbindliche Begriffsabgrenzung

Die folgenden drei Ebenen sind getrennt zu behandeln:

1. **Genesis-Slot-Identität:** Unveränderliche Koordinate `(row, position)` und die zugehörigen Pi-/Phi-Daten, gebunden durch den bestehenden Genesis-Root.
2. **Block-Slot-Referenz:** Eine mögliche deterministische Beziehung zwischen einem committed Block und einer Genesis-Slot-ID. Eine Referenz verbraucht oder verändert den Slot nicht automatisch.
3. **Slot-Aktivierung / Claim / Ownership:** Ein eigener veränderlicher Zustand, der nur durch eine ausdrücklich spezifizierte und autorisierte Operation entstehen darf. Er darf die Genesis-Identität nicht verändern.

Ein Block-zu-Slot-Verweis ist deshalb nicht gleichbedeutend mit Slot-Aktivierung, Claim, Eigentum oder Creator-Zuordnung. Recovery-Checkpoints können Blockhöhe, Chain-ID, AppHash und Genesis-Root referenzieren, ohne einen Pyramid-Slot zu verbrauchen.

## 2. Sieben angenommene Architektur-Leitlinien

### 385. Unveränderliche Slot-ID und separater veränderlicher Slot-State

- Jede Genesis-Slot-ID und ihre Pi-/Phi-Identität bleiben unveränderlich.
- Claims, Creator-Zuordnung, Reservierung, Aktivierungsstatus und sonstige spätere Attribute gehören in einen getrennten, versionierten State.
- `x/pyramid` bleibt die Autorität für Genesis-Identität und Geometrie. Ein späteres Domänenmodul darf diese Daten referenzieren, aber nicht überschreiben.
- Ein Slot kann referenziert werden, ohne aktiviert oder beansprucht zu sein.
- [x] [Isolierter SDK-Test](../chain/app/creator_isolation_test.go) für Slot 1.000.000. Nach Claim und Projekteröffnung bleiben Root, Pi-/Phi-Ziffern und Geometrie unverändert.
- [ ] Dieselbe Prüfung für alle später freigegebenen Übergänge in der laufenden App.

### 386. Deterministische Block-Slot-Referenz als getrennte Funktion

- [x] [Modell A](BLOCK_SLOT_STUDY_V1.md) als isolierte Referenz mit variabler Anfangshöhe. DEC-002 bleibt offen.

- Eine Block-Slot-Referenz darf nur von eindeutig definierten committed Konsensdaten abhängen.
- Lokale Uhrzeit, Zufall, Mempool, Proposer-Policy, RPC, externe Dienste und Indexer dürfen keine Eingaben sein.
- Eine mögliche blockhöhenbasierte Referenz ist nur ein zu prüfendes Modell, keine angenommene Regel.
- Falls eine lineare Abbildung gewählt wird, muss zuerst eine explizite erste zugeordnete Blockhöhe (H_0) festgelegt werden. Für (H \ge H_0) wäre der 1-basierte Slotindex (s=H-H_0+1). Diese Gleichung ist noch keine DEC-002-Entscheidung.
- Die Zuordnung eines globalen 1-basierten Slotindex (s) zur bereits bestehenden Pyramidengeometrie lautet:
  `row = floor(sqrt(s - 1)) + 1`,
  `position = s - (row - 1)^2`.
- **Wichtige Korrektur:** `floor(sqrt(H)) + 1` ist keine korrekte inverse Abbildung für den 1-basierten globalen Slotindex und darf nicht als solche übernommen werden.
- **Abnahme später:** reine, nebenwirkungsfreie Funktion mit ganzzahliger Arithmetik; Testvektoren für Reihenanfänge, Reihenenden, Achsenpositionen und Kapazitätsgrenzen.

### 387. Achsen-Slots bleiben zunächst reine Geometrie

- [x] [Claim-Vergleich](SLOT_CLAIM_SPEC.md) mit angrenzenden Positionen und allen 1.000 geometrischen Mittelpunkten im separaten Modelltest.

- Ein Achsen-Slot ist ausschließlich durch `position == row` definiert.
- Diese Eigenschaft erzeugt in v1.0 weder bevorzugte Zuweisung noch Eigentum, Claim-Recht, Auktion, Bonus, Rarität oder zusätzliche Konsensrechte.
- Eine spätere wirtschaftliche Sonderbehandlung benötigt eine eigene Claim-/Auktionsspezifikation und DEC-Freigabe.
- Zufällige Achsen-Anker und Hash-Lotterien sind keine angenommene Regel.
- **Abnahme später:** Geometrie- und State-Tests zeigen, dass Achsen-Flags keine Genesis-Daten und keine nicht freigegebenen Rechte verändern.

### 388. Deterministische Reihenfolge für zustandsändernde Claims
- [x] [SDK-Test mit zwei Konten, konkurrierenden Claims und absoluten Nachrichtenindizes](SLOT_CLAIM_SPEC.md). CheckTx separat offen.

- Wenn spätere Claims eingeführt werden, muss die Reihenfolge ausschließlich aus der tatsächlich committed Transaktionshistorie und einer präzisen Nachrichtenposition abgeleitet werden.
- Die Spezifikation muss Transaktionsindex und Nachrichtenindex, mehrere Pyramid-Nachrichten pro Transaktion, Ante-Fehler, fehlgeschlagene Nachrichten, atomare Rollbacks und Wiederholungen behandeln.
- Nicht inkludierte Transaktionen, CheckTx-Ergebnisse und Mempool-Reihenfolgen dürfen keine Slots reservieren.
- Ein fehlgeschlagener Claim darf keinen partiellen Claim-State hinterlassen. Die genaue Fehler-/Gas-Semantik muss gegen die gepinnte Cosmos-SDK-Version getestet werden.
- **Abnahme später:** deterministische Replay-Fixtures, Doppel-Claim-Negativtests, Mehrfachnachrichten- und Fehler-/Rollback-Tests.

### 389. Endliche Genesis-Kapazität ohne Wrap-around

- [x] [Modell A](BLOCK_SLOT_STUDY_V1.md) liefert jenseits der Kapazität keine Slot-ID. Virtuelle Sub-Batches verbrauchen keine Slots.

- v1.0 enthält exakt 1.000.000 Genesis-Slots in 1.000 Reihen.
- Keine Zuordnung darf nach Slot 1.000.000 auf Slot 1 zurückspringen oder eine bestehende Identität wiederverwenden.
- Das Ende des Genesis-Slot-Raums beendet nicht die Blockproduktion der Chain. Es bedeutet nur, dass die definierte Genesis-Slot-Referenz keine weiteren Genesis-Slots liefern kann.
- On-Demand-Erweiterung über 1.000.000 Slots bleibt in v1.0 ausgeschlossen. Ein späterer zusätzlicher Raum benötigt eine neue Protokoll-/Genesis-Version und eigene Kompatibilitätsregeln.
- **Abnahme später:** Grenztests für Slot 1.000.000, den ersten Index außerhalb des Raums und uint64-Überläufe; Chain-Fortsetzung ohne Slot-Wiederverwendung.

### 390. Restart-, Replay- und Multi-Validator-Reproduzierbarkeit

- [x] [Validator, Follower und Cold Restore](APP_RECOVERY_V1.md) mit zwei signierten Testtransaktionen. Mehrere stimmberechtigte Validatoren bleiben offen.

- Jeder für Konsens relevante Cursor oder Zustand muss aus committed Chain-State rekonstruierbar sein; kein lokaler Zähler, Dateistand oder Prozessspeicher darf maßgeblich sein.
- Nicht committed Proposals/Forks verbrauchen keine Slots.
- Dieselbe Genesis und dieselbe committed Block-/Transaktionshistorie müssen auf unabhängigen Nodes dieselben Ergebnisse und AppHashes erzeugen.
- Ein Restart darf weder Cursor noch Claim-Reihenfolge zurücksetzen oder doppelt ausführen.
- **Abnahme später:** deterministische Replay-Fixtures, Neustart-/Restore-Test und unabhängiger Multi-Node-AppHash-Vergleich.

### 391. Versionierte Zuordnungs- und Übergangsregeln
- [x] [Aktivierungsgrenze im Creator-Test](APP_RECOVERY_V1.md) mit Versionskarte und Neustart geprüft. Block-Slot-Regel unverändert.

- Eine spätere Block-/Slot-Regel erhält eine eindeutig identifizierbare Protokollversion und kanonische Parameter.
- Ein Wechsel der Regel ist eine Konsens-/Upgrade-Änderung, keine stille Codeänderung.
- Aktivierungshöhe, Upgrade-Handler, alter und neuer Zustand, Rollback-/Fehlerverhalten sowie Kompatibilitätsgrenzen müssen vorab dokumentiert sein.
- Modul-ConsensusVersion, Genesis-Schema-Version, Merkle-Encoding-Version und Block-/Slot-Regelversion sind getrennte Versionsdomänen.
- **Abnahme später:** Upgrade- und Replay-Tests über die Aktivierungsgrenze; nicht unterstützte Versionssprünge werden abgelehnt.

## 3. Abgleich mit bestehenden Ideen

| Bestehende Ideen | Abgleich mit 385–391 | Konsequenz |
|---|---|---|
| 26 – kleinste Reihe mit freiem Slot | Ist eine mögliche Claim-/Allocator-Strategie, nicht dasselbe wie Blockreferenz. | Nicht automatisch mit einer blockhöhenbasierten Zuordnung kombinieren. |
| 27 – Hash-basierte Position | Kollidiert mit der bevorzugten einfachen, vorhersehbaren Geometrie und eröffnet Manipulations-/Fairnessfragen. | Für v1.0 nicht übernehmen; als verworfene/alternative Idee dokumentiert lassen. |
| 28 – Linear Probing | Benötigt Kollisions- und Reihenfolgevertrag und kann implizite Zuweisung erzeugen. | Für v1.0 nicht übernehmen. |
| 29 – Achsen-Anker-Wahrscheinlichkeit | Vermischt Geometrie mit Zufall und wirtschaftlichen Sonderrechten. | Keine Konsensregel; Achse bleibt Geometrie. |
| 30–33 – Genesis und Datenhaltung | Stützen Unveränderlichkeit, 1-Mio.-Grenze und Trennung von Identität/State. | 385 und 389 konkretisieren Idee 33; keine Änderung an Genesis-Artefakten. |
| 85–99 – Recovery/Checkpoints | Checkpoints beziehen sich auf committed Höhe, AppHash, Chain-ID und Genesis-Root. | Recovery benötigt nicht automatisch Slot-Verbrauch oder EndBlock-Hook in `x/pyramid`. |
| 122–133 – Ökonomie/Creator | Creator-Identität, Block-Cap, Verteilung und Gebühren sind eigenständige Domänenregeln. | Block-Cap ist nicht Genesis-Slot-Kapazität; Claim/Creator bleiben nachgelagert. |
| 157–178 – CometBFT und Blockordnung | CometBFT-Commit-Reihenfolge bleibt maßgeblich; Proposer-Sortierung ist keine neue Konsensordnung. | Keine clientseitige oder mempool-basierte Slot-Zuweisung. |
| 179–190 – Genesis/Merkle | Root und Encoding bleiben unverändert und DRAFT_NOT_FROZEN. | Keine Änderung oder Freeze-Freigabe durch diese Erweiterung. |
| 206–213 – Versionierung/Invarianten | Unterstützt eindeutige Regelversion, Einmaligkeit, gültige Positionen und Root-Schutz. | 391 konkretisiert Versionierung; Claim-Invarianten erst mit Claim-Modul. |
| 281–290 – v1.0-Ausschlüsse | On-Demand-Erweiterung und Wallet-Migration bleiben ausgeschlossen. | 389 und 391 erweitern v1.0 nicht. |
| 291–294 – Vesting/Achsenrechte | Bleiben wirtschaftlich offen. | 387 erteilt keine Auktions- oder Eigentumsfreigabe. |
| 303–318 – Creator/Ownership | Creator-Registry und Claims sind spätere Domänen. | 385/388 sind Voraussetzungen, keine Implementierungsfreigabe. |
| 351–353 – Provenance/Proof/Preflight | Offline-Preflight bleibt von Slot-Übergängen getrennt; Batch-Proofs warten auf Merkle-Freeze. | Keine Abhängigkeit von DEC-002 für einfache Genesis-Preflight-Prüfungen. |
| 354–371 – Produktions- und Konsenshärtung | Idee 365 bleibt DEC-002; 366 bleibt Merkle-Draft; Migration/Proof-Contracts haben eigene Gates. | 385–391 ergänzen die Spezifikation, ersetzen keine vorhandenen Gates. |
| 372–384 – Moduloptimierung und Genesis-Audit | Minimaler Lifecycle, Read-only-Audit, Queries, Preflight und Provenance bleiben unverändert. | Kein EndBlock-Hook allein wegen dieser Dokumentation; Proof-Queries bleiben blockiert. |

## 4. Konflikt- und Statusentscheidungen

1. **Option A ist nicht angenommen.** Ein committed Block = ein Slot bleibt ein Bewertungsmodell in ADR-0003.
2. **Blockreferenz ist nicht Slotverbrauch.** Diese Unterscheidung ist ab sofort in allen abhängigen Spezifikationen zu verwenden.
3. **Slot-Aktivierung ist nicht Claim.** Aktivierung, Reservierung, Claim und Creator-Zuordnung benötigen eigene Zustands- und Berechtigungsdefinitionen.
4. **Kein EndBlock-Hook in `x/pyramid` jetzt.** Idee 372 und die bestehende Modularchitektur bleiben gültig. Ein späterer Hook braucht einen konkreten Lifecycle-Vertrag.
5. **Keine Änderung an Genesis oder Merkle.** Der Produktions-Root bleibt `ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356`; das Merkle-Encoding bleibt DRAFT / NOT FROZEN.
6. **Kein Creator-/Claim-Code.** `x/creator`, Slot-Ownership, Fees, Vesting und Achsen-Auktionen bleiben nachgelagert.
7. **DEC-002 bleibt OPEN.** Die sieben Leitlinien sind angenommen, die Zuordnungsfunktion, der Startblock, der Umgang mit leeren Blöcken und die Frage Referenz/Verbrauch sind noch nicht entschieden.

## 5. Nächste Spezifikationsarbeit

Vor einer DEC-002-Entscheidung sind mindestens diese Fragen explizit zu beantworten:

- Soll ein Block nur einen Slot referenzieren oder tatsächlich einen Slot-State-Übergang auslösen?
- Ist ein Block ohne Pyramid-Transaktion überhaupt slot-relevant?
- Was ist die erste zugeordnete committed Blockhöhe (H_0), unter Berücksichtigung von CometBFT `initial_height`?
- Sind mehrere Transaktionen/Nachrichten in einem Block unabhängig claimfähig?
- Welche Fehlerfälle verbrauchen keinen Slot und wie wird atomare Rückabwicklung garantiert?
- Was geschieht nach Slot 1.000.000, ohne die Chain-Produktion zu stoppen?
- Welches Modul besitzt zukünftigen mutable Slot-State?
- Welche konkrete SDK-Lifecycle-Phase ist erforderlich, und kann sie ohne Hook in `x/pyramid` umgesetzt werden?

**Freigaberegel:** Erst nach Antworten, formalen Transition-Vektoren, SDK-versionierten Integrationstests, Upgrade-Analyse und ausdrücklicher Projektinhaber-Entscheidung darf ADR-0003 auf ACCEPTED gesetzt und Konsenscode begonnen werden.

Nachtrag zu 387 / 024: Genehmigte lesende Rarity-Policy `v1.0-axis-neutral`
setzt AXIS_ANCHOR auf 0; historische v0.1 bleibt vergleichbar. Keine neue
Konsens-/Eigentumsregel. Tests und Live-Abnahme der neuen Version offen.
