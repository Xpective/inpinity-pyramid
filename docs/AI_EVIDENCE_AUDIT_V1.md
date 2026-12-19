# S09 / D02 / D05 evidence audit V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine run python -B evidence_audit_lab.py twice. The default
home is ~/.inpinity-ai. The lab checks the pinned S09 manifest and all seven
reports, then rebuilds the same alignment from dictionaries.sqlite before
auditing local gaps. This checks the selected evidence, not the entire
dictionary. The two SQLite files are opened read-only in separate transactions.
The new content-addressed report lives under evidence-audits. No imports,
model updates or edits to earlier reports occur.

A gap means zero exact-surface local senses returned the proposed English
pivot through the V2 gloss parser. The Mac baseline has Hebrew חכמה and
Greek φῶς in this category. Each inspected sense has a source ID, line,
digest, index, explicit gloss fields and parser terms. Reason precedence

- surface_variant covers a different surface from normalized lookup.
- form_excluded covers an explicit form-of relationship or tag.
- parser_hit denotes a matching V2 term.
- pivot_in_longer_gloss denotes a whole-token mention missed by V2.
- raw_only denotes a mention in raw_glosses only.
- no_gloss means no usable gloss strings.
- pivot_absent means no whole-token mention in the inspected gloss strings.

Empty entries or senses may yield an empty reason map. Explicit alt_of and
form_of links get one hop, up to 10 distinct sense/link/target tuples and
20 entries per lookup. Links in the terminal show type, spelling and count
of linked parser hits. English candidates come from the same exact English
entry and label as an exact listing in another proposed language. At most
40 are retained. The terminal prints up to 10 distinct spellings and eight
sense samples. Review the report before accepting an alternative.

The historical scan checks every stored OCR text against its stored SHA-256,
including pages with no matches. It commits an ordered inventory of references.
It cannot prove source authenticity, completeness or OCR accuracy. German
queries use Unicode case-insensitive whole-word boundaries with no stemming.
A compound such as Lichtquelle does not count as Licht. Older substring
reports use a different metric. The report retains the first context per
matching page for up to five pages per word, original character offsets and
source digests. Counts cover every indexed page. No dates, historical lineage
or shared meanings are inferred. Keep excerpts local and review licensing.
