#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
if ! command -v ignite >/dev/null 2>&1; then
  echo "ERROR: Install Ignite CLI v30 first: https://docs.ignite.com/" >&2
  exit 1
fi
VERSION="$(ignite version 2>&1 | head -n 1)"
case "$VERSION" in *30.*) ;; *) echo "ERROR: Expected Ignite CLI v30.x, found: $VERSION" >&2; exit 1 ;; esac
if [ -e "$ROOT/chain" ]; then
  echo "ERROR: chain/ already exists; refusing to overwrite." >&2
  exit 1
fi
ignite cosmos scaffold chain github.com/Xpective/inpinity-pyramid/chain --path chain --address-prefix inpi --skip-git
echo "Chain scaffold created in chain/. Review generated go.mod before building."
