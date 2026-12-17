#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CHAIN_DIR="$ROOT/chain"

if [[ ! -f "$CHAIN_DIR/go.mod" ]]; then
  echo "ERROR: Cosmos SDK module not found: $CHAIN_DIR/go.mod" >&2
  exit 1
fi

if ! command -v go >/dev/null 2>&1; then
  echo "ERROR: Go is required." >&2
  exit 1
fi

STAGE="$(mktemp -d)"
cleanup() {
  rm -rf "$STAGE"
}
trap cleanup EXIT

cd "$CHAIN_DIR"

echo "Generating Pyramid Query protobuf sources..."
echo "Buf: v1.50.0"
echo "gogoproto: version pinned by chain/go.mod"
echo "grpc-gateway: version pinned by chain/go.mod"
echo "Staging directory: $STAGE"

go run github.com/bufbuild/buf/cmd/buf@v1.50.0 generate proto \
  --template proto/buf.gen.gogo.yaml \
  --path proto/inpinity/pyramid/v1/query.proto \
  --output "$STAGE"

echo ""
echo "Checking and installing generated Pyramid files..."

python3 "$ROOT/scripts/install_pyramid_proto_outputs.py" \
  --stage "$STAGE" \
  --target "$CHAIN_DIR/x/pyramid/types" \
  --replace

echo ""
echo "Pyramid Query protobuf generation completed."
