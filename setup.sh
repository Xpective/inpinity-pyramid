#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

echo "Inpinity Pyramid Chain — environment check"
echo "Repository: $ROOT"
command -v python3 >/dev/null || { echo "ERROR: Python 3 is required." >&2; exit 1; }
python3 --version
if command -v go >/dev/null; then go version; else echo "Go is not installed (required for the Cosmos SDK chain)."; fi
if command -v ignite >/dev/null; then ignite version; else echo "Ignite CLI v30 is not installed yet."; fi

if python3 -c 'import mpmath' >/dev/null 2>&1; then
  echo "Python dependency mpmath: available"
else
  echo "Python dependency mpmath: missing"
  echo "Install with: python3 -m pip install -r requirements.txt"
fi

echo
echo "This script is intentionally non-destructive."
echo "It does not overwrite README, docs, genesis artifacts, or configuration."
echo "Next: scripts/scaffold_chain.sh (once Go and Ignite CLI v30 are installed)."
