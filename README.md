# Inpinity Pyramid Chain

BFT-Kette (CometBFT) mit Pi/Phi-basierter Pyramiden-Zustandsstruktur
als Overlay. Unendlich erweiterbar, on-chain verifizierbar.

## Status

| Phase | Komponente | Status |
|-------|-----------|--------|
| 0 | Docs + Repo | ✅ fertig |
| 1 | Genesis-Generator | ✅ fertig |
| 2 | Lokale Testchain | 🚧 in Arbeit |
| 3 | x/pyramid Modul | ⏳ geplant |
| 4 | Raritaet + Spiegelung | ⏳ geplant |
| 5 | tokenfactory | ⏳ geplant |
| 6 | IBC USDC | ⏳ geplant |
| 7 | Testnet + Multisig | ⏳ geplant |

## Spezifikation

- N = 1.000.000 Ziffern pro Konstante
- Hybrid-Slot-Zuweisung (Reihe sequenziell, Position hash)
- 3 Rollen der Spiegelung: Navigation, Raritaet, Recovery
- Details: docs/02_SPEC_PYRAMID.md

## Sicherheit

Keine Keys im Repo. 2-von-3-Multisig Pflicht.
Base-Contracts in contracts-legacy/ sind Referenz, nicht deploybar.

## Lizenz

Apache 2.0
