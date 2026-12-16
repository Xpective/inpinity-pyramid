# Repository audit and safe bootstrap

## Current state at audit

The repository contains the vision/specification, the Pi/Phi genesis artifacts,
and the Python genesis generator. It did not contain a Cosmos SDK application
(`go.mod`, `app/`, `cmd/`, or `x/`) at the time of this audit. Therefore
there was no executable Inpinity blockchain yet.

## Repairs in this branch

- `setup.sh` is now a non-destructive environment checker. It does not rewrite
  README, vision, specifications, generator files, or genesis artifacts.
- `scripts/deploy_testnet.sh` checks for the generated `chain/` project and
  uses the Ignite v30 Cosmos command namespace. It does not reset chain data.
- `scripts/scaffold_chain.sh` scaffolds into a new `chain/` directory and
  refuses to overwrite an existing directory.
- `requirements.txt` declares the Python dependency for genesis generation.
- The generator keeps integer and decimal digits separate, uses reproducible
  gzip output, and validates the documented row-1 and row-2 values.
- Python unit tests cover pyramid row widths, coordinate indexing, and mirror
  mapping. CI runs these checks.

## Important implementation boundary

Ignite scaffolding is an explicit local developer operation because it creates
a large generated Cosmos SDK application and resolves Go dependencies. The
scaffold script is provided, but no generated Go application is claimed to
exist until it has actually been run and built.

## Consensus-critical rules still requiring formalization

Before implementing `x/pyramid`, define canonical transaction bytes/hash,
collision and probing behavior, axis-slot priority, and whether mirrored
positions are duplicate state or a recovery index. These details must be
identical on every validator.

Before implementing tokenomics, define integer denomination precision,
rounding/remainder allocation, cap-clipped final emission, and exact epoch
height boundaries. Market-price-based scam detection and off-chain contribution
scores must not affect consensus unless their inputs are verifiable on-chain
or through a formally specified oracle.

Recovery anchors are witnesses, not a substitute for state snapshots or replay
data. Guardian recovery must not silently rewrite finalized consensus history.

## Local developer sequence

1. Install Go and Ignite CLI v30.
2. Run `python3 -m pip install -r requirements.txt`.
3. Run `bash setup.sh`.
4. Run `bash scripts/scaffold_chain.sh` once.
5. Review the generated `chain/` app and run `bash scripts/deploy_testnet.sh`.
6. Confirm block production and transaction execution before adding custom modules.
