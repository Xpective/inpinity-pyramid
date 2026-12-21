#!/usr/bin/env python3
"""Funded economy extension; no live authorization, pricing or minting."""
import argparse
from dataclasses import dataclass
from math import isqrt
import json
import economy_distribution as d
import economy_study as e

SCHEMA="inpinity.advanced-economy.study.v1"

@dataclass(frozen=True)
class Contribution:
    event:str
    group:str
    project:str
    units:int
    eligible:bool

def matching(budget,contributions,group_cap,project_cap):
    """Integer quadratic matching based on prequalified identity groups.
    Aggregation before sqrt removes the benefit of splitting one identity.
    Contributions are observations, not transfers; only separate funded
    matching reserve may be distributed. Unused budget stays reserved.
    """
    d.amount(budget);d.amount(group_cap,1);d.amount(project_cap,1)
    d.check(len(contributions)<=d.MAX_ENTRIES,"too many contributions")
    seen=set();groups={};by_project={}
    # Bound total weights to the existing integer allocator's domain.
    total=0
    for c in sorted(contributions,key=lambda x:x.event):
        for v in (c.event,c.group,c.project):d.ident(v)
        d.amount(c.units,1)
        d.check(type(c.eligible) is bool and c.event not in seen,"invalid or replayed contribution")
        seen.add(c.event)
        if not c.eligible:continue
        n=min(c.units,group_cap-groups.get(c.group,0))
        groups[c.group]=groups.get(c.group,0)+n
        total+=n
        d.check(total<=d.MAX//d.MAX_ENTRIES,"matching evidence exceeds bound")
        p=by_project.setdefault(c.project,{})
        p[c.group]=p.get(c.group,0)+n
    weights={}
    for project,values in by_project.items():
        roots=[isqrt(n) for n in values.values()]
        score=sum(roots)**2-sum(n*n for n in roots)
        if score:weights[project]=score
    if not weights:return {}
    return {p:min(n,project_cap) for p,n in d.allocate(budget,weights).items() if n}

def epoch_budget(epoch,genesis,decimals=18):
    e.integer(epoch,0,e.MAX_BLOCKS//e.EPOCH_BLOCKS-1,"epoch")
    first=epoch*e.EPOCH_BLOCKS
    before,_=d.emission_totals(first,genesis,decimals)
    after,_=d.emission_totals(first+e.EPOCH_BLOCKS,genesis,decimals)
    return {"epoch":epoch,"maximum_ordinals":e.EPOCH_BLOCKS,"gross_budget":after-before,
            "gross_after":after,"scheduled_reward":e.scheduled_reward(first+1,decimals)}

def demo():
    u=e.model_unit(18)
    s=d.Study.open(100000300*u,synthetic_funding=300*u).event("emit","emit",1,100)
    s=s.event("match-fund","fund","synthetic_funding","matching_reserve",100*u)
    s=s.event("buyback-fund","fund","synthetic_funding","buyback_inventory",20*u)
    s=s.event("vesting-fund","fund","synthetic_funding","vesting_reserve",100*u)
    trades=[d.Trade("trade-a","creator-a","group-a","group-b",100*u,10*u,True),
            d.Trade("trade-b","creator-b","group-c","group-d",200*u,20*u,True)]
    s=s.event("creator-100","creator_window",100,100*u,trades,200*u)
    contributions=[Contribution("a","group-a","project-a",25*u,True),Contribution("b","group-b","project-a",25*u,True),
                   Contribution("c","group-c","project-b",100*u,True)]
    s=s.event("matching-1","match",1,100*u,contributions,100*u,60*u)
    s=s.event("buyback-retire","buyback_burn","fixture-receipt",20*u)
    s=s.event("vesting","vest","creator-a","inpi",100*u,0,10,20)
    s=s.event("vest-claim","claim","creator-a",10)
    s=s.event("humanity-settlement","help","fixture-settlement","humanity-project",100*u)
    s.assert_conservation()
    return e.string_integers({"schema":SCHEMA,"status":"SYNTHETIC_OFFLINE_ONLY","denom":"inpi","decimals":18,
        "gross_units":s.gross,"burned_units":s.burned,"net_units":s.gross-s.burned,"cap_units":100000000000*u,
        "shares":d.SHARES,"creator_window_end":s.creator_window,"matching_round":s.matching_round,
        "balances":s.balances,"audit":s.audit,"epoch_budget":epoch_budget(0,s.genesis),
        "humanity_burn_percent":d.HUMANITY_BURN_PERCENT,"live_execution":False,
        "identity_authenticated":False,"buyback_executed":False,"inflation_changed":False})

if __name__=="__main__":
    print(json.dumps(demo(),indent=2,sort_keys=True))
