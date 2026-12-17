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


EXPECTED_STEP_KINDS = (
    "manifest",
    "pi_compressed_artifact",
    "phi_compressed_artifact",
    "pi_uncompressed_digits",
    "phi_uncompressed_digits",
    "draft_merkle_root",
)


def _is_sha256_hex(value: object) -> bool:
    return (
        isinstance(value, str)
        and len(value) == 64
        and all(character in "0123456789abcdef" for character in value)
    )


def verify_trail(trail: dict) -> bool:
    """Strictly verify the v1 envelope, fixed step schema, hash links and root binding."""
    if not isinstance(trail, dict):
        return False
    if set(trail) != {
        "schema",
        "status",
        "steps",
        "terminal_step_hash",
        "genesis_slot_root",
        "pic_fingerprint_included",
    }:
        return False
    if trail.get("schema") != "inpinity.pyramid.provenance.v1":
        return False
    if trail.get("status") != "OFFCHAIN_UNSIGNED":
        return False
    if trail.get("pic_fingerprint_included") is not False:
        return False
    if not _is_sha256_hex(trail.get("genesis_slot_root")):
        return False
    if not _is_sha256_hex(trail.get("terminal_step_hash")):
        return False

    steps = trail.get("steps")
    if not isinstance(steps, list) or len(steps) != len(EXPECTED_STEP_KINDS):
        return False

    previous = ZERO_HASH
    final_root = None
    for expected_index, (step, expected_kind) in enumerate(zip(steps, EXPECTED_STEP_KINDS)):
        if not isinstance(step, dict) or set(step) != {
            "index", "kind", "payload", "previous_hash", "step_hash"
        }:
            return False
        if type(step.get("index")) is not int or step["index"] != expected_index:
            return False
        if step.get("kind") != expected_kind:
            return False
        if step.get("previous_hash") != previous:
            return False
        if not _is_sha256_hex(step.get("previous_hash")) or not _is_sha256_hex(step.get("step_hash")):
            return False

        payload = step.get("payload")
        if not isinstance(payload, dict):
            return False
        if expected_kind == "draft_merkle_root":
            if set(payload) != {"root", "status"}:
                return False
            if payload.get("status") != "DRAFT_NOT_FROZEN":
                return False
            if not _is_sha256_hex(payload.get("root")):
                return False
            final_root = payload["root"]
        else:
            if set(payload) != {"sha256", "bytes"}:
                return False
            if not _is_sha256_hex(payload.get("sha256")):
                return False
            if type(payload.get("bytes")) is not int or payload["bytes"] <= 0:
                return False

        body = {
            "index": step["index"],
            "kind": step["kind"],
            "payload": payload,
            "previous_hash": step["previous_hash"],
        }
        try:
            actual = hashlib.sha256(canonical_json(body)).hexdigest()
        except (TypeError, ValueError):
            return False
        if step["step_hash"] != actual:
            return False
        previous = actual

    return (
        trail["terminal_step_hash"] == previous
        and final_root == trail["genesis_slot_root"]
    )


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
