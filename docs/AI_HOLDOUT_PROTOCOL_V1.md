# Independent evaluation preparation — Holdout protocol V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

2026-12-18. P1 prerequisite for AIC-047, AIC-044 and later AIC-027/071. Reuse existing learning_core context learner and curriculum.evaluation exact scorer, supplement improvement V7 development/test/retention. No new learning rule or competence certificate.

## Two-stage procedure

Independent examiner prepares a private question packet and separate answer key, retains their commitments before evaluation, and supplies independently retained lesson head. Use canonical pyramid_language.commitment, NOT raw JSON-file SHA-256. Question packet exact fields: schema=1, kind=holdout-questions, exam_id, author, questions (1..100). Each question exactly id/task/language/word/sentence using existing context schema. Key exact fields schema=1, kind=holdout-answer-key, question_sha256, answers (map all question IDs to exact expected label strings or null for explicitly expected abstention). Use unique opaque exam IDs; no real personal data. Examiner keeps solution file outside repository and away from predictor, until answers are frozen. An example public synthetic fixture is not independent evaluation.

Prediction requires both precommitted question/answer digests and expected lesson head. It reads no answer key and only runs existing core.predict on question fields. Reject normalized same-language sentence reuse across questions or any recorded lesson event, including superseded events, and duplicate/reused IDs. It does NOT prove semantic, near-duplicate, cross-language, dictionary/corpus, code or previous exam contamination absence. The examiner must independently check those, avoid repeated test tuning, document language expertise, license, sampling, ambiguity and label rubric. No real independent dataset is supplied yet.

Grade uses questions, frozen prediction report and answer key with all pins, checks coverage/order, policy and declared head, and does not access the learner. Report separates correct answer, wrong answer (including guessing when null expected), missed answer, correct abstention. Per-language/task counts, no confidence score or automatic threshold. No hidden test selection, no training or authority. Grade validates commitments, not authenticated authorship, timestamp, execution provenance or true independence. Operator must retain pins in independent custody, isolate key and learner, prevent replay/tuning on revealed tasks, review raw labels and independently attest results. No signatures, proof of actual model execution or trusted evaluator identity in V1. Local reports are private; prediction output contains labels, hashes not anonymization. Do not commit any private files or pins.

## CLI (from chain/ai-engine)

    python -B -m unittest test_holdout -v
    python -B -m unittest
    python -B ai_core.py holdout --demo
    python -B ai_core.py holdout

Normal status only reports awaiting_external_exam, no skill evidence. Actual two-stage usage with human-owned files outside Git:
    python -B ai_core.py --expected HEAD holdout --questions QUESTIONS --question-sha256 QPIN --answer-sha256 APIN > PREDICTIONS
    python -B ai_core.py --expected HEAD holdout --questions QUESTIONS --question-sha256 QPIN --answer-sha256 APIN --predictions PREDICTIONS --prediction-sha256 PPIN --answers ANSWER_KEY

PPIN is the independently retained report_sha256 from predictions, not the file hash. JSON reader bounded 64 KiB per file, rejects duplicates/nonfinite values. To compute QPIN/APIN in examiner environment: python -B -c 'from pathlib import Path; import sys; from knowledge.immune import read_candidate; from pyramid_language import commitment; print(commitment(read_candidate(Path(sys.argv[1]))))' FILE

Demo intentionally synthetic: four questions, one expected correct answer, two missed answers, one correct abstention. 17 new regression tests, 382 total expected (365 confirmed). Actual Mac/CI acceptance pending. Next independent human-authored and held-out language evaluation, then Skill Tree foundations without automatically assigning ranks or rights. No on-chain changes.

## Local and CI acceptance — 2026-12-18

Mac evidence at bfe2928: 17/17 Holdout tests, 382/382 full AI suite (5.652 s), clean main 0/0. Synthetic counts: 1 correct answer, 0 wrong, 2 missed, 1 correct abstention. Personal status awaiting_external_exam, no competence attestation. Both CI workflows success (repository-checks 50360470828, go-ci 50360470368). Holdout V1 accepted, not an actual independent exam. No private hashes stored.

[Examiner preflight V1](AI_EXAMINER_PREFLIGHT_V1.md) adds a private rubric and nonce-compatible answer-key validation. Legacy unsalted keys remain accepted; real exam preparation requires a secret random nonce.
