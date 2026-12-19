# English route comparison V29

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run from chain/ai-engine with the V21 packet budget and original prediction digest.

```sh
python -B ai_core.py role-exam convergence --exam-id maus01 \
  --prediction-sha256 "$PREDICTION_SHA256" --limit 3 --minutes 35
```

This stage replays V28 and binds its digest. Each visible term, middle and
end combination counts once. References are one-based pairs of definition
group and V28 extension position for that term. Shared ends require two
different English starting terms. Different middles take priority over
routes that reuse one intermediate word. Source IDs count visible second
step dictionary sources only. No independence or translation is inferred.

Sense reviews flag intermediate words whose source, line and zero-based
sense records show different endpoint sets. These are review prompts.
Alternatives can be compatible or caused by the bounded V28 sample.
The report carries limited groups, truncated terms and deferred counts.
It makes no assertions about omitted paths or real-world events and
does not write lessons or links.
