#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CHAIN_DIR="$ROOT/chain"

if [[ ! -f "$CHAIN_DIR/go.mod" ]]; then
  echo "ERROR: Cosmos SDK project not found at $CHAIN_DIR/go.mod" >&2
  echo "Run bash scripts/scaffold_chain.sh first, or restore the existing chain/ scaffold." >&2
  exit 1
fi

if ! command -v ignite >/dev/null 2>&1 || ! command -v go >/dev/null 2>&1; then
  echo "ERROR: Go and Ignite CLI are required." >&2
  exit 1
fi

VERSION="$(ignite version 2>&1 | head -n 1)"
if ! printf '%s' "$VERSION" | grep -Eq '(^|[^0-9])v?30\.'; then
  echo "ERROR: Ignite CLI v30.x is required by this scaffold; detected: $VERSION" >&2
  exit 1
fi

REAL_GO="$(command -v go)"
GO_BIN="$(go env GOPATH)/bin"
WRAPPER_DIR="$(mktemp -d)"
cleanup() { rm -rf "$WRAPPER_DIR"; }
trap cleanup EXIT

# Ignite invokes development tools with 'go tool', but the scaffold's
# go.mod intentionally does not retain optional tool directives.
# Run exact, pinned tool versions without changing the project's go.mod.
cat > "$WRAPPER_DIR/go" <<'GO_WRAPPER'
#!/usr/bin/env bash
set -euo pipefail

if [[ "${1:-}" == "tool" && "${2:-}" == "golang.org/x/tools/cmd/goimports" ]]; then
  shift 2
  exec "$REAL_GO" run golang.org/x/tools/cmd/goimports@v0.36.0 "$@"
fi

if [[ "${1:-}" == "tool" && "${2:-}" == "github.com/bufbuild/buf/cmd/buf" ]]; then
  shift 2
  exec "$REAL_GO" run github.com/bufbuild/buf/cmd/buf@v1.50.0 "$@"
fi

exec "$REAL_GO" "$@"
GO_WRAPPER
chmod +x "$WRAPPER_DIR/go"

cd "$CHAIN_DIR"
echo "Generating Cosmos SDK protobuf Go sources..."
echo "Ignite: $VERSION"
echo "Pinned generator tools: Buf v1.50.0; goimports v0.36.0"
PATH="$WRAPPER_DIR:$GO_BIN:$PATH" REAL_GO="$REAL_GO" \
  ignite cosmos generate proto-go --path "$CHAIN_DIR"

echo "Normalizing generated protobuf Go sources..."
python3 "$ROOT/scripts/normalize_proto_outputs.py" --root "$CHAIN_DIR"

echo "Protobuf generation and output normalization completed."
echo "This script does not edit go.mod, buf.yaml, or the source .proto files."
