#!/usr/bin/env python3
"""One native asset, multiple synthetic single-hop routes. Not an IBC client."""
from dataclasses import dataclass, field
from copy import deepcopy
import json
from economy_distribution import amount,check,ident

@dataclass
class Coverage:
    supply:int
    free:int
    escrow:dict=field(default_factory=dict)
    vouchers:dict=field(default_factory=dict)
    pending:dict=field(default_factory=dict)
    seen:set=field(default_factory=set)

    @classmethod
    def open(cls,supply):
        amount(supply,1)
        return cls(supply,supply)

    def validate(self):
        check(self.free>=0 and all(n>=0 for n in (*self.escrow.values(),*self.vouchers.values())),"negative coverage")
        check(self.free+sum(self.escrow.values())==self.supply,"native supply mismatch")
        check(set(self.vouchers)==set(self.escrow) and all(r in self.escrow and k in ("send","return") and q>0
                for r,k,q in self.pending.values()),"unknown route or pending direction")
        for route,n in self.escrow.items():
            inflight=sum(q for r,k,q in self.pending.values() if r==route)
            check(n==self.vouchers.get(route,0)+inflight,"unbacked or excess voucher inventory")

    def apply(self,event,kind,route,packet,n=0):
        for x in (event,route,packet):ident(x)
        check(event not in self.seen and len(self.seen)<10000,"event replay or limit")
        amount(n)
        c=deepcopy(self)
        escrow=c.escrow.setdefault(route,0)
        vouchers=c.vouchers.setdefault(route,0)
        # Packet key must be canonical path + sequence in production.
        key=route+":"+packet
        if kind in ("send","return"):
            check(n>0 and key not in c.pending and "packet:"+key not in c.seen,"packet replay")
            if kind=="send":
                check(c.free>=n,"insufficient native inventory")
                c.free-=n;c.escrow[route]=escrow+n
            else:
                check(vouchers>=n,"insufficient vouchers")
                c.vouchers[route]=vouchers-n
            c.pending[key]=(route,kind,n)
            c.seen.add("packet:"+key)
        elif kind in ("ack","timeout"):
            check(n==0 and key in c.pending,"missing or settled packet")
            r,previous,q=c.pending.pop(key)
            check(r==route,"route mismatch")
            if (previous=="send" and kind=="ack") or (previous=="return" and kind=="timeout"):
                c.vouchers[route]=vouchers+q
            else:
                c.escrow[route]=escrow-q;c.free+=q
        else:raise ValueError("unsupported operation")
        c.seen.add(event);c.validate()
        return c

    def report(self):
        self.validate()
        return {"schema":"inpinity.crosschain-coverage.study.v1","status":"SYNTHETIC_OFFLINE_ONLY",
                "native_supply":str(self.supply),"native_free":str(self.free),
                "escrow":{k:str(v) for k,v in self.escrow.items()},"vouchers":{k:str(v) for k,v in self.vouchers.items()},
                "pending":{k:{"route":r,"direction":d,"units":str(n)} for k,(r,d,n) in self.pending.items()},
                "economic_supply":str(self.supply),"proofs_authenticated":False,
                "ibc_eureka_enabled":False,"execution_enabled":False}

def demo():
    c=Coverage.open(1000).apply("a","send","route-a","1",100)
    c=c.apply("b","ack","route-a","1")
    c=c.apply("c","return","route-a","2",30).apply("d","ack","route-a","2")
    c=c.apply("e","send","route-b","1",50).apply("f","timeout","route-b","1")
    return c.report()

if __name__=="__main__":print(json.dumps(demo(),indent=2))
