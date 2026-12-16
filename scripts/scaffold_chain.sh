#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CHAIN_DIR="$ROOT/chain"

if [[ -e "$CHAIN_DIR" ]]; then
  echo "ERROR: $CHAIN_DIR already exists. Refusing to overwrite it." >&2
  echo "If this is an incomplete scaffold from a failed run, inspect it and remove it manually before retrying." >&2
  exit 1
fi
if ! command -v ignite >/dev/null 2>&1 || ! command -v go >/dev/null 2>&1; then
  echo "ERROR: Go and Ignite CLI v30 are required." >&2
  exit 1
fi

VERSION="$(ignite version 2>&1 | head -n 1)"
if ! printf '%s' "$VERSION" | grep -Eq '(^|[^0-9])v?30\.'; then
  echo "ERROR: Ignite CLI v30 is required; detected: $VERSION" >&2
  exit 1
fi

REAL_GO="$(command -v go)"
GO_BIN="$(go env GOPATH)/bin"
WRAPPER_DIR="$(mktemp -d)"
cleanup() { rm -rf "$WRAPPER_DIR"; }
trap cleanup EXIT

# Ignite runs "go mod tidy" internally before returning from scaffold.
# Intercept that exact command so its generated optional tool directive is
# removed and the patched SDK/CometBFT pair is selected BEFORE tidy executes.
cat > "$WRAPPER_DIR/go" <<'GO_WRAPPER'
#!/usr/bin/env bash
set -euo pipefail
# Go 1.24+ only resolves `go tool <module/package>` when the tool is
# declared in go.mod. Ignite currently invokes goimports without that setup.
# Run a pinned goimports release directly so scaffolding works reproducibly.
if [[ "${1:-}" == "tool" && "${2:-}" == "golang.org/x/tools/cmd/goimports" ]]; then
  shift 2
  exec "$REAL_GO" run golang.org/x/tools/cmd/goimports@v0.36.0 "$@"
fi
# Ignite also invokes Buf through `go tool`; run a pinned Buf v1 CLI directly.
if [[ "${1:-}" == "tool" && "${2:-}" == "github.com/bufbuild/buf/cmd/buf" ]]; then
  shift 2
  exec "$REAL_GO" run github.com/bufbuild/buf/cmd/buf@v1.50.0 "$@"
fi
if [[ "${1:-}" == "mod" && "${2:-}" == "tidy" && -f go.mod ]]; then
  python3 - <<'PY'
from pathlib import Path
import re
p = Path("go.mod")
s = p.read_text()
s, n = re.subn(r'\n?tool\s*\(\n.*?\n\)\s*(?=\n|$)', '\n', s, count=1, flags=re.S)
if n > 1:
    raise SystemExit("Multiple tool blocks found; refusing to edit go.mod.")
if n:
    p.write_text(s)
PY
  "$REAL_GO" mod edit -require=github.com/cosmos/cosmos-sdk@v0.55.2
  "$REAL_GO" mod edit -require=github.com/cometbft/cometbft@v0.40.1
fi
exec "$REAL_GO" "$@"
GO_WRAPPER
chmod +x "$WRAPPER_DIR/go"

cd "$ROOT"
echo "Scaffolding Cosmos SDK chain into ./chain (existing files are not overwritten)."
echo "Ignite's internal go mod tidy will be compatibility-adjusted before it runs."
PATH="$WRAPPER_DIR:$GO_BIN:$PATH" REAL_GO="$REAL_GO" ignite cosmos scaffold chain github.com/xpective/inpinity-pyramid/chain \
  --path "$CHAIN_DIR" \
  --address-prefix inpi \
  --skip-git \
  --skip-proto

if [[ ! -f "$CHAIN_DIR/go.mod" ]]; then
  echo "ERROR: Ignite did not create $CHAIN_DIR/go.mod" >&2
  exit 1
fi

cd "$CHAIN_DIR"
echo "Generating Cosmos SDK protobuf Go sources..."
PATH="$WRAPPER_DIR:$GO_BIN:$PATH" REAL_GO="$REAL_GO" ignite cosmos generate proto-go --path "$CHAIN_DIR"

echo "Normalizing generated protobuf Go sources..."
python3 "$ROOT/scripts/normalize_proto_outputs.py" --root "$CHAIN_DIR"

echo "Resolving dependencies and compiling all packages..."
PATH="$WRAPPER_DIR:$GO_BIN:$PATH" REAL_GO="$REAL_GO" go mod tidy
PATH="$WRAPPER_DIR:$GO_BIN:$PATH" REAL_GO="$REAL_GO" go build ./...

echo
echo "Scaffold, protobuf generation, dependency resolution, and build succeeded."
echo "Review generated denom and app configuration before starting a local node."
echo "Then run: bash scripts/deploy_testnet.sh"
