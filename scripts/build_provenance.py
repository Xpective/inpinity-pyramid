#!/usr/bin/env python3
"""Create a deterministic hash-linked, off-chain Genesis provenance trail."""
from __future__ import annotations

import argparse
import hashlib
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT))

from scripts.genesis_merkle import compute_genesis_root, load_genesis_artifacts

ZERO_HASH = "0" * 64


def canonical_json(value: dict) -> bytes:
    return json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode("utf-8")


def build_trail(genesis_dir: Path) -> dict:
    artifacts = load_genesis_artifacts(genesis_dir)
    manifest_raw = (genesis_dir / "manifest.json").read_bytes()
    pi_gzip = (genesis_dir / "pi_dec.bin.gz").read_bytes()
    phi_gzip = (genesis_dir / "phi_dec.bin.gz").read_bytes()
    root = compute_genesis_root(artifacts).hex()

    declarations = [
        ("manifest", {"sha256": hashlib.sha256(manifest_raw).hexdigest(), "bytes": len(manifest_raw)}),
        ("pi_compressed_artifact", {"sha256": hashlib.sha256(pi_gzip).hexdigest(), "bytes": len(pi_gzip)}),
        ("phi_compressed_artifact", {"sha256": hashlib.sha256(phi_gzip).hexdigest(), "bytes": len(phi_gzip)}),
        ("pi_uncompressed_digits", {"sha256": hashlib.sha256(artifacts.pi_digits).hexdigest(), "bytes": len(artifacts.pi_digits)}),
        ("phi_uncompressed_digits", {"sha256": hashlib.sha256(artifacts.phi_digits).hexdigest(), "bytes": len(artifacts.phi_digits)}),
        ("draft_merkle_root", {"root": root, "status": "DRAFT_NOT_FROZEN"}),
    ]

    steps = []
    previous = ZERO_HASH
    for index, (kind, payload) in enumerate(declarations):
        body = {"index": index, "kind": kind, "payload": payload, "previous_hash": previous}
        step_hash = hashlib.sha256(canonical_json(body)).hexdigest()
        steps.append({**body, "step_hash": step_hash})
        previous = step_hash

    return {
        "schema": "inpinity.pyramid.provenance.v1",
        "status": "OFFCHAIN_UNSIGNED",
        "steps": steps,
        "terminal_step_hash": previous,
        "genesis_slot_root": root,
        "pic_fingerprint_included": False,
    }


def verify_trail(trail: dict) -> bool:
    if trail.get("schema") != "inpinity.pyramid.provenance.v1":
        return False
    previous = ZERO_HASH
    steps = trail.get("steps")
    if not isinstance(steps, list) or not steps:
        return False
    for expected_index, step in enumerate(steps):
        if step.get("index") != expected_index or step.get("previous_hash") != previous:
            return False
        body = {key: step[key] for key in ("index", "kind", "payload", "previous_hash")}
        actual = hashlib.sha256(canonical_json(body)).hexdigest()
        if step.get("step_hash") != actual:
            return False
        previous = actual
    return trail.get("terminal_step_hash") == previous


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--genesis-dir", type=Path, default=ROOT / "artifacts" / "genesis")
    parser.add_argument("--output", type=Path)
    args = parser.parse_args()
    try:
        trail = build_trail(args.genesis_dir)
    except (OSError, ValueError, KeyError) as exc:
        print(f"Provenance generation failed: {exc}", file=sys.stderr)
        return 1
    if not verify_trail(trail):
        print("Provenance self-verification failed", file=sys.stderr)
        return 1
    rendered = json.dumps(trail, indent=2, sort_keys=True) + "\n"
    if args.output:
        args.output.write_text(rendered, encoding="utf-8")
    else:
        sys.stdout.write(rendered)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
