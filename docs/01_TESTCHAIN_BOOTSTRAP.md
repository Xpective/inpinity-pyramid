# Local Testchain Bootstrap

This guide distinguishes the documented vision from code that has actually
been generated, built, and run.

## Prerequisites

- Git
- Go version required by the generated Ignite v30 chain
- Ignite CLI v30.x
- Python 3.10+ and pip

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

When `chain/` already exists and only protobuf sources have changed, run this
from the repository root:

```bash
bash scripts/proto_gen.sh
```

Do not use the raw `ignite cosmos generate proto-go` command for this scaffold:
Ignite invokes Buf and goimports through `go tool`, while the generated
`go.mod` intentionally does not retain optional development-tool directives.
The reusable script temporarily wraps only those two tool calls and runs the
pinned Buf v1.50.0 and goimports v0.36.0 versions. It then runs the repository's
protobuf-output normalizer. The wrapper is removed on exit; it does not install
global tools or modify `go.mod`, `buf.yaml`, or source `.proto` files.

The local scaffold's generated Makefile may still expose a direct
`proto-gen` target that bypasses this wrapper. Until that Makefile is reviewed
and updated, use `bash scripts/proto_gen.sh` from the repository root instead.
A successful script exit is not, by itself, proof that generated output is
byte-identical across clean machines; that remains a separate reproducibility
gate.

The SDK's default staking denomination remains provisional until INPI
base-unit precision is explicitly decided. Do not silently assume 6 or 9
decimals.

If scaffolding or compilation fails, preserve the generated `chain/` folder
for diagnosis. The script intentionally refuses to overwrite an existing
directory. Inspect the folder before manually removing an incomplete scaffold
and retrying.

## Start a local development node

Only after the scaffold script reports a successful build:

```bash
bash scripts/deploy_testnet.sh
```

This starts a single local development node, not a public multi-validator
testnet. The script does not request a reset. Never reset data you need to
preserve.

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
