#!/usr/bin/env python3
"""Replay proposed DEC-002 A on verified local observations, without allocating slots."""
import argparse
from bisect import bisect_left
import json
from pathlib import Path
import sys

import block_evidence as blocks
import block_slot_study as study
import restart_evidence as restart

ROW_ENDS = tuple(row * row for row in range(1, 1001))


def candidate(height, initial):
    """Fixed million-slot geometry. Locate the row by its inclusive end."""
    if not 1 <= initial <= study.MAX_HEIGHT or not 1 <= height <= study.MAX_HEIGHT:
        raise ValueError("Invalid height")
    if height < initial:
        return {"status": "before_chain", "count": 0}
    offset = height - initial
    if offset >= ROW_ENDS[-1]:
        return {"status": "capacity_exhausted", "count": 0}
    index = offset + 1
    row = bisect_left(ROW_ENDS, index) + 1
    mirror = ROW_ENDS[row - 1] - offset
    position = 2 * row - mirror
    slot = {"slot_index": index, "row": row, "position": position,
            "mirror_position": mirror, "axis": mirror == position}
    return {"status": "reference", "count": 1, "first": slot, "last": slot}


def project(bundle):
    evidence = blocks.verify(bundle)
    initial = blocks.number(evidence["genesis"]["initial_height"])
    rows = []
    for record in evidence["records"]:
        height = record["height"]
        ref = candidate(height, initial)
        blocks.require(ref == study.reference_range(height, initial, initial, 1),
                       f"Model A disagreement at height {height}")
        rows.append({"height": height, "block_hash": record["block_hash"],
                     "status": ref["status"], "slot": ref.get("first")})
    return initial, rows


def replay(document):
    overlap = 0
    if "body" in document:
        report = restart.verify_report(document)
        _, old = project(report["before"]["body"]["evidence"])
        bundle = report["after"]["body"]["evidence"]
        initial, rows = project(bundle)
        blocks.require(old == rows[:len(old)], "Reference drift across restart")
        overlap = len(old)
    else:
        initial, rows = project(document)
    return {"schema": "inpinity.block-slot-replay.v1", "model": "A_HYPOTHETICAL",
            "source_sha256": blocks.digest(document), "initial_height": initial,
            "restart_overlap": overlap, "count": len(rows),
            "references": sum(row["slot"] is not None for row in rows),
            "rows_sha256": blocks.digest(rows), "rows": rows}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    source = parser.add_mutually_exclusive_group(required=True)
    source.add_argument("--input", type=Path, help="Block bundle or restart report")
    source.add_argument("--genesis", type=Path, help="Read 100 historical blocks via local RPC")
    parser.add_argument("--full", action="store_true", help="Include every projected row")
    args = parser.parse_args()
    try:
        if args.input:
            document = restart.read(args.input)
        else:
            document = blocks.capture(blocks.rpc_client(26657), args.genesis)
        result = replay(document)
        if not args.full:
            rows = result.pop("rows")
            result.update(first=rows[0], last=rows[-1])
        print(json.dumps(result, indent=2, sort_keys=True))
    except (OSError, ValueError, KeyError, TypeError, AttributeError) as exc:
        print("FAIL:", exc, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
