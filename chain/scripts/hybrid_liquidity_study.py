#!/usr/bin/env python3
"""Offline T1 candidate only. No signing, custody, SDK wiring or live prices."""
from dataclasses import dataclass
from fractions import Fraction
import json

from liquidity_study import Pool, check, describe, INPI_UNIT as I, QUOTE_UNIT as Q

PPM = 1_000_000
RATES = (0, 3141, 10000, 16180, 31410)
GENESIS = 100_000_000 * I
DAILY_HYBRID = 6480 * I


def allocate(validator_reward, remaining_cap):
    """Split the actual validator allocation, not a second mint.

    Cap remainder and rounding stay in the original reward/long-term bucket.
    The input is the already computed validator allocation (including its
    upstream remainder rule), not a guessed 45% of a scheduled reward.
    """
    check(validator_reward, 0)
    check(remaining_cap, 0)
    vault = min(validator_reward * 5 // 100, remaining_cap)
    hybrid = vault * 20 // 100
    matching = vault * 10 // 100
    return (validator_reward - vault, vault - hybrid - matching, hybrid, matching)


@dataclass(frozen=True)
class Budget:
    balance: int
    window_remaining: int
    tx_limit: int

    def __post_init__(self):
        for value in (self.balance, self.window_remaining, self.tx_limit):
            check(value, 0)

    @property
    def available(self):
        return min(self.balance, self.window_remaining, self.tx_limit)

    def spend(self, amount):
        check(amount, 0, self.available)
        return Budget(self.balance - amount, self.window_remaining - amount,
                      self.tx_limit)


@dataclass(frozen=True)
class Buy:
    pool: Pool
    budget: Budget
    rate: int
    reference: int
    amm: int
    vault: int
    quote_redirect: int


def buy(pool, amount, minimum, requested, budget, *, approved=False,
        reference_ok=False, depth_ok=False):
    """Immutable synthetic settlement; 30 bps all-in-pool fee fixture.

    Approved/reference/depth are external *fixture inputs*, not proofs.
    Pilot deliberately excludes every public LP share. User receives exactly
    the normal reference output. No automatic proportional matching, new LP
    shares or price-target rule. Never silently weaken the ordinary minOut.
    """
    if type(requested) is not int or requested not in RATES:
        raise ValueError("unknown factor")
    if any(type(v) is not bool for v in (approved, reference_ok, depth_ok)):
        raise ValueError("invalid gate")
    normal, output = pool.swap("buy_inpi", amount, minimum)
    if approved and reference_ok and depth_ok and pool.public_shares == 0:
        for rate in reversed(RATES[1:]):
            if rate > requested:
                continue
            q = amount * rate // PPM
            if q == 0:
                continue
            try:
                partial, amm = pool.swap("buy_inpi", amount - q, 1)
            except ValueError:
                continue
            vault = output - amm
            if not 0 < vault <= budget.available:
                continue
            final = Pool(partial.x, normal.y, pool.shares, pool.locked)
            if final.x * final.y < pool.x * pool.y:
                raise AssertionError("product")
            if pool.x + vault != final.x + output:
                raise AssertionError("INPI conservation")
            return Buy(final, budget.spend(vault), rate, output, amm, vault, q)
    return Buy(normal, budget, 0, output, output, 0, 0)


def vectors():
    rows = []
    pool = Pool.bootstrap(40_000_000 * I, 20_000 * Q)
    ample = Budget(GENESIS, GENESIS, GENESIS)
    for n in (100, 1000, 10000):
        for rate in RATES:
            b = buy(pool, n * Q, 1, rate, ample, approved=True,
                    reference_ok=True, depth_ok=True)
            _, back = b.pool.swap("sell_inpi", b.reference, 1)
            if b.rate != rate or back > n * Q:
                raise AssertionError("fixture round trip")
            rows.append(dict(amount=str(n * Q), rate=rate,
                             amm=str(b.amm), vault=str(b.vault),
                             output=str(b.reference), back=str(back)))
    return rows


# Same synthetic demand/sales as the earlier seven-year baseline; no
# probability, price prediction or autonomous trading. Scenario buyers
# and sellers are external model agents with assumed funds/inventory.
ANNUAL_REWARD = 3_679_200 * I
OTHER_NET = 469_360_800 * I
CASES = {
    "reference": (5000, 0, 0),
    "stress": (0, 0, ANNUAL_REWARD + OTHER_NET // 100),
    "middle": (5000, 10000, ANNUAL_REWARD // 4 + OTHER_NET // 100),
    "growth": (5000, 40000, ANNUAL_REWARD // 2 + OTHER_NET // 50),
}
# These studies assume A is active from day 1 and daily full issuance.
# Hybrid can spend only newly funded daily H, plus unused balance subject
# to the daily limit. No annual cap reset of already spent principal.
# "ladder" is only budget-constrained selection under assumed true gates,
# not the final market-risk controller.


def scenario(name, requested, *, selector=None):
    """Optional offline selector(day_index, pool, buy_amount, sell_amount).

    Existing fixed-ceiling fixtures are unchanged. Selector is not a trusted
    source of prices or authorization; buy still enforces the funded budget.
    """
    if name not in CASES or type(requested) is not int or requested not in RATES:
        raise ValueError("unknown scenario")
    wave, buys, sells = CASES[name]
    pool = Pool.bootstrap(40_000_000 * I, 20_000 * Q)
    used, deposits = pool.x, pool.y
    received = sold = bought = paid = funded = deployed = 0
    budget = Budget(0, 0, DAILY_HYBRID)
    counts = dict.fromkeys(RATES, 0)
    years = []
    for year in range(1, 8):
        if year > 1:
            cap = min(10_000_000 * I, GENESIS - used)
            dy = min(wave * Q, cap * pool.y // pool.x)
            dx = (dy * pool.x + pool.y - 1) // pool.y
            if dy:
                issued = min(dx * pool.shares // pool.x,
                             dy * pool.shares // pool.y)
                if not (0 < dx <= cap and issued > 0):
                    raise AssertionError("wave cap")
                pool = Pool(pool.x + dx, pool.y + dy, pool.shares + issued,
                            pool.locked + issued)
                used += dx
                deposits += dy
        for day in range(365):
            funded += DAILY_HYBRID
            budget = Budget(budget.balance + DAILY_HYBRID,
                            DAILY_HYBRID, DAILY_HYBRID)
            q = buys * Q * (day + 1) // 365 - buys * Q * day // 365
            s = sells * (day + 1) // 365 - sells * day // 365
            selected = (requested if selector is None else
                        selector((year - 1) * 365 + day, pool, q, s))
            if type(selected) is not int or selected not in RATES or selected > requested:
                raise ValueError("invalid scenario selector")
            if q:
                b = buy(pool, q, 1, selected, budget, approved=True,
                        reference_ok=True, depth_ok=True)
                pool, budget = b.pool, b.budget
                deployed += b.vault
                received += b.reference
                bought += q
                counts[b.rate] += 1
            if s:
                pool, out = pool.swap("sell_inpi", s, 1)
                paid += out
                sold += s
            if not (pool.x == used + sold + deployed - received
                    and pool.y == deposits + bought - paid
                    and budget.balance + deployed == funded
                    and deployed <= funded and used <= GENESIS):
                raise AssertionError("daily reconciliation")
        years.append({
            "year": year, "pool": describe(pool),
            "genesis_used": str(used), "external_deposits": str(deposits),
            "external_buys": str(bought), "sell_payouts": str(paid),
            "hybrid_funded": str(funded), "hybrid_spent": str(deployed),
            "hybrid_remaining": str(budget.balance),
            "effective_buy_counts": {str(k): v for k, v in counts.items()},
        })
    return years


def report():
    return {
        "status": "SYNTHETIC_OFFLINE_ONLY",
        "fee_model": "30bps_all_in_pool",
        "risk_gates": "assumed_true_for_study_not_authenticated",
        "daily_hybrid_limit": str(DAILY_HYBRID),
        "price_guarantee": False,
        "production_authorized": False,
        "vectors": vectors(),
        "cases": {name: {str(rate): scenario(name, rate) for rate in RATES}
                  for name in CASES},
    }


if __name__ == "__main__":
    print(json.dumps(report(), indent=2, sort_keys=True))
