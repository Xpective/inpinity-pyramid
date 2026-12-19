# Examiner preflight V1 — preparing the first external language exam

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

2026-12-18. P1 prerequisite for AIC-047/044 and later AIC-027/071. Holdout V1 accepted at bfe2928. This examiner-side command validates declared question/answer/rubric consistency and returns commitments. No model access, network, automatic writing, evaluation of actual language expertise, signature verification or authorization.

## First real exam — proposed starting scope

Start with German sense disambiguation, using the existing learner's exact label convention agreed before authoring. Suggest 20 independently authored, unexposed sentences: different meanings, fresh contexts, ambiguous cases with explicitly justified abstention. Add English and other languages only when a qualified human examiner is available and the intended label space and sampling are agreed. This is a proposed pilot size, not a pass threshold or a representative language proficiency exam. The learner currently requires explicit lessons; dictionary inventory does not equal learned contextual skills. Keep training material separate from held-out material. The independent examiner should inspect near-duplicates and translations, not just exact matches, and independently review correctness, ambiguity and rights. No actual exam has been obtained.

## Examiner-side private files

On a separate examiner machine/account outside Git, with the solution key and rationale not available to the learner. Use existing question packet format (see AI_HOLDOUT_PROTOCOL_V1.md). Example shape only, NOT independent exam content:

    {"schema":1,"kind":"holdout-questions","exam_id":"example-only","author":"example-examiner","questions":[{"id":"q1","task":"sense","language":"de","word":"Bank","sentence":"Die Bank am Fluss"}]}

Calculate the canonical question digest using pyramid_language.commitment, not the raw file hash. Answer key retains existing schema and adds a secret nonce:

    {"schema":1,"kind":"holdout-answer-key","question_sha256":"REPLACE_WITH_QPIN","answers":{"q1":"Sitzplatz"},"nonce":"REPLACE_WITH_SECRET_RANDOM_HEX"}

Generate a fresh 32-byte nonce privately for each real key: python3 -c 'import secrets; print(secrets.token_hex(32))'. Never share it with the learner before prediction. A hash of a small answer set alone can permit offline guessing. Nonce format is validated, but its entropy, secrecy and generation process are not proven. The digest is not encryption. Legacy unsalted keys remain accepted by Holdout grading for backward compatibility; examiner preflight requires nonce. Do not use the fixed synthetic nonce for a real exam.

Rubric example (private, in the same question order, exactly one row per question):

    {"schema":1,"kind":"holdout-rubric","examiner":"example-examiner","expertise":"declared relevant expertise","sampling":"declared sampling method","items":[{"id":"q1","rationale":"reason for exact label or justified null","source":"source or original author reference","rights":"original","rights_reference":"declared origin or permission reference"}]}

Allowed declared rights: original, public_domain, licensed, permission. Nonempty rationale/source/rights reference required. Examiner label must match question author. These are declarations, not verified claims. Review real licenses and provenance; do not include sensitive identifying information. Use fresh opaque question IDs. Each input file is bounded to 64 KiB.

## Workflow

1. Operator obtains the lesson head with ai_core.py holdout and shares only necessary context and the head, not private lessons. Agree the rubric and evaluation scope before seeing holdout questions.
2. Examiner prepares private files, validates and independently retains all pins:
       python -B ai_core.py --expected HEAD examiner --questions QUESTIONS --answers ANSWER_KEY --rubric RUBRIC
   No ledger access; HEAD is an independently retained declaration. Share question packet and required question/key pins and HEAD only; keep rubric and key private. Preflight report is local and does not attest independence or actual execution.
3. Operator predicts using holdout command, freezes prediction report and returns its independently retained digest to the examiner.
4. Examiner grades with the original pins and private key using holdout grading. No learner access in grading. Review results separately before any competency claim. Do not reuse revealed items as independent holdouts. Keep reports and all private files outside Git. No automatic skill rank or rights.

## Verification

    python -B -m unittest test_holdout test_examiner -v
    python -B -m unittest
    python -B ai_core.py examiner --demo
    python -B ai_core.py holdout

12 added tests (394 total expected, 382 confirmed). Synthetic preflight and grade should match the existing 1 correct/0 wrong/2 missed/1 correct abstention distribution. No real exam, no independent attestation. Local/CI acceptance pending.

## Local and CI acceptance — 2026-12-18

Mac evidence at 33f09a5: Holdout 17/17, Examiner 12/12, total 394/394 (5.658 s), clean main 0/0. Nonce-bound synthetic preflight and grade: 1 correct answer, 0 wrong, 2 missed, 1 correct abstention. Personal status awaiting_external_exam, no competence attestation. Both CI workflows success (repository-checks 50361764111, go-ci 50361764053). Examiner V1 accepted, no real independent exam yet. No private hashes stored.
