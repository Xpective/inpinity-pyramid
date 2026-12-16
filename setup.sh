#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

echo "Inpinity Pyramid Chain — safe environment check"
echo "Repository: $ROOT"
echo
# This script deliberately does not create or overwrite project documentation,
# genesis artifacts, application source, or configuration files.
missing=0
for tool in git python3; do
  if command -v "$tool" >/dev/null 2>&1; then
    printf 'OK      %s: %s\n' "$tool" "$(command -v "$tool")"
  else
    printf 'MISSING %s\n' "$tool"
    missing=1
  fi
done

if command -v go >/dev/null 2>&1; then
  printf 'OK      %s\n' "$(go version)"
else
  echo "INFO    Go is required to build/run the Cosmos SDK chain."
fi

if command -v ignite >/dev/null 2>&1; then
  printf 'OK      %s\n' "$(ignite version 2>&1 | head -n 1)"
else
  echo "INFO    Ignite CLI v30 is required for chain scaffolding."
fi

if python3 -c 'import mpmath' >/dev/null 2>&1; then
  echo "OK      Python dependency mpmath"
else
  echo "INFO    Install Python dependencies with: python3 -m pip install -r requirements.txt"
fi

echo
if [[ -f artifacts/genesis/manifest.json ]]; then
  echo "OK      Existing genesis manifest found (left untouched)."
else
  echo "WARN    Genesis manifest not found."
fi

if [[ -d chain && -f chain/go.mod ]]; then
  echo "OK      Cosmos SDK chain project exists at chain/"
else
  echo "INFO    Chain project not scaffolded yet. Run: bash scripts/scaffold_chain.sh"
fi

if [[ "$missing" -ne 0 ]]; then
  echo "One or more basic tools are missing."
  exit 1
fi
echo "Environment check complete. No project files were modified."
