"""Synthetic seven-year adaptive study; no authenticated observations."""
import json
from fractions import Fraction

from hybrid_liquidity_policy import Controller, Observation, WINDOW, depth_ok
from hybrid_liquidity_study import CASES, Q, scenario

BLOCKS_PER_DAY = 14400
# Explicit fictional risk events. Each regime supplies the same synthetic
# evidence for its windows; these are not independently observed markets.
PROFILES = ("clean_fixture", "risk_shocks", "unverified")


class SyntheticPolicy:
    def __init__(self, profile):
        if profile not in PROFILES:
            raise ValueError("unknown risk profile")
        self.profile = profile
        self.controller = Controller()
        self.previous_spot = None
        self.next_day = 0

    def __call__(self, day, pool, buy_amount, sell_amount):
        if day != self.next_day:
            raise ValueError("noncontiguous simulated day")
        self.next_day += 1
        spot = pool.spot
        # Absolute day-to-day spot change is a risk proxy, not a measured
        # intraday volatility or independent oracle deviation.
        proxy = 0 if self.previous_spot is None else (
            abs(spot - self.previous_spot) * 10000 / self.previous_spot
        )
        risk = (proxy.numerator + proxy.denominator - 1) // proxy.denominator if isinstance(proxy, Fraction) else proxy
        self.previous_spot = spot
        shock = self.profile == "risk_shocks" and 365 <= day % 730 < 395
        verified = self.profile != "unverified"
        active = buy_amount > 0
        # At day d, use the pre-trade boundary snapshot (including any
        # scheduled wave), repeated over the previous day's model windows.
        # This is deliberately optimistic synthetic evidence, not a temporal
        # reconstruction or a live oracle. Day 0 has no prior window.
        end = day * BLOCKS_PER_DAY
        if day:
            for ordinal in range(end - BLOCKS_PER_DAY + WINDOW, end + 1, WINDOW):
                self.controller = self.controller.observe(Observation(
                    ordinal, pool.y, max(1000 * Q, buy_amount),
                    risk, 100 if shock else 0, risk,
                    verified, active, pool.public_shares == 0))
        if not depth_ok(pool.y, max(1, buy_amount)):
            return 0
        return self.controller.effective(end + 1)


def adaptive(name, profile):
    return scenario(name, 31410, selector=SyntheticPolicy(profile))


def report():
    return {
        "status": "SYNTHETIC_OFFLINE_ONLY",
        "production_authorized": False,
        "observation_model": "daily proxy repeated over synthetic 100-ordinal windows",
        "cases": {name: {profile: adaptive(name, profile) for profile in PROFILES}
                  for name in CASES},
    }


if __name__ == "__main__":
    print(json.dumps(report(), indent=2, sort_keys=True))
