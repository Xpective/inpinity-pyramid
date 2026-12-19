# Dictionary reverse research V2 — provenance and geometry

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

At cba9401 the owner reported 845 AI tests, 45 Explorer tests, and a live
German dictionary page of 1000 entries, 215 skipped, 19,710 path queries
and 185 matched entries. These are entry counts, not unique words or
statistical evidence. The repeated display of one spelling motivated V2.

Schema 2 keeps V1 counts and adds unique words, distinct matched codes,
entry_lines and spellings. Group by NFC spelling (case preserved),
code and fields within the current page; all source line references retained.
No grouping across pages or sources. A dictionary headword can be a
loanword, inflected form, proper name or other entry, not proof of origin.

For displayed codes only, compute exact physical chains using the existing
hybrid search across all five path families and both directions, with
canonical min(forward slots, reverse slots). Each mode has at most 900
windows so limit 1000 does not truncate. Classify pure Pi/Phi availability
(the two may overlap) and hybrid-only. Identical physical chains from
different directions or row/stream are counted once. Compare displayed
distinct codes for identical full physical chains; partial overlaps not
counted. No independent significance inference. Original representative
sample and query counts stay available. No writes or new permissions.

Tests: nine test_dictionary_reverse tests expected, 849 total AI tests
assuming no other changes, 45 Explorer tests. No new persistent index yet;
next assess the live counts, then design index and preregister controls.
No changes to V36, ledger, chain or Explorer.
