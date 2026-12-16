#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CHAIN_DIR="$ROOT/chain"

if [[ -e "$CHAIN_DIR" ]]; then
  echo "ERROR: $CHAIN_DIR already exists. Refusing to overwrite it." >&2
  exit 1
fi
if ! command -v ignite >/dev/null 2>&1; then
  echo "ERROR: Install Ignite CLI v30 before scaffolding." >&2
  exit 1
fi

VERSION="$(ignite version 2>&1 | head -n 1)"
if ! printf '%s' "$VERSION" | grep -Eq '(^|[^0-9])v?30\.'; then
  echo "ERROR: Ignite CLI v30 is required; detected: $VERSION" >&2
  exit 1
fi

cd "$ROOT"
echo "Scaffolding Cosmos SDK chain into ./chain (existing files are not overwritten)."
# Keep the SDK's temporary default denom until INPI base-unit precision is
# explicitly specified in tokenomics. Do not silently assume 6 or 9 decimals.
ignite cosmos scaffold chain github.com/xpective/inpinity-pyramid/chain \
  --path "$CHAIN_DIR" \
  --address-prefix inpi \
  --skip-git

if [[ ! -f "$CHAIN_DIR/go.mod" ]]; then
  echo "ERROR: Ignite did not create $CHAIN_DIR/go.mod" >&2
  exit 1
fi

# Ignite v30's scaffold currently declares optional Go tools in a tool block.
# Their transitive test dependencies can make tidy fail on upstream packages
# that are no longer shipped. They are developer tools, not node build inputs.
# Remove only that optional block; keep all runtime dependencies and replaces.
python3 - "$CHAIN_DIR/go.mod" <<'PY'
from pathlib import Path
import re
import sys

path = Path(sys.argv[1])
source = path.read_text()
updated, count = re.subn(
    r'\n?tool\s*\(\n.*?\n\)\s*(?=\n|$)',
    '\n',
    source,
    count=1,
    flags=re.S,
)
if count > 1:
    raise SystemExit("ERROR: Multiple Go tool blocks found; refusing to edit go.mod.")
if count == 0:
    print("No optional Go tool block found; continuing.")
else:
    path.write_text(updated)
    print("Removed optional Go tool block from generated go.mod.")
PY

cd "$CHAIN_DIR"
# Use patched releases in the Ignite v30 compatibility family.
go mod edit -require=github.com/cosmos/cosmos-sdk@v0.55.2
go mod edit -require=github.com/cometbft/cometbft@v0.40.1

echo "Resolving runtime dependencies..."
go mod tidy

echo "Generating Cosmos SDK protobuf Go sources..."
ignite cosmos generate proto-go --path "$CHAIN_DIR"

echo "Rechecking dependencies and compiling all packages..."
go mod tidy
go build ./...

echo
echo "Scaffold, protobuf generation, dependency resolution, and build succeeded."
echo "Review generated denom and app configuration before starting a local node."
echo "Then run: bash scripts/deploy_testnet.sh"
