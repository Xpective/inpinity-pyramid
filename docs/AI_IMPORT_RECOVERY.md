# Snapshot import recovery

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Real corpus import exposed an invalid word at subset line 385857. Snapshot imports now quarantine invalid word records with original source ID, line, payload and reason in dictionary_rejections. Valid plus rejected counts must match the manifest inside the per-source transaction. Direct imports remain strict. JSON syntax errors and hash mismatches remain fatal. Existing successfully committed sources are reused; the failed source is retried. Keep original files and the existing subset directory. Progress goes to stderr. No deletion or re-download required. Rejections are excluded from the current dictionary Merkle root (which commits source metadata and accepted entries); original source digest still binds the raw subset. Tests pending local execution.
