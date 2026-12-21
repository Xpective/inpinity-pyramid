#!/usr/bin/env python3
"""Read-only CometBFT participation and voting-power observations, not signature verification."""
import argparse
import base64
from fractions import Fraction
import json
from pathlib import Path
import re
import sys
from http.client import HTTPException

import block_evidence as blocks
from block_evidence import number, require
from restart_evidence import node_id


def address(value):
    require(isinstance(value, str) and re.fullmatch("[0-9a-fA-F]{40}", value),
            "Malformed validator address")
    return value.upper()


def members(rpc, height):
    result = {}
    total = None
    for page in range(1, 11):
        data = rpc("validators", height=height, page=page, per_page=100)
        require(number(data["block_height"]) == height, "Validator height mismatch")
        if total is None:
            total = number(data["total"])
        rows = data["validators"]
        require(1 <= total <= 1000 and number(data["total"]) == total
                and isinstance(rows, list) and number(data["count"]) == len(rows)
                and len(rows) == min(100, total - len(result)), "Incomplete validator page")
        for row in rows:
            key = address(row["address"])
            power = number(row["voting_power"])
            require(key not in result and power > 0, "Duplicate validator or zero power")
            result[key] = power
        if len(result) == total:
            return result
    raise ValueError("Too many validators")


def summarize(powers):
    require(powers and all(type(w) is int and w > 0 for w in powers.values()), "Invalid weights")
    total = sum(powers.values())
    ranked = sorted(powers.items(), key=lambda pair: (-pair[1], pair[0]))
    accumulated = 0
    for count, (_, weight) in enumerate(ranked, 1):
        accumulated += weight
        if 3 * accumulated >= total:
            break
    quorum = (2 * total)//3 + 1
    cumulative = 0
    for signing, (_, weight) in enumerate(ranked, 1):
        cumulative += weight
        if cumulative >= quorum:
            break
    return {"minimum_signers_by_power": signing, "required_power": quorum,
            "max_offline_power": total-quorum,
            "effective_count": str(Fraction(total**2, sum(w*w for w in powers.values()))),
            "size": len(ranked), "total_power": total, "largest": ranked[0][0],
            "largest_share": str(Fraction(ranked[0][1], total)),
            "at_least_third": [key for key, weight in ranked if 3 * weight >= total],
            "minimum_for_one_third": count}


def votes(powers, signatures):
    require(isinstance(signatures, list) and len(signatures) == len(powers),
            "Commit size mismatch")
    result = {}
    for key, sig in zip(powers, signatures):
        flag = number(sig["block_id_flag"])
        require(flag in (1, 2, 3), "Unknown vote flag")
        if flag == 1:
            require(sig.get("validator_address") in ("", None)
                    and sig.get("signature") in ("", None), "Malformed absent vote")
        else:
            require(address(sig["validator_address"]) == key, "Commit order mismatch")
            raw = sig["signature"]
            require(isinstance(raw, str) and 0 < len(base64.b64decode(raw, validate=True)) <= 96,
                    "Invalid signature encoding")
        result[key] = {1: "absent", 2: "commit", 3: "nil"}[flag]
    signed = sum(powers[key] for key, kind in result.items() if kind == "commit")
    require(3 * signed > 2 * sum(powers.values()), "Insufficient reported commit power")
    return result


def observe(rpc, genesis, start=None):
    identity = node_id(rpc)
    stats, observations = {}, []

    def recording(method, **params):
        data = rpc(method, **params)
        if method == "commit":
            height = params["height"]
            powers = members(rpc, height)
            kinds = votes(powers, data["signed_header"]["commit"]["signatures"])
            for key, kind in kinds.items():
                row = stats.setdefault(key, dict(active=0, commit=0, absent=0, nil=0))
                row["active"] += 1
                row[kind] += 1
            observations.append((height, powers, kinds))
        return data

    bundle = blocks.capture(recording, genesis, start=start, count=100)
    require(node_id(rpc) == identity, "Node changed during observation")
    for row in stats.values():
        row["commit_fraction"] = str(Fraction(row["commit"], row["active"]))
    summaries = [summarize(p) for _, p, _ in observations]
    return {"schema": "inpinity.validator-window.v1",
            "heights": [observations[0][0], observations[-1][0]],
            "blocks_sha256": bundle["evidence_sha256"],
            "observations_sha256": blocks.digest(observations),
            "participation": stats, "last_set": summaries[-1],
            "changes_in_members_or_power": sum(a[1] != b[1] for a, b in zip(observations, observations[1:])),
            "heights_with_single_validator_at_least_third": sum(bool(s["at_least_third"]) for s in summaries)}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--genesis", type=Path, required=True)
    parser.add_argument("--start", type=int)
    args = parser.parse_args()
    try:
        print(json.dumps(observe(blocks.rpc_client(26657), args.genesis, args.start),
                         indent=2, sort_keys=True))
    except (OSError, HTTPException, ValueError, TypeError, KeyError, AttributeError) as exc:
        print("FAIL:", exc, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
