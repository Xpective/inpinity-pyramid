# ADR-0003: Zuordnung von CometBFT-Blöcken zu Pyramid-Slots

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

- **Status:** DRAFT — Entwicklungsrichtung bestätigt (22.12.2026), normativer Vertrag und Aktivierung offen
- **Datum:** 2026-12-17
- **Geltungsbereich:** Konsenssemantik von `x/pyramid`
- **Bezug:** ADR-0001, ADR-0002, DEC-002, Ideen 26–33, 85–99, 122–133, 157–178, 179–190, 206–213, 281–294, 303–318, 351–391
- **Wichtig:** Dieses Dokument legt keine Slot-Zuordnung fest und erteilt keine Implementierungsfreigabe.

## 1. Problemstellung

Die Chain besitzt eine unveränderliche Genesis-Pyramide mit 1.000.000 Slots. Noch nicht entschieden ist, ob und wie spätere Blockzustandsübergänge Slots referenzieren oder verbrauchen. Die Genesis-Identität und der Genesis-Merkle-Root dürfen durch eine solche Zuordnung niemals verändert werden.

Eine Zuordnungsregel ist konsensrelevant: Alle Validatoren müssen aus identischer Genesis und identischem committed Blockinhalt dieselbe Zuordnung ableiten. Lokale Uhrzeit, Zufall, externe Dienste und nicht-deterministische Indexer dürfen keine Eingabe sein.

## 2. Zu prüfende Modelle

### A. Ein committed Block entspricht genau einem Slot

Mögliche Abbildung: die Höhe eines committed Blocks wird über eine noch festzulegende Startregel auf einen globalen Slotindex abgebildet. Eine reine Referenz auf diesen Slot ist von einem fortschreitenden Cursor oder einem tatsächlichen Slot-Verbrauch zu unterscheiden; diese Varianten sind nicht gleichbedeutend.

**Vorteile:** einfache, blockhöhenbasierte Referenz; unabhängig von Anzahl und Erfolg einzelner Transaktionen.

**Offene Punkte:** Genesis-/Initialhöhe, erster referenzierter Block, leere Blöcke, Restart, Kapazitätsende und die Frage, ob überhaupt ein Cursor oder Slot-Verbrauch entstehen soll. Es muss ausdrücklich entschieden werden, ob ein Block ohne erfolgreiche Nachrichten nur einen Slot referenziert oder einen Slot-State-Übergang auslöst.

### B. Ein committed Block entspricht einer festen Anzahl N Slots

Mögliche Abbildung: ein deterministischer, blockhöhenabhängiger Slot-Bereich.

**Vorteile:** planbare Batch-Kapazität.

**Offene Punkte:** N muss fest und versioniert sein; ungenutzte Slots, Teilbatches, letzte unvollständige Reihe und Überlauf benötigen exakte Regeln. Ein späterer Wechsel von N wäre ein Konsens-/Upgrade-Thema.

### C. Eine erfolgreich ausgeführte Transaktion entspricht einem Slot

Mögliche Abbildung: Slot-Cursor schreitet nach einer präzise definierten Transaktionsreihenfolge fort.

**Vorteile:** Slot-Verbrauch hängt von tatsächlichen Operationen ab, nicht von leeren Blöcken.

**Offene Punkte:** Umgang mit fehlgeschlagenen DeliverTx-Ausführungen, Ante-Fehlern, mehrfachen Nachrichten pro Transaktion, Transaktionen ohne Pyramid-Operation, Transaktionsreihenfolge und Replay. Die Regel darf nicht von CheckTx- oder Mempool-Zuständen abhängen.

### D. Hybridmodell

Ein Block erhält einen deterministischen Bereich oder Anker; nur qualifizierte Pyramid-Operationen verbrauchen einzelne Slots.

**Vorteile:** kann Blockordnung und transaktionsbezogene Operationen trennen.

**Offene Punkte:** höchste Komplexität. Qualifikation, Bereichsgröße, Reihenfolge, leere Blöcke, Fehlschläge und Cursorfortschritt müssen vollständig spezifiziert werden.

## 3. Gemeinsame Pflichtfragen vor einer Entscheidung

Jedes Modell muss normative Antworten und Testvektoren liefern für:

