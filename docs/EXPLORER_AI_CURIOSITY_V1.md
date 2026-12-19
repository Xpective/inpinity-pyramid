# AI Studio — Curiosity questions V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

AIC-038 local browser adapter. First read-only step of [PoLT draft](AI_LEARNING_TEACHING_REWARDS_V1.md). Uses existing ai_core.py curiosity with fixed limit 10 / 60 estimated human review minutes. No demo fallback, external calls, answer submission, learning, settlement, reward reservation or vault. The question text is a generic review prompt with local references; contextual answer workflow remains future work. The proposed 1 simulated INPI is a label, not a balance or payout promise. AIC-051 and DEC-026 remain unactivated.

GET /api/v1/ai/curiosity requires X-Inpinity-AI: 1 and existing loopback Host restriction. No query parameters or POST accepted. Same bounded subprocess and semaphore as existing AI reads. No private references in Git or public hosting. Results are not atomic snapshots across both stores. UI serializes calls with the existing memory and ask operations and displays task references as text.

Local acceptance: restart only Explorer, open /explorer/ai.html, select AI Questions and Load review questions. Run python -B -m unittest discover -s chain/explorer -v (15 tests expected), then python -B chain/explorer/local_check.py. Compare audit heads before and after curiosity. No actual payments or new rights. The repository CI now includes Explorer unit tests and JavaScript syntax checks. All acceptance pending until executed.
