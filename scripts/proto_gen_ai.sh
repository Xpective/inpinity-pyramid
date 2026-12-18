#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
CHAIN_DIR="$ROOT/chain"

if [[ ! -f "$CHAIN_DIR/go.mod" ]]; then
  echo "ERROR: Cosmos SDK module not found: $CHAIN_DIR/go.mod" >&2
  exit 1
fi
command -v go >/dev/null 2>&1 || { echo "ERROR: Go is required." >&2; exit 1; }

STAGE="$(mktemp -d)"
cleanup() { rm -rf "$STAGE"; }
trap cleanup EXIT

cd "$CHAIN_DIR"
echo "Generating x/ai protobuf sources with the repository's pinned template..."
echo "Buf v1.50.0 via go run; output staged at $STAGE"

go run github.com/bufbuild/buf/cmd/buf@v1.50.0 generate proto \
  --template proto/buf.gen.gogo.yaml \
  --path proto/inpinity/ai \
  --output "$STAGE"

echo ""
echo "Installing only expected new x/ai generated files..."
python3 "$ROOT/scripts/install_ai_proto_outputs.py" \
  --stage "$STAGE" \
  --target "$CHAIN_DIR/x/ai/types"

echo ""
echo "x/ai protobuf generation completed."
