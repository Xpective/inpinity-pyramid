#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CHAIN_DIR="$ROOT/chain"

if [[ ! -d "$CHAIN_DIR" || ! -f "$CHAIN_DIR/go.mod" ]]; then
  echo "ERROR: Cosmos SDK chain project not found at: $CHAIN_DIR" >&2
  echo "Run ./scripts/scaffold_chain.sh first." >&2
  exit 1
fi

if ! command -v ignite >/dev/null 2>&1; then
  echo "ERROR: Ignite CLI v30 is required. Install it before starting the chain." >&2
  exit 1
fi

cd "$CHAIN_DIR"
echo "Starting the local Inpinity development chain."
echo "This command does not request a reset of existing chain data."
exec ignite cosmos chain serve
