#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CHAIN_DIR="$ROOT/chain"
RESET=0

if [[ "${1:-}" == "--reset" ]]; then
  RESET=1
  shift
fi
if [[ "$#" -ne 0 ]]; then
  echo "Usage: bash scripts/deploy_testnet.sh [--reset]" >&2
  exit 2
fi
if [[ ! -d "$CHAIN_DIR" || ! -f "$CHAIN_DIR/go.mod" ]]; then
  echo "ERROR: Cosmos SDK chain project not found at: $CHAIN_DIR" >&2
  echo "Run bash scripts/scaffold_chain.sh first." >&2
  exit 1
fi
if ! command -v ignite >/dev/null 2>&1; then
  echo "ERROR: Ignite CLI v30 is required." >&2
  exit 1
fi
cd "$CHAIN_DIR"
if [[ "$RESET" -eq 1 ]]; then
  echo "WARNING: Explicit reset requested for LOCAL development state."
  exec ignite cosmos chain serve --reset-once
fi
echo "Starting local Inpinity development chain without requesting a state reset."
exec ignite cosmos chain serve
