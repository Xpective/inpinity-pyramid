# INPinity Pyramid Chain — verifizierter Projektstand

- **Stand:** 17. Dezember 2026
- **Referenzstand:** `main` bei Commit `0b64e6d2f74fb84672ea4738d78dd9604ba7e47c` (vor den nachfolgenden Dokumentationskorrekturen auf einem separaten Arbeitsbranch).
- **Letzter bestätigter Integrations-Commit:** `9b1604e` — `Integrate Pyramid module into Cosmos SDK app`
- **Zweck:** Sachlicher Statusbericht. Er ersetzt ältere Statusangaben, die noch von einem nicht versionierten Scaffold oder einem nicht integrierten `x/pyramid` ausgehen.

## 1. Im Repository versioniert

Der vollständige Cosmos-SDK-Anwendungsquellbaum liegt jetzt unter `chain/` im GitHub-Repository. Der lokale Entwicklungsstand wurde auf `main` integriert.

Festgehaltene Versionen:
- Cosmos SDK v0.55.2
- CometBFT v0.40.1
- IBC-Go v11.2.0
- Go-Direktive: 1.26.11
- lokale Entwicklungsumgebung laut Terminalausgabe: Go 1.27.4, macOS Intel

## 2. x/pyramid — implementiert und in die App integriert

Vorhanden sind:
- Cosmos-SDK-Modulregistrierung über Depinject und App-Konfiguration;
- Pyramid-Keeper mit Speicherung der kanonischen Pi-/Phi-Ziffern, Genesis-Root, Reihen und Slot-Anzahl;
- Genesis-Validierung mit Schema-, Geometrie-, Längen-, Größen-, SHA-256-, ASCII-Ziffern- und Merkle-Root-Prüfung;
- DefaultGenesis mit 2 vollständigen Reihen und 4 Slots für lokale SDK-Tests;
- ExportGenesis, das die kanonischen State-Daten wieder als Genesis-Transportdaten ausgibt und erneut validiert;
- Schutz vor einer zweiten Genesis-Initialisierung;
- x/pyramid wird vor x/chain in der App-Genesis-Reihenfolge initialisiert.

Es gibt derzeit absichtlich **keine erfundenen Msg- oder Query-Services**. Insbesondere sind öffentliche Slot-/Proof-Queries noch nicht implementiert.

## 3. Nachgewiesene lokale Prüfungen

Laut den vom Entwickler ausgeführten Terminalbefehlen:
- `go build ./...` war in einem früheren lokalen Durchlauf erfolgreich;
- am 17.12.2026 lief `go test ./... -count=1` unter Go 1.27.4 (darwin/amd64) erneut erfolgreich: sieben Pakete mit Tests meldeten `ok`; sechs Pakete meldeten `[no test files]`;
- `git status --short --branch` zeigte vor Beginn der neuen Dokumentationsarbeiten `main...origin/main` ohne Änderungen;
- `git diff --check` war vor Beginn der neuen Dokumentationsarbeiten ohne Beanstandung;
- Python-Genesis-Artefaktprüfung: 15/15 Prüfungen bestanden;
- vollständiger Python-/Go-Merkle-Abgleich über 1.000.000 Slots: beide Implementierungen lieferten `ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356`;
- die fünf Dateien unter `artifacts/genesis/` waren im Git-Index versioniert und lokal vorhanden.

Der Merkle-Root und die Leaf-/Padding-/Internal-Encoding-Regeln bleiben trotzdem **DRAFT — NOT FROZEN**. Übereinstimmung zweier Implementierungen ist ein wichtiger Test, aber noch kein formaler Protokoll-Freeze.

## 4. Lokale Ein-Validator-Testchain

Die isolierte Testumgebung liegt außerhalb des Repositorys unter `$HOME/inpinity-localnet`; sie darf nicht committet werden.

Nachgewiesen wurden:
- Chain-ID: `inpinity-local-1`;
- Validator wurde als `BOND_STATUS_BONDED` abgefragt;
- CometBFT hat Block 1 und Block 2 nachweislich finalisiert und committed;
- eine Statusabfrage zeigte später Blockhöhe 30 und `catching_up=false`;
- ExportGenesis enthielt den Pyramid-State;
- die exportierten kleinen Testdaten Pi `141` und Phi `618`, beide SHA-256-Werte und der 4-Slot-Merkle-Root wurden unabhängig erneut geprüft und stimmten überein.

