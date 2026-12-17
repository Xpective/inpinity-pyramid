#!/usr/bin/env python3
"""Build a reproducible off-chain Pyramid Identity Certificate (PIC)."""
from __future__ import annotations

import argparse
import hashlib
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT))

from scripts.genesis_identity import fingerprint
from scripts.genesis_merkle import compute_genesis_root, load_genesis_artifacts


def build_identity(chain_id: str, merkle_spec_id: str, genesis_dir: Path = ROOT / "artifacts" / "genesis") -> dict:
    artifacts = load_genesis_artifacts(genesis_dir)
    root = compute_genesis_root(artifacts)
    manifest_bytes = (genesis_dir / "manifest.json").read_bytes()
    slots = artifacts.manifest["genesis_slot_count"]
    stored_length = slots - 1
    pi_stored = artifacts.pi_digits[:stored_length]
    phi_stored = artifacts.phi_digits[:stored_length]

    record = {
        "identity_version": 1,
        "genesis_schema_version": artifacts.manifest["schema_version"],
        "chain_id": chain_id,
        "merkle_spec_id": merkle_spec_id,
        "genesis_slot_root": root.hex(),
        "complete_rows": artifacts.manifest["genesis_complete_rows"],
        "slot_count": slots,
        "pi_digits_length": len(pi_stored),
        "pi_digits_sha256": hashlib.sha256(pi_stored).hexdigest(),
        "phi_digits_length": len(phi_stored),
        "phi_digits_sha256": hashlib.sha256(phi_stored).hexdigest(),
        "manifest_sha256": hashlib.sha256(manifest_bytes).hexdigest(),
    }
    return {
        "certificate_schema": "inpinity.pyramid.identity.v1",
        **record,
        "fingerprint": fingerprint(record),
        "merkle_status": "DRAFT_NOT_FROZEN",
        "authenticity": "UNSIGNED; compare fingerprint with an independently trusted publication",
    }


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--chain-id", required=True)
    parser.add_argument("--merkle-spec-id", required=True)
    parser.add_argument("--genesis-dir", type=Path, default=ROOT / "artifacts" / "genesis")
    parser.add_argument("--output", type=Path)
    args = parser.parse_args()

    try:
        certificate = build_identity(args.chain_id, args.merkle_spec_id, args.genesis_dir)
    except (OSError, ValueError, KeyError) as exc:
        print(f"Identity export failed: {exc}", file=sys.stderr)
        return 1

    rendered = json.dumps(certificate, indent=2, sort_keys=True) + "\n"
    if args.output:
        args.output.write_text(rendered, encoding="utf-8")
    else:
        sys.stdout.write(rendered)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
