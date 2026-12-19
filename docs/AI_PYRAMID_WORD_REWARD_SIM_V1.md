# Word contribution simulation V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern) — Die Vorschau und der lokale Beleg simulieren die Vergütung. Ein bestätigtes Bild oder Wort erzeugt weder einen INPI-Transfer noch einen Anspruch auf Auszahlung.

Baseline c8bf064: operator confirmed 945 AI tests and previously 61
Explorer tests, main synced, real local reviewed POS lesson admitted
and recalled, lessons 34 -> 35, contexts 29 -> 30, conflicts 0,
chain height 6472, live check PASS. No private answer, hashes or
personal ledger contents committed here.

This is a non-redeemable accounting demonstration, not an actual
reward entitlement or independent-review workflow. The existing
synthetic Explorer Vault remains unchanged. Reuse its proposed
fixture values (100 demo units, 1 per contribution, 10 per UTC day).
No historical reservation is claimed. No real payment, wallet,
mint, external identity, signing, network action or AI recipient.
Fixed display recipient local-human-demo; no transferable balance.
A local operator can demonstrate both roles, but independent reviewer
authentication, self-payment prevention for actual funds, Sybil and
collusion resistance, source rights and economic approvals are NOT
implemented. No conversion into actual INPI. Existing economic
decisions stay open.

One operator-triggered preview checks current source report, stored
accepted review, exact active uncontested POS lesson in existing
Learning Core. No automatic claims or discovery. Explicit record
requires matching preview commitment and confirmation. Append-only
local SQLite ~/.inpinity-ai/pyramid-word-rewards/simulation.sqlite;
replay all <=100 receipts, check sequence, hash chain, daily limits,
budget and duplicate question/answer/review/lesson/context/normalized
answer digest. Uses existing private file helpers and transaction
lock. No private answer text in receipts, but commitments are not
anonymization. Checksums are not authentication or tamper resistance
against an attacker controlling the full local store. No cross-store
atomicity, no claim of independence. A later source or lesson change
does not retroactively revoke a historical simulation receipt.
No browser write route. Status and preview read only; missing store
returns zero receipts without creation. Explicit record changes only
the simulation store. UTC day rollover or ledger changes invalidate
preview. No background execution. No external payout or real resource
allocation.

CLI: python3 -B chain/ai-engine/ai_core.py pyramid-word-reward status
Preview uses the same query, sentence and question/answer/review pins
as word-lesson. Record repeats those arguments with action record,
--preview-id DIGEST --confirm after inspection. Six new synthetic
tests, expected 951 AI / 61 Explorer. Actual local acceptance pending.
