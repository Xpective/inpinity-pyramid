# INPinity Pyramid Chain — verifizierter Projektstand

> [Stand 20.12.2026 · Betrieb](PROJECT_STATUS_2026-12-20.md#betrieb)

- **Dokumentationsstand:** 17. Dezember 2026
- **Branch:** `main`
- **Zweck:** Sachlicher Statusbericht. Historische Referenz-SHAs und frühere Prüfstände bleiben als solche gekennzeichnet; der aktuelle Repository-Stand ist über `main` und die Git-Historie festzustellen.
- **Arbeitsregel:** Dieser Bericht unterscheidet zwischen versioniertem Code, lokal ausgeführten Prüfungen, kleinem Integrationstest, Produktions-Genesis-Test und noch offenen Produktions-Gates.

## 1. Im Repository versioniert

- Dokumentations-Erweiterung 385–391: sieben Architektur-Leitlinien vom Projektinhaber angenommen; der Katalogbestand 1–391 ist in sechs nummerierten Quelldokumenten verzeichnet. Das vollständige domänenweise Audit bleibt offen.
- Letzter bestätigter Code-/Tooling-Commit vor dieser Dokumentationspflege: d0e1b0d (test(pyramid): harden genesis audit tooling). Der lokale Dokumentationsstand wurde auf `main` bis Commit 9087d63 synchronisiert.
- Die nach dem Pull ausgeführten lokalen Python-/Go-Prüfungen sind in Abschnitt 3 festgehalten; sie werden nicht mit CI- oder Produktionsnachweisen gleichgesetzt.

Der Cosmos-SDK-Anwendungsquellbaum liegt unter `chain/` im GitHub-Repository.

Festgehaltene Versionen:
- Cosmos SDK v0.55.2
- CometBFT v0.40.1
- IBC-Go v11.2.0
- Go-Direktive: 1.26.11
- lokale Entwicklungsumgebung laut Terminalausgabe: Go 1.27.4, macOS Intel

Die verbindliche Chain-Arbeitsstruktur ist `chain/`. Beide derzeit vorhandenen Custom-Module liegen unter `chain/x/`; die noch aktive Einbindung von `x/chain` ist in [CHAIN_MODULE_INVENTORY.md](CHAIN_MODULE_INVENTORY.md) dokumentiert.

## 2. x/pyramid — implementiert und in die App integriert

Vorhanden sind:
- Cosmos-SDK-Modulregistrierung über Depinject und App-Konfiguration;
- Pyramid-Keeper mit Speicherung der kanonischen Pi-/Phi-Ziffern, Genesis-Root, Reihen und Slot-Anzahl;
- Genesis-Validierung mit Schema-, Geometrie-, Längen-, Größen-, SHA-256-, ASCII-Ziffern- und Merkle-Root-Prüfung;
- DefaultGenesis mit 2 vollständigen Reihen und 4 Slots für lokale SDK-Tests;
- ExportGenesis, das die kanonischen State-Daten wieder als Genesis-Transportdaten ausgibt und erneut validiert;
- Schutz vor einer zweiten Genesis-Initialisierung;
- x/pyramid wird vor x/chain in der App-Genesis-Reihenfolge initialisiert.

Es gibt derzeit keinen implementierten Msg-Service. Der read-only RPC `GenesisInfo` ist dagegen definiert, implementiert, registriert und durch Unit-Tests abgedeckt:
- Proto-Definition in `chain/proto/inpinity/pyramid/v1/query.proto`;
- generierte Query-Go-Dateien sind versioniert;
- Keeper-Query liest die kanonisch gespeicherten Pi-/Phi-Bytes und den gespeicherten Genesis-Root;
- SHA-256 wird über die gespeicherten unkomprimierten Ziffernbytes berechnet;
- gRPC Query-Service und REST-Gateway-Route sind im Modul registriert;
- REST-Route: `/inpinity/pyramid/v1/genesis_info`.

Die Unit-Tests decken Metadaten, nicht initialisierten Zustand und die Isolation zurückgegebener Byte-Slices ab. Ein REST-Aufruf gegen eine laufende lokale Anwendung wurde erfolgreich ausgeführt (siehe Abschnitt 10). Ein separater direkter gRPC-Client-Aufruf, etwa mit grpcurl, wurde nicht durchgeführt. Slot-/Proof-Queries sind weiterhin offen.

## 3. Nachgewiesene lokale Prüfungen

Laut den ausgeführten Terminal- und CI-Prüfungen sowie den lokalen Prüfungen nach Synchronisierung auf `main` (Commit `9087d63`, 17.12.2026):
- Python-Test-Suite: `python3 -m unittest discover -s scripts -p 'test_*.py' -v` — 29/29 Tests bestanden.
- `python3 scripts/verify_genesis.py` — 15/15 Integritätsprüfungen bestanden.
- `python3 scripts/preflight.py --chain-id inpinity-audit-test-1 --merkle-spec-id draft-merkle-v1` — `status: PASS`; Merkle-Status ausdrücklich `DRAFT_NOT_FROZEN`.
- `GOMAXPROCS=2 go test ./... -count=1` — alle Pakete erfolgreich.
- `GOMAXPROCS=2 go vet ./...` — ohne gemeldete Fehler.
- `GOMAXPROCS=2 go build ./...` — erfolgreich.

Frühere fokussierte Prüfungen:
- `go test -mod=readonly -count=1 -timeout 10m ./x/pyramid/keeper ./x/pyramid/module` lief erfolgreich;
- `go vet -mod=readonly ./x/pyramid/...` lief ohne gemeldete Fehler;
- `go build -mod=readonly -o /tmp/inpinity-chaind-check ./cmd/chaind` lief erfolgreich;
- GitHub Actions `repository-checks` und `go-ci` für den dokumentierten Stand liefen erfolgreich (Run-IDs: `50089860679` und `50089860550`);
- Python-Genesis-Artefaktprüfung: 15/15 Prüfungen bestanden;
- vollständiger Python-/Go-Merkle-Abgleich über 1.000.000 Slots: beide Implementierungen lieferten `ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356`;
- die fünf Dateien unter `artifacts/genesis/` waren im Git-Index versioniert und lokal vorhanden.

Der Merkle-Root und die Leaf-/Padding-/Internal-Encoding-Regeln bleiben trotzdem **DRAFT — NOT FROZEN**. Übereinstimmung zweier Implementierungen und erfolgreiche Testvektoren sind wichtige Nachweise, aber noch kein formaler Protokoll-Freeze.

## 4. Kleine lokale Ein-Validator-Testchain

Eine frühere isolierte Testumgebung unter `$HOME/inpinity-localnet` verwendete die DefaultGenesis mit 2 Reihen und 4 Slots. Frühere Prüfungen bestätigten dort einen Validator, committed Blöcke und den exportierten Pyramid-State.

**Wichtige Grenze:** Diese Umgebung ist von der späteren Testumgebung unter `/tmp/inpinity-genesisinfo-localnet` und von der Produktions-Genesis-Testchain unter `$HOME/inpinity-genesis-validation-1` getrennt. Keine dieser Umgebungen darf miteinander verwechselt oder ohne ausdrückliche Freigabe überschrieben werden.

## 5. Noch offen — keine Fertigstellung behaupten

- Produktions-Genesis Export-/Import-Round-Trip mit den vollständigen 1.000.000 Slots erneut und reproduzierbar prüfen;
- mindestens 100 aufeinanderfolgende Blöcke und kontrollierten Neustart nachweisen;
- unabhängige Node-/AppHash-Reproduzierbarkeit testen;
- reproduzierbare Protobuf-Neugenerierung und Clean-Checkout-Build/CI nachweisen;
- direkter gRPC-Client-Aufruf separat testen; der REST-Gateway-Aufruf ist bereits nachgewiesen;
- Slot-/Proof-Queries spezifizieren und implementieren;
- DEC-002 bleibt OPEN: sieben Architektur-Leitlinien 385–391 sind angenommen, aber Modell A–D, Startblock, Referenz-vs.-Verbrauch und Transition sind nicht entschieden;
- Merkle-Encoding nach Review und vollständigen Testvektoren formal einfrieren;
- native `uinpi`-Denomination sowie Bank-, Staking-, Gebühren- und Mint-Genesis abstimmen;
- `x/chain` erst nach vollständiger Ablösung und Prüfung seiner Abhängigkeiten entfernen.

## 6. Verbindliche Grenzen

- PYRAMID-FIRST bleibt die bestätigte Architektur.
- v1.0 umfasst einen kanonischen Genesis-Merkle-Baum und genau 1.000.000 Genesis-Slots.
- Genesis-Slot-ID, Blockreferenz und mutable Slot-State sind getrennte Ebenen.
- Keine Slot-Wiederverwendung, kein Wrap-around und keine On-Demand-Erweiterung über Slot 1.000.000 in v1.0.
- Keine On-Demand-Aktivierung über diese Slots in v1.0.
- Guardians bleiben Off-chain; kein Guardian-Gatekeeper im Konsenspfad.
- Keine Tokenomics-, Creator-, Claim-, Vesting- oder Achsenrechte implementieren, solange die zugehörigen offenen Entscheidungen nicht ausdrücklich geschlossen sind.
- Keine privaten Schlüssel, Mnemonics, Validator-Homes, Passwörter oder lokalen Datenbanken ins Repository übernehmen.
- `stake` ist derzeit nur die lokale Test-Denomination, keine freigegebene INPI-Produktionskonfiguration.
- Das kleine DefaultGenesis-Integrationstesting ist kein Produktions-Genesis-Nachweis.

## 7. Nächste technische Reihenfolge

1. Produktions-Genesis aus dem isolierten Kandidaten exportieren und den Round-Trip samt Hashes, Längen und Root verifizieren.
2. 100-Blöcke-/Neustart-/Restore-Gate und unabhängige AppHash-Prüfung abschließen.
3. Protobuf-Codegenerierung und Query-Generierung reproduzierbar aus einem Clean Checkout nachweisen.
4. Direkten gRPC-Client-Aufruf und REST-Gateway-Verhalten getrennt dokumentieren.
5. Clean-Checkout-Build und CI auf frischer Umgebung nachweisen.
6. Erst danach Proof-Queries, Block-zu-Slot-Semantik und spätere Module einzeln spezifizieren.

## 8. Genesis-Importvorbereitung

Die CLI-Hilfen wurden lesend geprüft. `chaind init --help` bestätigt die expliziten Optionen `--chain-id`, `--default-denom` und `--home`. `chaind genesis validate --help` bestätigt die Validierung einer konkreten Genesis-Datei. Diese Hilfeausgaben belegen nur die verfügbaren CLI-Optionen, nicht einen Produktions-Genesis-Import.

Die Modulimplementierung wurde anhand von `x/pyramid/types/genesis.go`, `x/pyramid/module/module.go`, `x/pyramid/keeper/genesis.go`, `x/pyramid/types/genesis_validation.go` und `proto/inpinity/pyramid/v1/genesis.proto` geprüft. `DefaultGenesis()` ist ausdrücklich klein (2 Reihen, 4 Slots); die Produktionsdaten müssen gezielt im `pyramid`-Eintrag des App-Genesis-Dokuments bereitgestellt werden. Der sichere Ablauf ist in [GENESIS_PRODUCTION_IMPORT.md](GENESIS_PRODUCTION_IMPORT.md) festgehalten.

## 9. Produktions-Genesis-Kandidat

### 9.1 Isolierte Produktions-Genesis-Testchain

Zusätzlich zur kleinen Testchain wurde eine getrennte Validierungsumgebung verwendet:

- Node-Home: `$HOME/inpinity-genesis-validation-1`
- Chain-ID: `inpinity-pyramid-1`
- Produktions-Genesis-Kandidat: 1.000 vollständige Reihen und 1.000.000 Slots.
- Pi- und Phi-Daten: jeweils 1.000.000 Ziffern im geprüften Transportartefakt.
- Genesis-Builder: `scripts/build_production_genesis.py`.
- Genesis validiert; Validator-Gentx erzeugt und gesammelt.
- Der lokale Node wurde gestartet. CometBFT-Logs bestätigten die Initialisierung und committed Blöcke.
- Eine frühere RPC-Abfrage zeigte Blockhöhe 61 und `catching_up=false`; die lokale Validator-Abfrage zeigte Voting Power 100.

Dies belegt einen lokalen Ein-Validator-Test mit dem Produktions-Genesis-Kandidaten, aber keinen öffentlichen Testnet- oder Mainnet-Start und keine unabhängige Multi-Node-Reproduzierbarkeit.

Das separate Home `$HOME/inpinity-localnet` bleibt eine kleine Testchain mit Chain-ID `inpinity-local-1`. Beide Homes sind getrennt und dürfen nicht überschrieben werden.

### 9.2 Produktions-Genesis-Artefakte

- Pi SHA-256: `7806ee47461b49ef1f578e14461b2c83c09c6d7a9a914275da1d71e9cbbf7069`
- Phi SHA-256: `b3a8d00d8384e1eeda6f906db0132d39c2cbd38447a0fa6eda9f5a06773d72d7`
- Merkle-Root: `ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356`

Das Merkle-Encoding bleibt DRAFT und ist nicht als finales Protokoll eingefroren.

## 10. GenesisInfo — lokaler REST- und Datenintegritätstest

Am 17.12.2026 wurde eine zusätzliche, isolierte Testumgebung unter `/tmp/inpinity-genesisinfo-localnet` angelegt. Sie ist nicht identisch mit den Homes unter `$HOME` und liegt außerhalb des Repositorys.

Testparameter und Beobachtungen:
- Chain-ID: `inpi-genesisinfo-local-1`;
- Testdaten aus der kleinen DefaultGenesis: 2 vollständige Reihen, 4 Slots;
- Pi-Ziffern: `141`; Phi-Ziffern: `618`;
- Validator-Gentx wurde erzeugt und gesammelt; die Genesis-Datei wurde mit `chaind genesis validate` als gültig bestätigt;
- Node startete mit CometBFT, gRPC und REST-API; REST lauschte lokal auf `127.0.0.1:1317`;
- CometBFT-RPC-Status meldete später Blockhöhe 88 und `catching_up=false`;
- `GET /inpinity/pyramid/v1/genesis_info` lieferte HTTP 200 und die erwarteten Felder.

Unabhängige Integritätsprüfungen anhand der Genesis-Transportdaten und der REST-Antwort:
- Pi SHA-256 gegen Genesis: PASS;
- Pi SHA-256 gegen API: PASS;
- Pi-Länge gegen API: PASS;
- Phi SHA-256 gegen Genesis: PASS;
- Phi SHA-256 gegen API: PASS;
- Phi-Länge gegen API: PASS;
- gespeicherter Genesis-Merkle-Root gegen API: PASS;
- Ergebnis: 7/7 Prüfungen bestanden.

Anschließend wurden Pi und Phi aus den Base64-/Gzip-Transportdaten der Genesis erneut entpackt und mit der Go-Funktion `merkle.GenesisRoot` neu verarbeitet. Bei 4 Slots ergab sich:

```text
Berechneter Root: d0ae3871b486e09f4473d4d38f1dec15a112d2ee72e2c23134a500425903b3c0
Genesis Root:     d0ae3871b486e09f4473d4d38f1dec15a112d2ee72e2c23134a500425903b3c0
Genesis stimmt:   true
```

Der unabhängig berechnete 32-Byte-Root stimmt bytegenau mit dem Genesis-Root überein. Zusammen mit dem erfolgreichen REST-Aufruf belegt dies den Query-Pfad über das REST-Gateway und die Datenkonsistenz für diese kleine Test-Genesis.

**Grenzen dieses Nachweises:**
- Der Test verwendet nur 4 Slots und ist kein Produktionsdatensatz-Test.
- Der Root wurde mit der projektinternen Go-Merkle-Implementierung neu berechnet; es ist keine unabhängige zweite Implementierung des Algorithmus.
- Der REST-Aufruf verwendet den registrierten gRPC-Gateway-Pfad. Ein separater direkter gRPC-Client-Aufruf wurde nicht ausgeführt.
- Der Vergleich des API-Roots mit dem neu berechneten Root ist für diesen Test durch die übereinstimmenden Bytes belegt; er friert das Merkle-Protokoll nicht formal ein.

Die Testumgebung unter `/tmp/inpinity-genesisinfo-localnet` ist temporär und nicht zu committen. Der Node lief bei der letzten Statusprüfung; vor dem Beenden ist im Start-Terminal kontrolliert `Ctrl+C` zu verwenden. Keine anderen lokalen Node-Homes verändern.

Dieser Bericht unterscheidet bewusst zwischen versioniertem Code, Unit-/CI-Prüfungen, kleinem REST-Integrationstest und Produktions-Gates.
