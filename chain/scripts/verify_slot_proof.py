#!/usr/bin/env python3
"""Verify a single draft Pyramid slot proof against independently pinned inputs."""
import argparse
import hashlib
import json
import math
import re
import struct
import sys

MAX_SLOTS = 1_000_000
MAX_JSON = 16 * 1024


def require(ok, message):
    if not ok:
        raise ValueError(message)


def decimal(value):
    require(isinstance(value, str) and re.fullmatch(r"0|[1-9][0-9]{0,19}", value) is not None,
            "noncanonical uint64")
    result = int(value)
    require(result < 2**64, "uint64 overflow")
    return result


def hash_bytes(value):
    require(isinstance(value, str) and re.fullmatch(r"[0-9a-f]{64}", value) is not None,
            "invalid SHA-256 hex")
    return bytes.fromhex(value)


def integer(value, expected, label):
    require(type(value) is int and value == expected, label)


def verify(doc, expected_root, expected_count, expected_index):
    """Only membership of one coordinate and its two digits is authenticated."""
    root = hash_bytes(expected_root)
    require(type(expected_count) is int and 1 <= expected_count <= MAX_SLOTS,
            "unsupported trusted count")
    rows = math.isqrt(expected_count)
    require(rows * rows == expected_count, "trusted count is not complete rows")
    require(type(expected_index) is int and 0 <= expected_index < expected_count, "invalid trusted index")
    require(doc["schema"] == "inpinity.pyramid.slot.v1" and doc["scope"] == "genesis_coordinate"
            and doc["merkle_status"] == "DRAFT_NOT_FROZEN", "unsupported response profile")
    require(hash_bytes(doc["genesis_root"]) == root and decimal(doc["genesis_slots"]) == expected_count
            and decimal(doc["genesis_rows"]) == rows, "untrusted Genesis descriptor")
    index = decimal(doc["global_index"])
    row, pos = decimal(doc["row"]), decimal(doc["position"])
    require(index == expected_index and 1 <= row <= rows and 1 <= pos <= 2 * row - 1
            and (row-1)**2 + pos-1 == index, "wrong requested coordinate")
    require(decimal(doc["row_width"]) == 2*row-1 and decimal(doc["mirror_position"]) == 2*row-pos
            and doc["axis"] is (row == pos), "inconsistent geometry metadata")
    pi, phi = doc["pi"], doc["phi"]
    require(type(pi) is int and type(phi) is int and 0 <= pi <= 9 and 0 <= phi <= 9,
            "invalid digit bytes")
    if index == 0:
        require((pi, phi) == (3, 1) and doc["decimal_index"] is None, "invalid origin")
    else:
        require(decimal(doc["decimal_index"]) == index-1, "wrong decimal index")
    # Independent implementation of the existing draft byte encoding.
    leaf = hashlib.sha256(b"inpinity.slot.v1" + struct.pack(">QQBB", row, pos, pi, phi)).digest()
    require(hash_bytes(doc["leaf_hash"]) == leaf, "leaf hash mismatch")
    proof = doc["proof"]
    integer(proof["proof_version"], 1, "unknown proof version")
    integer(proof["encoding_version"], 1, "unknown encoding version")
    siblings = proof["siblings"]
    require(isinstance(siblings, list) and len(siblings) == (expected_count-1).bit_length(),
            "incorrect proof depth")
    cursor, node = index, leaf
    for sibling in siblings:
        other = hash_bytes(sibling)
        pair = other + node if cursor & 1 else node + other
        node = hashlib.sha256(b"inpinity.internal.v1" + pair).digest()
        cursor >>= 1
    require(node == root, "Merkle root mismatch")
    return {"verified": "genesis_membership", "global_index": str(index), "pi": pi, "phi": phi,
            "root": expected_root, "merkle_status": "DRAFT_NOT_FROZEN"}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", required=True, help="independently trusted lowercase SHA-256")
    parser.add_argument("--count", type=int, required=True)
    parser.add_argument("--index", type=int, required=True)
    args = parser.parse_args()
    try:
        raw = sys.stdin.buffer.read(MAX_JSON + 1)
        require(len(raw) <= MAX_JSON, "proof JSON exceeds bound")
        def unique(pairs):
            obj = {}
            for key, value in pairs:
                require(key not in obj, "duplicate JSON key")
                obj[key] = value
            return obj
        doc = json.loads(raw, object_pairs_hook=unique)
        print(json.dumps(verify(doc, args.root, args.count, args.index), sort_keys=True))
    except (ValueError, KeyError, TypeError, AttributeError, RecursionError, OverflowError) as exc:
        print("FAIL:", exc, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
