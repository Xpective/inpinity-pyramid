# S09 candidate sense alignment V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run twice from chain/ai-engine using the existing dictionaries.sqlite

    python -B sense_alignment_lab.py

The default datasets/sense_groups.json contains seven hypotheses (love, word,
peace, wisdom, truth, light, life). English is the proposed pivot. Each group
specifies one German, Ancient Greek and Hebrew spelling. Use --groups FILE
for another JSON list of 1–30 groups or --home DIR to change the data root.
One read transaction covers all lookups. Each normalized headword search takes
at most 20 entries plus a truncation probe. No import or dictionary writes.

For each English entry, the report preserves matching source translation objects
and indexes under their exact nonempty sense label. Missing labels stay separate.
No pooling across entries, labels or languages. Repeated links remain reviewable
but a language counts once per label. Summary counts require the English spelling
to match after NFC and trimming. Casefold-only English entries remain in the file.
The summary shows up to five shared labels abbreviated to 120 characters.
shared_labels requires at least two proposed languages under one label, including
variants. all_three_exact counts labels with all three exact target spellings.
Exact means NFC with surrounding whitespace stripped. Casefold-only and
mark-insensitive Greek/Hebrew hits are flagged as variants. They never fill an
exact slot. Distinct orthographic forms can have distinct meanings.

local_gloss_senses counts separate exact-surface local senses whose English
gloss yields the pivot with the V2 parser, excluding explicit form-of records.
A local gloss alone cannot establish alignment to a particular English label.
The two checks may use the same upstream dictionary. No automatic equivalence,
independent corroboration, calibrated confidence or training is implied.
missing reports empty normalized lookups. truncated reports capped searches.

The sense-alignments directory holds full reports and an ordered manifest
addressed by pyramid_language.commitment. batch is the manifest commitment.
matched_existing counts identical pre-existing group reports on successful runs.
A conflict raises an error and preserves the existing file. Replay checks the
selected evidence, not the integrity of the entire database. Keep V1/V2 gloss
bridge artifacts separately. This lab queries the specified words directly to
avoid inheriting the bridge's five-proposal display cap.
