# Research Explorer word context V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern) — Der isolierte Browserlauf erhielt bei `research-words` HTTP 503. Die Route ruft `pyramid-word-context` auf. Im leeren Testprofil fehlt dessen lokaler Wörterbuch- oder Zahlenindex. Eine positive Abnahme mit vorhandenem Index steht aus.

Baseline 04a0e94: 889 AI tests, 47 Explorer tests, live height 4542; owner
confirmed archive UI loads but numbers and technical details were unclear.

Add bounded read-only word context for three already indexed languages
(de, grc, he). First 100 matching index rows per default registered source,
group exact spellings with original line references, at most 12 displayed
per language; exact code matches first, then source line. Label partial
coverage/truncation, show normalized letters and values. No meanings inferred
from numeric matches. Sum matches do not assert the full letter sequence
exists in Genesis. Button runs existing exact Pyramid Lab word search.
All sample coordinates link to actual one-based slot on existing Pyramid
page; URL input validated and converted to row/position; original inspector
global index remains zero-based. Archive results/IDs unchanged; live index
context is supplemental and not part of archived commitment. Browser
context route is research opt-in only, read-only, no simulation or reward.
Collapse individual word cards, details and review forms; group words by language. For small sample paths, place clickable slots at actual relative row/column coordinates and number reading order; larger paths use a linear list. No new DB.
Three AI tests and one Explorer test expected (892 and 48). Browser
and Mac suite acceptance pending. No new knowledge or chain writes.
