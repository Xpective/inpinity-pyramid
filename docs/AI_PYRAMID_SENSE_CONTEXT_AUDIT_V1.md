# Lexical context coverage audit V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 2e88d20: 978 AI tests passed, previously 63 Explorer tests.
Actual fixed Hebrew diagnostic: two correct near-context predictions,
four unseen-neighbor abstentions, one wrong shortcut-control prediction,
and one ambiguous tie. 36 persistent lessons, 31 contexts, no conflicts,
live PASS at 7251, Git synced.

Explain the existing predictions; never replace or correct them.
Read-only audit reuses the already validated fixed contrast diagnostic
and two temporary draft examples, with no persistent changes. List
non-focus tokens covered and missing in active, uncontested contexts
supporting the original answer. Require a single context to cover all
query tokens for the coverage status; union coverage alone is partial.
Show up to eight supporting contexts, deterministically ordered.
Exact recall and abstention are separately identified. Coverage does
not validate meaning, grammar, word order, or source truth. Every
case remains subject to human review. No threshold fitting, automatic
admission, new rewards, or changes to prediction policy or consensus.
Existing reports and schemas unchanged. Not an independent benchmark.

CLI: python3 -B chain/ai-engine/ai_core.py pyramid-sense-context-audit
Four additional tests, expected 982 AI and unchanged 63 Explorer.
Local acceptance pending.
