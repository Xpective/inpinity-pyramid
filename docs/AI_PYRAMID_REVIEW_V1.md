# Pyramid Research Review V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 24c7978. Operator reported full control calculation PASS:
9,999 permutations, 330 test labels, zero Bonferroni-adjusted p <= .05.
The pasted suite output was from earlier commit 1e93496; 880 tests at
24c7978 not yet confirmed by that output.

Separate local read-only review preview inspired by existing Curiosity
task conventions. No change to linguistic Curiosity, queue hashes,
answer inbox, model, ledger, chain or vault. Explicit CLI
python -B ai_core.py pyramid-review --trials 9999
recomputes the fixed controls exactly once and includes the full report.
Three target questions plus one method question, at most four tasks,
estimated 40 review minutes. For each target select lowest unadjusted p
among positive observed counts with deterministic commitment tie break.
If no hits, ask about scope and operation limits instead. Cross-check
selected statistic with existing descriptive engines, include actual sample
coordinates and calculations, control mean as rational numerator/denominator,
raw and adjusted p numerators, family size and control report commitment.
Questions are exploratory, including when corrected positive count is zero.
Selection is not independent confirmation or a new significance test.
No claim of evidence for language meaning. No dictionary lookup or
private data access in this preview. No persistence, web endpoint,
automatic execution, reward, source verification or admission.
Four additional tests, expected 884 AI tests if no other changes.
Next: explicit local human review of selected evidence, then a separate
reviewed mathematical record format and teaching examples.
