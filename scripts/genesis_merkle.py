#!/usr/bin/env python3
"""Reference implementation for the draft INPinity Genesis Merkle commitment.

This tool is intentionally off-chain. The leaf encoding and tree construction
remain draft protocol rules until independently reviewed and frozen.
"""
from __future__ import annotations

import argparse
import gzip
import hashlib
import json
import math
import re
import struct
import sys
from dataclasses import dataclass
from pathlib import Path
from typing import Iterable, Iterator

ROOT = Path(__file__).resolve().parent.parent
DEFAULT_GENESIS_DIR = ROOT / "artifacts" / "genesis"

SLOT_DOMAIN = b"inpinity.slot.v1"
PADDING_DOMAIN = b"inpinity.padding.v1"
INTERNAL_DOMAIN = b"inpinity.internal.v1"

MAX_DECIMAL_DIGITS = 10_000_000
READ_CHUNK_SIZE = 64 * 1024
HEX_256_RE = re.compile(r"^[0-9a-f]{64}$")


class GenesisValidationError(ValueError):
    """Raised when Genesis artifacts are invalid or non-canonical."""


@dataclass(frozen=True)
class GenesisArtifacts:
    manifest: dict
    pi_digits: bytes
    phi_digits: bytes


def sha256(data: bytes) -> bytes:
    return hashlib.sha256(data).digest()


PADDING_HASH = sha256(PADDING_DOMAIN)


def slot_leaf_hash(row: int, position: int, pi_digit: int, phi_digit: int) -> bytes:
    """Hash one slot using the draft canonical byte encoding."""
    if not isinstance(row, int) or isinstance(row, bool) or not 1 <= row <= 0xFFFFFFFFFFFFFFFF:
        raise GenesisValidationError("row must be a positive uint64")
    if not isinstance(position, int) or isinstance(position, bool) or not 1 <= position <= 0xFFFFFFFFFFFFFFFF:
        raise GenesisValidationError("position must be a positive uint64")
    if row > 1 << 63:
        raise GenesisValidationError("row width exceeds uint64")
    if position > 2 * row - 1:
        raise GenesisValidationError("position is outside the row")
    for label, digit in (("Pi", pi_digit), ("Phi", phi_digit)):
        if not isinstance(digit, int) or isinstance(digit, bool) or not 0 <= digit <= 9:
            raise GenesisValidationError(f"{label} digit must be an integer from 0 through 9")

    preimage = SLOT_DOMAIN + struct.pack(">QQBB", row, position, pi_digit, phi_digit)
    return sha256(preimage)


def internal_hash(left: bytes, right: bytes) -> bytes:
    if len(left) != 32 or len(right) != 32:
        raise GenesisValidationError("Merkle child hashes must each be 32 bytes")
    return sha256(INTERNAL_DOMAIN + left + right)


def merkle_root(
    leaves: Iterable[bytes],
    *,
    expected_leaf_count: int | None = None,
) -> bytes:
    """Build the draft complete tree using repeated canonical padding leaves.

    Memory use is O(log(n)); the input leaves are consumed exactly once.
    The final tree is padded to the next power of two.
    """
    frontier: list[bytes | None] = []
    count = 0

    def append(node: bytes) -> None:
        nonlocal count
        if not isinstance(node, bytes) or len(node) != 32:
            raise GenesisValidationError("each Merkle leaf must be exactly 32 bytes")
        level = 0
        while True:
            if level == len(frontier):
                frontier.append(node)
                break
            left = frontier[level]
            if left is None:
                frontier[level] = node
                break
            frontier[level] = None
            node = internal_hash(left, node)
            level += 1
        count += 1

    for leaf in leaves:
        append(leaf)

    if count == 0:
        raise GenesisValidationError("Merkle tree must contain at least one real leaf")
    if expected_leaf_count is not None and count != expected_leaf_count:
        raise GenesisValidationError(
            f"expected {expected_leaf_count} real leaves, received {count}"
        )

    capacity = 1 << (count - 1).bit_length()
    while count < capacity:
        append(PADDING_HASH)

    root_level = capacity.bit_length() - 1
    root = frontier[root_level]
    if root is None:
        raise GenesisValidationError("internal Merkle accumulator error")
    return root


