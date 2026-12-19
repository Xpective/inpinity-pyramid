# Local acceptance check: AI busy handling

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline b201a64: operator reported 935 AI and 56 Explorer tests PASS,
JS PASS, main synced, chain height 5971 and matching Genesis reference.
Live AI check failed at /api/v1/ai/memory with HTTP 429.

The bridge uses a nonblocking single-request lock; the server maps
RuntimeError to HTTP 429 AI busy. The acceptance client previously
retried 502/503 but failed immediately on 429. Retry 429 only for
the three read-only AI acceptance operations (memory, audit, ask),
within the existing per-request readiness deadline, with a two-second
interval. Preserve the existing strict before/after ledger checks,
fail at deadline with a busy diagnostic, and do not retry writes.
No server concurrency change, no learning or chain modification.
Four synthetic client tests; expected 60 Explorer tests, 935 AI
unchanged. Live acceptance must be repeated by operator.
