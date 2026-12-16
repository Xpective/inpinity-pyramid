# Inpinity Pyramid Chain — configuration decisions

This document separates confirmed design constraints from provisional
development choices. It is not a claim that the corresponding code is already
implemented.

## Confirmed protocol design

- Native asset: INPI.
- Maximum supply: 100,000,000,000 INPI.
- Decimal precision: 18 places.
- Base denomination: uinpi.
- Conversion: 1 INPI = 1,000,000,000,000,000,000 uinpi.
- Maximum supply in base units: 100,000,000,000,000,000,000,000,000,000 uinpi
  (1e29 uinpi; fits in a 256-bit unsigned integer).
- Target block interval: 6 seconds.
- Initial target emission: 100 INPI per block = 100e18 uinpi.
- Halving interval: 499,400,000 blocks.
- Reward allocation target: 45% validators, 20% community pool,
  10% chain-creator pool, 15% token-creator pool, 10% burn.
- Account/address prefix: inpi (already used by the local app scaffold).

All monetary consensus calculations must use integer base units. Floating-point
arithmetic is forbidden for balances, supply, rewards, fees, or consensus
decisions.

## Provisional local development configuration

- Local development chain ID: inpinity-pyramid-local-1.
- Local node home: chain/.local-testnet (ignored by Git).
- This identifier and all local allocations are disposable development values,
  not a mainnet genesis specification.
- The SDK bond denomination should be uinpi only after the local genesis
  balances and staking parameters are deliberately configured.
- Do not use the Ignite sample denominations stake or token.

## Monetary arithmetic requirements

1. Every mint and transfer is represented as an integer number of uinpi.
2. Enforce the 1e29 uinpi maximum supply before every mint.
3. Compute each reward share with deterministic integer arithmetic.
4. Define a deterministic remainder policy; no fractional uinpi may be created.
5. Check arithmetic overflow and reject invalid negative or out-of-range values.
6. Persist the emission epoch and total minted amount in consensus state.
7. Test boundary blocks immediately before, at, and after every halving.
8. Test cap exhaustion, rounding remainders, genesis allocations and upgrades.

## Explicitly unresolved — do not hard-code yet

1. Initial genesis allocations and validator self-delegations.
2. Mainnet chain ID and genesis time.
3. Validator minimum self-delegation, unbonding and slashing policy.
4. Whether six seconds is a target or a hard operational requirement.
5. Exact rounding/remainder recipient for the 45/20/10/15/10 distribution.
6. Whether the proposed 1% per-epoch supply cap is an additional active cap.
   It must not be combined with the halving schedule until simulations show
   the intended emission curve and total supply.
7. Whether dynamic transaction-volume inflation is retained; if so it must
   have a bounded, deterministic formula and cannot silently override the
   hard cap or halving schedule.
8. Canonical transaction encoding and hash used for pyramid slot allocation.

## Consensus and security rules

- Every validator must derive identical state from identical ordered inputs.
- No wall-clock time, external API, floating-point operation, or nondeterministic
  iteration may affect consensus state transitions.
- Slot allocation must define canonical transaction bytes, hash domain,
  collision probing, axis priority and state-dependent ordering before launch.
- Recovery mechanisms may verify or coordinate recovery; they must not permit
  guardians to rewrite finalized history outside an explicitly specified
  consensus upgrade.
- Governance changes to consensus parameters require versioned migrations,
  activation heights and replay-safe tests.
- Genesis and all static Pi/Phi source artifacts must be hash-pinned in the
  genesis manifest; proofs beyond the one-million-digit data set require a
  separately specified source and verification scheme.

## Safety rule

Never commit private keys, mnemonics, node databases, local validator state or
chain/.local-testnet. A local development network is not a public testnet or
mainnet.
