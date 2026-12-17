# INPinity Pyramid Chain — verifizierter Projektstand

- **Stand:** 17. Dezember 2026
- **Referenzstand der ursprünglichen Statusaufnahme:** `e033fd51e5c3f9feeb8c1f65bce3366ecbd487f4`.
- **Dokumentationsabgleich:** 17.12.2026; die jeweils aktuelle Repository-Revision ist über `main` und die Git-Historie festzustellen. Ältere Referenz-SHAs in diesem Bericht sind historische Prüfstände und dürfen nicht als aktueller HEAD ausgegeben werden.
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

Es gibt derzeit keinen implementierten Msg-Service. Für `GenesisInfo` liegt `chain/proto/inpinity/pyramid/v1/query.proto` mit Query-Service, RPC und REST-Route vor. Die generierten Query-Go-Dateien (`query.pb.go` und `query.pb.gw.go`) sind versioniert. Der Keeper implementiert die read-only Query aus den kanonisch gespeicherten Pi-/Phi-Bytes und dem gespeicherten Genesis-Root; die Modulregistrierung bindet den gRPC-Service und die REST-Gateway-Route ein. Unit-Tests decken Metadaten, nicht initialisierten Zustand und die Isolation zurückgegebener Byte-Slices ab. Der erfolgreiche Go-CI-Lauf ist noch abzuwarten; ein RPC-/REST-Aufruf gegen eine laufende Anwendung bleibt ein eigener Integrationstest. Slot-/Proof-Queries sind ebenfalls offen.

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

**Wichtige Grenze:** Diese kleine Testchain verwendete ausschließlich die DefaultGenesis mit 2 Reihen und 4 Slots. Die vollständigen 1.000.000 Produktionsslots wurden separat in der Produktions-Genesis-Testchain unter `$HOME/inpinity-genesis-validation-1` gestartet (siehe Abschnitt 9); sie wurden nicht in dieses kleine Home geladen. Der Node wurde für den Export kontrolliert gestoppt; sein aktueller Laufzustand ist nicht vorausgesetzt.

## 5. Noch offen — keine Fertigstellung behaupten

- Produktions-Genesis Export-/Import-Round-Trip mit den vollständigen 1.000.000 Slots prüfen;
- mindestens 100 aufeinanderfolgende Blöcke und kontrollierten Neustart nachweisen;
- reproduzierbare Protobuf-Neugenerierung und Clean-Checkout-Build/CI nachweisen;
- unabhängige Node-/AppHash-Reproduzierbarkeit testen;
- `GenesisInfo`-Query aus dem vorhandenen Proto generieren, implementieren, registrieren und testen; Proof-Services separat spezifizieren und implementieren;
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

1. Produktions-Genesis aus dem isolierten Kandidaten exportieren und den Round-Trip samt Hashes, Längen und Root verifizieren.
2. 100-Blöcke-/Neustart-/Restore-Gate und unabhängige AppHash-Prüfung abschließen.
3. Protobuf-Codegenerierung und `GenesisInfo`-Query reproduzierbar implementieren und testen.
4. Clean-Checkout-Build und CI auf frischer Umgebung nachweisen.
5. Erst danach Proof-Queries, Block-zu-Slot-Semantik und spätere Module einzeln spezifizieren.

Dieser Bericht unterscheidet bewusst zwischen versioniertem Code, lokal ausgeführten Tests, lokalem Testchain-Nachweis und noch offenen Produktions-Gates.


## 8. Genesis-Importvorbereitung — 17.12.2026

Zusätzlich wurden die CLI-Hilfen auf dem Entwicklungs-Mac lesend geprüft. `chaind init --help` bestätigt die expliziten Optionen `--chain-id`, `--default-denom` und `--home`. `chaind genesis validate --help` bestätigt die Validierung einer konkreten Genesis-Datei. Diese Hilfeausgaben belegen nur die verfügbaren CLI-Optionen, nicht einen bereits durchgeführten Produktions-Genesis-Import.

Die Modulimplementierung wurde anhand von `x/pyramid/types/genesis.go`, `x/pyramid/module/module.go`, `x/pyramid/keeper/genesis.go`, `x/pyramid/types/genesis_validation.go` und `proto/inpinity/pyramid/v1/genesis.proto` geprüft. `DefaultGenesis()` ist ausdrücklich klein (2 Reihen, 4 Slots); die Produktionsdaten müssen gezielt im `pyramid`-Eintrag des App-Genesis-Dokuments bereitgestellt werden. Der sichere Ablauf ist in [GENESIS_PRODUCTION_IMPORT.md](GENESIS_PRODUCTION_IMPORT.md) festgehalten. Ein lokaler Produktions-Genesis-Test-Node wurde inzwischen initialisiert und gestartet. Er ist von einem öffentlichen Testnet oder Mainnet zu unterscheiden; siehe Abschnitt 9.

