#!/usr/bin/env python3
"""Isolated regional budget, ballot and bounty state machine. No on-chain authority."""
from dataclasses import dataclass,field
from copy import deepcopy
import json
from economy_distribution import amount,check,ident,MAX_ENTRIES
from block_evidence import digest

SCHEMA="inpinity.governance.study.v1"

@dataclass
class Proposal:
    zone:str
    sponsor:str
    recipient:str
    budget:int
    closes:int
    members:tuple
    votes:dict=field(default_factory=dict)
    state:str="open"

@dataclass
class Bounty:
    zone:str
    worker:str
    reviewers:tuple
    arbitrator:str
    milestones:tuple
    deadline:int
    cursor:int=0
    evidence:str=""
    votes:dict=field(default_factory=dict)
    state:str="active"

@dataclass
class Study:
    total:int
    budgets:dict
    members:dict
    now:int=0
    proposals:dict=field(default_factory=dict)
    bounties:dict=field(default_factory=dict)
    paid:dict=field(default_factory=dict)
    seen:set=field(default_factory=set)
    head:str=""

    @classmethod
    def open(cls,budgets,members):
        check(0<len(budgets)<=64 and set(budgets)==set(members),"zone mismatch")
        for z,n in budgets.items():
            ident(z);amount(n)
            m=members[z]
            check(type(m) in (tuple,list) and 1<=len(m)<=1000 and len(set(m))==len(m),"invalid members")
            for v in m:ident(v)
        total=sum(budgets.values());amount(total)
        s=cls(total,dict(budgets),{z:tuple(sorted(m)) for z,m in members.items()})
        s.head=digest({"schema":SCHEMA,"budgets":budgets,"members":s.members})
        return s

    def validate(self):
        held=sum(p.budget for p in self.proposals.values() if p.state=="open")
        held+=sum(sum(b.milestones[b.cursor:]) for b in self.bounties.values() if b.state in ("active","submitted","disputed"))
        check(all(n>=0 for n in self.budgets.values()) and all(n>=0 for n in self.paid.values()) and
              sum(self.budgets.values())+sum(self.paid.values())+held==self.total,"budget conservation")

    def apply(self,event,at,actor,action,*args):
        ident(event);ident(actor)
        check(event not in self.seen and len(self.seen)<MAX_ENTRIES,"replay or limit")
        check(type(at) is int and self.now<=at<2**63 and at>0,"invalid time")
        check(action in ("propose","vote","close","bounty","submit","review","dispute","resolve","expire"),"unknown action")
        s=deepcopy(self);s.now=at
        getattr(s,"_"+action)(actor,*args)
        s.seen.add(event);s.validate()
        s.head=digest({"previous":self.head,"event":event,"at":at,"actor":actor,"action":action,"args":args})
        return s

    def _reserve(self,zone,n):
        amount(n,1);check(zone in self.budgets and self.budgets[zone]>=n,"unfunded zone")
        self.budgets[zone]-=n

    def _pay(self,who,n):
        self.paid[who]=self.paid.get(who,0)+n

    def _propose(self,actor,zone,pid,recipient,n,closes):
        ident(pid);ident(recipient)
        check(pid not in self.proposals and actor in self.members.get(zone,()),"invalid proposal")
        check(type(closes) is int and self.now<closes<2**63,"invalid deadline")
        self._reserve(zone,n)
        self.proposals[pid]=Proposal(zone,actor,recipient,n,closes,self.members[zone])

    def _vote(self,actor,pid,yes):
        p=self.proposals[pid]
        check(p.state=="open" and self.now<p.closes and actor in p.members and actor not in p.votes and type(yes) is bool,"invalid vote")
        p.votes[actor]=yes

    def _close(self,actor,pid):
        p=self.proposals[pid]
        check(p.state=="open" and self.now>=p.closes,"not closable")
        # Fixed snapshot; > half of all eligible members must approve.
        if 2*sum(p.votes.values())>len(p.members):
            p.state="paid";self._pay(p.recipient,p.budget)
        else:
            p.state="rejected";self.budgets[p.zone]+=p.budget

    def _bounty(self,actor,pid,bid,worker,reviewers,arbitrator,milestones,deadline):
        # A separate majority-approved proposal authorizes this exact reserved
        # budget, worker, and sponsor via recipient=worker. Move from the paid
        # fixture account into escrow only as part of this synthetic operation.
        # No arbitrary debit: the recipient must itself initiate the escrow.
        ident(bid);ident(worker);ident(arbitrator)
        p=self.proposals[pid]
        check(p.state=="paid" and p.recipient==worker==actor and bid not in self.bounties,"unapproved bounty")
        check(type(reviewers) in (list,tuple) and len(reviewers)==3 and len(set(reviewers))==3,"three reviewers required")
        for r in reviewers:ident(r)
        check(all(r in p.members and r not in (worker,p.sponsor,arbitrator) for r in reviewers)
              and arbitrator in p.members and arbitrator not in (worker,p.sponsor),"review conflict")
        check(type(milestones) in (list,tuple) and 1<=len(milestones)<=20,"invalid milestones")
        for n in milestones:amount(n,1)
        check(sum(milestones)==p.budget and self.paid.get(worker,0)>=p.budget and type(deadline) is int and self.now<deadline<2**63,"invalid escrow funding")
        self.paid[worker]-=p.budget;p.state="escrowed"
        self.bounties[bid]=Bounty(p.zone,worker,tuple(sorted(reviewers)),arbitrator,tuple(milestones),deadline)

    def _submit(self,actor,bid,evidence):
        b=self.bounties[bid]
        check(actor==b.worker and b.state=="active" and self.now<b.deadline,"cannot submit")
        check(type(evidence) is str and len(evidence)==64 and all(c in "0123456789abcdef" for c in evidence),"invalid evidence digest")
        b.evidence=evidence;b.votes={};b.state="submitted"

    def _release(self,b):
        self._pay(b.worker,b.milestones[b.cursor]);b.cursor+=1;b.evidence="";b.votes={}
        b.state="completed" if b.cursor==len(b.milestones) else "active"

    def _refund(self,b):
        self.budgets[b.zone]+=sum(b.milestones[b.cursor:]);b.state="refunded"

    def _review(self,actor,bid,yes):
        b=self.bounties[bid]
        check(b.state=="submitted" and self.now<b.deadline and actor in b.reviewers and actor not in b.votes and type(yes) is bool,"invalid review")
        b.votes[actor]=yes
        if sum(b.votes.values())>=2:self._release(b)
        elif sum(not v for v in b.votes.values())>=2:b.state="disputed"

    def _dispute(self,actor,bid):
        b=self.bounties[bid]
        check(b.state=="submitted" and actor==b.worker and self.now<b.deadline,"invalid dispute")
        b.state="disputed"

    def _resolve(self,actor,bid,approve):
        b=self.bounties[bid]
        check(b.state=="disputed" and actor==b.arbitrator and type(approve) is bool and self.now<b.deadline,"invalid resolution")
        if approve:self._release(b)
        else:self._refund(b)

    def _expire(self,actor,bid):
        b=self.bounties[bid]
        check(b.state in ("active","submitted","disputed") and self.now>=b.deadline,"not expired")
        self._refund(b)

