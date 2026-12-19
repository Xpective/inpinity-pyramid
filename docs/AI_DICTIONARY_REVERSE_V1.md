# Dictionary reverse research V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Owner reported local acceptance at 4f02b69: 840 AI tests (including six Lab tests), 45 Explorer tests, live Lab discovery and full system PASS; seven encodable active vocabulary entries. No private records included here.

This increment extends the existing Pyramid Lab in the CLI, using dictionary_sources and dictionary_entries in the existing local dictionaries.sqlite, opened read-only. No schema migration, persistent index, network fetch, exam data, or model/ledger changes. One language, one registered source, at most 1000 entries in source line order per invocation. Default first source; explicit source plus next_after_line continues the page. Up to 32 sources listed, report binds declared source digest and actual reported results (not re-verification of source files). Continuation is not an immutable multi-page snapshot. No automatic progression.

Discovery examines exact concatenated letter values (4–24 digits, at least two letters); explicit --digits examines exact concatenations and sums separately, preserving leading zeros. Existing encoding rejects unsupported characters, no invented transliteration. Each distinct target uses five existing path layouts, two directions and three source choices. Counts overlap; positive_queries counts search variants, not independent evidence. One representative path per displayed entry, maximum 24 entries, prioritizing longer codes then source line. All eligible targets in the page are counted before display selection. Explicit target path report also returned for no dictionary match. Results are exploratory, not a significance test, etymological evidence, or proof of meaning. A word's inclusion in an imported source is not learned knowledge. No real payment or admission.

From chain/ai-engine:
  python -B ai_core.py dictionary-reverse --language de
  python -B ai_core.py dictionary-reverse --language grc --digits 888
Continue with --source ID --after-line NEXT (and same language/target).
Test: python -B -m unittest test_dictionary_reverse -v (5 tests).
Next: measured local performance and coverage; browser display; optional persistent numeric index with provenance and explicit operator-controlled build; controls for predeclared test families; mirror/arithmetic extensions. No changes to V36 or existing Explorer.
