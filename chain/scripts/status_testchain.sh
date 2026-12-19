#!/bin/bash
set -eu
cd "$(dirname "$0")"
exec python3 -B ./local_services.py status_testchain "$@"
