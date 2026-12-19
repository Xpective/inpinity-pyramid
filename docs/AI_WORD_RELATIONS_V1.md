# Cross-language Word Relations V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)
L12/S09 partial implementation; S05 evidence classification preparation.
Reuses semantic_bridge lookup and content-addressed artifacts.
Explicit translations only; target lookup capped at three entries per relation.
Reciprocal listing, target attestation and source-only evidence are distinct.
Reciprocity is not independent corroboration, calibrated confidence or sense alignment.
No inferred cognacy, automatic truth promotion or conflict resolution.
Bounded source/target searches can omit evidence; empty results are not disproof.
Read-only database, both original tests confirmed. Use --diagnose for raw field counts on stderr without changing valid V1 reports. No consensus changes.

## S09 English gloss bridge V1

From chain/ai-engine, run twice for local persistence and replay

    python -B gloss_bridge_lab.py --probes datasets/word_dna_probes.json

The batch opens dictionaries.sqlite and, for Liebe, historical.sqlite read-only
under ~/.inpinity-ai (override with --home). It rebuilds Word DNA from source.
The two known commitments in the probe file are checked before writing each
corresponding report. A mismatch stops the batch. matched_existing indicates
whether that DNA file was already present and matched. First creation is normal
for שלום. Output directories are word-dna and gloss-bridges. Never delete an
artifact to bypass a mismatch. Review the snapshot and query parameters first.

Only use for non-English entries with English glosses. Short glosses of up to
three simple English words, including items in short comma/semicolon lists,
are lookup hypotheses. The heuristic can miss longer definitions and match
unrelated headwords. Each path retains source sense ID, gloss index, English
source line, digest, translation index and original translation object.
The lab uses at most 20 terms and ten English entries per term. The artifact
keeps up to five normalized back-listings and five proposals per target per
entry. Exact nonempty shared English sense labels take precedence. Proposals
with an explicit conflicting label are omitted when a back label is known.
Unlabelled paths remain exploratory. The terminal shows up to six English
entries with back-listings and only same-label proposals. English entry
counts refer only to the terms probed. A back-listing uses normalized spelling
and language and may match a homograph. No new direct links, truth scores,
independence claims, cognacy or automatic training follow from these paths.

## S09 English gloss bridge V2

    python -B gloss_bridge_lab.py --v2 --probes datasets/word_dna_probes.json

V1 remains the default. The supplied probes check the recomputed DNA and V1
commitments for each word before writing its V2 result. Use a separate probe
file without pinned hashes for a different corpus. Existing reports are retained.
matched_existing refers to DNA, matched_existing_bridge to the selected bridge
version. A true value on a successful run means the existing file matched.

V2 trims a trailing parenthesized qualifier and leading English articles,
accepts labelled enumerations up to twelve parts and skips explicit form-of
senses. It keeps short phrases in source order. The old six-part limit dropped
the first λόγος enumeration. Qualifiers hid love and hello. New search terms
can fail lookup or be ambiguous. missing_headwords and truncated_headwords
distinguish absent headwords from the ten-entry cap.
source_language_listings counts valid translations into the original language
within the selected English entries. Samples include unrelated translations.
For he/el/grc, unmarked_only reports additional spellings matching after removing
combining marks. Such spellings never trigger back-listings or label alignment.
All V1 caveats on conflation, incomplete evidence and review continue to apply.
