#!/usr/bin/env python3
"""Allocate the offline economy study's validator bucket to fixed synthetic groups."""
import json
import re

import economy_study as economy


def distribute(budget, groups):
    """Integer largest remainders by group ID, then floor the operator share."""
    if type(budget) is not int or budget < 0 or not groups:
        raise ValueError("Invalid budget or empty set")
    weights = {}
    for key, (own, delegated, fee) in groups.items():
        if not re.fullmatch("[a-z0-9]{1,32}", key):
            raise ValueError("Invalid synthetic group ID")
        economy.integer(own, 1, 10**29, "own stake")
        economy.integer(delegated, 0, 10**29, "delegated stake")
        economy.integer(fee, 0, 10000, "commission")
        weights[key] = own + delegated
    total = sum(weights.values())
    parts = {k: divmod(budget*w, total) for k, w in weights.items()}
    order = sorted(parts, key=lambda k: (-parts[k][1], k))
    extra = set(order[:budget - sum(q for q, _ in parts.values())])
    result = {}
    for key in sorted(parts):
        own, delegated, fee = groups[key]
        gross = parts[key][0] + int(key in extra)
        operator = gross * (10000*own + fee*delegated) // (10000*weights[key])
        result[key] = dict(operator=operator, delegators=gross-operator)
    return result


def reconcile(opening, income, groups, payouts, closing):
    """Check a fixed-period simulation against operator and delegator payouts."""
    for amount in (opening, income, closing):
        if type(amount) is not int or amount < 0:
            raise ValueError("Invalid ledger amount")
    expected = distribute(income, groups)
    if payouts.keys() != expected.keys():
        raise ValueError("Missing or unknown group")
    paid = 0
    for key in sorted(expected):
        if payouts[key].keys() != expected[key].keys():
            raise ValueError("Invalid beneficiary classes")
        for role, limit in expected[key].items():
            value = payouts[key][role]
            if type(value) is not int or not 0 <= value <= limit:
                raise ValueError("Invalid payout")
            paid += value
    if opening + income != paid + closing:
        raise ValueError("Unbalanced reward ledger")
    return dict(opening=opening, income=income, paid=paid, unpaid=income-paid, closing=closing)


def demo():
    model = economy.simulate(10, 0, "original")
    pool = model["buckets_units"]["validators"]
    groups = {"a": (1000, 2000, 1000), "b": (6000, 0, 0)}
    payouts = distribute(pool, groups)
    return {"mode": "offline_example", "ledger": reconcile(0, pool, groups, payouts, 0), "units_per_inpi": model["unit_scale"],
            "validator_pool_units": pool, "groups": payouts}


if __name__ == "__main__":
    print(json.dumps(demo(), sort_keys=True, indent=2))
