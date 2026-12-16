# Local Testchain Bootstrap

This repository is being prepared for a real Cosmos SDK / CometBFT application. This guide distinguishes the existing specification from features that are not implemented yet.

## Prerequisites

- Git
- Go toolchain required by the generated Ignite v30 chain (verify the generated `chain/go.mod`)
- Ignite CLI v30.x
- Python 3.10+ and pip

Install the Python dependency and run the non-destructive environment check:

```bash
python3 -m pip install -r requirements.txt
bash setup.sh
```

## Generate the Cosmos SDK application

Run once from the repository root:

```bash
bash scripts/scaffold_chain.sh
```

The script refuses to overwrite an existing `chain/` directory. Ignite v30 uses the `ignite cosmos` command namespace. The generated default SDK denomination remains provisional until INPI base-unit precision is specified.

## Start a local development node

```bash
bash scripts/deploy_testnet.sh
```

This starts a single local development node, not a public multi-validator testnet. Existing local state is preserved by default. To explicitly reset only this local development node:

```bash
bash scripts/deploy_testnet.sh --reset
```

Never use the reset option against data you need to preserve.

## Verify pyramid rules

Run the Python unit tests:

```bash
python3 -m unittest discover -s tests -v
```

Regenerate Pi/Phi artifacts only intentionally. The generator protects existing outputs unless `--force` is supplied:

```bash
python3 scripts/gen_genesis.py --digits 1000000 --force
```

Review the manifest and hashes before committing regenerated files. Regeneration is not required merely to scaffold or start the local SDK chain.

## Implementation boundary

The first Ignite scaffold provides the Cosmos SDK application and CometBFT consensus. It does not yet implement the custom pyramid state machine, INPI tokenomics, guardian rules, recovery council, proof-of-contribution, or IBC asset integrations. Those must be implemented as versioned modules and covered by deterministic tests before being described as active features.

## Cloudflare and public testnet

Cloudflare is intended for DNS, TLS termination, rate limiting, a public read-only RPC/API gateway, and explorer/indexer delivery. It is not a host for a continuously running CometBFT validator. Validators and persistent node data require Linux hosts with stable storage and networking. Do not expose validator signing keys or unrestricted validator RPC endpoints through a public Worker.
