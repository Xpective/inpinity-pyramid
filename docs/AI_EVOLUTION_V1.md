# AI evolution increment E01–E12

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

E01 model DNA, E02 lineage, E03 fixed benchmark, E04 higher-order character models: initial implementation. E05 consolidation and E06 spaced repetition: deterministic review helper only. E07 semantic bridge, E08 historical bridge, E09 statistical counterproof, E10 knowledge proofs, E11 knowledge genome, E12 evolution controller remain planned. Cross-references K01, A04, B03, A22, M02.

Generation 1 reference observed on local Mac: 11 models, 3,411,770 accepted entries, one rejected entry, 1,582 historical pages, 27 passing tests. Dictionary root 2a91d65bfbabd26ebf39a04c7759156a9f593be5ed15fcbd7153e195ed2d24b1. This is user-reported, not independently recomputed here.

Run from chain/ai-engine:
    python -m unittest -v
    python -u evolution_engine.py --db "$HOME/.inpinity-ai/dictionaries.sqlite" --models "$HOME/.inpinity-ai/models" --output "$HOME/.inpinity-ai/evolution" --order 3

Baseline files are verified by report commitment and reconstructed training artifact. Candidate uses identical words and deterministic split; longest observed context with add-one smoothing. Comparison is a benchmark, not independent final validation; repeated selection can overfit it. No automatic promotion, no semantic learning, no chain activation. Review helper has no persistence or scheduler. Tests pending local execution.

## Chain-Ideen 144–156: getrennte Blockchain-Evolution

`chain/scripts/chain_evolution.py` ist kein Ersatz des bestehenden
Sprachmodell-Evolution-Controllers. Expliziter Bericht an 1000er-Höhe,
vollständig auditierter SQLite-Snapshot mit separat gepinntem Head,
fehlende Blockabdeckung sichtbar. Rarity-Census wird als RPC-Beobachtung
auf Konsistenz geprüft. Kandidatengewichte in Hundertstelpunkten, relativ
zur unveränderten V1-Basis höchstens ±5%, Achse null, Spiegelgewichte
identisch. Keine kumulative Gewichtserhöhung, kein Policy-Freeze.
Contribution-Replay mit Domänenzählern, kein PoC-Multiplikator.
Creator-Zahl und Live-Pool-Wachstum bleiben null ohne autoritative
State-Daten. Economy-Fixture und 4/20/250/1000-Jahre-Witness-Simulation
getrennt markiert. Unveränderliche Report-Datei, optional gepinnter
Vorgänger, exakt nächstes Fenster und gleiches Profil. AI-Befehl
`chain-evolution --report ... --report-sha256 ...` liefert Prüfaufträge,
kein selbständiges Lernen, Reward oder Konsenszugriff. Kein Scheduler.

Folgecommit: Report-Vorgänger muss zusätzlich auf dem exakten historischen
Journal-Head im selben vollständig auditierten DB-Snapshot liegen.
SQLite-Test mit 101/1000 und anschließend vollständigem 1000/1000-Fenster;
abweichender Parent-Head abgelehnt. Disposable-Daemon-HTTP-Probe prüft
Rarity-Lab am realen Census, Basis >190 exakt 378, Summe 1 Mio., keine
Aktivierung. KI-Pin- und Klassifikationstest ergänzt. CI noch offen.

AI range-observation command reads an explicitly pinned local range archive,
returns membership path and separately evaluated score. No learning,
reward or consensus mutation; source identity not authenticated.
