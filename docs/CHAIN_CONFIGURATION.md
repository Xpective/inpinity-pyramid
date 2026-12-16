# Inpinity Pyramid Chain — configuration decisions

This document separates confirmed design constraints from provisional
development choices. It is not a claim that the corresponding code is already
implemented.

## Confirmed by MASTER_CONCEPT.md

- Native asset: INPI.
- Maximum supply target: 100,000,000,000 INPI.
- Target block interval: 6 seconds.
- Initial target emission: 100 INPI per block.
- Halving interval: 499,400,000 blocks.
- Reward allocation target: 45% validators, 20% community pool,
  10% chain-creator pool, 15% token-creator pool, 10% burn.

## Provisional Cosmos SDK configuration

- Account/address prefix: inpi (already used by the local app scaffold).
- SDK base denomination: uinpi (technical denomination only).
- Chain ID for a disposable local development network:
  inpinity-pyramid-1 (provisional; not a mainnet identifier).
- Local development home should be kept separate from the default
  ~/.chain directory and must never contain production keys.

## Explicitly unresolved — do not hard-code yet

1. Number of atomic units per 1 INPI (decimal precision).
2. Initial genesis allocations and validator self-delegations.
3. Mainnet chain ID and genesis time.
4. Validator minimum self-delegation, staking unbonding and slashing policy.
5. Whether the 6-second interval is a target or a hard operational requirement.
6. Exact integer arithmetic, rounding and remainder handling for the five-way
   reward distribution.
7. Whether the emission schedule is governed only by the halving schedule or
   also by the proposed per-epoch 1% supply cap.

## Safety rule

Ignite's sample denominations stake and token are placeholders, not
Inpinity tokenomics. Replace them only with uinpi-denominated local test
balances after decimal precision and testnet allocation policy are approved.
Never copy local validator keys, mnemonics, node databases or generated
.local-testnet/ data into Git.
