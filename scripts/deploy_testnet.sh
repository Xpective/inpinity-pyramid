#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../inpinity"
ignite chain serve --reset-once
