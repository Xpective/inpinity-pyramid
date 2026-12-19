# S02 / S09 historical context review V2

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run python -B context_review_lab.py twice from chain/ai-engine. This separate
review lab keeps the Word DNA V1 overlap baseline unchanged. It checks the
pinned audit and variant reports, opens both SQLite databases read-only and
checks the English source records, translations, linked historical entry
origins, OCR digests, inventory and occurrence counts. Checks cover selected
records and cannot prove authenticity or completeness of an external corpus.

Each candidate is evaluated as a proposed noun. The English entry must be a
noun with a nonempty sense label. The exact German spelling must be listed
under that label in the same entry. An exact-surface historical headword must
also be listed locally as a noun. Missing fields or mismatches are recorded
separately. noun_candidate_for_review is a review lead only. Local POS belongs
to the headword, not necessarily the particular sense in an OCR excerpt.
Missing a noun test does not rule out verbal or other historical meanings.

Each original OCR token match gets a deterministic task ID, a page reference,
character offsets and up to 120 characters on either side. near_target counts
occurrences with the proposed German word fully inside that window, ignoring
case and excluding the focus token. This can cross sentence boundaries.
with_modern_neighbors counts occurrences with any of the seven terms.
Proximity does not establish a translation, ancestry or date. Terminal samples
are limited to eight. Review all tasks locally under ~/.inpinity-ai/context-reviews.
No automatic updates to learning memory, lexical evidence or chain state.
