# Truth Triangulation V1 — AIC-040

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

2026-12-18. Partial P1 candidate: symbolic Pi/Phi/Axis analysis of existing local V6 inferences. Not a general truth classifier, independent proof engine, or statistical confidence score. Uses Reasoning V6 and Counter-Mind V1; verifies report digest, case coverage and shared ledger heads. Existing Memory/Immune/Curiosity and lexical evidence.compare remain separate: no coercion of linguistic evidence scopes into local relation claims; no admission, new inference rules or external evidence fetching. Numeric Pi/Phi matches never count as evidence. AIC-040/041/042, C01/C04, S04/S05.

Pi: local rule derivation, counterevidence present, or premise integrity issue. Rule derivation is not a formal proof of truth. Phi: exact scoped active direct supports only; distinguish internal reason/ reviews, sources shared with premises, and distinct declared source names. The latter is not authenticated external evidence; copied sources, forged locators and common controllers remain possible. No source content or independence verified. Axis: block on premise integrity or counterevidence regardless of support, otherwise hypothesis_only, internal_review_only, premise_source_only or external_evidence_review (a request for external verification, not a claim that external evidence exists). Withdrawn records excluded. Existing narrow countercheck normalization and 500-case cap apply; --word limits existing reasoning subjects/focus. Alternative derivations remain merged by V6, not complete proof search.

All results require human review. Verified truth count is always zero in this version. No private raw statements or source names in output; commitments are not anonymization. Separate read-only ledger snapshots, not cross-DB atomic. No persistent reports, authority, execution or promotion.

## Verification

    python -B -m unittest test_triangulation -v
    python -B -m unittest
    python -B ai_core.py truth --demo
    python -B ai_core.py truth

Optional --word, global --expected, subcommand --expected-links. Demo: one hypothesis_only, one external_evidence_review, one blocked; zero verified truths. Sixteen new synthetic regression tests, 360 expected total (344 confirmed); Mac/CI pending. Next independently authored evidence/holdout protocol before competence claims, Skill Tree and specialization. No change to existing integration report schema.

## V6 premise-identity regression and correction — 2026-12-18

Local evidence at 0fe3285: Truth Triangulation 12/16 passed, total 356/360 passed (four failures); personal report has one internal_review_only, one hypothesis_only and zero verified truths. Existing integration report reproduced (five evaluated components, twelve bindings, no writes or authority). Main clean 0/0. GitHub repository-checks 50358037163 failed; go-ci 50358037122 succeeded. AIC-040 is not accepted. No private commitments stored here.

Root cause in the existing reasoning.build loop: the outer identity fixes its value, but for instance_of/refers_to the inner loop iterated all supported identities with the same subject/predicate/sentence. The second hop used the outer value while the first premise could be another relation. This incorrectly merged the direct conclusion into its own premises, falsely attributed direct support to premise sources and could also borrow support for a denial-only relation. This is a real V6 defect, not merely a Truth Triangulation test expectation problem.

Fix the producer by iterating only rows of the exact outer identity. Retain the by_subject index for the second hop, existing rule/claim IDs, active support/denial checks, same-scope rules and conservative merging of genuine alternative derivations. No ledger rewrite, no changes to truth-promotion policy. Existing four failing test assertions retained; strengthen direct-support regression in Truth and Counter-Mind. Five new V6 tests cover separation of direct conclusion, multiple class targets, denial-only target, multiple reference targets and legitimate alternative paths with multiple source records. Reports derived from affected histories may change their digest; old reports are historical and not silently reinterpreted. The existing V6 alternative-path union is still conservative, not full proof search. Mac and CI acceptance pending: 15 V6 tests, 16 Truth tests, 12 Counter-Mind tests and 365 total expected. Continue to independent evidence protocol only after actual acceptance.

## Local and CI acceptance — 2026-12-18

Mac evidence at 73ea499: V6 15/15, Counter-Mind 12/12, Truth 16/16, total 365/365 (5.483 s), clean main 0/0. Demo blocked/hypothesis/external review one each, zero verified truths; exact two premise groups for direct evidence. Personal report unchanged: one internal review and one hypothesis, integration digest reproduced, six review tasks. Both CI workflows success (repository-checks 50358935142, go-ci 50358935133). AIC-040 partial V1 accepted, no private hashes stored.
