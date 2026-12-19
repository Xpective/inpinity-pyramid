# Off-chain Word DNA V1 and evidence review

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine with the existing virtual environment. No import or download.
Use the same arguments plus --verify PATH_TO_HASH.json to check the file name,
rebuild the full report against the same inputs and compare commitments.
Word DNA embeds fresh layers. It does not import arbitrary precomputed graphs.
The layer digests use pyramid_language.commitment, not hashes of pretty JSON bytes.

    python word_dna_lab.py --db "$HOME/.inpinity-ai/dictionaries.sqlite" \
      --word Liebe --language de --target en --target el --target grc --target he --target ru \
      --historical-db "$HOME/.inpinity-ai/historical.sqlite" --historical-query Liebe \
      --output "$HOME/.inpinity-ai/word-dna"

Senses, morphology, phonetics, roots and translations share a 20-entry dictionary
snapshot. Up to 20 explicit translations, three target entries each. Diagnostics
include raw field presence, valid codes, malformed items, requested counts, nested
sense hints and source truncation. No automatic gloss-to-translation conversion.
Historical queries use a separate read transaction, with 20 literal page matches
per query. This can differ from older root runs with limit 10. Historical text
and supplied evidence remain local in the report. Keep source licences in mind.
Numeric data is exploratory additive Greek/Hebrew gematria where supported.
No Pi/Phi inference, global genome integration, trained neural model or chain activation.

## S04 and S05

The inventory preserves distinct sense IDs and source-linked etymology texts.
Text variants need human alignment. No free-text contradiction inference.
Use --claims FILE with a JSON array of up to 500 scoped assertions (2 MB maximum).
Synthetic example for Bank, de

    [
      {"word":"Bank","language":"de","sense":"seat","period":"modern","pos":"noun","predicate":"origin","value":"A","stance":"supports","source":"fixture1","locator":"p1","family":"F","quality":"primary","historical":true,"review":"accepted","reviewer":"R"},
      {"word":"Bank","language":"de","sense":"seat","period":"modern","pos":"noun","predicate":"origin","value":"A","stance":"denies","source":"fixture2","locator":"p2"}
    ]

Use an explicit shared sense label after alignment. Claims are external declarations,
not automatically verified against a dictionary line. Exact word, language, sense,
period, POS, predicate and value must match for opposing stances to conflict.
Distinct positive origin values are alternatives. Exact duplicate records collapse.
No claims gives null conflicts. Distinct scopes are never merged.
Optional quality is primary, secondary or unknown. Review requires a reviewer
and is accepted, pending or disputed. Both primary and secondary count as
classified sources. Historical flags are recorded separately and confer no boost.
Contested takes precedence over disputed, then counterevidence-only, then
multiple reviewed sources with distinct declared families, reviewed listing or listed.
These are evidence categories. Human identity, independence, date and source
quality still need verification. No probability, automatic resolution or truth update.

## S02 context baseline

Use --surface FORM --sentence TEXT for one query. Eligible lemmas come from
the exact normalized lemma or source-listed forms. The baseline uses distinct
token overlap with source examples excluding the focus and lemma. POS, tags,
example hashes, positions and morphological alternatives remain inspectable.
Ambiguous maximum, multiple focus occurrences or no overlap cause abstention.
This is not a syntactic parser or a historical language model.

Use --cases FILE with 1–100 external cases (2 MB maximum). Replace the placeholder
with a candidate sense ID in layers.context.candidates from a run without cases.

    [{"source":"held-out-book","locator":"p5","surface":"Bank","sentence":"Die Bank im Park ist frei.","expected":"REPLACE_WITH_SENSE_ID"}]

A separate evaluation artifact counts correct, incorrect and abstained cases.
Labels never enter prediction. Duplicate token sequences, exact example reuse,
known source IDs and inapplicable labels fail validation. This does not detect
paraphrases or source aliases. No independent corpus has been evaluated yet.

## Implementation audit

- A/B/C/M01 remain governed by the masterplan. The keeper implements authority,
  model registration, version checks and cached learning events. Its README lists
  target packages. Nonempty genesis is rejected in types/genesis.go. Query serving,
  app wiring, export and migration tests remain open. K03 remains proposed.
- L/P/M02 include lexical and numeric experiments. L01/S01 here cover a lexical
  snapshot only. Revision lineage, numeric controls and historical inference remain open.
- D/E retain raw importer payloads, quarantines, source digests, graph and genome
  commits. V2 reuses historical V1. S10/E11 integration of these new layers is pending.
- S04/S05/S02 are initial tools for supplied evidence and held-out testing.
  S09 still lacks validated sense alignment. Preserve the A/B/C/M/K/L/P/D/E/S
  identifiers, numeric catalogues and ADRs. ADR-0003 remains draft.
