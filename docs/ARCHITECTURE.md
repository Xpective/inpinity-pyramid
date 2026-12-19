# INPinity Pyramid — Architektur und technische Leitlinien

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

## 1. Verbindliche Architekturentscheidung

**Pyramid-first ist durch den Projektinhaber bestätigt.** Die Pyramide ist das Identitäts- und Zustandsfundament der gesamten INPinity-Blockchain. Sie ist kein optionales Anwendungsmodul und keine reine Explorer-Visualisierung.

Die verbindliche Entscheidung steht in [ADR-0001: PYRAMID-FIRST](ADR-0001-PYRAMID-FIRST.md).

Die Umsetzung der Katalogideen 1–353 und der separat gekennzeichneten Assistentenvorschläge 354–371 ist im [Implementierungs-Blueprint](IMPLEMENTATION_BLUEPRINT.md) zusammengeführt. Die konkrete Zielmodul-Zuordnung einschließlich der zwölf Ökonomieideen 122–133 steht in [MODULE_ARCHITECTURE.md](MODULE_ARCHITECTURE.md).

Konsequenzen:

- x/pyramid ist das erste grundlegende Custom-Modul.
- Genesis definiert die ursprüngliche Pyramidenidentität.
- Der kanonische genesis_slot_root wird im initialisierten Pyramid-State gespeichert und dadurch an den AppHash gebunden.
- Alle späteren Domänenobjekte referenzieren kanonische Slot-Identitäten.
- Tokenökonomie, Claims, Creator-Rechte und Recovery-Erweiterungen werden erst nach einem funktionsfähigen und getesteten x/pyramid aufgebaut.
- x/chain ist ein generisches Scaffold-Modul und gehört nicht zur fachlichen Zielarchitektur. Es bleibt jedoch integriert, bis eine vollständige Abhängigkeitsprüfung und eine gesonderte, getestete Ablösungsentscheidung vorliegen.

Diese Entscheidung friert die Architektur ein, nicht die noch offenen Protobuf-Wire-Details oder das Block-zu-Slot-Modell. Die Pi-/Phi-Datenhaltung wurde inzwischen durch ADR-0002 angenommen; deren Implementierungs- und Abnahme-Gates bleiben separat zu erfüllen.

## 2. Aktueller technischer Stand — 17.12.2026

### Versionierter Anwendungsquellbaum

Der vollständige Cosmos-SDK-Quellbaum liegt jetzt unter `chain/` im GitHub-Branch `main`. Er verwendet Cosmos SDK v0.55.2, CometBFT v0.40.1, IBC-Go v11.2.0 und die Go-Direktive 1.26.11.

### x/pyramid

Das Modul ist über Depinject und die App-Konfiguration registriert. Vorhanden sind Keeper, kanonischer Genesis-State, DefaultGenesis, Validierung, InitGenesis und ExportGenesis. `x/pyramid` wird vor `x/chain` initialisiert.

Der read-only `GenesisInfo`-RPC ist implementiert: Proto-Definition unter `chain/proto/inpinity/pyramid/v1/query.proto`, Query-Server in `chain/x/pyramid/keeper/query.go`, Gateway-Registrierung in `chain/x/pyramid/module/module.go` und REST-Route `/inpinity/pyramid/v1/genesis_info`. Unit-Tests liegen in `chain/x/pyramid/keeper/query_test.go`. Ein lokaler REST-Integrationstest mit der kleinen DefaultGenesis (2 Reihen, 4 Slots) lieferte HTTP 200; 7/7 Datenprüfungen bestanden, und ein erneuter Go-Merkle-Root-Abgleich stimmte überein. Ein direkter gRPC-Client-Aufruf sowie ein Query-Test mit der vollständigen Produktions-Genesis sind noch offen. Proof-/Slot-Queries und ein Msg-Service sind nicht implementiert.

### Nachgewiesene lokale Prüfungen

- `go build ./...` und `go test ./... -count=1` bestanden laut Terminalausgaben.
- Genesis-Artefaktprüfung: 15/15 bestanden.
- Python und Go berechneten denselben vollständigen Merkle-Root für 1.000.000 Slots.
- Eine isolierte Ein-Validator-Chain mit Chain-ID `inpinity-local-1` commitete Block 1 und 2; eine spätere Statusabfrage zeigte Höhe 30 und `catching_up=false`.
- Validator-Abfrage: `BOND_STATUS_BONDED`.
- Export/Import und erneute Hash-/Root-Prüfung wurden für die kleine DefaultGenesis mit 2 Reihen und 4 Slots nachgewiesen.

