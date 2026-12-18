#!/usr/bin/env bash
# Compile the candidate services with generated bindings outside the checkout.
set -euo pipefail
cd "$(dirname "$0")/../chain"
export GOMAXPROCS="${GOMAXPROCS:-2}"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT

go run github.com/bufbuild/buf/cmd/buf@v1.50.0 generate proto \
  --template proto/buf.gen.gogo.yaml \
  --path proto/inpinity/ai/v1/knowledge_tx.proto \
  --path proto/inpinity/ai/v1/knowledge_query.proto \
  --path proto/inpinity/ai/v1/knowledge_genesis.proto \
  --output "$stage"

python3 - "$stage" <<'PY'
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
(stage / "overlay.json").write_text(json.dumps({"Replace": files}))
PY

go test -mod=readonly -overlay="$stage/overlay.json" -tags=ai_knowledge_tx \
  -count=1 -v -run '^TestKnowledge' ./x/ai/keeper
