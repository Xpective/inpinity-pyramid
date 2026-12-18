# P0 CI gates — staged verification

2026-12-18. Integration V1 accepted at 19b106a. This change extends existing root workflows, without changing production Go wiring, Genesis, AI permissions, tokenomics, or private data. No additional branch. Normal Go tests/vet/build stay unchanged.

## Added automated checks

- repository-checks: six existing synthetic preflight regression tests plus actual offline production-profile preflight on committed artifacts (synthetic chain ID inpinity-ci-preflight-1; draft-merkle-v1). PASS is not a frozen Merkle specification or live node proof.
- go-ci isolated-protocol-checks: pinned repository Buf generation of Pyramid query protobufs into a temporary directory, compare query.pb.go and query.pb.gw.go byte-for-byte with tracked outputs using scripts/proto_gen.sh --check. Missing or divergent files fail; no installation in check mode. Default explicit regeneration behavior remains unchanged. This covers two Pyramid query files, not all protobuf outputs or independently reproducible binaries.
- go-ci isolated-protocol-checks: existing scripts/test_ai_knowledge_tx.sh --app with temporary generated service bindings and app overlay; isolated tagged keeper, candidate lifecycle, synthetic governance and genesis compatibility tests. No production module registration or live transaction. No personal data, real signing keys or node homes.
- verify Git checkout remains clean after isolated checks. CI dependencies still require downloads (Go modules/Buf registry); failure is visible, not suppressed.

## Local verification

From repository root:
    python3 -B -m unittest scripts.test_preflight -v
    python3 -B scripts/preflight.py --chain-id inpinity-ci-preflight-1 --merkle-spec-id draft-merkle-v1
    bash -n scripts/proto_gen.sh scripts/test_ai_knowledge_tx.sh
    GOMAXPROCS=2 bash scripts/proto_gen.sh --check
    GOMAXPROCS=2 bash scripts/test_ai_knowledge_tx.sh --app
    git status --short --branch

From chain/ai-engine: python -B -m unittest (344 expected, unchanged). New CI checks pending first execution; no assertion of pass until actual evidence. Remaining P0: full protobuf reproducibility across environments, production node export/import/100 blocks/restart/restore, independent multi-node AppHash, direct live gRPC/REST, status and traceability reconciliation. Governance activation remains paused. Do not use proto_gen.sh without --check for acceptance; the default installs regenerated files.

## Abnahme auf macOS und offener Linux-Befund — 18.12.2026

Nachweis für `d040853` laut Terminalausgabe: 6/6 Preflight-Tests, Offline-Produktionsprofil PASS (1.000 Reihen, 1.000.000 Slots, 999.999 gespeicherte fraktionale Ziffern je Konstante), Root `ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356`, Merkle weiterhin DRAFT_NOT_FROZEN. Beide Pyramid-Query-Dateien lokal byteidentisch, 14 Go-Keeper- und 3 App-Haupttests einschließlich Governance-Untertests bestanden; 344/344 Python-AI-Tests (5.274 s); main 0/0, sauber.

GitHub: [repository-checks](https://github.com/Xpective/inpinity-pyramid/actions/runs/50354698357) erfolgreich. [go-ci](https://github.com/Xpective/inpinity-pyramid/actions/runs/50354698318) fehlgeschlagen: regulärer Build/Test/Vet erfolgreich, isolierter Job 155340835272 scheiterte beim Vergleich von query.pb.go unter Go 1.26.11 linux/amd64. Der nachfolgende AI-Test wurde übersprungen; Checkout blieb sauber. Die genaue Differenz ist aus diesem Log nicht erkennbar. Eine Go-Versions- oder Plattformursache ist noch nicht nachgewiesen. Die lokale Toolchain war in der früheren Dokumentation Go 1.27.4 darwin/amd64; diese Terminalausgabe nennt keine aktuelle Version.

Diagnostik-Änderung: --check meldet Go-Version, OS/Architektur und Unified Diff für jede abweichende der beiden Dateien, behält Fehlerstatus und verändert nichts. Der isolierte AI-Test läuft auch nach einem fehlgeschlagenen Protobuf-Schritt, sofern dieser gestartet wurde und der Job nicht abgebrochen ist. Fehler werden nicht als Erfolg gewertet. Keine Änderung an generierten Dateien, Go-Abhängigkeiten, Genesis oder App-Wiring. Erneute CI-Abnahme erforderlich. Lokal zusätzlich mit GOTOOLCHAIN=go1.26.11 prüfen, um den Versionsfaktor einzugrenzen; keine Toolchain-Änderung am Projekt.
