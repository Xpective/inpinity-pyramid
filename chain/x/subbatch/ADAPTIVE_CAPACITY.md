# INPINITY Adaptive ISBP — cell division and burst capacity

Owner clarification: 10,000,000 offered transactions **per interval
between MacroBlocks**, as an elastic capture design goal, not a fixed
consensus limit, required block size, throughput claim or lifetime cap.

The existing ISBP V0 study in chain/scripts/subbatch_study.py uses 8192
virtual positions, 16 transactions per default group, and a nominal
6-second interval. Its virtual grid resolution is 732.421875 microseconds,
not a verified arrival timestamp. V0 roots and existing vectors remain
unchanged.

## Candidate planning model

One occupied cell contains up to 16 ordered pending transaction positions.
A branch has 8192 logical cells. Use only occupied cells. The virtual
branch capacity is the smallest power of two covering the occupied branches.
Examples: 7 inputs -> 1 cell, 1 branch; 131073 -> 8193 cells, 2 branches;
10 million -> 625000 cells, 77 occupied branches, 128 virtual branches.
The arithmetic planner allocates no queue, leaves, or branches. It does
not extend the existing Merkle encoding or grant any consensus authority.

Host-supplied admission limits account for pending backlog, byte budget,
maximum transaction envelope, and ingress per interval. Separate proposal
estimates account for transaction count, bytes and gas. Actual signed
transaction validation, replay protection, disk capacity, shared block gas
and CometBFT proposal limits must be enforced independently. Nothing
changes the canonical ordering of an already committed block.

## Next stages

1. Implement bounded durable ingress pages, idempotent receipt IDs,
   per-account quotas, expiry and explicit rejection. A receipt is only a
   signed observation by its issuer; local microsecond timestamps include
   clock source and uncertainty, never globally authoritative ordering.
2. Build a separately domain-separated adaptive branch commitment with
   wide indices, deterministic empty subtrees and streaming proofs. Bind
   chain/genesis/window/profile/indices/count and raw transaction hashes.
   Preserve old roots and decoders. Do not mix pending and committed roots.
3. Reconcile admitted records against canonical committed transactions,
   including failure codes and state evidence. Retry pending entries within
   policy, release expired entries, retain verifiable disposition evidence.
   No automatic replay of stale signatures or duplicate execution.
4. Attach verified public archive evidence to committed blocks via approved
   commitments and independently authenticated H/H+1 headers, retaining
   actual bytes with redundant read-only mirrors. A root is not availability.
   No pending metadata is published by default; separate privacy policy.
5. Exercise burst growth and contraction on an isolated Digital Twin with
   real bytes, signatures, gas, storage, network and independent validators.
   At 300 bytes each, 10 million inputs are 3 GB before overhead, or 4 Gbit/s
   over 6 seconds at a single receiver, not an accepted block size.
   Do not increase consensus limits from arithmetic alone.

No new rewards, slots, emission, consensus rounds or production permissions.
Any on-chain commitment or execution policy change requires coordinated
review and activation. No untrusted peer count can allocate physical cells.
