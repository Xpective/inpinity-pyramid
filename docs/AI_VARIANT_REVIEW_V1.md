# S09 / D05 spelling and historical evidence review

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run python -B variant_review_lab.py twice from chain/ai-engine.
The CLI checks the S09 manifest, its reports and the locally saved audit
6ba24d04d8ba4cf122c3a5c07f343fa62cea32c60b51f261cf791febc696270c.
It rebuilds the audit in two read-only SQLite transactions, then writes a
separate commitment under ~/.inpinity-ai/variant-reviews. A changed parent
or different historical inventory stops replay. The audit covers selected
records and cannot prove authenticity of the underlying dictionaries.

Each explicit alt_of link is looked up once, separately from form_of.
Greek targets also get a lookup dropping only combining breve and macron
when this changes the normalized key. Stress and breathing are retained.
Quoted pivot mentions refer to the original gloss even on a derived path.
The same mention across paths is one source. English candidates with a
whitespace-delimited backslash are compared as components while preserving
the entire original translation and index. No automatic equivalence or
change to Word DNA, S09, gematria or numeric commitments follows.

The lab looks for goh and gmh single-word translation listings in the
first 20 normalized English entries per pivot with exact surface. Up to
20 distinct language/spelling pairs per group are retained, with 20 local
entries per pair. Source senses remain unaligned. Empty lists indicate
no eligible leads within this scope. OCR tokens use Unicode word characters
and combining diacritics, NFC and case folding. Up to three page contexts
per spelling are stored. Shared spellings can recur across groups. The
modern and variant page unions each deduplicate by indexed PDF/page row.
Modern words use the original case-insensitive whole-word rules. Page
unions may overlap. No inferred ancestry, dates or semantic change.
