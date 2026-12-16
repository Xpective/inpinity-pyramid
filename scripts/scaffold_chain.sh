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
  --path chain \
  --address-prefix inpi \
  --skip-git

echo
echo "Scaffold complete. Review generated go.mod and denom settings before launch."
echo "Then run: bash scripts/deploy_testnet.sh"
