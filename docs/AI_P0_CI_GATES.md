# P0 CI gates — staged verification

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern) — Beide Root-Workflows waren bei `47c776d` erfolgreich. Im Python-Protokoll stehen 1.001 AI- und 69 Explorer-Tests. Der Playwright-Nachweis stammt aus dem separaten Mac-Lauf.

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

## Go-Generator-Pin und verifizierte Descriptor-Differenz — 18.12.2026

Nachweis bei 67e401b: macOS amd64 mit Go 1.27.4 reproduzierte beide Dateien; Go 1.26.11 auf demselben Mac und Linux amd64 in CI erzeugte exakt dieselbe Abweichung ausschließlich im gzip-Descriptor von query.pb.go (523 -> 526 Bytes). query.pb.gw.go war in allen Fällen byteidentisch. Die aus dem bisherigen Git-Blob und dem beobachteten Diff rekonstruierten gzip-Streams wurden unabhängig mit Python dekomprimiert: beide ergeben dieselben 1.057 Bytes, SHA-256 8e3054cec357e1eb450eaa12cec21e9c5f8c98918abf46432df16f94a503454a. Keine Schema-, Feld-, RPC- oder Genesis-Änderung.

CI bei 67e401b: repository-checks 50355750752 erfolgreich; go-ci 50355750632 weiterhin rot wegen Bytevergleich, regulärer Go-Job erfolgreich; isolierter AI-Schritt in Job 155344495855 erfolgreich (14 Keeper-/3 App-Haupttests einschließlich Governance-Untertests). Checkout unverändert. AI-CI-Gate damit für diesen Stand nachgewiesen, keine produktive Governance-Aktivierung.

Entscheidung für diesen Generator: scripts/proto_gen.sh setzt GOTOOLCHAIN explizit auf go1.26.11 (wie chain/go.mod), überprüft GOVERSION und vererbt den Pin an Buf und dessen lokale Go-Plugins. Buf bleibt v1.50.0; Plugin-Versionen unverändert. Host-Go und go.mod bleiben unverändert. Der Pin gilt auch bei expliziter Regeneration; externe GOTOOLCHAIN-Werte werden für dieses Skript bewusst überschrieben. Versionserhöhung künftig als gezielte Toolchain-Änderung mit neuem Vergleich.

query.pb.go übernimmt ausschließlich die zwei Zeilen aus dem übereinstimmenden Mac-/Linux-Generator-Diff. Kein manuelles Ändern der dekomprimierten Protobuf-Daten. --check bleibt strikt bytegenau, ohne Installation. Neue Mac-/CI-Abnahme erforderlich. Kein Nachweis vollständiger Protobuf- oder Binary-Reproduzierbarkeit.

## Generator and extended CI acceptance — 2026-12-18

Mac evidence at 517d9af: pinned Go 1.26.11 darwin/amd64 reproduces both Pyramid Query files byte-for-byte; host remains Go 1.27.4. Regular Go tests, module verification, isolated 14 keeper and 3 app main tests passed; no vet/build errors reported. Python AI 344/344 (5.265 s), main clean 0/0. Both GitHub workflows success: repository-checks 50357104108, go-ci 50357103544. Recently added CI gates accepted, not full P0 completion. No production governance activation or private hashes stored.
