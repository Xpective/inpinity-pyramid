# Contextual questions V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Local acceptance at 9cff985: 25 Explorer tests, synthetic settlement 99/0/1, full system check PASS. No real payment or learning.

The existing AIC-038 queue remains unchanged, including report hash. New local contextual-questions command resolves selected case IDs against reasoning, link versions against active links, and lesson commitments against due records. Original sentence/claim and declared source/locator shown; sense labels use existing dictionary lookup where possible, unresolved identifiers explicitly labelled. Up to 12 evidence rows per question. Generic predicates remain visible, not rewritten into unsupported claims. Both ledger heads rechecked; not an atomic cross-store snapshot. No external evidence verification, writes, payment or answer submission. Private local text is intentionally returned only via existing loopback/custom-header gate, never public hosting. Technical IDs in details.

Tests: from chain/ai-engine python -B -m unittest test_contextual_questions -v (5 expected); from repo root python -B -m unittest discover -s chain/explorer -v (26 expected). Restart Explorer, load AI Questions. Compare audit before/after. New API GET /api/v1/ai/contextual-questions. Existing curiosity API stays unchanged. No reward reserved; persistent reviewed answer workflow remains next.
