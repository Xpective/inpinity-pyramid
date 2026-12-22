#!/usr/bin/env bash
# Compile the candidate services with generated bindings outside the checkout.
set -euo pipefail
cd "$(dirname "$0")/../chain"
if [[ $# -gt 1 || ( $# -eq 1 && "$1" != "--app" ) ]]; then
  echo "usage: bash scripts/test_ai_knowledge_tx.sh [--app]" >&2
  exit 2
fi
export GOMAXPROCS="${GOMAXPROCS:-2}"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT

go run github.com/bufbuild/buf/cmd/buf@v1.50.0 generate proto \
  --template proto/buf.gen.gogo.yaml \
  --path proto/inpinity/ai/v1/knowledge_tx.proto \
  --path proto/inpinity/ai/v1/knowledge_query.proto \
  --path proto/inpinity/ai/v1/knowledge_genesis.proto \
  --output "$stage"

python3 - "$stage" "${1:-}" <<'PY'
import json
import sys
from pathlib import Path

stage = Path(sys.argv[1]).resolve()
files = {}
for name in ("knowledge_tx.pb.go", "knowledge_query.pb.go", "knowledge_genesis.pb.go"):
    source = stage / "inpinity/ai/v1" / name
    target = Path("x/ai/types").resolve() / name
    if not source.is_file():
        raise SystemExit(f"missing generated service {name}")
    if target.is_symlink() or (target.exists() and target.read_bytes() != source.read_bytes()):
        raise SystemExit(f"conflicting local service {name}")
    files[str(target)] = str(source)
if sys.argv[2] == "--app":
    config = Path("app/app_config.go").resolve()
    text = config.read_text()
    # Mirror the existing Pyramid wiring only in the temporary Go overlay.
    anchors = [
        ('_ "github.com/xpective/inpinity-pyramid/chain/x/pyramid/module"',
         '_ "github.com/xpective/inpinity-pyramid/chain/x/ai"'),
        ('pyramidmoduletypes "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"',
         'aimoduletypes "github.com/xpective/inpinity-pyramid/chain/x/ai/types"'),
        ("pyramidmoduletypes.ModuleName,\n\t\t\t\t\t\tchainmoduletypes.ModuleName}",
         "aimoduletypes.ModuleName,"),
        ("{\n\t\t\t\tName:   pyramidmoduletypes.ModuleName,",
         "{Name: aimoduletypes.ModuleName, Config: appconfig.WrapAny(&aimoduletypes.Module{})},"),
    ]
    if "aimoduletypes" in text:
        raise SystemExit("AI already configured, review the integration harness")
    for anchor, addition in anchors:
        if text.count(anchor) != 1:
            raise SystemExit(f"unexpected app config near {anchor!r}")
        text = text.replace(anchor, addition + "\n" + anchor)
    candidate = stage / "app_config.go"
    candidate.write_text(text)
    files[str(config)] = str(candidate)
(stage / "overlay.json").write_text(json.dumps({"Replace": files}))
PY

go test -mod=readonly -overlay="$stage/overlay.json" -tags=ai_knowledge_tx \
  -count=1 -v -run '^Test(Knowledge|Checkpoint)' ./x/ai/keeper

if [[ "${1:-}" == "--app" ]]; then
  go test -mod=readonly -overlay="$stage/overlay.json" -tags=ai_knowledge_tx,ai_knowledge_app \
    -count=1 -v -run '^Test(KnowledgeAppLifecycle|KnowledgeGovernance|KnowledgeCheckpointRouter|AppModuleGenesisCompatibilityContract)$' ./app
fi
