# Local research archive in AI Studio V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 2d32d60: 889 AI tests passed, live check height 4494, archived full report with four pending questions. The previous 45 Explorer tests passed at 539436a.

Separate explicit --enable-research-review flag (default off). Existing loopback Host, same-origin POST, bounded JSON and custom header restrictions remain. Fixed CLI mappings: GET research-status, POST research-show, POST research-review. All three are opt-in. No report preparation or arbitrary CLI actions via HTTP; no private paths or user-defined home. No authentication of a human identity; confirmation is a local UI/CLI safeguard, not an authorization system for shared hosts. Archive storage and immutable decision semantics remain unchanged. The UI shows archived reports, questions, evidence and existing decisions, requires own note, checkbox and confirmation dialog, reloads saved state. No statistical recomputation, learning or payments. Two additional bridge tests; expected 47 Explorer tests, 889 AI tests unchanged. Local acceptance and browser check required.

Start from repository root:
python -B chain/explorer/server.py --enable-answer-inbox --enable-research-review
Open http://127.0.0.1:8000/explorer/ai.html#ai-research-archive
If already running, stop only Explorer and restart with the new flags. Never expose this bridge publicly.
