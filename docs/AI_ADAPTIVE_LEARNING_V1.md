# Adaptive learning V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Base 58b2fbd: 38 tests confirmed, two curricula with 14 tasks, local and remote synchronized.

S08/S12: replay existing semantic attempt commitments, recompute evaluations, count errors and correct streaks, prioritize due tasks. Missing answers do not count as attempts. Intervals are logical cycles (1,2,4,8,16,32), not elapsed days. Identical reports deduplicate; therefore repeated identical successful answers cannot independently advance the streak in V1. A future explicit session protocol is needed. No model weights are updated. No semantic mastery or truth claim.

The existing evidence ledger is reused. Missing or corrupt referenced artifacts fail closed. Plans bind the ledger checkpoint. Local ledger hashes are not external authentication. No changes to genesis or chain consensus.

Run semantic_learning.py with --answers FILE --memory PATH first, then adaptive_learning.py with --curriculum FILE --artifacts DIRECTORY --memory PATH --output DIRECTORY. Use the same artifact directory for all semantic evaluations in that ledger. Tests pending local execution.
