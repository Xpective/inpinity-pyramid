#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

echo "Inpinity Pyramid Chain — safe environment check"
echo "Repository: $ROOT"

# This script intentionally NEVER writes or replaces project files.
for cmd in git python3; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "MISSING: $cmd"
    exit 1
  fi
  echo "OK: $cmd ($(command -v "$cmd"))"
done

python3 --version
if python3 -c 'import mpmath' >/dev/null 2>&1; then
  python3 -c 'import mpmath; print("OK: mpmath", mpmath.__version__)'
else
  echo "MISSING: Python package mpmath"
  echo "Install with: python3 -m pip install -r requirements.txt"
fi

if command -v go >/dev/null 2>&1; then
  echo "OK: $(go version)"
else
  echo "MISSING: Go toolchain (required for the Cosmos SDK chain)"
fi

if command -v ignite >/dev/null 2>&1; then
  echo "OK: $(ignite version 2>&1 | head -n 1)"
else
  echo "MISSING: Ignite CLI v30 (required to scaffold/run the Cosmos chain)"
fi

if [ -d "$ROOT/chain" ]; then
  echo "FOUND: chain/ scaffold directory"
else
  echo "NOT YET PRESENT: chain/ (run scripts/scaffold_chain.sh after installing Ignite v30)"
fi

echo
echo "Safe check complete. No repository files were modified."