def _read_gzip_digits(path: Path, expected_length: int, expected_sha256: str, label: str) -> bytes:
    digest = hashlib.sha256()
    output = bytearray()

    try:
        with gzip.open(path, "rb") as source:
            while True:
                chunk = source.read(READ_CHUNK_SIZE)
                if not chunk:
                    break
                if len(output) + len(chunk) > expected_length:
                    raise GenesisValidationError(
                        f"{label} decompressed data exceeds declared length {expected_length}"
                    )
                if any(value < 48 or value > 57 for value in chunk):
                    raise GenesisValidationError(f"{label} contains a non-ASCII decimal digit")
                output.extend(chunk)
                digest.update(chunk)
    except (OSError, EOFError) as exc:
        raise GenesisValidationError(f"cannot decompress {label}: {exc}") from exc

    if len(output) != expected_length:
        raise GenesisValidationError(
            f"{label} has {len(output)} digits; expected exactly {expected_length}"
        )
    if digest.hexdigest() != expected_sha256:
        raise GenesisValidationError(f"{label} SHA-256 does not match the manifest")
    return bytes(output)


def decode_manifest(raw: bytes) -> dict:
    """Parse bounded, unambiguous JSON; never coerce booleans or floats."""
    if type(raw) is not bytes or len(raw) > 65536:
        raise GenesisValidationError("manifest byte bound")
    def unique(pairs):
        out = {}
        for key, value in pairs:
            if key in out:
                raise GenesisValidationError("duplicate manifest key")
            out[key] = value
        return out
    def reject_constant(value):
        raise GenesisValidationError("nonfinite manifest number")
    try:
        manifest = json.loads(raw.decode("utf-8"), object_pairs_hook=unique,
                              parse_constant=reject_constant)
    except (UnicodeError, json.JSONDecodeError) as exc:
        raise GenesisValidationError("invalid manifest JSON") from exc
    if type(manifest) is not dict:
        raise GenesisValidationError("manifest root must be a JSON object")
    for key in ("schema_version", "N", "genesis_complete_rows",
                "genesis_slot_count", "pi_dec_size_gz", "phi_dec_size_gz"):
        if type(manifest.get(key)) is not int:
            raise GenesisValidationError(f"noncanonical manifest integer: {key}")
    slot = manifest.get("genesis_slot")
    if type(slot) is not dict or set(slot) != {"n", "p", "pi_digit", "phi_digit"} or any(type(v) is not int for v in slot.values()):
        raise GenesisValidationError("noncanonical genesis slot")
    row = manifest.get("row2")
    if type(row) is not dict or set(row) != {"pi", "phi"} or any(
        type(row[k]) is not list or len(row[k]) != 3 or
        any(type(v) is not int for v in row[k]) for k in ("pi", "phi")
    ):
        raise GenesisValidationError("noncanonical row-2 digits")
    return manifest


