# Explorer live integration V1 (Explorer V2, milestone 1)

> [Stand 20.12.2026 · Betrieb](PROJECT_STATUS_2026-12-20.md#betrieb) — Port 8001 gehört zum Explorer. Die Chain-Prüfung liest RPC 26657 und REST 1317. Der erfolgreiche Check belegt den Zustand während der Anfrage. Ein beendeter Explorer beendet den Node nicht.

Read-only local bridge and dashboard. Existing static geometry is unchanged; no module wiring, consensus, Genesis files or node keys change. The new server intentionally exposes only known Explorer files and fixed GET endpoints, bound to loopback. No generic RPC forwarding, CORS or transaction signing. Do not expose this development server publicly.

## Run

With the existing local production-profile node running, stop the old Python static HTTP server only (not the node), then from repository root:

```sh
python3 -B -m unittest discover -s chain/explorer -v
python3 -B chain/explorer/server.py
```

Open http://127.0.0.1:8000/explorer/. Fixed node endpoints are loopback RPC 26657 and REST 1317. Use `--port 8001` for the Explorer only if port 8000 is occupied. No new dependencies. The regular static preview still works, but live data requires this bridge.

## Data contract

The API passes through JSON from `/status`, `/validators`, `/inpinity/pyramid/v1/genesis_info` and the two ten-digit sample queries. The local reference endpoint validates the complete repository artifacts against their manifest and derives SHA-256 of their actual on-chain prefix (999,999 digits each, not the full million). The reference root is the documented draft root. The browser compares reported metadata and samples; it does not verify a state proof or assert a Merkle freeze. RPC and REST may report different heights, and their shared node identity is an operator configuration assumption. An old block time or catching_up flag is not displayed as live block production. Errors clear affected values.

## Acceptance

Observe increasing height and both live digit samples; compare REST root, prefix lengths and hashes against local reference; stop only the bridge to observe its offline state; reload after restart; check mobile view and keyboard navigation. Test against the small node separately if useful: production reference mismatch is expected. No AI APIs, wallets, block-to-slot mapping, rarity, claims, or rewards in this release. Local single-validator data does not prove a public testnet or restore/multi-node acceptance.