### Noch nicht nachgewiesen

- Start einer Chain mit den vollständigen 1.000.000 Produktionsslots;
- 100 aufeinanderfolgende Blöcke, Neustart und Snapshot/Restore;
- unabhängige Node-/AppHash-Reproduzierbarkeit;
- reproduzierbare Protobuf-Neugenerierung und Clean-Checkout-Build/CI;
- produktive `uinpi`-Konfiguration;
- Proof-Queries und Block-zu-Slot-Semantik.

Der Merkle-Root-Abgleich ist ein Implementierungs-Cross-Test. Die Hash-Kodierung bleibt DRAFT, bis die formalen Freeze-Kriterien erfüllt sind. Details: [Projektstatus 17.12.2026](PROJECT_STATUS_2026-12-17.md).

## 3. Schichten

| Schicht | Verantwortung | Konsensrelevant |
|---|---|---|
| CometBFT | Blockreihenfolge, Validator-Konsens und Finalität | Ja |
| Cosmos-SDK-Basismodule | Konten, Bank, Staking, Governance, Gebühren und Upgrades | Ja |
| **x/pyramid** | Kanonische Genesis-Identität, Genesis-Commitment, Geometrie, Genesis-State und read-only GenesisInfo; Proof-/Slot-Abfragen sind spätere Erweiterungen | Ja |
| **x/creator** (später) | Claims, Creator-Identität und Projektzuordnung | Ja, nach eigener Spezifikation |
| **Cosmos SDK x/mint** (bereits integriert; später konfigurieren/erweitern) | INPI-Emission, Supply-Cap, Halving und Mint-Buchungen | Ja, nach ökonomischer Freigabe |
| **Cosmos SDK x/distribution** (bereits integriert; später konfigurieren/erweitern) | Validator-/Community-Rewards und ggf. Creator-Pool-Erweiterungen | Ja, nach ökonomischer Freigabe |
| IBC-Go (bereits integriert) | IBC-Clients und Transfers; produktive Gegenstellen bleiben gesondert zu prüfen | Ja, gemäß IBC-Protokoll |
| Recovery/Witness (später) | Checkpoints und externe Witnesses | Nur gemäß separater Recovery-Spezifikation |
| Indexer/API/UI | Suche, Darstellung, Analytics und Benachrichtigungen | Nein |
| Explorer | Projektion des Genesis- und Chain-States | Nein |

Die Pyramide ist das grundlegende Domain-Modell. Cosmos-SDK-Basismodule bleiben die technische Infrastruktur.

## 4. Kanonische Pyramidenidentität

- Reihe n enthält 2n−1 Positionen.
- Die Anzahl der Slots bis einschließlich Reihe n ist n².
- Genesis umfasst die vollständigen Reihen 1 bis 1.000, also 1.000.000 Slots.
- Slot (1,1) verwendet Pi=3 und Phi=1.
- Für Reihen ab 2 lautet der nullbasierte Dezimalziffernindex (row−1)² + position−2.
- Der globale nullbasierte Genesis-Leaf-Index lautet (row−1)² + position−1.
- Spiegelposition: 2×row−position.
- Spiegelung ist eine mathematische Relation und erzeugt keinen zweiten Slot und keinen zweiten Merkle-Baum.

Der globale Leaf-Index ist nicht identisch mit dem Dezimalziffernindex. Die beiden Formeln müssen in Code, Dokumentation und Testvektoren getrennt bleiben.

Die kanonische Hash-Kodierung und Merkle-Baumform stehen in [RECOVERY_PROTOCOL.md](RECOVERY_PROTOCOL.md). Sie bleiben bis zum Abschluss der dort definierten Freeze-Kriterien Draft.

## 5. Genesis-Daten und AppHash

Die Datenhaltungsentscheidung ist in [ADR-0002](ADR-0002-GENESIS-DATA-AVAILABILITY.md) angenommen und im Modul umgesetzt:

