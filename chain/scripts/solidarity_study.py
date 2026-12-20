#!/usr/bin/env python3
"""Synthetic offline IHSF policy simulation; no identities, payments or live votes."""
import json

POINTS = 10000
MAX_AMOUNT = (1 << 64) - 1
MAX_PROJECTS = 64
MAX_BALLOTS = 10000


def integer(value, low, high, label):
    if type(value) is not int or not low <= value <= high:
        raise ValueError(f"invalid {label}")
    return value


def active_credits(completed_month, qualified_months):
    """Toy month indices, already-qualified synthetic evidence, not an identity verifier."""
    integer(completed_month, 0, MAX_AMOUNT, "completed month")
    months = set()
    for month in qualified_months:
        integer(month, 0, completed_month, "evidence month")
        if month >= max(0, completed_month - 11):
            months.add(month)
    return len(months)


def tier_weight(credits):
    integer(credits, 0, 12, "credits")
    return 100 + 5 * sum(credits >= threshold for threshold in (1, 3, 6, 9))


def budgets(total, voluntary, enabled):
    """Only unbound, specifically eligible voluntary funds can enter the bonus pot."""
    integer(total, 0, MAX_AMOUNT, "round budget")
    integer(voluntary, 0, total, "eligible voluntary funds")
    if type(enabled) is not bool:
        raise ValueError("invalid pilot authorization")
    bonus = min(total // 5, voluntary) if enabled else 0
    return total - bonus, bonus


def allocate(amount, ballots, project_count, weighted=False, quorum=False):
    """Hypothetical ballots: (credits, project-point tuple). Unused points stay reserved.

    All eligible projects and conflict-free voters are assumed prevalidated.
    No project caps, identity verification, real quorum checking or execution.
    """
    integer(amount, 0, MAX_AMOUNT, "amount")
    integer(project_count, 1, MAX_PROJECTS, "project count")
    if type(quorum) is not bool or type(weighted) is not bool:
        raise ValueError("invalid scenario flags")
    if len(ballots) > MAX_BALLOTS:
        raise ValueError("too many synthetic ballots")
    totals = [0] * (project_count + 1)  # final bucket is retained funds
    for credits, points in ballots:
        weight = tier_weight(credits) if weighted else 100
        integer(credits, 0, 12, "credits")
        if len(points) != project_count:
            raise ValueError("wrong number of project weights")
        for p in points:
            integer(p, 0, POINTS, "ballot points")
        used = sum(points)
        if used > POINTS:
            raise ValueError("ballot exceeds budget")
        for i, p in enumerate(points):
            totals[i] += p * weight
        totals[-1] += (POINTS - used) * weight
    denominator = sum(totals)
    if not quorum or not denominator:
        return {"projects": [0] * project_count, "retained": amount}
    # Exact integer Hamilton allocation, stable synthetic project order,
    # retained bucket last. No normalization away of abstentions.
    shares = [divmod(amount * w, denominator) for w in totals]
    result = [q for q, _ in shares]
    rest = amount - sum(result)
    order = sorted(range(len(shares)), key=lambda i: (-shares[i][1], i))
    for i in order[:rest]:
        result[i] += 1
    return {"projects": result[:-1], "retained": result[-1]}


def simulate(total, voluntary, regular_ballots, bonus_ballots, project_count,
             enabled=False, regular_quorum=False, bonus_quorum=False):
    regular, bonus = budgets(total, voluntary, enabled)
    return {
        "status": "SYNTHETIC_OFFLINE_ONLY",
        "regular_budget": regular,
        "bonus_budget": bonus,
        "regular": allocate(regular, regular_ballots, project_count,
                            quorum=regular_quorum),
        "bonus": allocate(bonus, bonus_ballots, project_count, weighted=True,
                          quorum=bonus_quorum),
    }


def demo():
    # Entirely fictional, no input files or user profiles.
    ballots = [(0, (10000, 0)), (12, (0, 10000))]
    return simulate(10000, 2000, ballots, ballots, 2, enabled=True,
                    regular_quorum=True, bonus_quorum=True)


if __name__ == "__main__":
    print(json.dumps(demo(), indent=2, sort_keys=True))