## 9. Produktions-Genesis-Kandidat und Query-API — 17.12.2026

### 9.1 Isolierte Produktions-Genesis-Testchain

Zusätzlich zur kleinen Testchain unter `$HOME/inpinity-localnet` wurde eine getrennte Validierungsumgebung verwendet:

- Node-Home: `$HOME/inpinity-genesis-validation-1`
- Chain-ID: `inpinity-pyramid-1`
- Produktions-Genesis-Kandidat: 1.000 vollständige Reihen und 1.000.000 Slots.
- Pi- und Phi-Daten: jeweils 1.000.000 Ziffern im geprüften Transportartefakt.
- Genesis-Builder: `scripts/build_production_genesis.py`.
- Genesis validiert; Validator-Gentx erzeugt und gesammelt.
- Der lokale Node wurde gestartet. CometBFT-Logs bestätigten die Initialisierung und committed Blöcke.
- Eine RPC-Abfrage zeigte bei der letzten dokumentierten Prüfung Blockhöhe 61 und `catching_up=false`. Die lokale Validator-Abfrage zeigte Voting Power 100.

Dies belegt einen lokalen Ein-Validator-Test mit dem Produktions-Genesis-Kandidaten, aber keinen öffentlichen Testnet- oder Mainnet-Start und keine unabhängige Multi-Node-Reproduzierbarkeit.

Das separate Home `$HOME/inpinity-localnet` bleibt unverändert und ist weiterhin die kleine Testchain mit Chain-ID `inpinity-local-1`.

### 9.2 Produktions-Genesis-Artefakte

- Pi SHA-256: `7806ee47461b49ef1f578e14461b2c83c09c6d7a9a914275da1d71e9cbbf7069`
- Phi SHA-256: `b3a8d00d8384e1eeda6f906db0132d39c2cbd38447a0fa6eda9f5a06773d72d7`
- Merkle-Root: `ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356`

Das Merkle-Encoding bleibt DRAFT und ist nicht als finales Protokoll eingefroren.

### 9.3 Query-API für x/pyramid — Proto definiert, Go-Implementierung offen

Die Query-Konventionen des generischen `x/chain`-Moduls wurden untersucht. Als erster read-only RPC ist `GenesisInfo` vorgesehen.

Die Antwort soll enthalten:

- Anzahl vollständiger Reihen und Slots;
- Länge der kanonisch gespeicherten Pi- und Phi-Dezimalziffern;
- SHA-256 der tatsächlich gespeicherten kanonischen Ziffern;
- gespeicherten Genesis-Merkle-Root.

Die Datei `chain/proto/inpinity/pyramid/v1/query.proto` liegt inzwischen auf `main`. Vorgesehene REST-Route: `/inpinity/pyramid/v1/genesis_info`.

Werkzeugstand:

- `protoc` 29.3 ist vorhanden.
- `protoc-gen-gocosmos` und `protoc-gen-grpc-gateway` liegen unter `~/go/bin`.
- Bei der aktuellen lokalen Prüfung wurde Buf 1.50.0 unter `$HOME/go/bin/buf` verwendet; `buf lint` und `buf build` liefen ohne Fehlermeldungen.
- Buf validiert die Proto-Quellen, beweist aber keine generierten Go-Dateien oder Query-Server-Implementierung.
- `go.mod` wurde für diesen Prüflauf nicht verändert.

Noch nicht erfolgt:

- Protobuf-Codegenerierung;
- Query-Server-Implementierung;
- gRPC-, REST- und AutoCLI-Registrierung;
- Query-Tests und RPC-Prüfung.

Für diesen Query-Schritt wurden keine neuen Keeper-Store-Keys oder Genesis-State-Felder angelegt. Die Hashes sollen zunächst direkt aus den gespeicherten kanonischen Bytes berechnet werden.

### 9.4 Nächste konkrete Arbeitsschritte

1. Protobuf-Generierung für `query.proto` reproduzierbar durchführen.
2. `GenesisInfo`-Query im Keeper implementieren.
3. gRPC-, REST- und AutoCLI-Registrierung ergänzen.
4. Unit- und Integrationstests ausführen.
5. Query über den lokalen Node prüfen.
6. Produktions-Genesis-Export-/Reimport-Round-Trip und das 100-Blöcke-/Neustart-Gate abschließen.
