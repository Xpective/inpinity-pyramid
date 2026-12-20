#!/usr/bin/env python3
"""Synthetic treasury risk and funded staking arithmetic. No market data or execution."""
import json

BPS = 10_000
MAX = (1 << 256) - 1
ASSETS = ("TEST_INPI", "TEST_USDC", "TEST_BTC", "TEST_ETH")


def integer(value, low=0, high=MAX):
    if type(value) is not int or not low <= value <= high:
        raise ValueError("invalid integer")
    return value


def funded_rewards(balance, requested, stakes):
    """Single-denomination hypothetical round; stakes are already validated fixtures."""
    integer(balance)
    integer(requested)
    if not isinstance(stakes, (list, tuple)) or len(stakes) > 10_000:
        raise ValueError("invalid stake list")
    for stake in stakes:
        integer(stake)
    total = sum(stakes)
    if total == 0:
        return {"rewards": [0 for _ in stakes], "remaining": balance}
    budget = min(balance, requested)
    parts = [divmod(budget * stake, total) for stake in stakes]
    rewards = [q for q, _ in parts]
    # Stable fixture ordering only; production requires canonical position IDs.
    order = sorted(range(len(parts)), key=lambda i: (-parts[i][1], i))
    for i in order[:budget-sum(rewards)]:
        rewards[i] += 1
    return {"rewards": rewards, "remaining": balance-sum(rewards)}


def stress_basket(values, shocks_bps):
    """Already-valued fictional treasury inventory, not AMM math or a price oracle."""
    if set(values) != set(shocks_bps) or not set(values) <= set(ASSETS):
        raise ValueError("asset mismatch")
    after = {}
    for asset in sorted(values):
        value = integer(values[asset])
        shock = integer(shocks_bps[asset], -BPS, BPS)
        after[asset] = value * (BPS + shock) // BPS
    return {"before": sum(values.values()), "after": sum(after.values()),
            "assets_after": after}


def review_intent(*, action, asset, purpose, amount, available, per_tx,
                  period_remaining, approved, valid_window, independent_review,
                  conflicts_clear, execution_enabled=False):
    """Illustrative fail-closed checklist; flags are synthetic, not authentic attestations.

    All amounts use the SAME input asset's smallest units. No authorization,
    reservation, signature, price signal, replay protection or transaction.
    Even a passing scenario cannot execute.
    """
    for flag in (approved, valid_window, independent_review, conflicts_clear,
                 execution_enabled):
        if type(flag) is not bool:
            raise ValueError("invalid scenario flag")
    integer(amount, 1)
    for value in (available, per_tx, period_remaining):
        integer(value)
    if execution_enabled:
        raise ValueError("execution unavailable in this study")
    if asset not in ASSETS:
        return "REJECT_ASSET"
    # No self-token trading or price targeting in this first candidate.
    if action in ("buy", "sell"):
        allowed = asset != "TEST_INPI" and purpose == "operational_rebalance"
    elif action == "burn":
        allowed = asset == "TEST_INPI" and purpose == "approved_supply_burn"
    else:
        allowed = False
    if not allowed:
        return "REJECT_SCOPE"
    if not all((approved, valid_window, independent_review, conflicts_clear)):
        return "REJECT_REVIEW"
    if amount > min(available, per_tx, period_remaining):
        return "REJECT_BUDGET"
    return "ELIGIBLE_FOR_FURTHER_REVIEW_ONLY"


def demo():
    return {
        "status": "SYNTHETIC_OFFLINE_ONLY",
        "funded_lp_rewards": funded_rewards(1000, 1200, [1, 2, 1]),
        "treasury_stress": stress_basket(
            {"TEST_USDC": 1750, "TEST_BTC": 500, "TEST_ETH": 250},
            {"TEST_USDC": -500, "TEST_BTC": -5000, "TEST_ETH": -6000}),
        "intent": review_intent(
            action="burn", asset="TEST_INPI", purpose="approved_supply_burn",
            amount=10, available=100, per_tx=20, period_remaining=30,
            approved=True, valid_window=True, independent_review=True,
            conflicts_clear=True),
    }


if __name__ == "__main__":
    print(json.dumps(demo(), sort_keys=True, indent=2))
