#!/usr/bin/env python3
"""Offline integer monetary-policy candidate; never reads or writes live chain state."""
from __future__ import annotations

import argparse
import json

UNIT = 10**6  # candidate precision, not an activated native denomination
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


def scheduled_reward(block_number):
    """Ordinal 1 is the first reward-bearing block, not necessarily height 1."""
    integer(block_number, 1, MAX_BLOCKS, "block ordinal")
    epoch = (block_number - 1) // EPOCH_BLOCKS
    if epoch >= INITIAL_REWARD.bit_length():
        return 0
    return INITIAL_REWARD >> epoch


def split_reward(amount, policy):
    integer(amount, 0, CAP, "reward")
    if policy not in SHARES:
        raise ValueError("unknown reward policy")
    parts = [divmod(amount * weight, 100) for weight in SHARES[policy]]
    allocated = [q for q, _ in parts]
    remaining = amount - sum(allocated)
    order = sorted(range(len(parts)), key=lambda i: (-parts[i][1], i))
    for i in order[:remaining]:
        allocated[i] += 1
    return dict(zip(BUCKETS, allocated))


def simulate(blocks, genesis_units, policy):
    """Closed-form epoch chunks equivalent to per-block splits from ordinal 1.

    Conservative candidate: cap counts genesis + cumulative gross issuance,
    including minted-then-burned reward. Burns do not reopen mint capacity.
    Genesis allocation is an explicit input, treated as not yet burned.
    Excludes external fees, transfers, staking and all other issuance.
    """
    integer(blocks, 0, MAX_BLOCKS, "block count")
    integer(genesis_units, 0, CAP, "genesis allocation")
    if policy not in SHARES:
        raise ValueError("unknown reward policy")
    buckets = dict.fromkeys(BUCKETS, 0)
    minted = 0
    emitted_blocks = 0
    rows = []
    remaining_blocks = blocks
    epoch = 0
    while remaining_blocks and genesis_units + minted < CAP:
        reward = INITIAL_REWARD >> epoch
        if not reward:
            break
        count = min(EPOCH_BLOCKS, remaining_blocks)
        capacity = CAP - genesis_units - minted
        full = min(count, capacity // reward)
        partial = min(reward - 1, capacity - full * reward) if full < count else 0
        # The partial is possible only at the cap boundary.
        subtotal = full * reward + partial
        per = split_reward(reward, policy)
        last = split_reward(partial, policy)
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
    net = gross - burned
    if (sum(buckets.values()) != minted or not 0 <= net <= gross <= CAP):
        raise AssertionError("monetary conservation failure")
    return {"schema": "inpinity.economy-study.v1", "status": "DRAFT_OFFLINE_ONLY",
            "policy": policy, "unit_scale": UNIT, "cap_units": CAP,
            "blocks": blocks, "genesis_units": genesis_units,
            "gross_reward_units": minted, "gross_issued_units": gross,
            "burned_reward_units": burned, "net_supply_units": net,
            "unissued_capacity_units": CAP - gross,
            "reward_bearing_blocks": emitted_blocks, "buckets_units": buckets,
            "epochs": rows}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--blocks", type=int, required=True)
    parser.add_argument("--genesis-units", type=int, required=True,
                        help="hypothetical initial allocation in smallest model units")
    parser.add_argument("--policy", choices=(*SHARES, "compare"), default="compare")
    args = parser.parse_args()
    try:
        policies = SHARES if args.policy == "compare" else (args.policy,)
        print(json.dumps({p: simulate(args.blocks, args.genesis_units, p)
                          for p in policies}, sort_keys=True, indent=2))
    except ValueError as exc:
        parser.error(str(exc))


if __name__ == "__main__":
    main()
