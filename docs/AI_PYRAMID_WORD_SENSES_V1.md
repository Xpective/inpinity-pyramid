# Archived word sense inventory V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 831154d: operator confirmed both JS tests, live system PASS
(height 6766), 35 lessons, 30 contexts, five candidates, main 0/0.
Previous Python tests 956 AI and 63 Explorer.

Read-only CLI joins a single existing archived word DNA report to
its exact dictionary records. Recheck source identity and original
payload commitment; preserve original sense index and use the exact
same identity commitment as sense_graph. Display at most 32 senses,
three glosses of 400 characters per sense. Blank glosses excluded.
Scope is bounded archived excerpts, not every dictionary meaning.
Existing report hashes, answer/review records and learning policies
unchanged. Optional example sentence queries existing sense memory;
an unmatched old label is explicitly distinguished from a source
sense identity. Recall is not independent evaluation or verification.
No auto-selection, training, write path, reward, source truth claim
or consensus change. No new database. Separate snapshots, not atomic
across stores. Original archived data must still be available.

Example from repository root:
python3 -B chain/ai-engine/ai_core.py pyramid-word-senses --language de --word Japan --sentence "Japan ist ein Land."

Five new AI tests, expected 961 AI and unchanged 63 Explorer.
Local acceptance pending. Browser integration and separately reviewed
sense lesson admission not implemented.
