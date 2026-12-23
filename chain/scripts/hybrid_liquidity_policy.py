"""Deterministic offline risk-policy candidate, not an authenticated oracle."""
from dataclasses import dataclass, replace

from liquidity_study import Pool, check, QUOTE_UNIT as Q
from hybrid_liquidity_study import Budget, RATES, allocate, buy

WINDOW = 100  # reward ordinals, not wall-clock seconds
CONFIRMATIONS = 3
# Illustrative thresholds, not approved market policy. Depth is verified
# against an explicit sale notional, not selected from a target INPI price.
LEVELS = (
    (3141, 20000 * Q, 100),
    (10000, 50000 * Q, 75),
    (16180, 100000 * Q, 50),
    (31410, 250000 * Q, 25),
)
MAX_DEPEG_BPS = 50
MAX_DEPTH_LOSS_BPS = 1000


@dataclass(frozen=True)
class Observation:
    end: int
    quote: int
    notional: int
    deviation_bps: int
    depeg_bps: int
    volatility_bps: int
    verified: bool = False
    activity_ok: bool = False
    ownership_ok: bool = False

    def __post_init__(self):
        check(self.end)
        if self.end % WINDOW:
            raise ValueError("window alignment")
        for value in (self.quote, self.deviation_bps, self.depeg_bps,
                      self.volatility_bps):
            check(value, 0)
        check(self.notional)
        if any(type(v) is not bool for v in
               (self.verified, self.activity_ok, self.ownership_ok)):
            raise ValueError("invalid evidence flag")


def depth_ok(quote, notional):
    """Exact ideal CP execution discount including the 30-bps fee."""
    if quote <= 0:
        return False
    return (quote * 9970 * 10000 >=
            (10000 - MAX_DEPTH_LOSS_BPS) * (quote * 10000 + notional * 9970))


def ceiling(o):
    if (not o.verified or not o.activity_ok or not o.ownership_ok
            or o.depeg_bps > MAX_DEPEG_BPS
            or not depth_ok(o.quote, o.notional)):
        return 0
    return max((rate for rate, quote, risk in LEVELS
                if o.quote >= quote and max(o.deviation_bps, o.volatility_bps) <= risk),
               default=0)


@dataclass(frozen=True)
class Controller:
    end: int = 0
    rate: int = 0
    pending: int = 0
    confirmations: int = 0

    def __post_init__(self):
        check(self.end, 0)
        if self.end % WINDOW or any(type(v) is not int or v not in RATES
                                    for v in (self.rate, self.pending)):
            raise ValueError("invalid controller state")
        check(self.confirmations, 0, CONFIRMATIONS - 1)
        if self.confirmations and self.pending <= self.rate:
            raise ValueError("invalid pending increase")
        if not self.confirmations and self.pending:
            raise ValueError("invalid empty pending state")

    def observe(self, o):
        if o.end <= self.end:
            raise ValueError("replayed observation")
        target = ceiling(o)
        # Missing windows cannot contribute to an upward confirmation.
        if o.end != self.end + WINDOW:
            return Controller(o.end)
        if target <= self.rate:
            return Controller(o.end, target)
        # Increase one rung per three contiguous, qualifying observations.
        step = RATES[RATES.index(self.rate) + 1]
        count = self.confirmations + 1 if self.pending == step else 1
        if count == CONFIRMATIONS:
            return Controller(o.end, step)
        return Controller(o.end, self.rate, step, count)

    def effective(self, ordinal):
        check(ordinal)
        if not self.end < ordinal <= self.end + WINDOW:
            return 0
        return self.rate


@dataclass(frozen=True)
class GlobalBudget:
    """One immutable owner for all synthetic routes.

    The caller must pass the returned state to the next route. No claim of
    persistent consensus, concurrency or authenticated reward receipts.
    """
    balance: int
    block_remaining: int
    window_remaining: int
    tx_limit: int

    def __post_init__(self):
        for v in (self.balance, self.block_remaining, self.window_remaining,
                  self.tx_limit):
            check(v, 0)

    def spend(self, pool, amount, minimum, controller, ordinal, *,
              approved=False, reference_ok=False, depth_gate=False):
        if any(type(v) is not bool for v in (approved, reference_ok, depth_gate)):
            raise ValueError("invalid live gate")
        # A stale/unsafe policy only disables the subsidy; normal minOut
        # and the pool's usual validation still apply.
        # Recheck current route reserves rather than trust a previous
        # window's quote depth. This still does not authenticate pool identity
        # or bind a prior observation to a particular route.
        check(amount)
        route_ceiling = max((rate for rate, quote, _ in LEVELS
                             if pool.y >= quote), default=0)
        requested = min(controller.effective(ordinal), route_ceiling)
        b = buy(pool, amount, minimum, requested,
                Budget(self.balance, min(self.block_remaining, self.window_remaining),
                       self.tx_limit),
                approved=approved, reference_ok=reference_ok,
                depth_ok=depth_gate and depth_ok(pool.y, amount))
        return b, replace(self, balance=self.balance-b.vault,
                          block_remaining=self.block_remaining-b.vault,
                          window_remaining=self.window_remaining-b.vault)


def fund_actual(validator_reward, remaining_cap):
    """Cap/halving-aware allocation helper, not a reward receipt verifier."""
    return allocate(validator_reward, remaining_cap)