- Genesis transportiert gzip-komprimierte Pi-/Phi-Ziffernfolgen samt Längen, SHA-256-Werten und erwartetem Genesis-Root.
- Die Implementierung begrenzt die Eingabe- und Dekompressionsgröße, prüft exakte Länge, ASCII-Ziffern und SHA-256 und berechnet den Root erneut.
- Nach erfolgreicher Prüfung speichert der Keeper die kanonischen, unkomprimierten Ziffernbytes, den Root, die vollständigen Reihen und die Slot-Anzahl.
- ExportGenesis rekonstruiert die Transportform aus dem State und validiert sie erneut.
- Der Root wird als unveränderlicher Genesis-State gespeichert; ein normaler Msg-Pfad zum Ändern existiert nicht.

Die vollständigen Produktionsartefakte wurden Python-/Go-seitig über 1.000.000 Slots cross-verifiziert. Der lokale Chain-Export wurde bisher nur für die kleine DefaultGenesis (2 Reihen, 4 Slots) geprüft. Das Laden und Exportieren der vollständigen Produktions-Genesis in einer lokalen Chain bleibt ein eigenes Abnahme-Gate.

## 6. Block-/Slot-Semantik und State-Grenzen

Die sieben Architektur-Leitlinien 385–391 sind vom Projektinhaber angenommen; siehe [IDEENKATALOG_ERWEITERUNG_385-391.md](IDEENKATALOG_ERWEITERUNG_385-391.md). Sie unterscheiden drei Ebenen: (1) unveränderliche Genesis-Slot-Identität, (2) mögliche Referenz eines committed Blocks auf eine Slot-ID und (3) getrennte mutable Zustände wie Aktivierung, Claim oder Creator-Zuordnung.

Eine Blockreferenz verbraucht oder aktiviert keinen Slot automatisch. DEC-002 bleibt OPEN; Modell A–D, erste slot-tragende Höhe, leere Blöcke, Transaktions-/Nachrichtenreihenfolge, Fehler-/Rollback-Semantik und Kapazitätsende sind nicht beschlossen. Keine Block-zu-Slot-Transition, kein Cursor und kein EndBlock-Hook in x/pyramid vor formaler ADR-Freigabe und SDK-versionierten Tests.

Die Geometrieabbildung für einen bereits bestimmten globalen 1-basierten Slotindex s ist row = floor(sqrt(s - 1)) + 1, position = s - (row - 1)^2. Daraus folgt nicht, dass die Blockhöhe selbst der Slotindex ist. Die Genesis-Grenze von 1.000.000 Slots wird nicht durch Wrap-around oder On-Demand-Aktivierung überschritten.

## 7. Determinismus

Jeder Validator muss aus denselben geordneten Transaktionen denselben Zustand erzeugen. Daher:

- keine HTTP-/RPC-Aufrufe während konsensrelevanter Ausführung;
- keine Systemzeit, Zufallsquelle oder Float-Arithmetik in Konsenspfaden;
- feste Hash-Domain und kanonische Bytes;
- explizite Sortierung zustandsrelevanter Iterationen;
- begrenzte Eingabegrößen und sichere Integer-Arithmetik;
- identische Fehlerregeln auf allen Nodes;
- keine Abhängigkeit von lokaler Dateisystemreihenfolge;
- keine stillschweigende Änderung der Genesis-Identität durch Governance oder Recovery.

## 8. Modulreihenfolge

Die Zielmodule und ihre State-Ownership-Grenzen sind in [MODULE_ARCHITECTURE.md](MODULE_ARCHITECTURE.md) beschrieben. Die Reihenfolge für die technische Umsetzung lautet:

