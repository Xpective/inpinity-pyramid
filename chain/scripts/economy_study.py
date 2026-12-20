#!/usr/bin/env python3
"""Offline integer monetary-policy candidate; never reads or writes live chain state."""
from __future__ import annotations

import argparse
import json

UNIT = 10**6  # historical candidate precision, not activated
GENESIS_LIQUIDITY_RESERVE_INPI = 100_000_000


def model_unit(decimals):
    if type(decimals) is not int or decimals not in (6, 18):
        raise ValueError("unsupported model precision")
    return 10**decimals

CAP = 100_000_000_000 * UNIT
INITIAL_REWARD = 100 * UNIT
BLOCKS_PER_YEAR = 5_256_000
EPOCH_BLOCKS = 95 * BLOCKS_PER_YEAR
MAX_BLOCKS = (1 << 64) - 1
SHARES = {
    "original": (45, 20, 10, 15, 10, 0),
    "humanity": (45, 10, 10, 15, 10, 10),
}
BUCKETS = ("validators", "community", "chain_creator", "token_creator",
           "burn", "humanity")


def integer(value, low, high, name):
    if type(value) is not int or not low <= value <= high:
        raise ValueError(f"invalid {name}")
    return value


def scheduled_reward(block_number, decimals=6):
    """Ordinal 1 is the first reward-bearing block, not necessarily height 1."""
    integer(block_number, 1, MAX_BLOCKS, "block ordinal")
    epoch = (block_number - 1) // EPOCH_BLOCKS
    initial = 100 * model_unit(decimals)
    if epoch >= initial.bit_length():
        return 0
    return initial >> epoch


def split_reward(amount, policy, decimals=6):
    integer(amount, 0, 100_000_000_000 * model_unit(decimals), "reward")
    if policy not in SHARES:
        raise ValueError("unknown reward policy")
    parts = [divmod(amount * weight, 100) for weight in SHARES[policy]]
    allocated = [q for q, _ in parts]
    remaining = amount - sum(allocated)
    order = sorted(range(len(parts)), key=lambda i: (-parts[i][1], i))
    for i in order[:remaining]:
        allocated[i] += 1
    return dict(zip(BUCKETS, allocated))


def simulate(blocks, genesis_units, policy, decimals=6, voluntary_burn_units=0):
    """Closed-form epoch chunks equivalent to per-block splits from ordinal 1.

    Accepted cap direction: cap counts genesis + cumulative gross issuance,
    including minted-then-burned reward. Burns do not reopen mint capacity.
    Genesis allocation is an explicit input, treated as not yet burned.
    Optional voluntary burn is a final aggregate scenario, not a balance check
    or a chronological transaction simulation. Other fees/transfers excluded.
    """
    integer(blocks, 0, MAX_BLOCKS, "block count")
    unit = model_unit(decimals)
    cap = 100_000_000_000 * unit
    initial = 100 * unit
    integer(genesis_units, 0, cap, "genesis allocation")
    if policy not in SHARES:
        raise ValueError("unknown reward policy")
    buckets = dict.fromkeys(BUCKETS, 0)
    minted = 0
    emitted_blocks = 0
    rows = []
    remaining_blocks = blocks
    epoch = 0
    while remaining_blocks and genesis_units + minted < cap:
        reward = initial >> epoch
        if not reward:
            break
        count = min(EPOCH_BLOCKS, remaining_blocks)
        capacity = cap - genesis_units - minted
        full = min(count, capacity // reward)
        partial = min(reward - 1, capacity - full * reward) if full < count else 0
        # The partial is possible only at the cap boundary.
        subtotal = full * reward + partial
        per = split_reward(reward, policy, decimals)
        last = split_reward(partial, policy, decimals)
        for key in BUCKETS:
            buckets[key] += full * per[key] + last[key]
        rows.append({"epoch": epoch, "scheduled_reward_units": reward,
                     "full_reward_blocks": full, "partial_reward_units": partial,
                     "gross_units": subtotal})
        minted += subtotal
        emitted_blocks += full + int(partial > 0)
        remaining_blocks -= count
        epoch += 1
    gross = genesis_units + minted
    burned = buckets["burn"]
    integer(voluntary_burn_units, 0, gross - burned, "voluntary burn")
    net = gross - burned - voluntary_burn_units
    if (sum(buckets.values()) != minted or not 0 <= net <= gross <= cap):
        raise AssertionError("monetary conservation failure")
    return {"schema": "inpinity.economy-study.v1", "status": "DRAFT_OFFLINE_ONLY",
            "policy": policy, "unit_scale": unit, "cap_units": cap,
            "blocks": blocks, "genesis_units": genesis_units,
            "gross_reward_units": minted, "gross_issued_units": gross,
            "burned_reward_units": burned, "voluntary_burn_units": voluntary_burn_units,
            "total_burned_units": burned + voluntary_burn_units, "net_supply_units": net,
            "unissued_capacity_units": cap - gross,
            "reward_bearing_blocks": emitted_blocks, "buckets_units": buckets,
            "epochs": rows}


def string_integers(value):
    if type(value) is int:
        return str(value)
    if isinstance(value, dict):
        return {key: string_integers(v) for key, v in value.items()}
    if isinstance(value, list):
        return [string_integers(v) for v in value]
    return value


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--blocks", type=int, required=True)
    parser.add_argument("--genesis-units", type=int, required=True,
                        help="hypothetical initial allocation in smallest model units")
    parser.add_argument("--decimals", type=int, choices=(6, 18), default=6)
    parser.add_argument("--voluntary-burn-units", type=int, default=0)
    parser.add_argument("--policy", choices=(*SHARES, "compare"), default="compare")
    args = parser.parse_args()
    try:
        policies = SHARES if args.policy == "compare" else (args.policy,)
        result = {p: simulate(args.blocks, args.genesis_units, p, args.decimals,
                              args.voluntary_burn_units) for p in policies}
        # JSON numbers above 2^53 are unsafe in JavaScript. Keep the existing
        # six-decimal output for compatibility; 18-decimal CLI uses strings.
        if args.decimals == 18:
            result = {"integer_encoding": "decimal-string",
                      "scenarios": string_integers(result)}
        print(json.dumps(result, sort_keys=True, indent=2))
    except ValueError as exc:
        parser.error(str(exc))


if __name__ == "__main__":
    main()
