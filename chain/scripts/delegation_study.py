"""GOV-002/004 offline only. One synthetic seat per eligible voter."""
from collections import Counter
from dataclasses import dataclass

from block_evidence import require
from solidarity_study import MAX_BALLOTS


@dataclass(frozen=True)
class Event:
    height: int
    voter: str
    delegate: str | None
    expires: int = 0


def valid_height(h):
    return type(h) is int and 0 < h < 2**63


def snapshot(voters, events, ballots, cutoff, *, mode, cap):
    """Ordered assignments, exclusive expiry and direct overrides for a single proposal."""
    require(valid_height(cutoff) and mode in ("direct", "delegated"), "Invalid snapshot")
    require(0 < len(voters) <= MAX_BALLOTS and all(type(v) is str and v for v in voters)
            and len(set(voters)) == len(voters), "Invalid electorate")
    require(type(cap) is int and 1 <= cap <= len(voters), "Invalid cap")
    eligible = set(voters)
    require(len(events) <= MAX_BALLOTS and len(ballots) <= len(voters), "Oversized input")
    current = {}
    last = 0
    for event in events:
        require(valid_height(event.height) and event.height >= last and event.voter in eligible,
                "Invalid event order or owner")
        last = event.height
        if event.delegate is None:
            require(type(event.expires) is int and event.expires == 0, "Invalid revocation")
        else:
            require(event.delegate in eligible and event.delegate != event.voter and
                    valid_height(event.expires) and event.expires > last, "Invalid delegation")
        if last <= cutoff:
            current[event.voter] = event
    direct = {}
    for voter, choice in ballots:
        require(voter in eligible and voter not in direct and choice in ("yes", "no", "abstain"),
                "Invalid or duplicate ballot")
        direct[voter] = choice
    edges = {v: e.delegate for v, e in current.items()
             if mode == "delegated" and v not in direct and cutoff < e.expires}
    # Memoize sinks. Never count cycles, including paths that lead into them.
    sinks = {}
    for start in sorted(eligible):
        voter, path = start, set()
        while voter in edges and voter not in sinks:
            require(voter not in path, "Delegation cycle")
            path.add(voter)
            voter = edges[voter]
        sink = sinks.get(voter, voter)
        for key in path:
            sinks[key] = sink
        sinks[start] = sink
    power = Counter(sinks.values())
    require(max(power.values()) <= cap, "Delegation cap exceeded")
    totals = dict(yes=0, no=0, abstain=0, missing=0)
    for voter, weight in power.items():
        totals[direct.get(voter, "missing")] += weight
    require(sum(totals.values()) == len(voters), "Double count")
    return dict(height=cutoff, mode=mode, totals=totals, peak=max(power.values()))


def receipt(voters, events, ballots, cutoff, *, mode, cap, proposal, quorum_bps, approval_bps):
    """GOV-056 aggregate simulation. Require direct participation separately from delegation."""
    from block_evidence import digest, hash32
    proposal = hash32(proposal)
    require(all(type(b) is int and 1 <= b <= 10000 for b in (quorum_bps, approval_bps)),
            "Invalid thresholds")
    result = snapshot(voters, events, ballots, cutoff, mode=mode, cap=cap)
    totals = result["totals"]
    decisive = totals["yes"] + totals["no"]
    quorum = len(ballots)*10000 >= quorum_bps*len(voters)
    approved = decisive > 0 and totals["yes"]*10000 >= approval_bps*decisive
    body = dict(schema="inpinity.gov.study.v1", proposal=proposal, snapshot=result,
                seats=len(voters), direct=len(ballots), cap=cap, quorum_bps=quorum_bps,
                approval_bps=approval_bps, quorum_met=quorum, passed=quorum and approved)
    return dict(body=body, sha256=digest(body))