**Wichtige Grenze:** Diese Testchain verwendete die kleine DefaultGenesis mit 2 Reihen und 4 Slots. Die vollständigen 1.000.000 Produktionsslots wurden Python/Go-seitig cross-verifiziert, aber noch nicht in diese lokale Chain geladen und dort gestartet. Der Node wurde für den Export kontrolliert gestoppt; sein aktueller Laufzustand ist nicht vorausgesetzt.

## 5. Noch offen — keine Fertigstellung behaupten

- Produktions-Genesis mit 1.000.000 Slots in einem separaten, isolierten Node-Home erzeugen, validieren und starten;
- Export → erneute Genesis → InitGenesis mit den vollständigen Produktionsdaten prüfen;
- mindestens 100 aufeinanderfolgende Blöcke und kontrollierten Neustart nachweisen;
- reproduzierbare Protobuf-Neugenerierung und Clean-Checkout-Build/CI nachweisen;
- unabhängige Node-/AppHash-Reproduzierbarkeit testen;
- Query- und Proof-Services spezifizieren und implementieren;
- Block-zu-Slot-Semantik entscheiden;
- Merkle-Encoding nach Review und vollständigen Testvektoren formal einfrieren;
- native `uinpi`-Denomination sowie Bank-, Staking-, Gebühren- und Mint-Genesis abstimmen;
- `x/chain` erst nach vollständiger Ablösung und Prüfung seiner Abhängigkeiten entfernen.

## 6. Verbindliche Grenzen

- PYRAMID-FIRST bleibt die bestätigte Architektur.
- v1.0 umfasst einen kanonischen Genesis-Merkle-Baum und genau 1.000.000 Genesis-Slots.
- Keine On-Demand-Aktivierung über diese Slots in v1.0.
- Guardians bleiben Off-chain; kein Guardian-Gatekeeper im Konsenspfad.
- Keine Tokenomics-, Creator-, Claim-, Vesting- oder Achsenrechte implementieren, solange die zugehörigen offenen Entscheidungen nicht ausdrücklich geschlossen sind.
- Keine privaten Schlüssel, Mnemonics, Validator-Homes, Passwörter oder lokalen Datenbanken ins Repository übernehmen.
- `stake` ist derzeit nur die lokale Test-Denomination, keine freigegebene INPI-Produktionskonfiguration.

## 7. Nächste technische Reihenfolge

1. Produktions-Genesis-Transport aus den bereits geprüften Artefakten in ein **neues** isoliertes Node-Home einbringen.
2. Genesis validieren, initialisieren und den Start mit vollständigen 1.000.000 Slots prüfen.
3. Produktions-Genesis exportieren und den Round-Trip samt Hashes und Root verifizieren.
4. 100-Blöcke-/Neustart-/Restore-Gate und unabhängige AppHash-Prüfung abschließen.
5. Protobuf-Generierung, Clean-Checkout-Build und CI reproduzierbar machen.
6. Erst danach Proof-Queries, Block-zu-Slot-Semantik und spätere Module einzeln spezifizieren.

Dieser Bericht unterscheidet bewusst zwischen versioniertem Code, lokal ausgeführten Tests, lokalem Testchain-Nachweis und noch offenen Produktions-Gates.


## 8. Genesis-Importvorbereitung — 17.12.2026

Zusätzlich wurden die CLI-Hilfen auf dem Entwicklungs-Mac lesend geprüft. `chaind init --help` bestätigt die expliziten Optionen `--chain-id`, `--default-denom` und `--home`. `chaind genesis validate --help` bestätigt die Validierung einer konkreten Genesis-Datei. Diese Hilfeausgaben belegen nur die verfügbaren CLI-Optionen, nicht einen bereits durchgeführten Produktions-Genesis-Import.

Die Modulimplementierung wurde anhand von `x/pyramid/types/genesis.go`, `x/pyramid/module/module.go`, `x/pyramid/keeper/genesis.go`, `x/pyramid/types/genesis_validation.go` und `proto/inpinity/pyramid/v1/genesis.proto` geprüft. `DefaultGenesis()` ist ausdrücklich klein (2 Reihen, 4 Slots); die Produktionsdaten müssen gezielt im `pyramid`-Eintrag des App-Genesis-Dokuments bereitgestellt werden. Der sichere Ablauf ist in [GENESIS_PRODUCTION_IMPORT.md](GENESIS_PRODUCTION_IMPORT.md) festgehalten. Ein Produktions-Node wurde noch nicht initialisiert oder gestartet.
