# INPINITY Eternal Archive — long horizon requirements

The project target is a configurable **10 million offered transactions
between successive MacroBlocks** as a burst capture scenario, not a
cumulative lifetime cap or a promise to execute them all in one block.
Adaptive ISBP branches should grow and shrink with eligible demand; unused
positions are virtual. Transactions exceeding actual proposal budgets remain
pending if durably admitted, or are explicitly rejected/deferred otherwise.
Only committed transactions have canonical inclusion, and only successful
execution changes balances. No protocol lifetime transaction cap is intended.
The community horizon is 200 years. A transaction may create zero, one or
multiple native bank flow rows; these counters are not transaction counters.

## Public verification and independent operation

- Publish canonical, content-addressed, versioned archive segments and
  authenticated checkpoints through read-only transports. Anyone should
  be able to mirror, fetch and independently verify public chain evidence.
- Preserve the existing private, single-writer archive directory. Public
  readers must never have write access to it or to validator keys.
- Use bounded streaming, cancellation, per-request and per-peer budgets,
  retryable batches and immutable manifests. Independent mirrors must be
  replaceable; consensus must not depend on a mirror being online.
- The portable segment decoder and resumable hash-chain review are an
  initial reader primitive, not a public service or proof of finality.
  Retain trusted start/end anchors independently; never trust a cursor
  simply because an archive server supplies it.

## Required next acceptance work

1. Reconcile and persist multi-page **whole-block** economic transitions,
   with signed headers, bank memberships, receipts and burn passports.
2. Introduce versioned, sharded, content-addressed manifests and redundant
   mirrors, verified restoration, periodic checks and migration rehearsal.
   Do not delete consensus rows based on a local archive acknowledgement.
3. Exercise a 10 million offered signed-transaction burst within a
   MacroBlock interval in staged load tests, with bounded ingress,
   backpressure, durable pending state, eventual inclusion or explicit
   expiry/rejection, and no duplicate execution. Measure offered, admitted,
   queued, included and successful counts separately. Long-run history
   tests remain a separate requirement.
4. Publish archive size, restoration time, p95/p99 latency, write growth,
   bandwidth, verified retention and resource budgets. Extend scenarios to
   100 million and 1 billion cumulative transactions as planning targets.
5. Establish long-term funding, replication, format migration and operator
   succession. No software alone can guarantee 200 years of availability.

The current page reader processes at most 128 historical block segments
per invocation, one bounded segment at a time. This is a local work
budget, not a lifetime cap. The existing per-block settlement, proof and
retention constraints remain until separately accepted.
