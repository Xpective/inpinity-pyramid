#!/usr/bin/env bash
# Compile the candidate service with generated bindings outside the checkout.
set -euo pipefail
cd "$(dirname "$0")/../chain"
export GOMAXPROCS="${GOMAXPROCS:-2}"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT

go run github.com/bufbuild/buf/cmd/buf@v1.50.0 generate proto \
  --template proto/buf.gen.gogo.yaml \
  --path proto/inpinity/ai/v1/knowledge_tx.proto \
  --output "$stage"

python3 - "$stage" <<'PY'
import json
import sys
from pathlib import Path

stage = Path(sys.argv[1]).resolve()
source = stage / "inpinity/ai/v1/knowledge_tx.pb.go"
target = Path("x/ai/types/knowledge_tx.pb.go").resolve()
if not source.is_file():
    raise SystemExit("missing generated knowledge service")
if target.exists() and target.read_bytes() != source.read_bytes():
    raise SystemExit("generated service differs from local file")
(stage / "overlay.json").write_text(json.dumps({"Replace": {str(target): str(source)}}))
PY

go test -mod=readonly -overlay="$stage/overlay.json" -tags=ai_knowledge_tx \
  -count=1 -v -run '^TestKnowledge' ./x/ai/keeper
