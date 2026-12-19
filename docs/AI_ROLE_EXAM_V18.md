# Examiner-authored role cases V18

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine with the target dictionary and lesson state.
Use a fresh exam ID and original German sentences. The examiner should
choose a sampling plan and expected meanings before seeing predictions.
Record ambiguity explicitly. Zero means the rubric expects abstention.
Select each dictionary sense by its displayed number. The author declares
original authorship at confirmation. Enter on an empty sentence ends
the list. Up to 32 cases for one word are supported.

```sh
python -B ai_core.py role-exam prepare --exam-id trial01 --word Maus --source examiner
python -B ai_core.py role-exam predict --exam-id trial01
```

Record the preparation report separately. Before grading, independently
retain report_sha256 from predict as PPIN. The prediction file is created
once. To recover the digest, inspect the saved predictions.json locally.

```sh
python -B ai_core.py role-exam grade --exam-id trial01 --prediction-sha256 "$PPIN"
```

Files are local plaintext under ~/.inpinity-ai/role-exams/trial01 by
default. Each new exam directory uses mode 0700. questions.json and
manifest.json are needed for prediction. The examiner can remove
answers.json and rubric.json to private custody before prediction and
restore them before grading. Protect the private nonce and answer key.
The same user can access all files by default. Local separation cannot
attest examiner independence, honest sampling or order of operations.

[V17](AI_ROLE_HOLDOUT_V17.md) performs overlap checks and replay grading.
The dictionary menu supplies sense IDs without running prediction.
Known sentences may be rejected. Related wording, other prior exposure
and imperfect labels still require human review. Keep all inputs and
the lesson and review stores unchanged through grading. No new lesson
or review is recorded. Self-authored trials remain development evidence.
