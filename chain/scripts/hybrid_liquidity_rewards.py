"""Exact cumulative offline A/70-20-10 projection on native row candidate.

No new issuance. Split each actual scheduled/partial reward before aggregating.
The cap argument is remaining protocol allocation capacity at genesis, not
a cap that can be reset per period. Default 100M genesis liquidity principle
is already counted against the proposed 15B absolute allocation ceiling.
"""
from native_row_economy import CAP, INITIAL, MAX, boundary
from economy_distribution import split
from hybrid_liquidity_study import allocate, I, GENESIS
from liquidity_study import check

LIQUIDITY_CAP = 15_000_000_000 * I
YEAR = 5_256_000
DAY = 14_400


def projection(blocks, genesis=GENESIS, capacity=LIQUIDITY_CAP-GENESIS):
    check(blocks, 0, MAX)
    check(genesis, 0, CAP)
    check(capacity, 0, LIQUIDITY_CAP)
    gross = genesis
    totals = [0, 0, 0, 0]  # F1, long-term, hybrid, matching
    last = 0
    k = 1

    def add(validator, count):
        nonlocal capacity
        if not count:
            return
        per = validator * 5 // 100
        full = count if not per else min(count, capacity // per)
        parts = allocate(validator, capacity)
        if full:
            for index, value in enumerate(parts):
                totals[index] += value * full
            capacity -= full * sum(parts[1:])
        if full < count:
            tail = allocate(validator, capacity)
            for index, value in enumerate(tail):
                totals[index] += value
            capacity -= sum(tail[1:])
            totals[0] += (count - full - 1) * validator

    while last < blocks and gross < CAP:
        scheduled = INITIAL >> (k - 1)
        if not scheduled:
            break
        end = min(blocks, boundary(k))
        count = end - last
        remaining = CAP - gross
        full = min(count, remaining // scheduled)
        partial = min(scheduled - 1, remaining - full * scheduled) if full < count else 0
        add(split(scheduled)["validators"], full)
        if partial:
            add(split(partial)["validators"], 1)
        gross += full * scheduled + partial
        last, k = end, k + 1
    return dict(gross=gross, f1=totals[0], long_term=totals[1],
                hybrid=totals[2], matching=totals[3],
                liquidity_remaining=capacity)


def delta(first, last, genesis=GENESIS, capacity=LIQUIDITY_CAP-GENESIS):
    """Inclusive ordinal range. Pure projection difference, not receipt proof."""
    check(first, 1, MAX)
    check(last, first, MAX)
    before = projection(first - 1, genesis, capacity)
    after = projection(last, genesis, capacity)
    return {key: after[key] - before[key] for key in
            ("gross", "f1", "long_term", "hybrid", "matching")}
