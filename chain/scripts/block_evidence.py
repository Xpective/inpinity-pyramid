#!/usr/bin/env python3
"""Read-only local CometBFT history evidence; not a light client."""
from __future__ import annotations

import argparse
import base64
import hashlib
import json
from pathlib import Path
import re
import sys
from urllib.request import build_opener, ProxyHandler, HTTPRedirectHandler
from urllib.parse import urlencode

NETWORK = "inpinity-pyramid-1"
ROOT = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
SCHEMA = "inpinity.block-evidence.v1"
MAX_RESPONSE = 16 * 1024 * 1024


def require(condition, message):
    if not condition:
        raise ValueError(message)


def digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True, separators=(",", ":"),
                                     ensure_ascii=True, allow_nan=False).encode()).hexdigest()


def number(value):
    require(type(value) in (str, int) and re.fullmatch(r"0|[1-9][0-9]*", str(value)),
            "Invalid unsigned integer")
    result = int(value)
    require(result < 2**64, "Integer exceeds uint64")
    return result


def hash32(value):
    require(isinstance(value, str) and re.fullmatch(r"[a-fA-F0-9]{64}", value),
            "Expected 32-byte hexadecimal hash")
    return value.lower()


class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


def rpc_client(port):
    require(1 <= port <= 65535, "Invalid RPC port")
    opener = build_opener(ProxyHandler({}), NoRedirect())

    def call(method, **params):
        url = f"http://127.0.0.1:{port}/{method}"
        if params:
            url += "?" + urlencode(params)
        with opener.open(url, timeout=15) as response:
            raw = response.read(MAX_RESPONSE + 1)
        require(len(raw) <= MAX_RESPONSE, "RPC response too large")
        data = json.loads(raw)
        require(isinstance(data.get("result"), dict) and not data.get("error"),
                f"RPC {method} failed: {data.get('error')}")
        return data["result"]

    return call


def genesis_identity(genesis):
    require(genesis["chain_id"] == NETWORK, "Wrong Genesis chain ID")
    pyramid = genesis["app_state"]["pyramid"]
    require(number(pyramid["genesis_complete_rows"]) == 1000 and
            number(pyramid["genesis_slot_count"]) == 1000000, "Wrong Genesis geometry")
    root = base64.b64decode(pyramid["genesis_slot_root"], validate=True).hex()
    require(root == ROOT, "Wrong Pyramid Genesis root")
    return {"chain_id": NETWORK, "pyramid_root": root,
            "app_state_sha256": digest(genesis["app_state"]),
            "initial_height": max(1, number(genesis.get("initial_height", "1")))}


def status_height(rpc):
    status = rpc("status")
    require(status["node_info"]["network"] == NETWORK, "Wrong RPC chain ID")
    sync = status["sync_info"]
    require(sync["catching_up"] is False, "Node is catching up")
    return number(sync["latest_block_height"])


def block_record(rpc, height, *, network=NETWORK):
    block = rpc("block", height=height)
    result = rpc("commit", height=height)
    header = block["block"]["header"]
    signed = result["signed_header"]
    commit = signed["commit"]
    block_hash = hash32(block["block_id"]["hash"])
    require(result["canonical"] is True, f"Noncanonical commit at {height}")
    require(header == signed["header"], f"Header disagreement at {height}")
    require(header["chain_id"] == network and number(header["height"]) == height and
            number(commit["height"]) == height, f"Chain/height mismatch at {height}")
    require(hash32(commit["block_id"]["hash"]) == block_hash,
            f"Commit/block mismatch at {height}")
    return {"height": height, "block_hash": block_hash,
            "previous_block_hash": hash32(header["last_block_id"]["hash"]),
            "prior_app_hash": hash32(header["app_hash"]),
            # CometBFT protobuf JSON omits the zero-valued app field.
            # Explicit null or malformed values still fail number().
            "app_version": number(header["version"].get("app", 0)),
            "block_version": number(header["version"]["block"])}


