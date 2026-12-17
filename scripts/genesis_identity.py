"""Portable Pyramid Genesis identity fingerprint v1.

This module intentionally implements the byte encoding independently from Go.
The manifest digest is SHA-256 over the exact raw manifest.json bytes.
"""
from __future__ import annotations

import hashlib
import struct

DOMAIN = b"INPFINITY-PYRAMID-IDENTITY\x00"
IDENTITY_VERSION = 1
SHA256_LENGTH = 32


class IdentityError(ValueError):
    """Raised when an identity record cannot be encoded canonically."""


def _u32(value: int) -> bytes:
    if not isinstance(value, int) or isinstance(value, bool) or value < 0 or value > 0xFFFFFFFF:
        raise IdentityError("uint32 value out of range")
    return struct.pack(">I", value)


def _u64(value: int) -> bytes:
    if not isinstance(value, int) or isinstance(value, bool) or value < 0 or value > 0xFFFFFFFFFFFFFFFF:
        raise IdentityError("uint64 value out of range")
    return struct.pack(">Q", value)


def _text(value: str, field: str) -> bytes:
    if not isinstance(value, str) or not value:
        raise IdentityError(f"{field} must be a non-empty string")
    encoded = value.encode("utf-8", errors="strict")
    return _u32(len(encoded)) + encoded


def _digest(value: str, field: str) -> bytes:
    if not isinstance(value, str):
        raise IdentityError(f"{field} must be lowercase hexadecimal")
    try:
        decoded = bytes.fromhex(value)
    except ValueError as exc:
        raise IdentityError(f"{field} must be lowercase hexadecimal") from exc
    if len(decoded) != SHA256_LENGTH or value != decoded.hex():
        raise IdentityError(f"{field} must be 32-byte lowercase hexadecimal")
    return decoded


def canonical_bytes(record: dict) -> bytes:
    """Encode the required identity fields using the v1 canonical format."""
    if not isinstance(record, dict):
        raise IdentityError("identity record must be an object")

    version = record.get("identity_version")
    schema = record.get("genesis_schema_version")
    rows = record.get("complete_rows")
    slots = record.get("slot_count")
    pi_length = record.get("pi_digits_length")
    phi_length = record.get("phi_digits_length")

    if not isinstance(version, int) or isinstance(version, bool) or version != IDENTITY_VERSION:
        raise IdentityError("unsupported identity version")
    if not isinstance(schema, int) or isinstance(schema, bool) or schema <= 0 or schema > 0xFFFFFFFF:
        raise IdentityError("Genesis schema version must be positive")
    if not isinstance(rows, int) or isinstance(rows, bool) or rows <= 0 or rows > 0xFFFFFFFFFFFFFFFF // rows:
        raise IdentityError("complete row count is invalid")
    if not isinstance(slots, int) or isinstance(slots, bool) or slots != rows * rows:
        raise IdentityError("slot count must equal complete rows squared")
    if (not isinstance(pi_length, int) or isinstance(pi_length, bool) or\n            not isinstance(phi_length, int) or isinstance(phi_length, bool) or\n            slots == 0 or pi_length != slots - 1 or phi_length != slots - 1):
        raise IdentityError("stored Pi and Phi lengths must each equal slot count minus one")

    root = _digest(record.get("genesis_slot_root"), "genesis_slot_root")
    pi_hash = _digest(record.get("pi_digits_sha256"), "pi_digits_sha256")
    phi_hash = _digest(record.get("phi_digits_sha256"), "phi_digits_sha256")
    manifest_hash = _digest(record.get("manifest_sha256"), "manifest_sha256")

    return b"".join((
        DOMAIN,
        _u32(version),
        _u32(schema),
        _text(record.get("chain_id"), "chain_id"),
        _text(record.get("merkle_spec_id"), "merkle_spec_id"),
        root,
        _u64(rows),
        _u64(slots),
        _u64(pi_length),
        pi_hash,
        _u64(phi_length),
        phi_hash,
        manifest_hash,
    ))


def fingerprint(record: dict) -> str:
    """Return the lowercase SHA-256 fingerprint of the canonical v1 bytes."""
    return hashlib.sha256(canonical_bytes(record)).hexdigest()
