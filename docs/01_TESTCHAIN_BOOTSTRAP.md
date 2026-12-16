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

The script refuses to overwrite an existing `chain/` directory. It creates
the application with Ignite v30, removes only the generated optional Go
`tool` directive block (whose lint/protobuf tool dependency graph currently
breaks `go mod tidy`), pins Cosmos SDK v0.55.2 and CometBFT v0.40.1, resolves
runtime dependencies, generates protobuf Go sources using an explicit
`--path`, and runs `go build ./...`. The script stops on any failure.

The SDK's default staking denomination remains provisional until INPI
base-unit precision is explicitly decided. Do not silently assume 6 or 9
decimals.

If scaffolding or compilation fails, preserve the generated `chain/` folder
for diagnosis; do not delete it and rerun the script, because the script
intentionally refuses to overwrite existing files.

## Start a local development node

Only after the scaffold script reports a successful build:

```bash
bash scripts/deploy_testnet.sh
```

This starts a single local development node, not a public multi-validator
testnet. The script does not request a reset. If you need a clean development
state, stop the node and use Ignite's documented local reset procedure only
after confirming that the local data can be discarded. Never reset data you
need to preserve.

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

Review the manifest and hashes before committing regenerated files. The
checked-in genesis artifacts are not overwritten by setup or chain startup.

## Implementation boundary

The generated scaffold provides a Cosmos SDK application and CometBFT
consensus. It does not yet implement the custom pyramid state machine, INPI
tokenomics, guardian rules, recovery council, proof-of-contribution, or IBC
asset integrations. Those must be implemented as versioned modules and covered
by deterministic tests before being described as active features.

## Cloudflare and public testnet

Cloudflare is intended for DNS, TLS termination, rate limiting, a public
read-only RPC/API gateway, and explorer/indexer delivery. It is not a host for
a continuously running CometBFT validator. Validators and persistent node data
require Linux hosts with stable storage and networking. Do not expose validator
signing keys or unrestricted validator RPC endpoints through a public Worker.
