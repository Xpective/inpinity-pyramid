"""Synthetic funded pool ledger, with non-consuming Genesis reference."""
from copy import deepcopy
from dataclasses import dataclass
import json
from block_evidence import ROOT,require
from interop_review import PYRAMID,verify
from liquidity_study import Pool,describe,check

@dataclass
class Ledger:
    pool:Pool
    reference:tuple
    wallets:dict
    lp:dict
    seen:set
    initial:tuple

    @classmethod
    def open(cls,slot,x,y,wallets):
        ref=verify(PYRAMID,slot)
        p=Pool.bootstrap(x,y)
        require(type(wallets) is dict and 1<=len(wallets)<=1000,"wallets")
        for k,v in wallets.items():
            require(type(k) is str and 1<=len(k)<=64 and len(v)==2,"wallet")
            for n in v:check(n,0)
        return cls(p,ref,{k:list(v) for k,v in wallets.items()},{},set(),
                   (x+sum(v[0] for v in wallets.values()),y+sum(v[1] for v in wallets.values())))

    def validate(self):
        require(all(n>=0 for v in self.wallets.values() for n in v),"negative wallet")
        require((self.pool.x+sum(v[0] for v in self.wallets.values()),
                 self.pool.y+sum(v[1] for v in self.wallets.values()))==self.initial,"reserve conservation")
        require(all(v>=0 for v in self.lp.values()) and sum(self.lp.values())==self.pool.public_shares,"LP conservation")

    def apply(self,event,actor,kind,a,b=0):
        require(type(event) is str and 1<=len(event)<=128 and event not in self.seen and len(self.seen)<10000,"replay")
        require(actor in self.wallets,"unknown wallet")
        check(a);check(b,0)
        c=deepcopy(self);w=c.wallets[actor]
        if kind=="add":
            require(w[0]>=a and w[1]>=b,"insufficient funds")
            c.pool,shares=c.pool.add(a,b)
            w[0]-=a;w[1]-=b;c.lp[actor]=c.lp.get(actor,0)+shares
        elif kind=="withdraw":
            require(b==0 and c.lp.get(actor,0)>=a,"not own LP")
            c.pool,(x,y)=c.pool.withdraw_public(a)
            c.lp[actor]-=a;w[0]+=x;w[1]+=y
        elif kind in ("buy_inpi","sell_inpi"):
            i=1 if kind=="buy_inpi" else 0
            require(w[i]>=a,"insufficient funds")
            c.pool,out=c.pool.swap(kind,a,b);w[i]-=a;w[1-i]+=out
        else:raise ValueError("unsupported operation")
        c.seen.add(event);c.validate();return c

    def report(self):
        self.validate()
        return {"schema":"inpinity.pyramid-pool.study.v1","status":"SYNTHETIC_OFFLINE_ONLY",
                "reference":list(self.reference),"pool":describe(self.pool),
                "wallets":{k:[str(n) for n in v] for k,v in self.wallets.items()},
                "lp":{k:str(v) for k,v in self.lp.items()},"conserved":True,
                "slot_consumed":False,"owner_authenticated":False,"execution_enabled":False}

def demo():
    from genesis_guard import reference,vectors
    from interop_review import Slot
    artifacts=reference.load_genesis_artifacts(reference.DEFAULT_GENESIS_DIR)
    v=vectors(artifacts,[(1,1)],ROOT)[0]
    slot=Slot(PYRAMID,1,**{**v,"siblings":tuple(v["siblings"])})
    p=Ledger.open(slot,100000,50000,{"alice":[100000,50000],"bob":[0,10000]})
    p=p.apply("1","alice","add",100000,50000).apply("2","bob","buy_inpi",1000,1)
    return p.apply("3","alice","withdraw",p.lp["alice"]).report()

if __name__=="__main__":print(json.dumps(demo(),indent=2))
