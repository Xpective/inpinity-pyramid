#!/usr/bin/env python3
"""Long-horizon extension of economy_study; never connects to a blockchain."""
from __future__ import annotations

import argparse
from dataclasses import dataclass, replace
from fractions import Fraction
import hashlib
import json

import economy_study as e

SCHEMA = "inpinity.economy-millennium.v1"
YEAR_MS = 365 * 86400 * 1000
HORIZONS = (4, 20, 95, 250, 1000, 10000)
INTERVALS = (4000, 5126, 6000, 8000)


def digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True, separators=(",", ":"),
                                     ensure_ascii=True).encode("ascii")).hexdigest()


def first_cap_ordinal(genesis, policy, decimals):
    """First ordinal reaching gross cap, or None if precision ends issuance first."""
    cap = 100_000_000_000 * e.model_unit(decimals)
    e.integer(genesis, 0, cap, "genesis")
    if genesis == cap:
        return 0
    hi = (100 * e.model_unit(decimals)).bit_length() * e.EPOCH_BLOCKS
    if e.simulate(hi, genesis, policy, decimals)["gross_issued_units"] < cap:
        return None
    lo = 1
    while lo < hi:
        mid = (lo + hi) // 2
        if e.simulate(mid, genesis, policy, decimals)["gross_issued_units"] == cap:
            hi = mid
        else:
            lo = mid + 1
    return lo


def scenario(interval_ms, decimals, policy, reserve=e.GENESIS_LIQUIDITY_RESERVE_INPI):
    e.integer(interval_ms, 1000, 60000, "interval ms")
    e.integer(reserve, 0, 100_000_000_000, "reserve INPI")
    unit = e.model_unit(decimals)
    genesis = reserve * unit
    cap_at = first_cap_ordinal(genesis, policy, decimals)
    points = []
    for year in HORIZONS:
        n = year * YEAR_MS // interval_ms
        r = e.simulate(n, genesis, policy, decimals)
        points.append({"years": year, "reward_ordinals": n,
                       "epoch_at_next_reward": n // e.EPOCH_BLOCKS,
                       "next_scheduled_reward_units": e.scheduled_reward(n + 1, decimals),
                       "next_effective_reward_units": min(e.scheduled_reward(n + 1, decimals),
                                                          r["unissued_capacity_units"]),
                       "gross_units": r["gross_issued_units"],
                       "net_units": r["net_supply_units"],
                       "burn_units": r["total_burned_units"],
                       "remaining_cap_units": r["unissued_capacity_units"]})
    return {"interval_ms": interval_ms, "decimals": decimals, "policy": policy,
            "genesis_units": genesis, "unit_scale": unit, "cap_units": 100_000_000_000 * unit,
            "epoch_blocks": e.EPOCH_BLOCKS,
            "first_epoch_duration_years_exact": str(Fraction(e.EPOCH_BLOCKS * interval_ms, YEAR_MS)),
            "first_cap_ordinal": cap_at,
            "cap_elapsed_years_exact": None if cap_at is None else str(Fraction(cap_at * interval_ms, YEAR_MS)),
            "points": points}


def report(intervals=INTERVALS):
    # All monetary and ordinal integers are strings, including six-decimal mode.
    return {"schema": SCHEMA, "status": "DRAFT_OFFLINE_ONLY",
            "integer_encoding": "decimal-string", "live_supply": None,
            "assumptions": ["365-day model years; constant hypothetical interval",
                            "reward ordinal is not authenticated block height",
                            "100 million INPI reserve; other Genesis allocation zero",
                            "reward burn included; no voluntary burn in projection",
                            "no mint, payout, consensus or calendar-rule activation",
                            "5126 ms is a rounded historical sample, not a forecast"],
            "scenarios": e.string_integers([scenario(ms, d, p)
                                           for ms in intervals for d in (6, 18)
                                           for p in e.SHARES])}


@dataclass(frozen=True)
class Ledger:
    """Immutable synthetic replay state. No balances or authorization model."""
    decimals: int
    policy: str
    genesis: int
    ordinal: int = 0
    gross: int = 0
    reward_burn: int = 0
    voluntary_burn: int = 0
    head: str = ""

    @classmethod
    def open(cls, genesis, policy="original", decimals=18):
        r = e.simulate(0, genesis, policy, decimals)
        return cls(decimals, policy, genesis, gross=r["gross_issued_units"],
                   head=digest([SCHEMA, decimals, policy, genesis]))

    @property
    def net(self):
        return self.gross - self.reward_burn - self.voluntary_burn

    def advance(self, first, last, claimed_buckets, voluntary_burn=0):
        """One contiguous ordinal batch; verify all reported reward buckets.
        Optional voluntary burn is a final aggregate scenario, not wallet authorization.
        Rejection leaves the original immutable ledger unchanged.
        """
        e.integer(first, 1, e.MAX_BLOCKS, "first ordinal")
        e.integer(last, first, e.MAX_BLOCKS, "last ordinal")
        if first != self.ordinal + 1:
            raise ValueError("gap, duplicate or replayed ordinal")
        before = e.simulate(self.ordinal, self.genesis, self.policy, self.decimals,
                            self.voluntary_burn)
        if (self.gross != before["gross_issued_units"] or
                self.reward_burn != before["burned_reward_units"]):
            raise ValueError("inconsistent opening ledger")
        after = e.simulate(last, self.genesis, self.policy, self.decimals)
        expected = {k: after["buckets_units"][k] - before["buckets_units"][k]
                    for k in e.BUCKETS}
        if (not isinstance(claimed_buckets, dict) or set(claimed_buckets) != set(expected)
                or any(type(v) is not int for v in claimed_buckets.values())
                or claimed_buckets != expected):
            raise ValueError("unexpected emission or split")
        remaining_net = after["net_supply_units"] - self.voluntary_burn
        e.integer(voluntary_burn, 0, remaining_net, "voluntary burn")
        return replace(self, ordinal=last, gross=after["gross_issued_units"],
                       reward_burn=after["burned_reward_units"],
                       voluntary_burn=self.voluntary_burn + voluntary_burn,
                       head=digest([self.head, first, last, expected, voluntary_burn]))


def expected_buckets(ledger, last):
    before = e.simulate(ledger.ordinal, ledger.genesis, ledger.policy, ledger.decimals)
    after = e.simulate(last, ledger.genesis, ledger.policy, ledger.decimals)
    return {k: after["buckets_units"][k] - before["buckets_units"][k] for k in e.BUCKETS}


def replay(genesis, policy, decimals, events):
    state = Ledger.open(genesis, policy, decimals)
    for first, last, buckets, burn in events:
        state = state.advance(first, last, buckets, burn)
    return state


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--interval-ms", type=int, action="append",
                        help="hypothetical mean interval in milliseconds, repeatable")
    args = parser.parse_args()
    try:
        intervals = args.interval_ms or INTERVALS
        if len(intervals) > 8:
            raise ValueError("at most eight interval scenarios")
        print(json.dumps(report(intervals), indent=2, sort_keys=True))
    except ValueError as exc:
        parser.error(str(exc))


if __name__ == "__main__":
    main()
