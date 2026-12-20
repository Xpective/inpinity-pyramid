#!/usr/bin/env python3
"""Hypothetical fixed-price sale and locked-liquidity funding plan, not execution."""
import argparse
import json
from fractions import Fraction

INPI = 10**18
QUOTE = 10**6
RESERVE = 100_000_000 * INPI
MAX_QUOTE = 10**24


def plan(target_quote_units, seed_inpi=1_000_000*INPI, seed_quote=500*QUOTE):
    """Target is quote reserve, not independently valued TVL.

    Assume no trades or costs, full sale at initial spot, all net proceeds
    paired at that same ratio. Reject unrepresentable or over-cap plans.
    """
    for value, maximum in ((target_quote_units, MAX_QUOTE),
                           (seed_inpi, RESERVE), (seed_quote, MAX_QUOTE)):
        if type(value) is not int or not 1 <= value <= maximum:
            raise ValueError("invalid positive integer amount")
    if target_quote_units < seed_quote:
        raise ValueError("target below existing quote reserve")
    extra_quote = target_quote_units - seed_quote
    sale, remainder = divmod(extra_quote * seed_inpi, seed_quote)
    if remainder:
        raise ValueError("ratio cannot be represented exactly in smallest units")
    paired = sale
    committed = seed_inpi + sale + paired
    if committed > RESERVE:
        raise ValueError("insufficient genesis reserve for sale and matching")
    return {
        "status": "SYNTHETIC_OFFLINE_ONLY",
        "seed_inpi_units": str(seed_inpi),
        "seed_quote_units": str(seed_quote),
        "additional_quote_proceeds_units": str(extra_quote),
        "sale_inpi_units": str(sale),
        "matching_inpi_units": str(paired),
        "total_reserve_committed_units": str(committed),
        "unused_reserve_units": str(RESERVE - committed),
        "target_pool_inpi_units": str(seed_inpi + paired),
        "target_pool_quote_units": str(target_quote_units),
        "spot_valued_pool_quote_units": str(2 * target_quote_units),
        "initial_spot_quote_per_inpi": str(Fraction(seed_quote*INPI, seed_inpi*QUOTE)),
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--target-quote-units", type=int, default=2500*QUOTE,
                        help="target quote reserve, in six-decimal model units")
    args = parser.parse_args()
    try:
        print(json.dumps(plan(args.target_quote_units), indent=2, sort_keys=True))
    except ValueError as exc:
        parser.error(str(exc))


if __name__ == "__main__":
    main()
