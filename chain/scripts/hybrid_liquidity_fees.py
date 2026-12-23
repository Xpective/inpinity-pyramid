"""Offline 30-bps fee split candidate, not an activated fee policy."""
from dataclasses import dataclass

from liquidity_study import Pool, check, BPS, FEE_BPS
from hybrid_liquidity_study import Budget, RATES, PPM


@dataclass(frozen=True)
class Settlement:
    pool: Pool
    output: int
    protocol_fee: int
    vault: int
    rate: int
    budget: Budget


def quote(rout, rin, amount):
    effective = amount * (BPS - FEE_BPS)
    return rout * effective // (rin * BPS + effective)


def settle(pool, direction, amount, minimum, budget, requested=0, *,
           approved=False, protocol_bps=5):
    """Fee is assessed on full input; protocol takes floor(input*5/10000).

    Output pricing keeps the full 30 bps (same normal reference). LPs
    retain the remaining fee and dust. Protocol fee asset is the input
    asset: quote on buy, INPI on sell. No claim of actual free revenue.
    """
    check(amount)
    check(minimum)
    check(protocol_bps, 0, FEE_BPS)
    if type(requested) is not int or requested not in RATES or type(approved) is not bool:
        raise ValueError("invalid policy")
    if direction not in ("buy_inpi", "sell_inpi"):
        raise ValueError("invalid direction")
    fee = amount * protocol_bps // BPS
    rin, rout = (pool.y, pool.x) if direction == "buy_inpi" else (pool.x, pool.y)
    output = quote(rout, rin, amount)
    if not minimum <= output < rout:
        raise ValueError("slippage or insufficient output")
    actual, vault, amm = 0, 0, output
    if direction == "buy_inpi" and approved and pool.public_shares == 0:
        for rate in reversed(RATES[1:]):
            if rate > requested:
                continue
            redirect = amount * rate // PPM
            partial = quote(rout, rin, amount - redirect)
            delta = output - partial
            if partial and 0 < delta <= budget.available:
                actual, vault, amm = rate, delta, partial
                break
    if direction == "buy_inpi":
        final = Pool(pool.x - amm, pool.y + amount - fee, pool.shares, pool.locked)
        if pool.x + vault != final.x + output or pool.y + amount != final.y + fee:
            raise AssertionError("buy accounting")
    else:
        final = Pool(pool.x + amount - fee, pool.y - output, pool.shares, pool.locked)
        if pool.x + amount != final.x + fee or pool.y != final.y + output:
            raise AssertionError("sell accounting")
    if final.x * final.y < pool.x * pool.y:
        raise AssertionError("reserve product")
    return Settlement(final, output, fee, vault, actual, budget.spend(vault))
