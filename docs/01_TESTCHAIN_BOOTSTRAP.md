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

## Generate and compile the Cosmos SDK application

Run once from the repository root:

```bash
bash scripts/scaffold_chain.sh
```

The script refuses to overwrite an existing `chain/` directory. Ignite v30
is invoked with `--skip-proto` so protobuf generation can happen after its
initial project setup. Ignite internally invokes `go mod tidy` during
scaffolding; therefore the script temporarily places a Go wrapper first in
`PATH`. The wrapper intercepts only `go mod tidy`, removes the generated
optional Go `tool` directive (development tools, not node runtime inputs),
and selects Cosmos SDK v0.55.2 with CometBFT v0.40.1 before dependency
resolution. All other Go commands are passed directly to the installed Go
binary. The wrapper is temporary and is removed when the script exits.

After scaffolding, the script generates protobuf Go sources, runs a normal
`go mod tidy`, and compiles all packages with `go build ./...`. It stops on
any failure.

## Regenerate protobuf sources in an existing scaffold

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

## Implementation boundary

The generated scaffold provides a Cosmos SDK application and CometBFT
consensus. The repository separately contains a pure-Go pyramid geometry
library, but it is not wired into the application or persisted on-chain. The
chain does not yet implement the custom pyramid state machine, INPI tokenomics,
guardian rules, recovery council, proof-of-contribution, or IBC asset integrations. Those must be implemented as versioned modules and covered
by deterministic tests before being described as active features.

## Cloudflare and public testnet

Cloudflare is intended for DNS, TLS termination, rate limiting, a public
read-only RPC/API gateway, and explorer/indexer delivery. Validators and
persistent node data require Linux hosts with stable storage and networking.
Do not expose validator signing keys or unrestricted validator RPC endpoints
through a public Worker.
