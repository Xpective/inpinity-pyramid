#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CHAIN_DIR="$ROOT/chain"

if [[ $# -gt 1 || ( $# -eq 1 && "$1" != "--check" ) ]]; then
  echo "usage: bash scripts/proto_gen.sh [--check]" >&2
  exit 2
fi
CHECK_MODE="${1:-}"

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

# Match the module's canonical Go release for both Buf and its local plugins.
# Do not inherit a newer host toolchain: gzip descriptor bytes can differ.
export GOTOOLCHAIN=go1.26.11
if [[ "$(go env GOVERSION)" != "$GOTOOLCHAIN" ]]; then
  echo "ERROR: Expected generator toolchain $GOTOOLCHAIN" >&2
  exit 1
fi

echo "Generating Pyramid Query protobuf sources..."
echo "Buf: v1.50.0"
go version
go env GOOS GOARCH GOTOOLCHAIN
echo "gogoproto: version pinned by chain/go.mod"
echo "grpc-gateway: version pinned by chain/go.mod"
echo "Staging directory: $STAGE"

go run github.com/bufbuild/buf/cmd/buf@v1.50.0 generate proto \
  --template proto/buf.gen.gogo.yaml \
  --path proto/inpinity/pyramid/v1/query.proto \
  --output "$STAGE"

echo ""
if [[ "$CHECK_MODE" == "--check" ]]; then
  echo "Checking staged Pyramid query files without installing..."
  failed=0
  for name in query.pb.go query.pb.gw.go; do
    source="$STAGE/inpinity/pyramid/v1/$name"
    target="$CHAIN_DIR/x/pyramid/types/$name"
    if [[ ! -f "$source" || ! -f "$target" || -L "$target" ]]; then
      echo "ERROR: Missing or invalid generated file: $name" >&2
      failed=1
      continue
    fi
    if cmp -s "$source" "$target"; then
      echo "MATCH: $name"
    else
      echo "ERROR: Generated file differs: $name" >&2
      # Report differences without modifying or accepting generated output.
      diff -u "$target" "$source" || true
      failed=1
    fi
  done
  if [[ "$failed" -ne 0 ]]; then
    exit 1
  fi
  echo "Pyramid Query protobuf check passed (no installation)."
  exit 0
fi

echo "Checking and installing generated Pyramid files..."

python3 "$ROOT/scripts/install_pyramid_proto_outputs.py" \
  --stage "$STAGE" \
  --target "$CHAIN_DIR/x/pyramid/types" \
  --replace

echo ""
echo "Pyramid Query protobuf generation completed."
