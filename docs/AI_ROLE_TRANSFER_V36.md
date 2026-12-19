# Private German negative-object trial V36

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern) — Die Übertragung auf unabhängig erstellte deutsche Sätze bleibt eine eigene Prüfung. Die synthetische Testsuite ersetzt diesen Versuch nicht.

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

## Automatic synthetic batch

From chain/ai-engine run `python -B maus02.py`. The default data root
is ~/.inpinity-ai. The script creates role-transfer/maus02 with local
plaintext questions, answer key, rubric, manifest and predictions. It
grades via the regular V36 replay and prints the sentences in case order.
Repeated runs reuse an identical packet and replay the saved predictions.
A conflicting or incomplete packet stops the run without replacement.

The fixed partner pools supply three device pairs, three prey pairs
and three ambiguous controls. The latter include two negated controls.
Eligibility uses overlap screening and dictionary syntax before prediction.
The expected labels are template intentions. The script resolves the two
German Maus sense IDs by exact gloss, independently of dictionary order.
Synthetic labels are public design choices. This demonstration cannot
certify examiner independence or transfer to unseen natural sentences.
No training command is run.
