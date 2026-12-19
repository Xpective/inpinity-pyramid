# Local numeric dictionary index V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern) — Bei einem leeren Testprofil kann der Wortkontext trotz erfolgreichem Pyramidenlabor fehlen. Zuerst den Indexstatus für de, grc und he lesen. Kein automatischer Neuaufbau und keine Änderung persönlicher Daten.

Baseline 59fc883: owner reported 849 AI tests PASS, nine Reverse V2 tests
PASS and live first page with 185 entry hits, 137 unique spellings, 134 codes.
No private dictionary content copied here.

Operator-only CLI, no agent scheduling or browser write endpoint.
Separate ~/.inpinity-ai/numeric-index/index.sqlite, directory 0700,
file 0600. Read-only dictionary snapshot; no changes to original dictionary,
lessons, links, exams, genesis or rewards. Existing numeral encoder reused.
Each explicit build processes 1–10 pages, 1000 source rows each. Page
transaction atomically records codes and cursor; resume after interruption.
Default source is lexicographically first for requested language; explicit
--source selects a registered source. Source ID/digest/language/system/policy
bound to progress. A declared digest is not a new verification of source files.
Index assumes registered dictionary sources are immutable; new or edited
source contents under unchanged ID/digest are not comprehensively detected.
Returned lookup rows are checked against the current source and encoder.
No automatic rebuild/reset; index is a derived local cache, not knowledge.
Encoding changes require a new policy/schema and explicit rebuild.
Unsupported words skipped; no invented transliteration.

CLI from chain/ai-engine:
  python -B ai_core.py numeric-index status --language de
  python -B ai_core.py numeric-index build --language de --pages 10
  python -B ai_core.py numeric-index lookup --language de --digits 45
Repeat explicit build until complete. Lookup returns at most 100 entries
with source lines, encoding, digits/sum match fields and continuation cursor.
Leading zeroes preserved. Results include completion status; absence in a
partial index is not absence from dictionary. No geometry scan in this
increment; use pyramid-lab for targeted paths or dictionary-reverse V2 for
page discovery. No significance inference or new learning.
Tests: six test_numeric_index cases; 855 AI total expected.
Next: read-only index-to-pyramid join and statistical controls; mirror,
arithmetic, zigzag families; human-reviewed research proposals.
