# Local INPINITY system acceptance

> [Stand 20.12.2026 · Betrieb](../../docs/PROJECT_STATUS_2026-12-20.md#betrieb) — Der Mac-Browserlauf bestätigte den Chain-Teil über /api/v1/ai/chain-check. Für die vollständige Abnahme mit persönlichem Lernspeicher nach dem nächsten Start im Repository `python3 -B chain/explorer/local_check.py --port 8001 --wait 120` ausführen.

Use the existing isolated production-candidate node home and the AI Studio server.
Do not reset or initialize a node. Start the node and Explorer in separate terminals.

From the repository root, in a third terminal:

```sh
python3 -B chain/explorer/local_check.py
python3 -B chain/explorer/local_check.py --only ai
python3 -B chain/explorer/local_check.py --only chain
python3 -B -m unittest discover -s chain/explorer -v
```

The check retries connection errors and HTTP 502/503 for a bounded readiness
window per request (default 60 seconds; configurable with --wait). A 404/405
indicates an incompatible server version rather than readiness. Chain and AI
checks report independently; either failure makes the full check exit nonzero.
The AI query is read-only and checks lesson and link ledger consistency before
and after the request. Abstention is allowed; dictionary coverage is required
for the fixed German test word. Do not treat this as an AI competence test.

The chain check compares the reported genesis geometry, stored-prefix hashes,
draft Merkle reference, initial digits and synchronization state. It is not a
state proof, an export/import or restore test, or a multi-validator attestation.
No writes, secrets, private ledger content or full AI reports are exported.
The tests use synthetic fixtures, not the user's local AI databases.

After the managed start with explicit visual memory opt-in, run `python3 -B chain/explorer/module_check.py --require-visual` from the repository root. This checks the expected local RPC/REST network, SDK version inventory and all four Studio flags. It is not a module execution proof or production authorization. See [Mac synchronization](../readme.md#synchronisieren-alle-lokalen-studio-optionen-starten-und-prüfen).
