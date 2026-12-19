# INPinity Cosmos-SDK-Chain

> [Stand 20.12.2026 · Testchain](../docs/PROJECT_STATUS_2026-12-20.md#testchain)

Der kanonische Cosmos-SDK-Anwendungsquellbaum liegt in diesem Verzeichnis. Das Repository wird auf dem Branch `main` entwickelt. Das Modul `x/pyramid` ist in der App registriert; das generische `x/chain`-Modul bleibt bis zu einer gesonderten Ablösungsentscheidung bestehen.

## Voraussetzungen

- Go gemäß `go.mod` (aktuelle Direktive: 1.26.11; lokal wurde Go 1.27.4 verwendet).
- Buf für Proto-Prüfungen; die zuletzt dokumentierte lokale Prüfung verwendete Buf 1.50.0.
- Python-Abhängigkeiten für Genesis-Artefaktprüfungen stehen in der Repository-Root-`requirements.txt`.

## Lokale Prüfungen

Aus dem Verzeichnis `chain/`:

```bash
go test -mod=readonly ./... -count=1
go vet -mod=readonly ./...
$HOME/go/bin/buf lint
$HOME/go/bin/buf build
```

Die Buf-Befehle prüfen Proto-Quellen. Sie generieren keine Go-Dateien und beweisen keine Query-Server-Implementierung.

## Quellstruktur

- `app/` — Cosmos-SDK-App, Modulregistrierung und App-Konfiguration.
- `cmd/chaind/` — Node-CLI.
- `x/pyramid/` — kanonischer Pyramid-Genesis-State, Keeper, Validierung und Export/Import.
- `x/chain/` — generisches Modul; Ablösung ist noch nicht freigegeben.
- `proto/inpinity/pyramid/v1/` — Pyramid-Protobuf-Definitionen.

## Aktueller Query-Status

Die Read-only-RPCs `GenesisInfo` und `Digits` sind implementiert:

- Proto-Definition: `proto/inpinity/pyramid/v1/query.proto`.
- Query-Server und Keeper-Zugriff: `x/pyramid/keeper/query.go`.
- gRPC-Gateway-Registrierung: `x/pyramid/module/module.go`.
- REST-Route: `GET /inpinity/pyramid/v1/genesis_info`.
- Query-Unit-Tests: `x/pyramid/keeper/query_test.go`.
- Lokaler REST-Integrationstest am 17.12.2026 mit der kleinen DefaultGenesis (2 Reihen, 4 Slots): HTTP 200 und 7/7 unabhängige Antwort-/Genesis-Prüfungen bestanden; der Root wurde zusätzlich mit `merkle.GenesisRoot` neu berechnet und stimmte überein.

Am 20.12. bestand zusätzlich die REST-Stichprobe am Millionenprofil mit `GenesisInfo` und `Digits` für die ersten zehn Nachkommastellen von π und φ. Ein direkter Live-gRPC-Aufruf bleibt offen. Proof- und Slot-Queries sind nicht implementiert und benötigen eine separate Spezifikation.

## Genesis- und Node-Sicherheit

- `DefaultGenesis()` ist eine kleine Test-Genesis (2 Reihen, 4 Slots), keine Produktions-Genesis.
- Der lokale Produktions-Genesis-Kandidat wurde in einem separaten Home unter `$HOME/inpinity-genesis-validation-1` gestartet.
- Das kleine Test-Home `$HOME/inpinity-localnet` ist davon getrennt.
- Bestehende Node-Homes, Validator-Schlüssel und Datenbanken niemals durch Setup-/Reset-Befehle überschreiben oder löschen.
- Node-Homes, private Schlüssel, Mnemonics, Datenbanken und Laufzeitlogs gehören nicht ins Git-Repository.
- Ein lokaler Ein-Validator-Start ist kein öffentliches Testnet und kein Mainnet.

## Noch offene Abnahme-Gates

Produktions-Genesis Export-/Import-Round-Trip, 100-Blöcke-/Neustart-/Restore, unabhängige Multi-Node-AppHash-Reproduzierbarkeit, reproduzierbare Protobuf-Codegenerierung, Clean-Checkout-Build/CI, Query-/Proof-Implementierung und Block-zu-Slot-Semantik sind offen.
