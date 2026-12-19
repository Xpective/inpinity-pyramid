# Archived sense contrast catalog V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline c7ee475: 967 AI and previously 63 Explorer tests confirmed.
Operator explicitly admitted first archived sense lesson; 36 lessons,
31 contexts, no conflicts. Exact recall matched, three informal
transfer probes: one match and two abstentions. No independent
evaluation or evidence of general language understanding.
Simulation unchanged: 99 available, one credited. Live PASS at 6952.

Read-only catalog of already saved word discoveries, not a new scan.
At most three selected languages, first two saved pages of each
current dictionary snapshot, eight displayed words per language.
Recheck representative Genesis digits and original dictionary
references. Reuse existing source sense identity logic. Count
distinct normalized complete displayed gloss tuples, not proven
distinct semantic meanings. Display up to three examples per word.
Only first 32 candidate senses considered per word for contrast.
No automatic labeling, selection, training, payment or new storage.
Missing current archive/index/source blocks command. Partial coverage
must not be interpreted as absence of meanings elsewhere.

CLI: python3 -B chain/ai-engine/ai_core.py pyramid-sense-catalog --languages de grc he
Four new AI tests, expected 971 AI and unchanged 63 Explorer.
Local acceptance pending.

## Live regression and compatibility fix

4737051 passed 971 AI tests, but the actual multilingual CLI raised
KeyError 'system' in source_record. Greek and Hebrew encoders return
letters, values, sum and digits without a system field. Latin/Russian
ordinal encoders include it. German-only catalog fixtures missed
this difference. Resolve system from the existing numeric-index
language policy, reject conflicting explicit systems and mismatched
digits/sum/available values or letters, and add the system only to
the temporary presentation encoding. Word DNA view had the same
assumption and is fixed as well. Original archived encoding, schema,
report references, and existing German report output stay unchanged.
Three new regression tests using actual Greek/Hebrew encoder shapes;
expected 974 AI tests. Live multilingual retry pending. No writes
to local data or consensus. Last live check height 7000, 36 lessons,
31 contexts, five candidates, PASS.
