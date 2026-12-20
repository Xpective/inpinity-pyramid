#!/usr/bin/env python3
"""Offline ADR-0003 comparison: hypothetical references, never slot allocation."""
from __future__ import annotations

import argparse
import json
from math import isqrt
import sys

MAX_HEIGHT = (1 << 64) - 1
CAPACITY = 1_000_000
SCHEMA = "inpinity.block-slot-study.v1"


def positive(value, maximum, name):
    if type(value) is not int or not 1 <= value <= maximum:
        raise ValueError(f"{name} must be an integer in 1..{maximum}")
    return value


def coordinate(index):
    """One-based real Genesis slot, not a block height or a claim ID."""
    positive(index, CAPACITY, "slot index")
    row = isqrt(index - 1) + 1
    position = index - (row - 1)**2
    return {"slot_index": index, "row": row, "position": position,
            "mirror_position": 2 * row - position, "axis": position == row}


def reference_range(height, initial_height, first_height, width):
    """Study A (width=1) or B (width>1), explicit parameters, no writes.

    A final partial B range is clipped for this study only. No wrap-around.
    Noncommitted heights must not be interpreted as actual chain references.
    """
    positive(height, MAX_HEIGHT, "height")
    positive(initial_height, MAX_HEIGHT, "initial height")
    positive(first_height, MAX_HEIGHT, "first reference height")
    positive(width, CAPACITY, "reference width")
    if first_height < initial_height:
        raise ValueError("first reference height precedes initial height")
    if height < initial_height:
        return {"status": "before_chain", "count": 0}
    if height < first_height:
        return {"status": "before_reference_start", "count": 0}
    offset = height - first_height
    # Compare before multiplication; no uint64 overflow or repeated indices.
    if offset > (CAPACITY - 1) // width:
        return {"status": "capacity_exhausted", "count": 0}
    first = offset * width + 1
    last = min(first + width - 1, CAPACITY)
    return {"status": "partial_range" if last-first+1 < width else "reference",
            "count": last-first+1, "first": coordinate(first), "last": coordinate(last)}


def study(initial_height, first_height, batch_width, heights):
    positive(batch_width, CAPACITY, "batch width")
    if batch_width < 2:
        raise ValueError("model B needs width >= 2")
    if not 1 <= len(heights) <= 64 or len(set(heights)) != len(heights):
        raise ValueError("provide 1..64 distinct study heights")
    return {"schema": SCHEMA, "status": "HYPOTHETICAL_NOT_APPROVED",
            "initial_height": initial_height, "first_reference_height": first_height,
            "genesis_slot_count": CAPACITY, "batch_width": batch_width,
            "assumptions": ["A and B refer to slots, never consume them",
                            "All supplied heights are hypothetical committed heights",
                            "Empty blocks have the same reference as nonempty blocks",
                            "B clips the last partial range for this study only",
                            "No claims, ownership, rewards, cursor or consensus activation"],
            "rows": [{"height": h,
                      "model_a": reference_range(h, initial_height, first_height, 1),
                      "model_b": reference_range(h, initial_height, first_height, batch_width)}
                     for h in heights],
            "models_c_d": "Not evaluated: qualification, order, rollback and cursor undecided"}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--initial-height", type=int, required=True)
    parser.add_argument("--first-reference-height", type=int, required=True)
    parser.add_argument("--batch-width", type=int, required=True)
    parser.add_argument("--heights", type=int, nargs="+", required=True)
    args = parser.parse_args()
    try:
        result = study(args.initial_height, args.first_reference_height,
                       args.batch_width, args.heights)
        print(json.dumps(result, indent=2, sort_keys=True))
        return 0
    except ValueError as exc:
        print("FAIL:", exc, file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
