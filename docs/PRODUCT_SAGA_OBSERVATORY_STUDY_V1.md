# Product Studio V9 — local saga journal and evidence binding (study)

Extends the existing detached `contract_workflow_router` and `contract_transaction_bridge` candidates. One immutable workflow/policy pair per explicitly created SQLite database; journal snapshots are append-only through the adapter, with compare-and-swap against a caller-supplied trusted latest head. Read replays the bounded journal in one read transaction. No existing registry or bank ledger is replaced.

## Boundaries

- Bridge binding pins the product, source and destination steps/plans, successful source receipt and protocol-specific proof reference. An independent host must authenticate proof semantics and supply expected pins. An IBC-labelled binding is only accepted for two Cosmos profiles in this study; no IBC packet/client proof is verified here. A digest is not a proof.
- Existing workflow format precommits transaction identifiers and bridge pins. It cannot yet build a new destination transaction dynamically after an unknown source receipt. No cross-chain atomicity, compensation execution, signing, broadcasting or settlement.
- Unknown observations can resolve but cannot be erased; resolved observations and previously accepted evidence are immutable. Revisions and time cannot move backwards. Failed/overdue/unknown states remain visible. Explicit compensation pins are review suggestions only.
- External trusted head is necessary on every read/update; commit returns the new head but does not publish it independently. A crash between commit and external publication stops normal progress; an authenticated reconciliation procedure is still required. Restoring both DB and external head can bypass freshness. No distributed witness integration or automatic recovery.
- Limit: 64 steps, 256 revisions, 2 MiB canonical JSON per snapshot. Full replay is deliberately bounded; not production scalability. Local SQLite permissions, external evidence provenance, actual authenticated clocks, signing, consensus verification and global replay protection across saga files are not supplied.
- Health report is a read-only projection of the pinned local journal. Fee observations are grouped by network and fee asset; no bank balance, live RPC status, budget reservation or security certification is implied. Integrate with existing Product Studio/Explorer only after separate validation.

## Acceptance

Offline tests cover persistence, eight concurrent updates with one successful CAS, rollback on SQLite trigger failure, stale DB rejection relative to an external latest head, missing DB refusal, immutable receipts, evidence mismatch, unknown-resolution, overdue and failure health, fee grouping. No production gate closed. Existing F/H requirements and no live migration, emissions or permission widening remain in effect.
