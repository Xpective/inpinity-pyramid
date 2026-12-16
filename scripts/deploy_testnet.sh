#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CHAIN_DIR="$ROOT/chain"

if ! command -v ignite >/dev/null 2>&1; then
  echo "ERROR: Ignite CLI is not installed." >&2
  exit 1
fi

if [ ! -d "$CHAIN_DIR" ] || [ ! -f "$CHAIN_DIR/go.mod" ]; then
  echo "ERROR: Cosmos chain scaffold not found at $CHAIN_DIR." >&2
  echo "Run scripts/scaffold_chain.sh first." >&2
  exit 1
fi

cd "$CHAIN_DIR"
echo "Starting Inpinity local development chain."
echo "This is a LOCAL development node, not a public testnet."

if [ "${RESET_LOCAL:-0}" = "1" ]; then
  echo "RESET_LOCAL=1: local chain state will be reset by Ignite."
  ignite cosmos chain serve --reset-once
else
  echo "Existing local state will be preserved."
  ignite cosmos chain serve
fi
