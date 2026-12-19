# German role evaluation V17

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine with a local dictionary and lesson store.

```sh
python -B ai_core.py role-holdout --demo
```

These eight public development cases demonstrate paired predictions only.
V12 proposes a sense from roles. V13 checks partner sensitivity without
extra cues. Both use the same lesson state and dictionary transaction.
Review records are used only for overlap checks and checkpoint binding.
The comparison evaluates the underlying predictors. V16 compares selected
reviews and makes no predictions. Demo glosses describe V12 proposals.

## Separate prediction and grading

Use the [holdout packet format](AI_HOLDOUT_PROTOCOL_V1.md) and examiner
preflight with 1–32 German sense cases. The private key needs a random
nonzero 32-byte hexadecimal nonce. Use dictionary sense IDs for answers,
or null for a required abstention. Check label validity independently.
Keep the key with the examiner until the prediction digest is retained.
Set HEAD_PIN, QPIN and APIN to the independently retained lesson_head,
question_sha256 and answer_key_sha256. Use a private working directory
for the files and a fresh output filename.

```sh
python -B ai_core.py --expected "$HEAD_PIN" role-holdout \
  --questions questions.json --question-sha256 "$QPIN" \
  --answer-sha256 "$APIN" > predictions.json
```

Retain report_sha256 from predictions.json externally as PPIN before
revealing answers. Grading repeats the prediction and requires exact
agreement with the saved report and digest before reading the key.

```sh
python -B ai_core.py --expected "$HEAD_PIN" role-holdout \
  --questions questions.json --question-sha256 "$QPIN" \
  --answer-sha256 "$APIN" --predictions predictions.json \
  --prediction-sha256 "$PPIN" --answers answers.json
```

Keep the original environment available for replay. Even unrelated review
changes can invalidate the checkpoint. Each column counts correct answers,
wrong answers, missed answers and correct abstentions. errors_avoided and
correct_withheld count V12 answers withheld by V13.

Screening rejects normalized German lesson history, selected development
probes and exact word/sentence review hashes. It cannot detect all variants,
prior informal exposure, biased sampling or dependent examiners. Report
digests alone cannot prove chronology. No result authorizes learning,
promotion or certification. Keep reports local.
