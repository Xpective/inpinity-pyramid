# Local word research answers V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 0b7b4ae: operator confirmed 927 AI / 54 Explorer tests,
JS PASS, main 0/0, chain height 5843, memory unchanged. Live readable
Japan profile confirmed.

Explicit local operator replies, one immutable answer per question ID,
bounded 600 characters and 200-character source or calculation.
Recompute the DNA query server-side, check current report hash and
question commitment. No client-supplied question/report accepted.
Private SQLite ~/.inpinity-ai/pyramid-word-answers/inbox.sqlite,
100-record capacity, existing private file creation helpers. Same
submission is idempotent while its original report remains current;
changed submission rejected. Status reads by ID and CLI list do not
create a database. Old answers remain available via ID after index
changes; no automatic transfer to a new question. Local checksums
are not signatures or authentication. Existing loopback and explicit
research opt-in apply. UI loads status on demand, confirms submission,
shows pending review and source. No learning, reward, source validation,
or chain writes. Do not enter secrets in answers; local subprocess
arguments may be visible to local processes.

CLI: python -B chain/ai-engine/ai_core.py pyramid-word-answers list
Four new AI tests and one Explorer test; expected 931 AI / 55 Explorer.
Local/browser acceptance pending; restart only Explorer.