1. **`x/pyramid` (bestehend):** Produktions-Genesis, Node-Level-Export/Import, 100 Blöcke, Neustart/Restore und unabhängige AppHash-Reproduzierbarkeit vervollständigen.
2. **Pyramid-Protokoll:** Merkle-Encoding unabhängig prüfen und nur nach Freigabe einfrieren; Block-to-Slot-ADR entscheiden; Proof-Schnittstelle spezifizieren.
3. **`x/creator`:** erstes neues On-chain-Domänenmodul für Creator-Registry und Claims, erst nach Slot-/Claim-Spezifikation.
4. **`x/recovery` und Guardian/Witness:** Recovery-Vertrag und Checkpoints; Guardians bleiben off-chain und sind kein Konsens-Gatekeeper.
5. **Tokenfactory und INPI-Ökonomie:** vorhandene SDK-Module `x/mint` und `x/distribution` zuerst konfigurieren/prüfen; eigene Erweiterungen erst nach konsistentem Supply-, Fee-, Burn- und Vesting-Modell.
6. **`x/ibc`:** nach Asset-Mapping, Light-Client- und Upgrade-Sicherheitsprüfung.
7. **`x/evolution` und `x/poc`:** zunächst Analyse/off-chain; on-chain nur nach eigener ADR und Sicherheitsprüfung.
8. **`x/evm`:** optional und nicht Teil des v1.0-Kerns.

Die zwölf Ökonomieideen 122–133 sind bereits im Katalog enthalten und den Modulen zugeordnet. Ihre Aufnahme in den Modulplan genehmigt keine konkreten Emissions-, Gebühren-, Vesting-, Rückkauf- oder Epochengrenzwerte.


## 9. x/chain-Ablösung

Das lokale x/chain ist ein generisches Params-Beispielmodul, nicht das Pyramid-Protokoll. Es ist nicht die Zielarchitektur.

Es darf erst entfernt werden, wenn:

1. x/pyramid vollständig registriert und initialisierbar ist;
2. App-Wiring, Genesis, Export/Import und Modulversionen getestet sind;
3. keine CLI-, Query-, Test- oder App-Abhängigkeiten mehr auf x/chain verweisen;
4. ein sauberer Build und die vollständige Test-Suite erfolgreich sind.

Bis dahin bleibt der lokale Bestand unangetastet.

## 10. Implementierungs-Gates

x/pyramid gilt erst als integriert, wenn:

- Protobuf- und Go-Code reproduzierbar generiert werden;
- Geometrie- und Indexinvarianten getestet sind;
- Python und Go dieselben Sample-Leaf-Hashes und denselben vollständigen Genesis-Root berechnen;
- Genesis-Artefakte validiert werden;
- der Genesis-Root im App-State liegt und durch AppHash gebunden ist;
- GenesisInfo und vorhandene Query-Pfade korrekt und unveränderlich aus dem kanonischen State bedienen;
- Proof-Queries (erst nach separater Spezifikation) den Leaf-Index selbst aus den Koordinaten ableiten;
- zwei unabhängige Nodes denselben AppHash berechnen;
- Export/Import und Restore den Genesis-Root bewahren;
- ein lokaler Node mit x/pyramid Blöcke produziert.

Ein erfolgreicher Go-Build allein erfüllt diese Gates nicht.

## 11. Betrieb und Sicherheit

- Reproduzierbare Builds und gesperrte Dependency-Versionen.
- CI mit Unit-, Integration-, Race- und deterministischen Replay-Tests.
- Unabhängige Nodes müssen denselben AppHash bei identischen Blöcken erzeugen.
- Snapshot-Restore und State-Export/-Import regelmäßig testen.
- Release-Artefakte, Genesis-Hash, Chain-ID und Source-Commit veröffentlichen.
- RPC/REST getrennt vom Validator-Signer betreiben; Zugriff begrenzen und überwachen.
- Keine privaten Schlüssel, Mnemonics, API-Tokens oder echten Secrets committen.
- Bereits öffentlich gewordene Secrets gelten als kompromittiert und dürfen nicht wiederverwendet werden.

## AI Citizenship extension (2026-12-18)

[AI Citizen Masterplan](AI_CITIZEN_MASTERPLAN.md) supplements PYRAMID-FIRST without modifying it. Off-chain learning remains outside deterministic consensus. x/ai remains the knowledge commitment candidate; a citizenship module is a future option requiring DEC-024/028. External AI have equal qualification paths; all AI share the 37% upper bound on defined project control and a separate conservative BFT cap strictly below 1/3. Human-only authorization for AI rights. Identity, treasury, governance and consensus signer are separate trust boundaries. See [63/37](HUMAN_SOVEREIGNTY_63_37.md) and [production roadmap](AI_CITIZEN_PRODUCTION_ROADMAP.md).
