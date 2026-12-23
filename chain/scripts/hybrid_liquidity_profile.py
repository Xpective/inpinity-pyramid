"""Unified offline journal v2 candidate; pinned fixture evidence only.

No wallet balances, live orders, signatures, oracle or chain authority.
Advancement derives synthetic funding from the existing row projection.
All amounts are integer units. Budget periods are ordinal-based.
"""
from dataclasses import asdict
import hashlib
import json

from hybrid_liquidity_policy import (Controller, Observation, LEVELS, WINDOW,
    CONFIRMATIONS, MAX_DEPEG_BPS, MAX_DEPTH_LOSS_BPS, depth_ok)
from hybrid_liquidity_study import Budget, RATES, PPM, I, GENESIS
from hybrid_liquidity_fees import settle
from hybrid_liquidity_rewards import projection, delta, DAY, YEAR, LIQUIDITY_CAP
from liquidity_study import Pool, check, FEE_BPS

SCHEMA = "inpinity.hybrid.offline-journal.v2"


def evidence_pin(rows):
    raw = json.dumps(rows, sort_keys=True, separators=(",", ":"), allow_nan=False)
    return hashlib.sha256(b"inpinity.hybrid.fixture-observations.v1\x00" +
                          raw.encode("utf-8")).hexdigest()


def configuration(pools, observations, pin, *, approved=False,
                  genesis=GENESIS, capacity=LIQUIDITY_CAP-GENESIS,
                  protocol_bps=5, tx_limit=6480*I):
    if (type(approved) is not bool or not 1 <= len(pools) <= 4 or
            not isinstance(observations, list) or len(observations) > 256 or
            evidence_pin(observations) != pin):
        raise ValueError("invalid pinned fixture")
    check(genesis, GENESIS, 10**29)
    check(capacity, 0, LIQUIDITY_CAP-GENESIS)
    check(protocol_bps, 0, FEE_BPS)
    check(tx_limit, 0)
    if any(type(k) is not str or not k or len(k)>64 for k in pools):
        raise ValueError("invalid route")
    if any(not isinstance(p, Pool) for p in pools.values()) or sum(p.x for p in pools.values()) > GENESIS:
        raise ValueError("fixture genesis pool cap")
    seen = set()
    for row in observations:
        if set(row) != {"route", "observation", "pool"} or row["route"] not in pools:
            raise ValueError("invalid observation route")
        o = Observation(**row["observation"])
        p = Pool(**row["pool"])
        if o.quote != p.y or o.ownership_ok != (p.public_shares == 0):
            raise ValueError("inconsistent observation snapshot")
        key = (row["route"], o.end)
        if key in seen:
            raise ValueError("duplicate observation")
        seen.add(key)
    return dict(schema=SCHEMA, approved=approved, genesis=genesis,
                capacity=capacity, protocol_bps=protocol_bps, tx_limit=tx_limit,
                observations=observations, observation_pin=pin,
                pools={k: asdict(v) for k,v in pools.items()},
                policy=dict(version=2, rates=list(RATES), ppm=PPM,
                    levels=[list(row) for row in LEVELS], window=WINDOW,
                    confirmations=CONFIRMATIONS, max_depeg_bps=MAX_DEPEG_BPS,
                    max_depth_loss_bps=MAX_DEPTH_LOSS_BPS, fee_bps=FEE_BPS,
                    day=DAY, year=YEAR, allocation_cap=LIQUIDITY_CAP))


def initial(cfg):
    pools = {k: Pool(**v) for k,v in cfg["pools"].items()}
    rebuilt = configuration(pools, cfg["observations"], cfg["observation_pin"],
        approved=cfg["approved"], genesis=cfg["genesis"], capacity=cfg["capacity"],
        protocol_bps=cfg["protocol_bps"], tx_limit=cfg["tx_limit"])
    if rebuilt != cfg:
        raise ValueError("profile policy mismatch")
    state = dict(ordinal=0, funded=0, balance=0, spent=0,
                 block_spent=0, day_spent=0, year_spent=0,
                 fee_inpi=0, fee_quote=0,
                 controllers={k:asdict(Controller()) for k in pools})
    return pools, state


def apply(cfg, pools, state, command):
    op = command.get("id")
    if type(op) is not str or not op or len(op)>64:
        raise ValueError("invalid operation id")
    kind = command.get("kind")
    s = dict(state)
    updated = dict(pools)
    g, cap = cfg["genesis"], cfg["capacity"]
    n = s["ordinal"]
    if kind == "advance":
        if set(command) != {"id","kind","ordinal"}:
            raise ValueError("invalid advance")
        target = check(command["ordinal"], n+1)
        p = projection(target, g, cap)
        funded = p["hybrid"]
        s.update(ordinal=target, funded=funded, balance=funded-s["spent"],
                 block_spent=0)
        if not n or (n-1)//DAY != (target-1)//DAY:
            s["day_spent"] = 0
        if not n or (n-1)//YEAR != (target-1)//YEAR:
            s["year_spent"] = 0
        receipt = dict(kind=kind, allocation=p)
    elif kind == "observe":
        if set(command) != {"id","kind","index"}:
            raise ValueError("invalid observe")
        index = check(command["index"], 0, len(cfg["observations"])-1)
        row = cfg["observations"][index]
        o = Observation(**row["observation"])
        route = row["route"]
        if o.end != n:
            raise ValueError("observation must bind completed ordinal")
        if row["pool"] != asdict(pools[route]):
            raise ValueError("observation pool mismatch")
        c = Controller(**s["controllers"][route]).observe(o)
        s["controllers"] = dict(s["controllers"], **{route:asdict(c)})
        receipt = dict(kind=kind, route=route, evidence_index=index,
                       evidence_pin=cfg["observation_pin"], controller=asdict(c))
    elif kind in ("buy_inpi", "sell_inpi"):
        if set(command) != {"id","kind","route","amount","minimum"} or not n:
            raise ValueError("invalid trade")
        route = command["route"]
        if route not in pools:
            raise ValueError("unknown route")
        pool = pools[route]
        amount = check(command["amount"])
        c = Controller(**s["controllers"][route])
        requested = min(c.effective(n), max((r for r,q,_ in LEVELS
                                             if pool.y>=q), default=0))
        approved = cfg["approved"] and depth_ok(pool.y,amount) and kind=="buy_inpi"
        block = delta(n,n,g,cap)["hybrid"]
        day = delta((n-1)//DAY*DAY+1,n,g,cap)["hybrid"]
        year = delta((n-1)//YEAR*YEAR+1,n,g,cap)["hybrid"]
        available = min(block-s["block_spent"],day-s["day_spent"],
                        year-s["year_spent"])
        b = settle(pool,kind,amount,command["minimum"],
                   Budget(s["balance"],available,cfg["tx_limit"]),requested,
                   approved=approved,protocol_bps=cfg["protocol_bps"])
        updated[route] = b.pool
        s["balance"] -= b.vault
        for key in ("spent","block_spent","day_spent","year_spent"):
            s[key] += b.vault
        s["fee_quote" if kind=="buy_inpi" else "fee_inpi"] += b.protocol_fee
        receipt = dict(kind=kind,route=route,output=b.output,rate=b.rate,
                       vault=b.vault,protocol_fee=b.protocol_fee,pool=asdict(b.pool))
    else:
        raise ValueError("unknown operation kind")
    if s["balance"]<0 or s["balance"]+s["spent"]!=s["funded"]:
        raise AssertionError("budget conservation")
    return updated,s,dict(receipt,state=s)
