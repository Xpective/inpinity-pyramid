# Deterministic protocol architecture

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

This document separates implemented chain foundations from planned protocol capabilities and defines deterministic constraints for both.

## 1. Layer boundaries

1. **CometBFT / Cosmos SDK application:** consensus, transaction execution,
   account balances, staking, governance and upgrade framework.
2. **Pyramid state machine (`chain/x/pyramid`, integrated):** canonical Genesis state, row/position geometry, Pi/Phi digit data, Genesis commitment, validation, export/import and read-only GenesisInfo query. Slot ownership, claims, rarity rules and proof services are not thereby implemented.
3. **Tokenomics (planned x/emission):** capped emission schedule, reward
   accounting, creator pools, fees, burn and vesting.
4. **Guardian (planned x/guardian):** policy flags, evidence records, review
   windows and appeal state. It must not make irreversible asset freezes from
   an unauthenticated external price feed.
5. **Recovery (planned x/recovery):** genesis commitments, periodic state
   commitments and recovery governance metadata.
6. **Evolution / PoC (future):** non-critical analytics first; any influence
   over consensus, validator power or protocol parameters requires a separate
   formal security review.

## 2. Determinism invariants

- Identical genesis and ordered transactions must produce identical app state.
- Consensus logic must not depend on wall-clock time, HTTP calls, random values,
  floating-point arithmetic, local filesystem state or map iteration order.
- Every state transition must be bounded in gas and storage growth.
- All externally supplied values require canonical encoding, validation,
  replay protection and explicit versioning.
- Any change to a consensus-critical algorithm requires an upgrade version,
  activation height and migration tests.

## 3. Pyramid slot identity

A slot is identified by the tuple (algorithm_version, row, position).
For row n, valid positions are 1 through 2n-1 and mirror position is 2n-p.
The row-one integer digits are Pi=3 and Phi=1. Rows n>=2 use the documented
one-based decimal-index formula.

Before slot assignment becomes consensus logic, specify:
- canonical transaction bytes and hash domain;
- deterministic transaction ordering within a block;
- collision probing and full-row expansion;
- whether the axis position is reserved or is only a scoring attribute;
- replay behavior and idempotency;
- behavior when source data or proofs are unavailable;
- version migration if the allocation algorithm changes.

The current hybrid allocation in docs/02_SPEC_PYRAMID.md is a proposal, not
a consensus-ready rule. Do not implement it as consensus behavior yet.

The implemented `x/pyramid` module currently establishes Genesis identity and read-only access; it does not assign mutable slots to transactions or blocks.

## 4. Genesis and proof model

- Pin the source-artifact hashes and generator version in the genesis manifest.
- Record the Pi/Phi data length and exact indexing convention.
- Reject any requested digit index outside the committed data range unless a
  separately specified proof-backed extension is activated.
- Separate a slot's mathematical mirror relation from physical state
  duplication.
- Define Merkle leaf encoding, tree shape, hash function, domain separation,
  proof format and version before using proofs for recovery or cross-chain
  witnesses.

## 5. Tokenomics invariants

- INPI precision: 18 decimal places; base denomination uinpi.
- Maximum supply: 100,000,000,000 INPI = 10^29 uinpi.
- Use integer arithmetic only; no float or decimal approximations in consensus.
- Enforce the cap before minting, including genesis and upgrade paths.
- The halving interval, optional annual cap, dynamic-volume proposal and reward
  split must be simulated together before activation.
- A deterministic remainder policy must ensure that allocated shares plus burn
  equal exactly the block reward.

## 6. Guardian due process

A policy flag is not proof of wrongdoing. Keep separate states for:
observation, evidence submitted, review, temporary protective action,
appeal and resolution. Define evidence requirements, expiry, appeal authority,
conflict-of-interest rules and transparent event records. Avoid permanent
wallet-wide sanctions based solely on indirect funding relationships.

## 7. Recovery trust boundaries

Recovery guardians may coordinate key rotation, emergency pause proposals,
snapshot verification and a documented restart procedure. They must not be
able to silently rewrite finalized CometBFT history. Define threshold
signatures, group independence, rotation, compromised-key handling, public
audit logs and a reproducible state-verification process.

## 8. Current implementation boundary and next order

Already present in `chain/x/pyramid`:
- canonical Genesis state, validation and Keeper persistence;
- geometry and Genesis Merkle-root calculation;
- Genesis import/export validation;
- read-only `GenesisInfo` query and REST-gateway integration.

Still required before treating the protocol foundation as production-ready:
1. Production Genesis export/import round-trip and restart/restore tests.
2. Reproducible protobuf generation and clean-checkout build.
3. Direct gRPC-client verification and production-sized query tests.
4. Formal Merkle-encoding review and freeze criteria.
5. Proof/slot query specifications and implementation.
6. Block-to-slot semantics ADR and deterministic test vectors.
7. Independent multi-node AppHash reproducibility.

Only after the applicable gates pass should later work proceed to slot assignment, tokenomics, recovery, guardian workflows, IBC and evolution research.
