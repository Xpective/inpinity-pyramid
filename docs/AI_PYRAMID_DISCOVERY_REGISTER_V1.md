# Local full-Genesis discovery register V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 8fa5e3d: 902 AI, 50 Explorer tests passed at 31c2288; letter
overlay Node regression passed at 8fa5e3d. Live check port 8001 height
4958. Three first pages: de 38/64 in 5.57 s, grc 15/64 in 5.50 s,
he 31/64 in 5.51 s. 84 language/code hits, not necessarily distinct across
languages. Existing scans did not persist their full JSON reports.

Explicit CLI next computes one page (including misses) and stores the
full report and continuation atomically in private SQLite at
~/.inpinity-ai/pyramid-discoveries/register.sqlite. status and show are
read-only. next resumes at saved cursor for current source/progress,
Genesis and policy snapshot; complete snapshot returns without recompute.
No arbitrary report import. Initial pages must be regenerated once.
Old snapshots are preserved and listed by status; show --snapshot HASH
--after-code CURSOR reads the specified saved page (empty cursor = first).
After index expansion, new snapshot starts at first page; do not merge
coverage across snapshots. Hash checks detect inconsistent records, not
malicious rewriting of the local store. 4096 pages / 256 MiB payload cap,
2 MiB per page; no automatic deletion. Existing read-only discovery
command and Explorer unchanged. No learning, approval, token or chain
writes; no background process or external access.

CLI: python -B ai_core.py pyramid-register next --language de
     python -B ai_core.py pyramid-register status --language de
     python -B ai_core.py pyramid-register show --language de

Five new AI tests, expected 907; Explorer unchanged (50). Mac acceptance
and browser integration pending.
