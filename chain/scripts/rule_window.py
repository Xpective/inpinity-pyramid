#!/usr/bin/env python3
"""Ideas 206-208: compare height-specific Comet parameters with committed headers."""
import argparse
import hashlib
from http.client import HTTPException
import json
from pathlib import Path
import re
import sys

import block_evidence as blocks
from block_evidence import require, number
from restart_evidence import node_id

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT))
from scripts import genesis_merkle

FIXTURE = ROOT / "chain/app/testdata/rules_v1.json"
MANIFEST = ROOT / "artifacts/genesis/manifest.json"


def int64(value):
    require(type(value) in (str, int) and re.fullmatch(r"-1|0|[1-9][0-9]*", str(value)),
            "Invalid block limit")
    result = int(value)
    require(result < 1 << 63, "Block limit exceeds int64")
    return result


def consensus_hash(limits):
    # CometBFT v0.40.1 types.ConsensusParams.Hash marshals HashedParams.
    # Both fields are protobuf int64 (not sint64). Default zeros are omitted.
    encoded = bytearray()
    for tag, key in ((8, "max_bytes"), (16, "max_gas")):
        n = int64(limits[key]) & ((1 << 64) - 1)
        if not n:
            continue
        encoded.append(tag)
        while n >= 128:
            encoded.append((n & 127) | 128)
            n >>= 7
        encoded.append(n)
    return hashlib.sha256(encoded).hexdigest()


def local_reference(manifest=MANIFEST):
    fixture = json.loads(FIXTURE.read_bytes())
    raw = manifest.read_bytes()
    version = json.loads(raw)["schema_version"]
    require(type(version) is int and version == fixture["manifest_version"] == 1,
            "Unsupported Genesis manifest version")
    require(hashlib.sha256(raw).hexdigest() == fixture["manifest_sha256"], "Genesis manifest drift")
    require(fixture["leaf_encoding_version"] == genesis_merkle.SLOT_DOMAIN.decode("ascii")
            and fixture["genesis_root"] == blocks.ROOT, "Draft identity mismatch")
    for vector in fixture["leaves"]:
        require(genesis_merkle.slot_leaf_hash(*vector["input"]).hex() == vector["sha256"],
                "Draft leaf encoding drift")
    for vector in fixture["params"]:
        require(consensus_hash(vector) == vector["hash"], "HashedParams encoding drift")
    return {k: v for k, v in fixture.items() if k not in ("params", "leaves")}


def observe(rpc, genesis, start=None):
    reference = local_reference()
    identity = node_id(rpc)
    headers = {}

    def recording(method, **params):
        data = rpc(method, **params)
        if method == "block":
            headers[params["height"]] = data["block"]["header"]
        return data

    bundle = blocks.capture(recording, genesis, start=start, count=100)
    body = blocks.verify(bundle)
    segments = []
    timeline = []
    for row in body["records"]:
        height = row["height"]
        result = rpc("consensus_params", height=height)
        require(number(result["block_height"]) == height, f"Wrong parameter height at {height}")
        params = result["consensus_params"]
        require(isinstance(params, dict) and all(isinstance(params.get(k), dict)
                for k in ("block", "evidence", "validator", "version")), "Incomplete parameter response")
        digest = consensus_hash(params["block"])
        require(digest == blocks.hash32(headers[height]["consensus_hash"]),
                f"Consensus hash mismatch at {height}")
        rules = {"protocol_version": row["block_version"], "app_version": row["app_version"],
                 "parameter_app_version": number(params["version"].get("app", 0)),
                 "consensus_hash": digest, "parameters_sha256": blocks.digest(params)}
        require(rules["protocol_version"] > 0, "Invalid block protocol version")
        key = blocks.digest(rules)
        timeline.append([height, row["block_hash"], key])
        if not segments or key != segments[-1]["rules_sha256"]:
            segments.append({"first": height, "last": height, "rules_sha256": key, **rules})
        else:
            segments[-1]["last"] = height
    require(node_id(rpc) == identity and blocks.status_height(rpc) > timeline[-1][0],
            "Node identity changed or history regressed")
    return {"schema": "inpinity.rule-window.v1", "network": blocks.NETWORK,
            "local_reference": reference, "count": len(timeline), "segments": segments,
            "block_evidence_sha256": bundle["evidence_sha256"],
            "timeline_sha256": blocks.digest(timeline)}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--genesis", type=Path, required=True)
    parser.add_argument("--start", type=int)
    parser.add_argument("--expect-blocks", help="Previously recorded block_evidence_sha256")
    parser.add_argument("--expect-timeline", help="Previously recorded timeline_sha256")
    args = parser.parse_args()
    try:
        report = observe(blocks.rpc_client(26657), args.genesis, args.start)
        for expected, field in ((args.expect_blocks, "block_evidence_sha256"),
                                (args.expect_timeline, "timeline_sha256")):
            if expected is not None:
                require(blocks.hash32(expected) == report[field], f"Mismatch: {field}")
        print(json.dumps(report, indent=2, sort_keys=True))
    except (OSError, HTTPException, ValueError, TypeError, KeyError, AttributeError) as exc:
        print("FAIL:", exc, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
