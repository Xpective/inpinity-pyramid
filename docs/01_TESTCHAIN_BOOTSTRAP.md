# Local Testchain Bootstrap

The project is being brought to a real Cosmos SDK / CometBFT application in reviewable steps. This guide distinguishes implemented code from planned features.

## Prerequisites

- Git
- Go version required by the generated Ignite v30 chain (check generated go.mod)
- Ignite CLI v30.x
- Python 3.10+ and pip

Install Python dependency with `python3 -m pip install -r requirements.txt` and run the non-destructive environment check with `./setup.sh`.

## Generate the Cosmos SDK application

Run once from the repository root: `./scripts/scaffold_chain.sh`. The script refuses to overwrite an existing `chain/` directory. Ignite v30 uses the `ignite cosmos` command namespace.

## Start a local development node

Run `./scripts/deploy_testnet.sh`. This starts a single local development node, not a public multi-validator testnet. Existing local state is preserved by default. To explicitly reset only this local development node, run `RESET_LOCAL=1 ./scripts/deploy_testnet.sh`. Never use reset against data you need to preserve.

## Verify pyramid rules

Run `python3 scripts/test_pyramid_spec.py`. Regenerate Pi/Phi artifacts only intentionally with `N_DIGITS=1000000 python3 scripts/gen_genesis.py`. Review the manifest and hashes before committing regenerated files.

## Implementation boundary

The first runnable scaffold provides the Cosmos SDK application and CometBFT consensus. It does not yet implement the custom pyramid state machine, INPI tokenomics, guardian rules, recovery council, proof-of-contribution, or IBC asset integrations. Those must be implemented as versioned modules and covered by deterministic tests before being described as active features.

## Cloudflare and public testnet

Cloudflare is intended for DNS, TLS termination, rate limiting, a public read-only RPC/API gateway, and explorer/indexer delivery. It is not a host for a continuously running CometBFT validator. Validators and persistent node data require Linux hosts with stable storage and networking. Do not expose validator signing keys or unrestricted validator RPC endpoints through a public Worker.
