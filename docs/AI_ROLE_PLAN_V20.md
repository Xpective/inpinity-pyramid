# Planning practice from German role exams V20

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine use the existing exam and retained prediction digest.

```sh
python -B ai_core.py role-exam plan --exam-id trial01 --prediction-sha256 "$PPIN" --limit 3 --minutes 35
```

The command repeats the [V19 analysis](AI_ROLE_ANALYSIS_V19.md) and
examiner checks. Compare analysis_sha256 with the prior report digest.
Each gap group gets a predefined question and exercise. Wrong answers
rank first, followed by affected case count descending and stable lexical
ties. Review times are planning estimates. A task that does not fit is
deferred and smaller tasks can still fit. Defaults are 12 tasks and 60
minutes. Limits follow the curiosity scheduler but this budget is local
to this command. Controls preserve successful outcomes and their reasons
even under a zero budget. Case numbers refer to the original question order.

Use fresh practice material and retain separate unseen evaluation cases.
No exam text, labels or rationales are copied to the plan. No examples
are generated or saved, tasks executed, thresholds changed or lessons
activated. A single packet cannot establish generalization.
