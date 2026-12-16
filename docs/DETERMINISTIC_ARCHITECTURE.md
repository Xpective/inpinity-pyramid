# Deterministic protocol architecture

This document turns the high-level vision into implementation constraints.
It does not claim that these modules or rules are already implemented.

## 1. Layer boundaries

1. **CometBFT / Cosmos SDK application:** consensus, transaction execution,
   account balances, staking, governance and upgrade framework.
2. **Pyramid state machine (planned x/pyramid):** row/position identifiers,
   Pi/Phi digit lookup, slot ownership, mirror relations and rarity facts.
3. **Tokenomics (planned x/tokenomics):** capped emission schedule, reward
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

## 8. Suggested implementation order

1. Reproducible local chain and clean genesis.
2. Pyramid read-only queries and pure deterministic library with exhaustive tests.
3. Slot assignment only after its algorithm is frozen.
4. Tokenomics integer model and property tests before mint integration.
5. Recovery commitments and independent verifier.
6. Guardian evidence workflow and appeal model.
7. IBC and external witnesses.
8. Evolution and PoC research behind feature gates; no consensus influence
   until formally reviewed.
