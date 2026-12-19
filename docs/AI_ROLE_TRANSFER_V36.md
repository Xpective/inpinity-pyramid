# Private German negative-object trial V36

Use a fresh ID under ~/.inpinity-ai/role-transfer. Files are private
plaintext. An examiner should supply new original German sentences and
choose dictionary senses or explicit abstention before prediction.
Prefer an independent author unaware of predictions. Include new partners,
affirmative controls, ambiguous controls and negated objects. Do not copy
development examples. Record selection criteria and reasons honestly.

```sh
python -B ai_core.py role-exam prepare --transfer --exam-id maus02 --word Maus --source local
python -B ai_core.py role-exam predict --transfer --exam-id maus02
python -B ai_core.py role-exam grade --transfer --exam-id maus02 --prediction-sha256 "$PIN"
```

PIN is the prediction report_sha256 saved separately before grading.
The normal V18 packet and rubric checks still apply. Existing lesson,
probe and review checks apply to the question and its projection. Exact
normalized overlaps with other role exams, transfer packets and local role
practice files are rejected, including projected forms. This cannot detect
paraphrases, outside exposure or examiner dependence. Related cases in
one packet are not statistically independent. Adding overlapping files can
invalidate a later replay. Existing role-exams remain separate.

Compare V12 with V12 plus a single experimental fallback. For five words
with a sole negative marker keine directly before the focus object,
require a unique matching case analysis before and after replacing
keine with eine. Only a V12 proposal on the projection can fill the
negation abstention. The event remains negated. V13 remains a separate
reference. Its safeguards and production behavior are unchanged.
V35 supplies no predictions to this trial.

Grading replays all predictions before reading the answer key. Changes
are one-based case numbers relative to V12. Regressions lose an exact
match including correct abstention. New wrong answers also include
previously missed questions answered incorrectly. Always inspect both.
Controls include unsupported forms. No changed cases give no evidence of
improvement. No lesson or link is written and no rule is activated.
