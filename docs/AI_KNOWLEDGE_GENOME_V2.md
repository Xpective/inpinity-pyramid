# Knowledge Genome V2

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Base 673ba04: 47 tests passed; controller cycle 5, six resolved errors.
E11/E12/S10: extend a hash-verified historical V1 artifact with explicitly
selected sense graphs and curricula, rebuilding curricula from graphs and
replaying the existing ledger in a read-only SQLite snapshot. Commit
controller, schedule and consolidation hashes and ordered Merkle root.
Duplicate selected artifacts are deduplicated. No database migration.
V1 is not rescanned: this is a historical base, not proof of current
dictionary contents. Graph provenance is content-addressed, not independently
validated against the dictionary. Learning scope is explicit, not exhaustive.
Keep artifacts and ledger available for replay. No consensus or model promotion.
Tests pending local execution.
