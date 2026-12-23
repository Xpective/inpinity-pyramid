"""Exact long-horizon candidate geometry and monetary allocation.

The existing monetary model is reused, not replaced. Rarity allocations
are not claims. Resource gameplay, market prices and actual digit
throughput are not assumed. No chain state is read or written.
"""
import argparse,json
from math import isqrt
import native_row_economy as n
from block_evidence import ROOT,require,digest
from frontier_pair import MAX_ROWS

def study(ordinals,genesis,reviewed_last):
    require(type(ordinals) is list and 1<=len(ordinals)<=128 and
            all(type(v) is int and 1<=v<=n.MAX for v in ordinals) and
            ordinals==sorted(set(ordinals)),"ordered unique ordinal inventory")
    require(type(reviewed_last) is int and 1000000<=reviewed_last<=MAX_ROWS**2 and
            isqrt(reviewed_last)**2==reviewed_last,"local reviewed frontier")
    n.d.amount(genesis)
    points=[]
    for o in ordinals:
        c=n.coordinate(o);p=n.project(o,genesis);prev=n.project(o-1,genesis)
        issued=p["gross"]-prev["gross"]
        last=max(1000000,o)
        row=isqrt(last-1)+1
        points.append({"ordinal":str(o),"candidate_row":str(c["row"]),"position":str(c["position"]),
                       "complete_rows":str(isqrt(last)),"required_complete_row_slots":str(row*row),
                       "uncovered_complete_row_slots":str(max(0,row*row-reviewed_last)),
                       "mathematical_compute_budget_exceeded":row>MAX_ROWS,
                       "epoch":str(n.epoch(o)),"scheduled_uinpi":str(n.reward(o)),"issued_uinpi":str(issued),
                       "gross_uinpi":str(p["gross"]),"regular_burn_uinpi":str(p["burned"]),
                       "net_uinpi":str(p["net"]),"unissued_uinpi":str(p["unissued"]),
                       "cumulative_rarity_allocation_uinpi":str(p["buckets"]["rarity"]),
                       "block_rarity_allocation_uinpi":str(p["buckets"]["rarity"]-prev["buckets"]["rarity"]),
                       "resource_production":None,"rarity_claims_verified":False,"extension_admitted":False})
    body={"schema":"inpinity.growth-economy.study.v1","genesis_root":ROOT,"genesis_uinpi":str(genesis),
          "reviewed_last_slot_assumption":str(reviewed_last),"points":points,
          "model":"DEC-002/007/008 candidate, start height 2, no external burns",
          "resource_policy_modeled":False,"market_prices_modeled":False,
          "economic_rights":False,"production_authorized":False}
    return {"body":body,"report_sha256":digest(body)}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--genesis",required=True,help="explicit INPI decimal amount")
    p.add_argument("--reviewed-last",required=True,type=int,help="assumed complete mathematical frontier, not an authenticated report")
    p.add_argument("--ordinal",type=int,action="append")
    a=p.parse_args()
    points=a.ordinal or sorted({1,1000000,1000001,1002001,1002002,n.boundary(1),n.boundary(1)+1,n.boundary(2),n.boundary(2)+1,1000*n.e.BLOCKS_PER_YEAR})
    print(json.dumps(study(points,n.units(a.genesis),a.reviewed_last),indent=2,sort_keys=True))
if __name__=="__main__":main()
