# Local knowledge commitment registry V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Registry version 1 records the reviewed Genome V3 snapshot. The receipt contains
only commitments and format metadata. This is a local audit trail. It supplies
no signature, timestamp or proof of blockchain inclusion.

From chain/ai-engine run `python -B knowledge_registry.py --register` once.
Repeat to check idempotence. Omit the flag for a read-only audit. The default
home is ~/.inpinity-ai. Each run reassembles the pinned local artifacts with
the V3 validation rules, checks the exact persisted manifest and proof bundle,
and compares the genome with the independently pinned reference digest.

The file knowledge-registry/00000001.json uses compact sorted ASCII JSON
with one final LF. Its raw SHA-256 is
`03abff8ff54bda9d3e83c7499055d87f50577f9aa27830c719de77d43c00e6ad`.
This digest uses no report prefix. The first predecessor is null. A future
reviewed catalogue must include every predecessor in order. Only the last
version can be added. The CLI currently trusts just the first snapshot.

Registration publishes a flushed temporary file via an exclusive hard link
on the same filesystem. Existing receipts must match byte for byte. Missing
predecessors and unexpected JSON versions fail closed. Local deletion remains
possible. Read-only audit detects missing files. Registration can recreate
a missing final receipt without proving its original creation time.

From chain run `go run ./cmd/knowledgeverify x/ai/commitment/testdata/genome_v3.json cmd/knowledgeverify/testdata/00000001.json`.
Replace both paths with the local proofs and receipt for production replay.
Go checks the pinned proof bundle and reconstructs receipt 1 from constants.
Only Python checks the underlying local artifact files. No keeper writes,
model updates, consensus changes or semantic approvals occur.
