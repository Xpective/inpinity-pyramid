#!/usr/bin/env python3
"""Build and verify the canonical draft Merkle root for the Pi/Phi Genesis slots.

This is an off-chain reference tool. The format follows docs/RECOVERY_PROTOCOL.md
(draft3) and is NOT a frozen consensus implementation.
"""
from __future__ import annotations

import argparse
import gzip
import hashlib
import json
from pathlib import Path
from typing import Any

ROOT = Path(__file__).resolve().parent.parent
DEFAULT_GENESIS = ROOT / "artifacts" / "genesis"
LEAF_DOMAIN = b"inpinity.slot.v1"
PADDING_DOMAIN = b"inpinity.padding.v1"
INTERNAL_DOMAIN = b"inpinity.internal.v1"
EXPECTED_ROWS = 1000
EXPECTED_SLOTS = EXPECTED_ROWS * EXPECTED_ROWS


def sha256(data: bytes) -> bytes:
    return hashlib.sha256(data).digest()


def slot_leaf_preimage(row: int, position: int, pi_digit: int, phi_digit: int) -> bytes:
    """Return the exact draft leaf preimage; coordinates are unsigned uint64 BE."""
    if not (1 <= row <= 0xFFFFFFFFFFFFFFFF):
        raise ValueError("row must be a positive uint64")
    if not (1 <= position <= 0xFFFFFFFFFFFFFFFF):
        raise ValueError("position must be a positive uint64")
    if not (0 <= pi_digit <= 9 and 0 <= phi_digit <= 9):
        raise ValueError("Pi/Phi digits must be integers from 0 through 9")
    if position > 2 * row - 1:
        raise ValueError("position is outside the row")
    return (
        LEAF_DOMAIN
        + row.to_bytes(8, "big")
        + position.to_bytes(8, "big")
        + bytes((pi_digit, phi_digit))
    )


def slot_leaf_hash(row: int, position: int, pi_digit: int, phi_digit: int) -> bytes:
    return sha256(slot_leaf_preimage(row, position, pi_digit, phi_digit))


def build_merkle_root(pi_digits: bytes, phi_digits: bytes, rows: int) -> dict[str, Any]:
    """Build the complete power-of-two Merkle tree for rows 1..rows."""
    if rows < 1:
        raise ValueError("rows must be positive")
    slots = rows * rows
    required_digits = slots - 1  # row (1,1) uses integer digits Pi=3 and Phi=1
    if len(pi_digits) < required_digits or len(phi_digits) < required_digits:
        raise ValueError(f"need at least {required_digits} fractional digits per constant")
    if any(c < 48 or c > 57 for c in pi_digits[:required_digits]):
        raise ValueError("Pi fractional data contains a non-ASCII decimal digit")
    if any(c < 48 or c > 57 for c in phi_digits[:required_digits]):
        raise ValueError("Phi fractional data contains a non-ASCII decimal digit")

    leaves: list[bytes] = []
    for row in range(1, rows + 1):
        width = 2 * row - 1
        for position in range(1, width + 1):
            if row == 1:
                pi_digit, phi_digit = 3, 1
            else:
                digit_index = (row - 1) * (row - 1) + position - 2
                pi_digit = pi_digits[digit_index] - 48
                phi_digit = phi_digits[digit_index] - 48
            leaves.append(slot_leaf_hash(row, position, pi_digit, phi_digit))

    leaf_count = 1
    while leaf_count < slots:
        leaf_count <<= 1
    padding_count = leaf_count - slots
    padding_hash = sha256(PADDING_DOMAIN)
    leaves.extend([padding_hash] * padding_count)

    level_count = 0
    while len(leaves) > 1:
        leaves = [
            sha256(INTERNAL_DOMAIN + leaves[i] + leaves[i + 1])
            for i in range(0, len(leaves), 2)
        ]
        level_count += 1

    return {
        "genesis_slot_root": leaves[0].hex(),
        "genesis_rows": rows,
        "genesis_slots": slots,
        "merkle_leaf_count": leaf_count,
        "padding_leaf_count": padding_count,
        "merkle_depth": level_count,
        "hash": "SHA-256",
        "encoding": "inpinity-recovery-protocol-v1.0.0-draft3",
        "status": "DRAFT_NOT_FROZEN",
    }


def load_and_validate(genesis_dir: Path) -> tuple[dict[str, Any], bytes, bytes]:
    manifest = json.loads((genesis_dir / "manifest.json").read_text(encoding="utf-8"))
    pi_gz = (genesis_dir / "pi_dec.bin.gz").read_bytes()
    phi_gz = (genesis_dir / "phi_dec.bin.gz").read_bytes()
    pi_digits = gzip.decompress(pi_gz)
    phi_digits = gzip.decompress(phi_gz)

    if manifest.get("schema_version") != 1:
        raise ValueError("unsupported manifest schema_version")
    rows = manifest.get("genesis_complete_rows")
    slots = manifest.get("genesis_slot_count")
    if not isinstance(rows, int) or rows < 1 or slots != rows * rows:
        raise ValueError("manifest rows/slot count are inconsistent")
    if len(pi_digits) != manifest.get("N") or len(phi_digits) != manifest.get("N"):
        raise ValueError("decompressed digit count does not match manifest N")
    if hashlib.sha256(pi_digits).hexdigest() != manifest.get("pi_dec_sha256"):
        raise ValueError("Pi SHA-256 does not match manifest")
    if hashlib.sha256(phi_digits).hexdigest() != manifest.get("phi_dec_sha256"):
        raise ValueError("Phi SHA-256 does not match manifest")
    if len(pi_gz) != manifest.get("pi_dec_size_gz"):
        raise ValueError("Pi compressed size does not match manifest")
    if len(phi_gz) != manifest.get("phi_dec_size_gz"):
        raise ValueError("Phi compressed size does not match manifest")
    if (genesis_dir / "pi_int.txt").read_text(encoding="ascii").strip() != manifest.get("pi_int") or manifest.get("pi_int") != "3":
        raise ValueError("Pi integer part is inconsistent")
    if (genesis_dir / "phi_int.txt").read_text(encoding="ascii").strip() != manifest.get("phi_int") or manifest.get("phi_int") != "1":
        raise ValueError("Phi integer part is inconsistent")
    if manifest.get("genesis_slot") != {"n": 1, "p": 1, "pi_digit": 3, "phi_digit": 1}:
        raise ValueError("Genesis slot (1,1) must be Pi=3, Phi=1")
    if manifest.get("row2") != {"pi": [1, 4, 1], "phi": [6, 1, 8]}:
        raise ValueError("row 2 manifest sample is inconsistent")
    return manifest, pi_digits, phi_digits


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--genesis-dir", type=Path, default=DEFAULT_GENESIS)
    parser.add_argument("--output", type=Path, help="optional JSON report path")
    args = parser.parse_args()

    manifest, pi_digits, phi_digits = load_and_validate(args.genesis_dir)
    result = build_merkle_root(
        pi_digits,
        phi_digits,
        manifest["genesis_complete_rows"],
    )
    if result["genesis_slots"] != manifest["genesis_slot_count"]:
        raise ValueError("computed slot count does not match manifest")
    result["pi_dec_sha256"] = manifest["pi_dec_sha256"]
    result["phi_dec_sha256"] = manifest["phi_dec_sha256"]
    rendered = json.dumps(result, indent=2, sort_keys=True) + "\n"
    if args.output:
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(rendered, encoding="utf-8")
        print(f"Merkle report written to {args.output}")
    print(rendered, end="")


if __name__ == "__main__":
    main()
