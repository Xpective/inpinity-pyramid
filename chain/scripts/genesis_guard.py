#!/usr/bin/env python3
"""Offline draft proof vectors and optional read-only live Genesis identity check."""
from __future__ import annotations

import argparse
import base64
import hashlib
import json
from pathlib import Path
import sys
from urllib.request import build_opener, ProxyHandler

import block_evidence as blocks

REPO = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO))
from scripts import genesis_merkle as reference

SCHEMA = "inpinity.genesis-guard.v1"
COORDS = ((1, 1), (2, 1), (2, 2), (500, 500), (1000, 1000), (1000, 1999))


def vectors(artifacts, coordinates, expected_root):
    count = artifacts.manifest["genesis_slot_count"]
    blocks.require(type(count) is int and 1 <= count <= 1_000_000, "Invalid slot count")
    blocks.require(1 <= len(coordinates) <= 64 and len(set(coordinates)) == len(coordinates),
                   "Invalid proof batch")
    indices = []
    for row, position in coordinates:
        blocks.require(type(row) is int and type(position) is int and
                       1 <= row <= 1000 and 1 <= position <= 2 * row - 1,
                       "Invalid coordinates")
        index = (row - 1)**2 + position - 1
        blocks.require(index < count, "Padding is not a real slot")
        indices.append(index)
    capacity = 1 << (count - 1).bit_length()
    # Independent level-by-level reference; no Go code or Go outputs consumed.
    level = list(reference.genesis_leaf_hashes(artifacts))
    level.extend([reference.PADDING_HASH] * (capacity - count))
    paths = [[] for _ in indices]
    positions = indices[:]
    while len(level) > 1:
        for i, index in enumerate(positions):
            paths[i].append(level[index ^ 1].hex())
            positions[i] >>= 1
        level = [reference.internal_hash(level[i], level[i + 1])
                 for i in range(0, len(level), 2)]
    root = level[0].hex()
    blocks.require(root == expected_root, "Reference Genesis root mismatch")
    result = []
    for (row, position), index, path in zip(coordinates, indices, paths):
        pi, phi = (3, 1) if index == 0 else (
            artifacts.pi_digits[index - 1] - 48, artifacts.phi_digits[index - 1] - 48)
        result.append({"row": row, "position": position, "pi": pi, "phi": phi,
                       "siblings": path})
    return result


def expected_identity(artifacts, root):
    count = artifacts.manifest["genesis_slot_count"]
    return {"complete_rows": artifacts.manifest["genesis_complete_rows"],
            "slot_count": count, "genesis_slot_root": root,
            "pi_digits_length": count - 1, "phi_digits_length": count - 1,
            "pi_digits_sha256": hashlib.sha256(artifacts.pi_digits[:count - 1]).hexdigest(),
            "phi_digits_sha256": hashlib.sha256(artifacts.phi_digits[:count - 1]).hexdigest()}


def compare_live(expected, response):
    for key, value in expected.items():
        raw = response[key]
        if type(value) is int:
            actual = blocks.number(raw)
        else:
            actual = base64.b64decode(raw, validate=True).hex()
        blocks.require(actual == value, f"Live GenesisInfo mismatch: {key}")


def live_check(expected):
    rpc = blocks.rpc_client(26657)
    height = blocks.status_height(rpc)
    # No proxies or redirects, no mutations; existing REST endpoint only.
    opener = build_opener(ProxyHandler({}), blocks.NoRedirect())
    with opener.open("http://127.0.0.1:1317/inpinity/pyramid/v1/genesis_info",
                     timeout=15) as response:
        raw = response.read(64 * 1024 + 1)
    blocks.require(len(raw) <= 64 * 1024, "GenesisInfo response exceeds bound")
    compare_live(expected, json.loads(raw))
    blocks.require(blocks.status_height(rpc) >= height, "RPC height regressed")
    return height


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--live", action="store_true")
    args = parser.parse_args()
    try:
        artifacts = reference.load_genesis_artifacts(reference.DEFAULT_GENESIS_DIR)
        identity = expected_identity(artifacts, blocks.ROOT)
        blocks.require(identity["slot_count"] == 1_000_000 and
                       identity["complete_rows"] == 1000, "Wrong production geometry")
        proof_vectors = vectors(artifacts, COORDS, blocks.ROOT)
        height = live_check(identity) if args.live else None
        document = {"schema": SCHEMA, "proof_version": 1, "encoding_version": 1,
                    "merkle_status": "DRAFT_NOT_FROZEN", "identity": identity,
                    "vectors": proof_vectors}
        with args.output.open("x", encoding="utf-8") as out:
            json.dump(document, out, sort_keys=True, indent=2)
            out.write("\n")
        print("PASS: Python reference root and", len(proof_vectors), "proof vectors")
        if height is not None:
            print("PASS: seven live GenesisInfo fields match Git artifacts; RPC height", height)
        print("Vector file:", args.output)
        return 0
    except (OSError, ValueError, KeyError, TypeError, AttributeError) as exc:
        print("FAIL:", exc, file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
