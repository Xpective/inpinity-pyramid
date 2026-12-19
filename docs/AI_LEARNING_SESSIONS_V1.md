# Learning sessions V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Optional --session-id on semantic_learning.py requires --answers and --memory.
IDs are globally unique within one local ledger. Reuse the same ID for retry;
use a new ID only for a genuinely new attempt. Identical answers in distinct
sessions count independently. Conflicting reuse is rejected under a SQLite
write transaction. Legacy attempts retain content-based deduplication.

Session claims commit to curriculum and evaluation hashes. Adaptive replay
uses ledger sequence, not wall-clock time. No migration or second database
is needed. This prepares provenance and genome integration; it does not
authenticate learners, establish semantic mastery or anchor data on-chain.
The operator supplies IDs; a future controller must manage their lifecycle.
