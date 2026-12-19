# German role exercise candidates V21

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine using an existing V18 exam and its retained
prediction digest. The following preview leaves all files unchanged.

```sh
python -B ai_core.py role-exam exercises --exam-id trial01 --prediction-sha256 "$PPIN" --limit 3 --minutes 35
```

Append --export-practice to create ~/.inpinity-ai/role-practice/trial01.json
once under the default home. No file is written for an empty result.
Inspect it with the existing practice preview.

```sh
python -B ai_core.py practice --file "$HOME/.inpinity-ai/role-practice/trial01.json"
```

The [V20 plan](AI_ROLE_PLAN_V20.md) selects tasks after verified replay.
Only Maus with benutzt and jagt is supported. A fixed list of masculine
nouns and templates proposes two object examples and an ambiguous
contrast candidate, two polarity pairs and two swapped-role pairs.
The dictionary and V7 check word classes and a single article-based
reading. Humans must judge plausibility, case, intended sense and
whether a genuine counterexample exists. Skip implausible examples.

Partner tokens are excluded from German lesson history, selected public
probes and questions in up to 128 local role exam directories. Malformed
exam packets stop generation. Exact syntax and role review hashes exclude
matching sentences. Unavailable partners and unsupported tasks appear
in missing. This screening does not cover unpublished external exams,
paraphrases or all prior exposure. Reserve fresh evaluation cases.

Templates never receive the answer key or rationales. The exported packet
contains no labels. Previewing practice does not train. Explicit lesson
confirmation changes the lesson head and prevents replay of the original
exam against the new state. Preserve the baseline before training.