1. **Initialhöhe:** Wie wird CometBFT `initial_height` behandelt? Welche Höhe ist der erste Slot-tragende Block?
2. **Genesis-Block:** Verbraucht oder referenziert Block 0/Initialhöhe einen Slot?
3. **Leere Blöcke:** Wird ein Slot-Cursor fortgeschrieben, obwohl keine Transaktion oder keine Pyramid-Nachricht enthalten ist?
4. **Transaktionsordnung:** Welche kanonische Reihenfolge gilt? Nur die committed Blockreihenfolge darf maßgeblich sein.
5. **Fehlerhafte Ausführung:** Verbrauchen inkludierte, aber fehlgeschlagene Transaktionen einen Slot? Ante-Fehler und nicht inkludierte Transaktionen müssen getrennt behandelt werden.
6. **Mehrere Nachrichten:** Wie werden mehrere Pyramid-Nachrichten in einer Transaktion und mehrere Transaktionen in einem Block geordnet?
7. **Restart:** Der Cursor muss vollständig aus committed State rekonstruierbar sein; kein lokaler Zähler oder Dateistand.
8. **Forks/Proposals:** Nicht committed Vorschläge verbrauchen keine Slots. Die Regel gilt nur für die tatsächlich committed Historie; CometBFT-Finality-/Commit-Semantik bleibt maßgeblich.
9. **Upgrade:** Änderungen der Zuordnungsregel benötigen eine explizite, höhengebundene und kompatibilitätsgeprüfte Migration/ADR.
10. **Überlauf und Grenzen:** uint64-Grenzen, Ende des definierten Slot-Raums und Verhalten nach Erreichen der Kapazität müssen vorab festgelegt sein.
11. **Genesis-Trennung:** Spätere Slot-Zuweisung darf Genesis-Leaf-Preimages und `genesis_slot_root` nicht verändern.
12. **Replay und Idempotenz:** Dieselbe committed Operation darf nicht durch Wiederholung einen zweiten Slot erhalten.

## 4. Entscheidungskriterien

Ein Modell darf erst ausgewählt werden, wenn es:

- für alle Validatoren deterministisch und aus committed Daten reproduzierbar ist;
- keine Abhängigkeit von Zeit, Zufall, RPC, Mempool oder Off-chain-Indexern besitzt;
- bei leeren Blöcken, Fehlern, mehreren Nachrichten und Neustarts eindeutig bleibt;
- mit der bestehenden Pyramid-Geometrie und den v1.0-Grenzen vereinbar ist;
- einen klaren State-Cursor und Überlaufvertrag besitzt;
- mit unabhängigen Transition-Tests und Replay-Fixtures nachgewiesen wurde;
- von unabhängiger technischer Prüfung und dem Projektinhaber ausdrücklich freigegeben wurde.

## 5. Vorläufige Empfehlung (keine Entscheidung)

Als Vergleichsbasis kann Modell A (ein committed Block erhält eine deterministische Slot-Referenz) untersucht werden. Dies ist ausdrücklich nur eine **Assistentenempfehlung zur Bewertung**, keine bestätigte Projektentscheidung. Eine reine Referenz ist von Cursor-Fortschritt, Slot-Verbrauch und Slot-State-Änderung zu unterscheiden. Insbesondere sind die erste Referenzhöhe und die Behandlung leerer Blöcke noch nicht beschlossen.

## 6. Angenommene Architektur-Leitlinien 385–391

Der Projektinhaber hat die sieben Leitlinien aus [IDEENKATALOG_ERWEITERUNG_385-391.md](IDEENKATALOG_ERWEITERUNG_385-391.md) angenommen. Sie legen Architekturgrenzen fest, wählen aber keines der Modelle A–D aus:

1. Genesis-Slot-ID und veränderlicher Slot-State bleiben getrennt.
2. Eine Block-Slot-Referenz ist eine deterministische Ableitung aus committed Daten; Referenz bedeutet nicht Verbrauch oder Aktivierung.
3. Achsen-Slots bleiben in v1.0 eine geometrische Eigenschaft und erzeugen keine Sonderrechte.
4. Spätere Claims benötigen eine deterministische Reihenfolge und atomare Fehler-/Rollback-Regeln.
5. Der Genesis-Slot-Raum ist endlich; kein Wrap-around und keine On-Demand-Erweiterung in v1.0.
6. Restart, Replay und unabhängige Validatoren müssen identische Ergebnisse erzeugen.
7. Zuordnungsregeln und Übergänge benötigen eine eigene Protokollversion und Upgrade-Regel.