def demo():
    s=Study.open({"north":1000,"south":500},{"north":("sponsor","worker","r1","r2","r3","arb"),"south":("other",)})
    s=s.apply("p",1,"sponsor","propose","north","p1","worker",300,10)
    for i,who in enumerate(("sponsor","r1","r2","arb")):s=s.apply("v"+str(i),2,who,"vote","p1",True)
    s=s.apply("c",10,"r1","close","p1").apply("b",11,"worker","bounty","p1","b1","worker",("r1","r2","r3"),"arb",(100,200),100)
    s=s.apply("s",12,"worker","submit","b1","a"*64).apply("r1",13,"r1","review","b1",True).apply("r2",14,"r2","review","b1",True)
    s=s.apply("s2",15,"worker","submit","b1","b"*64).apply("d",16,"worker","dispute","b1").apply("a",17,"arb","resolve","b1",False)
    return {"schema":SCHEMA,"status":"SYNTHETIC_OFFLINE_ONLY","total_units":str(s.total),"zone_budgets":{k:str(v) for k,v in s.budgets.items()},
            "paid":{k:str(v) for k,v in s.paid.items()},"bounty_state":s.bounties["b1"].state,"head":s.head,
            "subtokens_minted":False,"consensus_changed":False,"execution_enabled":False,"identity_authenticated":False}

if __name__=="__main__":print(json.dumps(demo(),indent=2,sort_keys=True))
