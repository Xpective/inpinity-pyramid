#!/usr/bin/env python3
"""Original ideas 35, 171 and 212: observe historical timing and reconcile the SDK bond denom."""
import argparse
from datetime import datetime
from fractions import Fraction
from http.client import HTTPException
import json
from pathlib import Path
import re
import sys
from urllib.parse import urlencode

import block_evidence as blocks
from block_evidence import require
import economy_study as economy
from restart_evidence import node_id
from validator_profile import STAKING, integer, paged, sdk_get

BANK = "/cosmos/bank/v1beta1"
COIN = re.compile(r"([0-9]+)([a-zA-Z][a-zA-Z0-9/:._-]{2,127})")


def snapshot(read):
    denom = read(STAKING + "/params")["params"]["bond_denom"]
    require(isinstance(denom, str) and re.fullmatch(r"[a-zA-Z][a-zA-Z0-9/:._-]{2,127}", denom),
            "Invalid bond denom")
    supply = read(BANK + "/supply/by_denom?" + urlencode({"denom": denom}))["amount"]
    require(supply["denom"] == denom, "Supply denomination mismatch")
    total = integer(supply["amount"])
    accounts = {}
    for item in paged(read, BANK + "/denom_owners_by_query", "denom_owners", denom=denom):
        address, coin = item["address"], item["balance"]
        require(isinstance(address, str) and address and address not in accounts
                and coin["denom"] == denom, "Duplicate owner or wrong denomination")
        accounts[address] = integer(coin["amount"])
    require(sum(accounts.values()) == total, "Bank supply differs from all account balances")
    modules, seen = {}, set()
    for module in read("/cosmos/auth/v1beta1/module_accounts")["accounts"]:
        name, address = module["name"], module["base_account"]["address"]
        require(name and address and name not in modules and address not in seen,
                "Ambiguous module account")
        seen.add(address)
        modules[name] = accounts.get(address, 0)
    pool = read(STAKING + "/pool")["pool"]
    for field in ("bonded_tokens", "not_bonded_tokens"):
        require(modules.get(field + "_pool") == integer(pool[field]),
                f"Staking pool mismatch: {field}")
    return {"denom": denom, "supply": total, "owners": len(accounts),
            "module_balances": modules, "non_module_total": total - sum(modules.values())}


def flows(result, height, denom):
    require(blocks.number(result["height"]) == height, "Wrong block_results height")
    events = list(result["finalize_block_events"] or [])
    for tx in result["txs_results"] or []:
        # A failed transaction can still have committed ante-handler events.
        events.extend(tx.get("events") or [])
    amounts = {"coinbase": 0, "burn": 0}
    for event in events:
        kind = event["type"]
        if kind not in amounts:
            continue
        values = [a["value"] for a in event["attributes"] if a["key"] == "amount"]
        require(len(values) == 1, f"Ambiguous {kind} amount")
        seen = set()
        for value in values[0].split(","):
            match = COIN.fullmatch(value)
            require(match and match[2] not in seen, "Invalid bank event amount")
            seen.add(match[2])
            if match[2] == denom:
                amounts[kind] += integer(match[1])
    return amounts["coinbase"], amounts["burn"]


def timestamp_ns(value):
    match = re.fullmatch(r"(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)(?:\.(\d{1,9}))?Z", value)
    require(match, "Expected UTC block time")
    delta = datetime.fromisoformat(match[1]) - datetime(1970, 1, 1)
    return (delta.days*86400 + delta.seconds)*10**9 + int((match[2] or "").ljust(9, "0"))


def audit(rpc, genesis, start=None, sdk=sdk_get):
    identity = node_id(rpc)
    times = []

    def recording(method, **params):
        result = rpc(method, **params)
        if method == "block":
            times.append(timestamp_ns(result["block"]["header"]["time"]))
        return result

    bundle = blocks.capture(recording, genesis, start=start, count=100)
    rows = blocks.verify(bundle)["records"]
    first, last = rows[0]["height"], rows[-1]["height"]
    intervals = [b-a for a, b in zip(times, times[1:])]
    require(min(intervals) > 0, "Block time did not advance")
    before = snapshot(lambda path: sdk(path, first))
    after = snapshot(lambda path: sdk(path, last))
    denom = before["denom"]
    require(denom == after["denom"], "Bond denomination changed")
    minted = burned = 0
    for row in rows[1:]:
        h = row["height"]
        add, sub = flows(rpc("block_results", height=h), h, denom)
        minted += add
        burned += sub
    require(before["supply"] + minted - burned == after["supply"],
            f"Supply mismatch: opening={before['supply']} mint={minted} burn={burned} closing={after['supply']}")
    require(node_id(rpc) == identity and blocks.status_height(rpc) > last, "Node changed or regressed")
    elapsed = times[-1] - times[0]
    target = len(intervals)*6*10**9
    return {"schema": "inpinity.supply-check.v1", "network": blocks.NETWORK,
            "block_evidence_sha256": bundle["evidence_sha256"], "heights": [first, last],
            "opening": before, "closing": after, "transitions": len(intervals),
            "minted": minted, "burned": burned, "net_per_transition": str(Fraction(minted-burned, len(intervals))),
            "timing": {"mean_ns_floor": elapsed // len(intervals), "min_ns": min(intervals),
                       "max_ns": max(intervals), "drift_from_six_second_target_ns": elapsed-target}}


def projection(decimals=18, reserve=economy.GENESIS_LIQUIDITY_RESERVE_INPI):
    # Keep model ordinals separate from real block heights and SDK denominations.
    allocation = reserve * economy.model_unit(decimals)
    result = economy.simulate(1000*economy.BLOCKS_PER_YEAR, allocation, "original", decimals=decimals)
    return {"model": "offline_inpi_1000_years", "unit_scale": result["unit_scale"],
            "genesis": allocation, "gross": result["gross_issued_units"], "net": result["net_supply_units"],
            "reward_burn": result["burned_reward_units"], "buckets": result["buckets_units"]}


def projections():
    return [projection(6, 0), projection(6), projection(18)]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--genesis", type=Path)
    mode.add_argument("--model-only", action="store_true")
    parser.add_argument("--start", type=int)
    args = parser.parse_args()
    try:
        require(args.genesis or args.start is None, "--start requires a live read")
        live = audit(blocks.rpc_client(26657), args.genesis, args.start) if args.genesis else None
        print(json.dumps({"sdk": live, "separate_projections": projections() if args.model_only else None}, indent=2, sort_keys=True))
    except (OSError, HTTPException, ValueError, TypeError, KeyError, AttributeError, IndexError) as exc:
        print("FAIL:", exc, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