**Geometriehinweis:** Für einen bereits definierten 1-basierten globalen Slotindex s gilt row = floor(sqrt(s - 1)) + 1 und position = s - (row - 1)^2. Diese Inversabbildung beschreibt nur die vorhandene Geometrie. Sie legt nicht fest, dass eine Blockhöhe H direkt ein Slotindex ist. Eine mögliche lineare Blockreferenz s = H - H0 + 1 setzt eine noch nicht beschlossene erste Slot-tragende Blockhöhe H0 voraus.

**Nicht angenommen:** Option A, ein EndBlock-Hook in x/pyramid, Slot-Verbrauch durch leere Blöcke, Slot-Aktivierung durch Blockhöhe oder eine Creator-/Claim-Regel.

## 7. Status und nächste Schritte

- [ ] Projektinhaber wählt oder verwirft ein Modell.
- [ ] Initialhöhe und erster Slot-tragender Block sind normativ festgelegt.
- [ ] Alle Pflichtfragen aus Abschnitt 3 sind beantwortet.
- [ ] Transition-Funktion ohne Keeper-/I/O-Abhängigkeit spezifiziert.
- [ ] Grenz-, Fehler-, Restart- und Replay-Tests veröffentlicht.
- [ ] App-/Keeper-Integration erst nach diesen Gates.

**Bis dahin:** Keine Block-zu-Slot-Transition und keine Slot-Zuweisungslogik in `chain/x/pyramid` implementieren.

## 8. Offline-Vergleich (20.12.2026)

[Idee 397](BLOCK_SLOT_STUDY_V1.md) liefert hypothetische A/B-Referenzvektoren
außerhalb von x/pyramid. Keine Transition, keine Auswahl, keine Freigabe.
Die Empfehlung A als reine Referenz bleibt ausdrücklich offen; C/D
werden ohne normative Claim-Regeln nicht implementiert.

## Fortlaufende Blockhöhen (Teilentscheidung 20.12.2026)

Projektinhaber bestätigt: 1.000.000 ist keine Blockhöhen-Grenze.
1.000.001 und folgende Blöcke werden fortlaufend produziert, kein
Reset. Unveränderlicher Genesis-Root und endliche committed Slots
bleiben getrennt. Geometrische Fortsetzung ist kein automatischer
Claim oder Merkle-Nachweis; Erweiterungscommitment separat entscheiden.
Modell A–D, Startregel und Claim-Semantik bleiben DEC-002 OPEN.

## Entscheidungsvorlage 402 (20.12.2026)

[Transport- und Integrationsgate](PYRAMID_TRANSPORT_INTEGRATION_V1.md)
beantwortet alle zwölf Pflichtfragen als konkreten A-Entwurf.
Keine Auswahl oder Implementierungsfreigabe. DEC-002 bleibt OPEN;
Projektinhaber-Freigabe und unabhängige technische Prüfung erforderlich.


## 9. Bestätigte Entwicklungsrichtung 22.12.2026

[**P0 / RELEASE BLOCKER — Critical Production Masterplan**](CRITICAL_PRODUCTION_MASTERPLAN_V1.md). Reine fortlaufende Blockreferenz (Modell A als bevorzugte Richtung), separate Creator-Claims, globale Reihen-/Slot-/Ziffernfortsetzung ohne Reset, geprüfte Erweiterungscommitments, unveränderte Genesis und Rarity V1. Epoche 1 nach Genesis, folgende Halvings am Reihenabschluss. Der konkrete Startblock, Leerblock-/Reward-Ordinal-Vertrag, Reihen-/Halving-Grenzformel und alle Pflichtfragen müssen noch normativ beantwortet und unabhängig getestet werden. Die früheren Aussagen über eine völlig ungewählte Entwicklungsrichtung sind insoweit historisch; die Implementierungssperre bis zur konkreten ADR-Abnahme bleibt unverändert.
