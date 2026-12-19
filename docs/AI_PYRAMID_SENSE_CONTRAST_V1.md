# Fixed Hebrew contrast diagnostic V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 2236c30: multilingual catalog and live system PASS (height
7055); 36 persistent lessons, 31 contexts. Manual Hebrew contrast
baseline 0/6 correct, 0 wrong, 6 abstentions. Two temporary examples:
2/6 correct, 0 wrong, 4 abstentions; ambiguous probe tied 2:2.
Original memory and synthetic vault unchanged. Full post-fix unit
count 974 not independently confirmed in the provided transcript.

This fixed diagnostic reproduces the six previously authored cases,
separating near-context and unseen-neighbor groups, and adds one
draft shortcut control (stone difficult to lift) plus the ambiguous
probe. The control deliberately exposes lexical overlap errors.
No independent evaluation, source truth claim, or parameter changes.
The two manually specified glosses must map uniquely to the exact
current archived adjective senses. Reject stale inventory, missing or
ambiguous labels, or overlap with any historical lesson sentence.
Use existing Core.exam and replay into temporary memory for exactly
two fixed draft examples. No persistent writes, automated admission,
new rewards, optimizer, or adaptive loop. Temporary count separate
from original memory. Re-read persisted memory to detect concurrent
changes; not a cross-store atomic snapshot. Existing policies unchanged.

CLI from repository root:
python3 -B chain/ai-engine/ai_core.py pyramid-sense-contrast

Four new unit tests; expected 978 AI and previously 63 Explorer.
Local acceptance pending. Human-authored draft labels are not
independently validated linguistic benchmark data.