def validate_body(body):
    require(set(body) == {"schema", "genesis", "records"}, "Invalid evidence fields")
    require(body["schema"] == SCHEMA, "Unsupported evidence schema")
    g = body["genesis"]
    require(set(g) == {"chain_id", "pyramid_root", "app_state_sha256",
                       "initial_height", "rpc_genesis_sha256", "local_file_sha256"},
            "Invalid Genesis evidence fields")
    require(g["chain_id"] == NETWORK and g["pyramid_root"] == ROOT,
            "Unexpected Genesis identity")
    for field in ("app_state_sha256", "rpc_genesis_sha256", "local_file_sha256"):
        require(hash32(g[field]) == g[field], "Noncanonical Genesis hash")
    initial = number(g["initial_height"])
    require(initial >= 1, "Invalid initial height")
    records = body["records"]
    require(isinstance(records, list) and 100 <= len(records) <= 1000,
            "Evidence must contain 100 to 1000 blocks")
    previous = None
    for row in records:
        require(set(row) == {"height", "block_hash", "previous_block_hash",
                             "prior_app_hash", "app_version", "block_version"},
                "Invalid block evidence fields")
        for field in ("height", "app_version", "block_version"):
            require(type(row[field]) is int, "Noncanonical integer")
            number(row[field])
        require(row["height"] > initial, "First Genesis block not supported")
        for field in ("block_hash", "previous_block_hash", "prior_app_hash"):
            require(hash32(row[field]) == row[field], "Noncanonical block hash")
        if previous is not None:
            require(row["height"] == previous["height"] + 1, "Height gap")
            require(row["previous_block_hash"] == previous["block_hash"], "Broken block link")
        previous = row


def seal(body):
    validate_body(body)
    return {"evidence": body, "evidence_sha256": digest(body)}


def verify(bundle):
    require(set(bundle) == {"evidence", "evidence_sha256"}, "Invalid bundle")
    body = bundle["evidence"]
    validate_body(body)
    require(bundle["evidence_sha256"] == digest(body), "Evidence digest mismatch")
    return body


def capture(rpc, genesis_path, start=None, count=100):
    require(type(count) is int and 100 <= count <= 1000, "Count must be 100 to 1000")
    raw = genesis_path.read_bytes()
    local = genesis_identity(json.loads(raw))
    latest = status_height(rpc)
    remote_genesis = rpc("genesis")["genesis"]
    remote = genesis_identity(remote_genesis)
    require(remote == local, "Local and RPC Genesis identities differ")
    # Keep one height behind the tip: /commit is canonical for historical blocks.
    if start is None:
        start = latest - count
    require(type(start) is int and start > local["initial_height"] and
            start + count - 1 < latest, "Requested historical range not yet available")
    records = [block_record(rpc, height) for height in range(start, start + count)]
    require(status_height(rpc) >= latest, "RPC height regressed during capture")
    return seal({"schema": SCHEMA, "genesis": {
        **local, "rpc_genesis_sha256": digest(remote_genesis),
        "local_file_sha256": hashlib.sha256(raw).hexdigest(),
    }, "records": records})


def compare(left, right):
    a, b = verify(left), verify(right)
    # Local file formatting is allowed to differ; RPC Genesis and history must not.
    ga = {k: v for k, v in a["genesis"].items() if k != "local_file_sha256"}
    gb = {k: v for k, v in b["genesis"].items() if k != "local_file_sha256"}
    require(ga == gb, "Genesis identities differ")
    require(a["records"] == b["records"], "Block ranges or history differ")
    return a


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="action", required=True)
    collect = sub.add_parser("capture")
    collect.add_argument("--genesis", type=Path, required=True)
    collect.add_argument("--rpc-port", type=int, default=26657)
    collect.add_argument("--start", type=int)
    collect.add_argument("--count", type=int, default=100)
    collect.add_argument("--output", type=Path, required=True)
    check = sub.add_parser("verify")
    check.add_argument("bundle", type=Path)
    diff = sub.add_parser("compare")
    diff.add_argument("left", type=Path)
    diff.add_argument("right", type=Path)
    args = parser.parse_args()
    try:
        if args.action == "capture":
            bundle = capture(rpc_client(args.rpc_port), args.genesis, args.start, args.count)
            # Never overwrite previously collected evidence.
            with args.output.open("x", encoding="utf-8") as out:
                json.dump(bundle, out, sort_keys=True, indent=2)
                out.write("\n")
            body = verify(bundle)
            print("Evidence SHA256:", bundle["evidence_sha256"])
        elif args.action == "verify":
            body = verify(json.loads(args.bundle.read_text()))
        else:
            body = compare(json.loads(args.left.read_text()), json.loads(args.right.read_text()))
        print(f"PASS {NETWORK}: {len(body['records'])} blocks, "
              f"heights {body['records'][0]['height']}–{body['records'][-1]['height']}")
        print("RPC consistency evidence only; no independent signature verification.")
        return 0
    except (OSError, ValueError, KeyError, TypeError, AttributeError) as exc:
        print(f"FAIL: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
