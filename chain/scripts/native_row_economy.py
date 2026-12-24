#!/usr/bin/env python3
"""P0 exact 18-decimal row-boundary candidate; no SDK or live state writes."""
import argparse
import json
import re
from math import isqrt
from pathlib import Path
import economy_study as e
import economy_distribution as d
from block_evidence import ROOT,require,digest

SCHEMA="inpinity.native-row-economy.study.v1"
UNIT=10**18
CAP=10**29
INITIAL=100*UNIT
L=e.EPOCH_BLOCKS
MAX=e.MAX_BLOCKS
POWER_LIMIT=(2**63-1)//8

def units(value):
    require(type(value) is str and len(value)<=32 and re.fullmatch(r"(0|[1-9][0-9]*)(\.[0-9]{1,18})?",value),"canonical decimal amount")
    whole,_,fraction=value.partition(".")
    return d.amount(int(whole)*UNIT+int(fraction.ljust(18,"0")))

def display(n):
    d.amount(n)
    q,r=divmod(n,UNIT)
    return str(q)+("."+str(r).zfill(18).rstrip("0") if r else "")

def power(stakes,reduction=UNIT):
    require(type(reduction) is int and 1<=reduction<=CAP and type(stakes) is list and 1<=len(stakes)<=10000,"power inputs")
    for n in stakes:d.amount(n)
    require(sum(stakes)<=CAP,"stake exceeds cap")
    powers=[n//reduction for n in stakes]
    return {"powers":powers,"total":sum(powers),"cap_upper_bound":CAP//reduction,
            "safe_at_cap":CAP//reduction<=POWER_LIMIT,"zero_positive_stakes":sum(n>0 and p==0 for n,p in zip(stakes,powers)),
            "sdk_compatibility_verified":False}

def coordinate(s):
    e.integer(s,1,MAX,"slot")
    r=isqrt(s-1)+1;p=s-(r-1)**2
    return {"row":r,"position":p,"width":2*r-1,"mirror":2*r-p,"axis":p==r,
            "index":s-1,"digit_offset":None if s==1 else s-2}

def boundary(k):
    e.integer(k,0,MAX//L+1,"epoch boundary")
    n=k*L;r=isqrt(n)
    return (r+int(r*r!=n))**2

def epoch(s):
    e.integer(s,1,MAX,"ordinal")
    # Smallest k whose ceil-sqrt(k*L)^2 >= s.
    return isqrt(s-1)**2//L+1

def reward(s):
    k=epoch(s)-1
    return INITIAL>>k if k<INITIAL.bit_length() else 0

def project(blocks,genesis):
    e.integer(blocks,0,MAX,"ordinal count");d.amount(genesis)
    buckets=dict.fromkeys(d.SHARES,0);minted=0;last=0;k=1;issued_blocks=0
    while last<blocks and minted+genesis<CAP:
        scheduled=INITIAL>>(k-1)
        if scheduled==0:break
        end=min(blocks,boundary(k));count=end-last
        capacity=CAP-genesis-minted
        full=min(count,capacity//scheduled)
        partial=min(scheduled-1,capacity-full*scheduled) if full<count else 0
        split=d.split(scheduled);tail=d.split(partial)
        for key in buckets:buckets[key]+=full*split[key]+tail[key]
        minted+=full*scheduled+partial;issued_blocks+=full+int(partial>0)
        last=end;k+=1
    gross=genesis+minted;burn=buckets["burn"]
    require(sum(buckets.values())==minted and 0<=gross-burn<=gross<=CAP,"conservation")
    return {"blocks":blocks,"genesis":genesis,"gross":gross,"burned":burn,"net":gross-burn,
            "buckets":buckets,"reward_bearing_blocks":issued_blocks,"unissued":CAP-gross}

# Exact owner-selected fresh Genesis total. Earlier review fixtures may
# retain their own supply; they are not the planned production allocation.
PLANNED_GENESIS_UNITS=133029919700542365143803014
def planned_genesis_review(actual):
    d.amount(actual)
    scheduled=project(MAX,0)["gross"]
    target=CAP-scheduled
    require(target==PLANNED_GENESIS_UNITS,"planned Genesis schedule mismatch")
    ceiling=15000000000*UNIT
    first=100000000*UNIT
    return {"genesis_total_units":str(target),"scheduled_emission_units":str(scheduled),
            "gross_cap_units":str(CAP),"liquidity_cap_units":str(ceiling),
            "genesis_cap_reservation_units":str(target),
            "remaining_liquidity_capacity_units":str(ceiling-target),
            "initial_matching_ceiling_units":str(first),
            "unallocated_above_matching_ceiling_units":str(target-first),
            "actual_genesis_units":str(actual),"matches_planned_supply":actual==target,
            "allocations_reconciled":False,"production_authorized":False}

def vectors():
    from pyramid_range_study import cross_vectors
    ordinals=[1,1000000,1000001,499299025,499320000,boundary(1),boundary(1)+1,boundary(2),boundary(2)+1,MAX]
    return e.string_integers({"schema":SCHEMA,"genesis_root":ROOT,"unit":UNIT,"cap":CAP,
           "points":[{"slot":s,"coordinate":coordinate(s),"epoch":epoch(s),"reward":reward(s)} for s in ordinals],
           "boundaries":[{"k":k,"end":boundary(k)} for k in (0,1,2,3,10,67,MAX//L+1)],
           "projections":[project(n,g) for n,g in [(0,0),(1,0),(2,CAP-INITIAL-1),(MAX,CAP-1),(MAX,100000000*UNIT)]+[(y*e.BLOCKS_PER_YEAR,100000000*UNIT) for y in (4,20,250,1000)]],
           "amounts":[{"display":display(n),"units":n} for n in (0,1,UNIT-1,UNIT,INITIAL,CAP)],
           "rarity_rows":cross_vectors()})

if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--output",type=Path)
    a=p.parse_args();body=vectors()
    report={"body":body,"report_sha256":digest(body),"policy_activated":False}
    if a.output:
        with a.output.open("x") as f:json.dump(report,f,indent=2,sort_keys=True)
    print(json.dumps(report,indent=2,sort_keys=True))
