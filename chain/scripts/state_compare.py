#!/usr/bin/env python3
"""Compare verified historical observations. No node writes, signatures or state replay."""
import argparse
import json
from pathlib import Path
import sys

import block_evidence as blocks
import restart_evidence as restart


def compare(left, right):
    a, b = blocks.verify(left), blocks.verify(right)
    for field in sorted(a["genesis"]):
        if field != "local_file_sha256":
            blocks.require(a["genesis"][field] == b["genesis"][field],
                           f"Genesis mismatch: {field}")
    result = compare_records(a["records"], b["records"])
    result["evidence_sha256"] = [left["evidence_sha256"], right["evidence_sha256"]]
    return result


def compare_pinned(left, right, expected_left, expected_right, expected_genesis):
    """Match historical observations against separately supplied pins, not execution."""
    for expected in (expected_left, expected_right, expected_genesis):
        blocks.require(blocks.hash32(expected)==expected, "Noncanonical external pin")
    a,b=blocks.verify(left),blocks.verify(right)
    blocks.require(left["evidence_sha256"]==expected_left and
                   right["evidence_sha256"]==expected_right,"External evidence pin mismatch")
    blocks.require(a["genesis"]["rpc_genesis_sha256"]==expected_genesis and
                   b["genesis"]["rpc_genesis_sha256"]==expected_genesis,
                   "External RPC Genesis pin mismatch")
    result=compare(left,right)
    result.update(mode="externally_pinned_offline_bundles",
                  rpc_genesis_sha256=expected_genesis,
                  external_pins_checked=True,
                  independent_execution_verified=False,
                  light_client_verified=False,
                  production_authorized=False)
    return result


def compare_records(x, y):
    """Compare already checked records, including disposable networks."""
    blocks.require(x and y, "Empty history")
    blocks.require(len(x) == len(y) and x[0]["height"] == y[0]["height"],
                   "Different historical windows")
    for first, second in zip(x, y):
        changed = sorted(k for k in first if first[k] != second[k])
        if changed:
            height = first["height"]
            detail = {k: [first[k], second[k]] for k in changed}
            state = f", state height {height-1}" if "prior_app_hash" in changed else ""
            raise ValueError(f"First divergence at header {height}{state}: {json.dumps(detail)}")
    return {"schema": "inpinity.state-compare.v1", "count": len(x),
            "header_heights": [x[0]["height"], x[-1]["height"]],
            "state_heights": [x[0]["height"] - 1, x[-1]["height"] - 1],
            "prior_app_hashes_sha256": blocks.digest([r["prior_app_hash"] for r in x])}


def observe(first, second, genesis, peer=False):
    ids = [restart.node_id(rpc) for rpc in (first, second)]
    blocks.require((ids[0] != ids[1]) == peer, "Unexpected node identities for selected mode")
    # Use the slower endpoint as the upper bound. Never compare moving tips.
    tip = min(blocks.status_height(first), blocks.status_height(second))
    start = tip - 100
    left = blocks.capture(first, genesis, start=start)
    right = blocks.capture(second, genesis, start=start)
    for rpc, node in zip((first, second), ids):
        blocks.require(restart.node_id(rpc) == node, "Node changed during comparison")
        blocks.require(blocks.status_height(rpc) >= tip, "RPC height regressed")
    result = compare(left, right)
    result["mode"] = "distinct_rpc_node_ids" if peer else "single_node_repeat"
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    source = parser.add_mutually_exclusive_group(required=True)
    source.add_argument("--bundles", type=Path, nargs=2)
    source.add_argument("--genesis", type=Path)
    parser.add_argument("--peer-port", type=int)
    parser.add_argument("--expect-bundles", nargs=2, metavar=("LEFT_SHA256","RIGHT_SHA256"))
    parser.add_argument("--expect-rpc-genesis")
    args = parser.parse_args()
    try:
        pinned=args.expect_bundles is not None or args.expect_rpc_genesis is not None
        if pinned:
            blocks.require(args.bundles and args.expect_bundles and args.expect_rpc_genesis,
                           "External pins require offline bundles and all three pins")
        if args.bundles:
            blocks.require(args.peer_port is None, "--peer-port needs --genesis")
            left,right=(restart.read(p) for p in args.bundles)
            if pinned:
                result=compare_pinned(left,right,*args.expect_bundles,args.expect_rpc_genesis)
            else:
                result=compare(left,right)
                result["mode"]="offline_bundles"
        else:
            peer = args.peer_port is not None
            blocks.require(args.peer_port != 26657, "Peer must use another port")
            rpc = blocks.rpc_client(26657)
            result = observe(rpc, blocks.rpc_client(args.peer_port) if peer else rpc,
                             args.genesis, peer)
        print(json.dumps(result, indent=2, sort_keys=True))
    except (OSError, ValueError, TypeError, KeyError, AttributeError) as exc:
        print("FAIL:", exc, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
