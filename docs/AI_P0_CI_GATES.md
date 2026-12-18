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
