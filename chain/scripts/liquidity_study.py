#!/usr/bin/env python3
"""Synthetic constant-product AMM; no wallets, real tokens, network or custody."""
from dataclasses import dataclass
from math import isqrt
from fractions import Fraction
import json

INPI_UNIT = 10**18
QUOTE_UNIT = 10**6
RESERVE_INPI = 100_000_000 * INPI_UNIT
MAX = (1 << 256) - 1
BPS = 10000
FEE_BPS = 30  # illustrative; not an approved fee


def check(value, lo=1, hi=MAX):
    if type(value) is not int or not lo <= value <= hi:
        raise ValueError("invalid integer amount")
    return value


@dataclass(frozen=True)
class Pool:
    x: int
    y: int
    shares: int
    locked: int

    def __post_init__(self):
        check(self.x)
        check(self.y)
        check(self.shares)
        check(self.locked, 1, self.shares)

    @classmethod
    def bootstrap(cls, x, y):
        check(x, 1, RESERVE_INPI)
        check(y)
        shares = isqrt(x * y)
        return cls(x, y, shares, shares)

    @property
    def public_shares(self):
        return self.shares - self.locked

    @property
    def spot(self):
        return Fraction(self.y * INPI_UNIT, self.x * QUOTE_UNIT)

    def add(self, x, y, lock=False):
        check(x)
        check(y)
        if type(lock) is not bool or x * self.y != y * self.x:
            raise ValueError("deposit must match the reserve ratio")
        issued = x * self.shares // self.x
        check(issued)
        return Pool(self.x+x, self.y+y, self.shares+issued,
                    self.locked+(issued if lock else 0)), issued

    def withdraw_public(self, shares):
        # Aggregate fictional public shares only; no caller authorization model.
        check(shares, 1, self.public_shares)
        x, y = self.x*shares//self.shares, self.y*shares//self.shares
        check(x)
        check(y)
        return Pool(self.x-x, self.y-y, self.shares-shares, self.locked), (x, y)

    def swap(self, direction, amount, min_out):
        check(amount)
        check(min_out)
        if direction == "buy_inpi":
            rin, rout = self.y, self.x
        elif direction == "sell_inpi":
            rin, rout = self.x, self.y
        else:
            raise ValueError("invalid swap direction")
        effective = amount * (BPS-FEE_BPS)
        out = rout*effective//(rin*BPS+effective)
        if not min_out <= out < rout:
            raise ValueError("slippage or insufficient output")
        if direction == "buy_inpi":
            updated = Pool(self.x-out, self.y+amount, self.shares, self.locked)
        else:
            updated = Pool(self.x+amount, self.y-out, self.shares, self.locked)
        if updated.x*updated.y < self.x*self.y:
            raise AssertionError("constant product decreased")
        return updated, out


def describe(p):
    return {"inpi_reserve_units": str(p.x), "quote_reserve_units": str(p.y),
            "total_lp_shares": str(p.shares), "locked_lp_shares": str(p.locked),
            "public_lp_shares": str(p.public_shares),
            "spot_quote_per_inpi": str(p.spot)}


def demo():
    # 500 fictional quote tokens, not a live EUR/USDC conversion.
    start = Pool.bootstrap(100_000*INPI_UNIT, 500*QUOTE_UNIT)
    deeper, shares = start.add(100_000*INPI_UNIT, 500*QUOTE_UNIT)
    bought, out = deeper.swap("buy_inpi", 100*QUOTE_UNIT, 1)
    final, returned = bought.withdraw_public(shares)
    return {"status": "SYNTHETIC_OFFLINE_ONLY", "fee_bps": FEE_BPS,
            "initial": describe(start), "after_public_deposit": describe(deeper),
            "after_buy": describe(bought), "bought_inpi_units": str(out),
            "after_public_withdrawal": describe(final),
            "returned_inpi_units": str(returned[0]),
            "returned_quote_units": str(returned[1]),
            "unused_bootstrap_reserve_units": str(RESERVE_INPI-start.x)}


if __name__ == "__main__":
    print(json.dumps(demo(), sort_keys=True, indent=2))
