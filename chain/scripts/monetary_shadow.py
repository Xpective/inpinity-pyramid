"""Atomic offline row-emission and Rarity reserve study using existing ledger."""
from dataclasses import dataclass,field
from copy import deepcopy
import json
from block_evidence import ROOT,NETWORK,require,digest
import economy_distribution as d
import economy_study as e
import native_row_economy as n
import pyramid_range_study as r

@dataclass
class Shadow(d.Study):
    reservations:dict=field(default_factory=dict)
    fund_slots:set=field(default_factory=set)
    range_pin:str=""
    @classmethod
    def open(cls,genesis,decimals=18,*,synthetic_funding=0):
        require(decimals==18,"native precision")
        return super().open(genesis,decimals,synthetic_funding=synthetic_funding)
    def _emit(self,first,last):
        e.integer(first,1,n.MAX,"first");e.integer(last,first,n.MAX,"last")
        require(first==self.ordinal+1,"emission gap or replay")
        before=n.project(self.ordinal,self.genesis);after=n.project(last,self.genesis)
        for k in d.SHARES:
            v=after["buckets"][k]-before["buckets"][k]
            if k=="burn":self.burned+=v
            else:self.balances[k]=self.balances.get(k,0)+v
        self.gross=after["gross"];self.ordinal=last
    def assert_conservation(self):
        super().assert_conservation()
        held=sum(sum(x["claims"].values()) for x in self.reservations.values())
        require(0<=held<=self.balances.get("rarity",0),"rarity reserve underfunded")
        require(self.decimals==18,"native precision")
    def event(self,event,action,*args):
        d.ident(event);require(event not in self.seen and len(self.seen)<10000,"event replay or limit")
        if action in ("emit","help"):
            return super().event(event,action,*args)
        require(action in ("reserve","rarity_claim","expire"),"unsupported shadow action")
        s=deepcopy(self);getattr(s,"_"+action)(*args);s.seen.add(event);s.assert_conservation()
        delta={k:s.balances.get(k,0)-self.balances.get(k,0) for k in sorted(set(s.balances)|set(self.balances)) if s.balances.get(k,0)!=self.balances.get(k,0)}
        s.audit.append({"event":event,"action":action,"gross_delta":s.gross-self.gross,"burn_delta":s.burned-self.burned,"balance_deltas":delta})
        return s
    def _reserve(self,slot,ranges,pin,participants,max_payout,expiry):
        require(slot==self.ordinal and slot not in self.fund_slots,"linear fund ordinal or replay")
        if slot<=1000000:
            require(ranges==[] and pin==ROOT,"Genesis evidence scope")
            scored=r.genesis_score(slot)
        else:
            require(not self.range_pin or pin==self.range_pin,"single pinned extension inventory per study")
            scored=r.score(slot,ranges,pin)
        require(scored["score"] is not None and scored["score"]>190,"unverified or nonqualifying slot")
        d.amount(max_payout,1);e.integer(expiry,self.ordinal+1,min(n.MAX,self.ordinal+10000),"expiry")
        require(type(participants) is list and 1<=len(participants)<=1000,"participants")
        eligible=set()
        for group,success,fee in participants:
            d.ident(group);d.amount(fee);require(type(success) is bool,"success")
            if success and fee>0:eligible.add(group)
        held=sum(sum(x["claims"].values()) for x in self.reservations.values())
        budget=min(max_payout,self.balances.get("rarity",0)-held)
        require(eligible and budget>0,"no eligible funded participants")
        fund=digest({"network":NETWORK,"genesis_root":ROOT,"policy":r.POLICY,"epoch":n.epoch(slot),"slot":slot,"fund_ordinal":self.ordinal})
        claims={k:v for k,v in d.allocate(budget,{g:1 for g in eligible}).items() if v}
        self.reservations[fund]={"slot":slot,"epoch":n.epoch(slot),"expiry":expiry,"claims":claims}
        self.fund_slots.add(slot)
        if slot>1000000:self.range_pin=pin
    def _rarity_claim(self,fund,group):
        d.ident(group)
        require(fund in self.reservations,"unknown fund")
        rec=self.reservations[fund]
        require(self.ordinal<rec["expiry"] and group in rec["claims"],"expired or claimed")
        amount=rec["claims"].pop(group);self.move("rarity","wallet:"+group,amount)
        if not rec["claims"]:del self.reservations[fund]
    def _expire(self,fund):
        require(fund in self.reservations and self.ordinal>=self.reservations[fund]["expiry"],"not expired")
        del self.reservations[fund]
    def report(self):
        self.assert_conservation()
        held=sum(sum(x["claims"].values()) for x in self.reservations.values())
        body=e.string_integers({"schema":"inpinity.monetary-shadow.study.v1","genesis_root":ROOT,"ordinal":self.ordinal,
              "gross":self.gross,"burned":self.burned,"net":sum(self.balances.values()),"balances":self.balances,
              "rarity_reserved":held,"rarity_available":self.balances.get("rarity",0)-held,
              "fund_slots":sorted(self.fund_slots),"range_pin":self.range_pin,"reservations":self.reservations,"audit":self.audit,
              "source_authenticated":False,"participants_authenticated":False,"live_execution":False,
              "policy_activated":False,"consensus_changed":False})
        return {"body":body,"report_sha256":digest(body)}

def fixture():
    # Deliberately artificial complete row 1001; NOT real Pi/Phi extension data.
    pi=phi=b"1"*2001
    m=r.make(1000001,1002001,pi,phi,ROOT,digest("synthetic digit fixture"))
    return [(m,pi,phi)],digest(m)
def demo():
    ranges,pin=fixture()
    s=Shadow.open(100000000*n.UNIT).event("emit","emit",1,1000002)
    s=s.event("reserve","reserve",1000002,ranges,pin,[("alice",True,1),("bob",True,1),("failed",False,1)],10*n.UNIT,1000005)
    fund=next(iter(s.reservations))
    s=s.event("claim","rarity_claim",fund,"alice").event("advance","emit",1000003,1000005)
    s=s.event("expire","expire",fund).event("help","help","fixture-settlement","project",100*n.UNIT)
    return s.report()
if __name__=="__main__":print(json.dumps(demo(),indent=2,sort_keys=True))
