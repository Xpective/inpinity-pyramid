#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CHAIN_DIR="$ROOT/chain"

if [[ ! -d "$CHAIN_DIR" || ! -f "$CHAIN_DIR/go.mod" ]]; then
  echo "ERROR: Cosmos SDK chain has not been scaffolded yet."
  echo "Run: scripts/scaffold_chain.sh"
  exit 1
fi
if ! command -v ignite >/dev/null 2>&1; then
  echo "ERROR: Ignite CLI is required. Install Ignite CLI v30 first." >&2
  exit 1
fi
if ! ignite version 2>&1 | grep -Eq 'v?30\.'; then
  echo "ERROR: This repository targets Ignite CLI v30.x." >&2
  ignite version || true
  exit 1
fi

cd "$CHAIN_DIR"
if [[ "${1:-}" == "--reset" ]]; then
  echo "WARNING: resetting local development chain state."
  exec ignite cosmos chain serve --reset-once
elif [[ $# -eq 0 ]]; then
  exec ignite cosmos chain serve
else
  echo "Usage: $0 [--reset]"
  echo "The default mode preserves local chain state."
  exit 2
fi
