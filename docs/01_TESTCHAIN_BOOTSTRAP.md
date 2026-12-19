# Local Testchain — bestehender Chain-Quellbaum

> [Stand 20.12.2026 · Betrieb](PROJECT_STATUS_2026-12-20.md#betrieb)

Der Cosmos-SDK-Anwendungsquellbaum ist bereits unter `chain/` versioniert und in `main` integriert. Diese Anleitung dient der sicheren Prüfung und dem Betrieb des vorhandenen Quellbaums; sie fordert nicht dazu auf, ein neues Scaffold zu erzeugen.

## Prerequisites

- Git
- Go-Version gemäß `chain/go.mod` (Direktive 1.26.11)
- Buf für Proto-Prüfungen und Codegenerierung gemäß den Repository-Skripten
- Python 3.10+ und pip für Genesis-Artefaktprüfungen

Install the Python dependency and run the non-destructive environment check:

```bash
python3 -m pip install -r requirements.txt
bash setup.sh
```

## Vorhandenen Chain-Quellbaum prüfen

**Nicht erneut ausführen:** `bash scripts/scaffold_chain.sh`. Das Scaffold wurde bereits erzeugt, integriert und versioniert. Das Skript ist nur für eine ausdrücklich neue, leere `chain/`-Struktur vorgesehen; ein erneuter Scaffold-Versuch ist für den aktuellen Projektstand nicht der Entwicklungsweg.

Aus dem Repository-Root:

```bash
cd chain
go test -mod=readonly ./... -count=1
go vet -mod=readonly ./...
go build -mod=readonly ./cmd/chaind
```

Die Befehle prüfen den vorhandenen Chain-Code. Sie verändern keine Node-Homes und erzeugen kein neues Chain-Scaffold.

## Protobuf-Quellen und Codegenerierung

Die Proto-Quellen und generierten Go-Dateien sind bereits im Repository vorhanden. Die reproduzierbare Neugenerierung aus einem Clean Checkout ist jedoch noch ein offenes Abnahme-Gate.

Bei einer ausdrücklich vorgenommenen Änderung an `.proto`-Dateien:

```bash
# Aus dem Repository-Root
bash scripts/proto_gen.sh
```

Das Skript pinnt Buf v1.50.0 und goimports v0.36.0, verwendet einen temporären Wrapper und normalisiert die generierten Ausgaben. Es verändert weder `go.mod` noch die Proto-Quellen. Keine direkte Ignite-/Makefile-Proto-Generierung an diesem Skript vorbei verwenden, solange der Makefile-Pfad nicht geprüft und vereinheitlicht wurde.

Ein erfolgreicher Skriptlauf allein beweist noch keine Byte-Reproduzierbarkeit auf Clean Checkout. Vor dem Commit sind die erzeugten Dateien gezielt zu prüfen und der Diff zu kontrollieren.

## Starten eines lokalen Entwicklungs-Nodes

Ein lokaler Ein-Validator-Start ist bereits dokumentiert. Vor einem weiteren Start zuerst die vorhandenen Homes und Prozesse prüfen. Insbesondere `$HOME/inpinity-localnet` und `$HOME/inpinity-genesis-validation-1` sind getrennte, zu schützende Umgebungen. Keine Init-, Reset- oder Setup-Befehle auf bestehenden Homes ausführen.

Ein lokaler Ein-Validator-Node ist weder ein öffentliches Testnet noch ein Mainnet. Produktions-Genesis-Round-Trip, 100-Blöcke-/Neustart-/Restore und unabhängige AppHash-Reproduzierbarkeit bleiben offene Gates.

## Verify pyramid rules and genesis data

Run the dependency-free specification tests:

```bash
python3 scripts/test_pyramid_spec.py
```

Regenerate Pi/Phi artifacts only intentionally. The generator refuses to
overwrite existing files unless `--force` is provided:

```bash
python3 scripts/gen_genesis.py --digits 1000000 --force
```

Review the manifest and hashes before committing regenerated files.

## Implementierungsgrenze

Die Cosmos-SDK-App ist vorhanden; `x/pyramid` ist integriert und registriert. Implementiert sind Genesis-Validierung, Keeper-State, Export/Import sowie der read-only `GenesisInfo`-RPC mit REST-Gateway. Der kleine lokale REST-Integrationstest mit 4 Slots ist dokumentiert.

Nicht als implementiert gelten: Proof- und Slot-Queries, Block-zu-Slot-Zuordnung, mutable Slot-Claims, INPI-Tokenomics, Guardian-Konsensregeln, Recovery-Council, Proof-of-Contribution und IBC-Asset-Integrationen. Diese benötigen jeweils eigene Spezifikationen, ADRs soweit konsensrelevant, deterministische Tests und explizite Freigaben.

## Cloudflare and public testnet

Cloudflare is intended for DNS, TLS termination, rate limiting, a public
read-only RPC/API gateway, and explorer/indexer delivery. Validators and
persistent node data require Linux hosts with stable storage and networking.
Do not expose validator signing keys or unrestricted validator RPC endpoints
through a public Worker.
