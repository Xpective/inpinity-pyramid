#!/usr/bin/env python3
"""Offline, deterministic preflight for the Pyramid production Genesis."""
from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT))

from scripts.export_identity import build_identity


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--chain-id", required=True)
    parser.add_argument("--merkle-spec-id", required=True)
    parser.add_argument("--genesis-dir", type=Path, default=ROOT / "artifacts" / "genesis")
    args = parser.parse_args()

    try:
        certificate = build_identity(args.chain_id, args.merkle_spec_id, args.genesis_dir)
    except (OSError, ValueError, KeyError) as exc:
        print(json.dumps({"status": "FAIL", "error": str(exc)}, sort_keys=True), file=sys.stderr)
        return 1

    result = {
        "status": "PASS",
        "checks": [
            "manifest_and_artifacts_validated",
            "pi_phi_stored_lengths_and_hashes_derived",
            "genesis_root_recomputed",
            "identity_fingerprint_recomputed",
            "merkle_protocol_status_explicitly_draft",
        ],
        "chain_id": certificate["chain_id"],
        "genesis_slot_root": certificate["genesis_slot_root"],
        "fingerprint": certificate["fingerprint"],
        "merkle_status": certificate["merkle_status"],
    }
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
