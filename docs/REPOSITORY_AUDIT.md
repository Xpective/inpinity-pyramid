# Repository audit and safe bootstrap

> [Stand 20.12.2026 · Betrieb](PROJECT_STATUS_2026-12-20.md#betrieb)

> **Historical snapshot — superseded:** This audit describes the repository before the Cosmos SDK application was committed under `chain/`. Its statements about the absence of `chain/go.mod`, `app/`, `cmd/`, SDK wiring and an executable node are no longer current.

## Historical repository state — 17.12.2026

The canonical Cosmos SDK application is versioned under `chain/` on `main`. It contains `app/`, `cmd/`, `x/chain/`, and `x/pyramid/`; the `x/pyramid` module is registered in the app. Local Go tests and `go vet` passed in the developer environment. A separate local single-validator candidate with the full 1,000,000-slot production Genesis was initialized and started. This is not a public testnet or mainnet. Production export/import round-trip, 100-block/restart/restore, independent multi-node AppHash reproducibility, clean-checkout build and reproducible protobuf generation remain open.

## Historical state at original audit

The branch also contains a static read-only Explorer under explorer/. It visualizes
committed Pi/Phi genesis data and geometry, but is not connected to a Cosmos SDK
node and does not provide consensus state or proof verification.

## Repairs in this branch

- `setup.sh` is now a non-destructive environment checker. It does not rewrite
  README, vision, specifications, generator files, or genesis artifacts.
- `scripts/deploy_testnet.sh` checks for the generated `chain/` project and
  uses the Ignite v30 Cosmos command namespace. It does not reset chain data.
- `scripts/scaffold_chain.sh` scaffolds into a new `chain/` directory and
  refuses to overwrite an existing directory.
- `scripts/proto_gen.sh` provides a reusable protobuf-generation path for an
  existing scaffold. It temporarily wraps Ignite's `go tool` calls for pinned
  Buf/goimports versions and normalizes generated Go output; it does not edit
  the scaffold's `go.mod` or Buf source configuration.
- `requirements.txt` declares the Python dependency for genesis generation.
- The generator keeps integer and decimal digits separate, uses reproducible
  gzip output, and validates the documented row-1 and row-2 values.
- Python unit tests cover pyramid row widths, coordinate indexing, and mirror
  mapping. CI runs these checks.

## Important implementation boundary

The original geometry-only package description above applies only to the historical audit snapshot. The current `x/pyramid` module includes Keeper state, Genesis import/export integration and the read-only `GenesisInfo` query with REST-gateway registration. Proof/slot queries and the concrete Block-to-Slot model remain open under DEC-002. The project owner has accepted architecture principles 385–391, which separate immutable Genesis slot identity, optional block reference and future mutable claim/creator state; they do not authorize a transition, cursor or EndBlock hook.


The scaffold instructions above describe the historical bootstrap process. The generated Cosmos-SDK application now exists, is versioned under `chain/`, and is integrated on `main`. `scripts/scaffold_chain.sh` must not be rerun against the existing working tree; it is only a guarded bootstrap helper for a genuinely new, empty `chain/` directory.

## Consensus-critical rules still requiring formalization

Before adding consensus-level slot assignment or mutable slot behavior to `x/pyramid`, define canonical transaction bytes/hash, collision and probing behavior, axis-slot priority, and whether mirrored positions are duplicate state or a recovery index. These details must be identical on every validator.

Before implementing tokenomics, define integer denomination precision,
rounding/remainder allocation, cap-clipped final emission, and exact epoch
height boundaries. Market-price-based scam detection and off-chain contribution
scores must not affect consensus unless their inputs are verifiable on-chain
or through a formally specified oracle.

Recovery anchors are witnesses, not a substitute for state snapshots or replay
data. Guardian recovery must not silently rewrite finalized consensus history.

## Local developer sequence

1. Use the existing versioned Cosmos-SDK application under `chain/`; do not run `scripts/scaffold_chain.sh` again.
2. Install the Go toolchain required by `chain/go.mod` and the Python dependencies from `requirements.txt`.
3. Run `bash setup.sh` for the non-destructive environment check.
4. From `chain/`, run the existing Go tests, vet and build; inspect the full output.
5. For intentional `.proto` changes, use `bash scripts/proto_gen.sh` from the repository root and review every generated-file diff.
6. Before starting any local node, inspect existing processes and isolated Node-Homes. Never overwrite `$HOME/inpinity-localnet` or `$HOME/inpinity-genesis-validation-1`.
7. Treat local single-validator runs as development evidence only, not as public testnet or mainnet proof.
