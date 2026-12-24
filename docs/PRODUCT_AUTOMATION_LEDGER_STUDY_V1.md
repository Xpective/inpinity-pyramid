# Local automation proposal ledger — study V1

Scope: Product Studio Guardian continuation, based on main 31315f334616f40fc3bf54a451196d414d818321. This is a local SQLite proposal store, NOT a bank escrow, consensus database, or contract executor. No production authorization. The pre-existing project origin and rule ID supply the replay identity.

- Explicit initialization binds a product, EVM network/genesis, denomination label and fixed cumulative budget. Missing files fail closed in reserve; no implicit initialization.
- BEGIN IMMEDIATE serializes review, insertion and exact readback. A unique intent key persists across calls/reopens. Full synchronous writes; errors roll back the batch.
- The proposal delegation is pinned to the current policy and product, named delegate, time window, denomination, maximum batch fee, rule and target fingerprint. The host must authenticate every input and current time/revocation; this is not a signature verifier or authority to call a function.
- Each proposal reserves synthetic units against the fixed budget. No actual custody, release, settlement or transfer. No budget expansion. Existing Guardian capacity remains 1024 proposals; no production scaling claim.
- A hash detects inconsistent stored row content, not deliberate rewriting or deletion of whole rows or restoring an older DB. Before production, authenticate a durable monotonic external checkpoint, reconcile journal and custody, bind actual function selectors and argument restrictions, and design crash-safe execution/receipt reconciliation. Never retry an uncertain submission blindly.
- Local database is trusted-operator-only; no distributed consensus or exactly-once transaction execution guarantee. No runtime permission, native emission, live migration or actual balances changed.