def load_genesis_artifacts(genesis_dir: Path) -> GenesisArtifacts:
    """Load and validate the manifest, integer digits and bounded gzip payloads."""
    manifest_path = genesis_dir / "manifest.json"
    try:
        with manifest_path.open("rb") as stream:
            manifest = decode_manifest(stream.read(65537))
    except (OSError, GenesisValidationError, UnicodeError, json.JSONDecodeError) as exc:
        raise GenesisValidationError(f"cannot read manifest.json: {exc}") from exc

    if not isinstance(manifest, dict):
        raise GenesisValidationError("manifest root must be a JSON object")
    if manifest.get("schema_version") != 1:
        raise GenesisValidationError("unsupported Genesis manifest schema_version")

    digit_count = manifest.get("N")
    if (
        not isinstance(digit_count, int)
        or isinstance(digit_count, bool)
        or not 1 <= digit_count <= MAX_DECIMAL_DIGITS
    ):
        raise GenesisValidationError(
            f"manifest N must be an integer from 1 through {MAX_DECIMAL_DIGITS}"
        )

    rows = math.isqrt(digit_count + 1)
    slots = rows * rows
    if manifest.get("genesis_complete_rows") != rows:
        raise GenesisValidationError("genesis_complete_rows is inconsistent with N")
    if manifest.get("genesis_slot_count") != slots:
        raise GenesisValidationError("genesis_slot_count is inconsistent with complete rows")
    if slots - 1 > digit_count:
        raise GenesisValidationError("not enough decimal digits for the declared Genesis slots")
    expected_genesis_slot = {"n": 1, "p": 1, "pi_digit": 3, "phi_digit": 1}
    if manifest.get("genesis_slot") != expected_genesis_slot:
        raise GenesisValidationError("Genesis slot (1,1) must be Pi=3, Phi=1")

    for key in ("pi_dec_sha256", "phi_dec_sha256"):
        value = manifest.get(key)
        if not isinstance(value, str) or not HEX_256_RE.fullmatch(value):
            raise GenesisValidationError(f"{key} must be 64 lowercase hexadecimal characters")

    for filename, manifest_key, expected_value, label in (
        ("pi_int.txt", "pi_int", "3", "Pi integer part"),
        ("phi_int.txt", "phi_int", "1", "Phi integer part"),
    ):
        try:
            actual = (genesis_dir / filename).read_text(encoding="ascii").strip()
        except (OSError, UnicodeError) as exc:
            raise GenesisValidationError(f"cannot read {filename}: {exc}") from exc
        if actual != expected_value or manifest.get(manifest_key) != expected_value:
            raise GenesisValidationError(f"{label} must match the canonical value {expected_value}")

    for filename, size_key, label in (
        ("pi_dec.bin.gz", "pi_dec_size_gz", "Pi compressed artifact"),
        ("phi_dec.bin.gz", "phi_dec_size_gz", "Phi compressed artifact"),
    ):
        try:
            actual_size = (genesis_dir / filename).stat().st_size
        except OSError as exc:
            raise GenesisValidationError(f"cannot stat {filename}: {exc}") from exc
        declared_size = manifest.get(size_key)
        if not isinstance(declared_size, int) or isinstance(declared_size, bool) or actual_size != declared_size:
            raise GenesisValidationError(f"{label} size does not match the manifest")

    pi_digits = _read_gzip_digits(
        genesis_dir / "pi_dec.bin.gz", digit_count, manifest["pi_dec_sha256"], "Pi"
    )
    phi_digits = _read_gzip_digits(
        genesis_dir / "phi_dec.bin.gz", digit_count, manifest["phi_dec_sha256"], "Phi"
    )

    if manifest.get("pi_dec_first_10") != pi_digits[:10].decode("ascii"):
        raise GenesisValidationError("Pi first-10 digits do not match the manifest")
    if manifest.get("phi_dec_first_10") != phi_digits[:10].decode("ascii"):
        raise GenesisValidationError("Phi first-10 digits do not match the manifest")
    if digit_count < 3:
        raise GenesisValidationError("at least three decimal digits are required for row-2 checks")
    row2_pi = [value - 48 for value in pi_digits[:3]]
    row2_phi = [value - 48 for value in phi_digits[:3]]
    if manifest.get("row2") != {"pi": row2_pi, "phi": row2_phi}:
        raise GenesisValidationError("row-2 digits do not match the manifest")
    if row2_pi != [1, 4, 1] or row2_phi != [6, 1, 8]:
        raise GenesisValidationError("row-2 digits do not match the canonical Pi/Phi values")

    return GenesisArtifacts(manifest=manifest, pi_digits=pi_digits, phi_digits=phi_digits)


def genesis_leaf_hashes(artifacts: GenesisArtifacts) -> Iterator[bytes]:
    """Yield the 1-indexed pyramid slots in canonical row-major order."""
    slot_count = artifacts.manifest["genesis_slot_count"]
    for leaf_index in range(slot_count):
        row = math.isqrt(leaf_index) + 1
        position = leaf_index - (row - 1) ** 2 + 1
        if leaf_index == 0:
            pi_digit, phi_digit = 3, 1
        else:
            digit_index = leaf_index - 1
            pi_digit = artifacts.pi_digits[digit_index] - 48
            phi_digit = artifacts.phi_digits[digit_index] - 48
        yield slot_leaf_hash(row, position, pi_digit, phi_digit)


def compute_genesis_root(artifacts: GenesisArtifacts) -> bytes:
    slot_count = artifacts.manifest["genesis_slot_count"]
    return merkle_root(genesis_leaf_hashes(artifacts), expected_leaf_count=slot_count)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--genesis-dir", type=Path, default=DEFAULT_GENESIS_DIR)
    args = parser.parse_args()

    try:
        artifacts = load_genesis_artifacts(args.genesis_dir)
        root = compute_genesis_root(artifacts)
    except GenesisValidationError as exc:
        print(f"Genesis validation failed: {exc}", file=sys.stderr)
        return 1

    result = {
        "status": "draft-reference-only",
        "schema_version": artifacts.manifest["schema_version"],
        "genesis_complete_rows": artifacts.manifest["genesis_complete_rows"],
        "genesis_slot_count": artifacts.manifest["genesis_slot_count"],
        "merkle_leaf_capacity": 1 << (artifacts.manifest["genesis_slot_count"] - 1).bit_length(),
        "merkle_padding_leaf_count": (1 << (artifacts.manifest["genesis_slot_count"] - 1).bit_length()) - artifacts.manifest["genesis_slot_count"],
        "merkle_depth": (1 << (artifacts.manifest["genesis_slot_count"] - 1).bit_length()).bit_length() - 1,
        "merkle_root": root.hex(),
        "protocol_status": "DRAFT — NOT FROZEN; do not use as a production consensus constant",
    }
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
