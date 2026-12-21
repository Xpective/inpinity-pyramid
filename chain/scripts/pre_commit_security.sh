#!/usr/bin/env bash
# Optional manually installed hook. Never reads unstaged files or private homes.
set -euo pipefail
ROOT="$(git rev-parse --show-toplevel)"
cd "$ROOT"
python3 -B chain/scripts/secret_guard.py --staged --baseline 12dcd8350e5a7b25ddcc02f60fb6151ad5ce6d05 --fail-new
