#!/usr/bin/env python3
"""Isolated INPI distribution candidate. All identities and evidence are synthetic."""
from dataclasses import dataclass, field
import json
import re
from copy import deepcopy

import economy_study as e

VERSION = "inpinity.distribution-study.v2"
HUMANITY_BURN_PERCENT = 10
DENOM = "inpi"
SHARES = {"validators":45, "community":10, "chain_creator":10,
          "token_creator":13, "rarity":2, "burn":10, "humanity":10}
MAX = 10**29
MAX_ENTRIES = 10000


def check(ok, msg):
    if not ok:
        raise ValueError(msg)


def amount(n, minimum=0):
    return e.integer(n, minimum, MAX, "amount")


def ident(s):
    check(isinstance(s,str) and re.fullmatch(r"[a-zA-Z0-9_-]{1,64}",s), "invalid fixture identity")
    return s


def allocate(n, weights):
    amount(n)
    check(0 < len(weights) <= MAX_ENTRIES, "invalid allocation size")
    for v in weights.values():
        amount(v)
    total = sum(weights.values())
    check(total > 0, "empty weight")
    parts = {k:divmod(n*v,total) for k,v in weights.items()}
    keys = sorted(parts, key=lambda k:(-parts[k][1],k))
    extra = set(keys[:n-sum(q for q,r in parts.values())])
    return {k:q+int(k in extra) for k,(q,r) in parts.items()}


def split(n):
    return allocate(n, SHARES)


def emission_totals(blocks, genesis, decimals=18):
    """Reuse established integer cap/epoch engine; change only split policy."""
    model = e.simulate(blocks,genesis,"humanity",decimals)
    buckets = dict.fromkeys(SHARES,0)
    for row in model["epochs"]:
        full = split(row["scheduled_reward_units"])
        tail = split(row["partial_reward_units"])
        for k in buckets:
            buckets[k] += full[k]*row["full_reward_blocks"]+tail[k]
    check(sum(buckets.values()) == model["gross_reward_units"], "split conservation")
    return model["gross_issued_units"], buckets


def vested(total, start, cliff, end, now):
    amount(total)
    for x in (start,cliff,end,now):
        e.integer(x,0,e.MAX_BLOCKS,"vesting coordinate")
    check(start <= cliff <= end and end > start,"invalid schedule")
    return 0 if now < cliff else total*min(now-start,end-start)//(end-start)


@dataclass(frozen=True)
class Trade:
    event: str
    creator: str
    buyer_group: str
    seller_group: str
    volume: int
    fees: int
    verified: bool


def volume_awards(budget,trades,group_cap):
    """Conservative synthetic window. Preverified normalization/groups required.
    Reject duplicates; exclude self/reverse-pair trades; per creator fee ceiling.
    This is not a real-world identity or wash-trading proof.
    """
    amount(budget)
    amount(group_cap,1)
    check(len(trades)<=MAX_ENTRIES,"too many trades")
    seen=set()
    pairs=set()
    for t in trades:
        for v in (t.event,t.creator,t.buyer_group,t.seller_group):ident(v)
        amount(t.volume,1)
        amount(t.fees)
        check(type(t.verified) is bool and t.event not in seen,"invalid or replayed trade")
        seen.add(t.event)
        if t.verified:pairs.add((t.buyer_group,t.seller_group))
    weights,fees,groups={},{},{}
    for t in sorted(trades,key=lambda item:item.event):
        if not t.verified or t.buyer_group==t.seller_group or (t.seller_group,t.buyer_group) in pairs:
            continue
        key=(t.creator,t.buyer_group)
        v=min(t.volume,group_cap-groups.get(key,0))
        groups[key]=groups.get(key,0)+v
        weights[t.creator]=weights.get(t.creator,0)+v
        # A capped-out observation cannot add to the reward ceiling.
        fees[t.creator]=fees.get(t.creator,0)+(t.fees*v//t.volume)
    if not sum(weights.values()):return {}
    return {k:min(v,fees[k]) for k,v in allocate(budget,weights).items() if min(v,fees[k])>0}


@dataclass
class Study:
    genesis: int
    decimals: int=18
    ordinal: int=0
    gross: int=0
    burned: int=0
    balances: dict=field(default_factory=dict)
    seen: set=field(default_factory=set)
    finds: set=field(default_factory=set)
    volume_events: set=field(default_factory=set)
    volume_mode: str=""
    creator_window: int=0
    matching_round: int=0
    matching_events: set=field(default_factory=set)
    buyback_receipts: set=field(default_factory=set)
    vesting: dict=field(default_factory=dict)
    settled_donations: set=field(default_factory=set)
    audit: list=field(default_factory=list)

    @classmethod
    def open(cls, genesis, decimals=18, *, synthetic_funding=0):
        e.simulate(0,genesis,"humanity",decimals)
        e.integer(synthetic_funding,0,genesis,"separate fixture funding")
        return cls(genesis,decimals,gross=genesis,
                   balances={"genesis_locked":genesis-synthetic_funding,
                             "synthetic_funding":synthetic_funding})

    def assert_conservation(self):
        check(all(type(v) is int and v>=0 for v in self.balances.values()),"negative balance")
        check(sum(self.balances.values())+self.burned==self.gross<=100_000_000_000*e.model_unit(self.decimals),"supply mismatch")

    def move(self, src,dst,n):
        amount(n)
        check(src!=dst and self.balances.get(src,0)>=n,"insufficient funds or self payment")
        self.balances[src]=self.balances.get(src,0)-n
        self.balances[dst]=self.balances.get(dst,0)+n

    def burn(self,src,n):
        amount(n)
        check(self.balances.get(src,0)>=n,"insufficient burn balance")
        self.balances[src]=self.balances.get(src,0)-n
        self.burned+=n

    def event(self,event,action,*args):
        """Copy-on-write transaction fixture; duplicate event rejected."""
        ident(event)
        check(event not in self.seen,"event replay")
        check(action in ("emit","fee","fund","find","help","donate","donate_burn","vest","claim","volume","creator_window","match","buyback_burn"),"unknown action")
        s=deepcopy(self)
        getattr(s,"_"+action)(*args)
        s.seen.add(event)
        s.assert_conservation()
        changes={k:s.balances.get(k,0)-self.balances.get(k,0)
                 for k in sorted(set(s.balances)|set(self.balances))
                 if s.balances.get(k,0)!=self.balances.get(k,0)}
        s.audit.append({"event":event,"action":action,"gross_delta":s.gross-self.gross,
                        "burn_delta":s.burned-self.burned,"balance_deltas":changes})
        return s

    def _emit(self,first,last):
        e.integer(first,1,e.MAX_BLOCKS,"first")
        e.integer(last,first,e.MAX_BLOCKS,"last")
        check(first==self.ordinal+1,"emission gap or replay")
        _,old=emission_totals(self.ordinal,self.genesis,self.decimals)
        gross,new=emission_totals(last,self.genesis,self.decimals)
        for k in SHARES:
            v=new[k]-old[k]
            if k=="burn":self.burned+=v
            else:self.balances[k]=self.balances.get(k,0)+v
        self.gross,self.ordinal=gross,last

    def _fund(self,wallet,pool,n):
        # The locked Genesis-liquidity fixture is never a spendable source.
        check(wallet=="synthetic_funding","unsupported funding source")
        check(pool in ("vesting_reserve","matching_reserve","buyback_inventory") or pool.startswith("wallet:"),"unknown funding destination")
        if pool.startswith("wallet:"):ident(pool[7:])
        self.move(wallet,pool,amount(n,1))

    def _fee(self,wallet):
        ident(wallet)
        n=1000*e.model_unit(self.decimals)
        self.move("wallet:"+wallet,"community",n//2)
        self.burn("wallet:"+wallet,n-n//2)

    def _find(self,slot_id,score,participants,max_payout):
        """Synthetic already verified slot/block mapping and successful fee-paying signers.
        participants=(group, success, fee_paid); one share per group, no tx-count weight.
        """
        e.integer(slot_id,1,1000000,"slot id")
        e.integer(score,0,225,"score")
        amount(max_payout,1)
        check(score>190 and slot_id not in self.finds,"not a new qualifying find")
        check(len(participants)<=MAX_ENTRIES,"too many participants")
        eligible=set()
        for group,success,fee in participants:
            ident(group)
            check(type(success) is bool,"invalid status")
            amount(fee)
            if success and fee>0:eligible.add(group)
        self.finds.add(slot_id)
        if not eligible:return
        budget=min(self.balances.get("rarity",0),max_payout)
        for k,n in allocate(budget,{g:1 for g in eligible}).items():
            self.move("rarity","wallet:"+k,n)

    def _donate(self,wallet,n):
        """Explicit voluntary funding, no burn until settlement."""
        ident(wallet)
        self.move("wallet:"+wallet,"humanity",amount(n,1))

    def _help(self,settlement,recipient,n):
        """Final approved synthetic settlement: 90% help, 10% burn.
        Settlement ID is distinct from the ledger event ID.
        Floor burn in base units, remainder benefits the project.
        """
        ident(settlement)
        ident(recipient)
        amount(n,1)
        check(settlement not in self.settled_donations,"settlement replay")
        check(self.balances.get("humanity",0)>=n,"unfunded settlement")
        burn=n*HUMANITY_BURN_PERCENT//100
        self.move("humanity","wallet:"+recipient,n-burn)
        self.burn("humanity",burn)
        self.settled_donations.add(settlement)

    def _donate_burn(self,wallet,n):
        ident(wallet)
        self.burn("wallet:"+wallet,amount(n,1))

    def _vest(self,creator,asset,total,start,cliff,end):
        ident(creator)
        check(asset==DENOM,"only funded INPI in this ledger; other assets separate")
        check(creator not in self.vesting and len(self.vesting)<100,"duplicate or first-100 limit")
        amount(total,1)
        vested(total,start,cliff,end,start)
        self.move("vesting_reserve","vesting:"+creator,total)
        self.vesting[creator]=(total,start,cliff,end,0)

    def _claim(self,creator,now):
        ident(creator)
        check(creator in self.vesting,"unknown grant")
        total,start,cliff,end,paid=self.vesting[creator]
        n=vested(total,start,cliff,end,now)-paid
        check(n>0,"nothing newly vested")
        self.move("vesting:"+creator,"wallet:"+creator,n)
        self.vesting[creator]=(total,start,cliff,end,paid+n)

    def _volume(self,budget,trades,group_cap):
        check(self.volume_mode in ("","legacy"),"cannot mix volume settlement modes")
        self.volume_mode="legacy"
        self._apply_volume(budget,trades,group_cap)

    def _creator_window(self,end,budget,trades,group_cap):
        # Windows are emission ordinals, not an asserted live height mapping.
        check(self.volume_mode in ("","windowed"),"cannot mix volume settlement modes")
        e.integer(end,100,e.MAX_BLOCKS,"window end")
        check(end==self.creator_window+100 and end<=self.ordinal,"incomplete, skipped or repeated creator window")
        _,old=emission_totals(end-100,self.genesis,self.decimals)
        _,new=emission_totals(end,self.genesis,self.decimals)
        amount(budget)
        check(budget<=new["token_creator"]-old["token_creator"],"window issuance budget exceeded")
        self._apply_volume(budget,trades,group_cap)
        self.volume_mode="windowed"
        self.creator_window=end

    def _match(self,round_id,budget,contributions,group_cap,project_cap):
        from economy_advanced import matching
        e.integer(round_id,1,e.MAX_BLOCKS,"matching round")
        check(round_id==self.matching_round+1,"matching round gap or replay")
        amount(budget)
        check(budget<=self.balances.get("matching_reserve",0),"unfunded matching budget")
        check(not any(c.event in self.matching_events for c in contributions),"contribution replay across rounds")
        for project,n in matching(budget,contributions,group_cap,project_cap).items():
            self.move("matching_reserve","wallet:"+project,n)
        self.matching_events.update(c.event for c in contributions)
        self.matching_round=round_id

    def _buyback_burn(self,receipt,n):
        # Already acquired synthetic inventory, never executes a purchase.
        ident(receipt)
        check(receipt not in self.buyback_receipts,"buyback receipt replay")
        self.burn("buyback_inventory",amount(n,1))
        self.buyback_receipts.add(receipt)

    def _apply_volume(self,budget,trades,group_cap):
        amount(budget)
        check(budget<=self.balances.get("token_creator",0),"unfunded volume budget")
        check(not any(t.event in self.volume_events for t in trades),"trade replay across windows")
        awards=volume_awards(budget,trades,group_cap)
        for creator,n in awards.items():
            self.move("token_creator","wallet:"+creator,n)
        self.volume_events.update(t.event for t in trades)


def demo():
    u=e.model_unit(18)
    s=Study.open(100001100*u,synthetic_funding=1100*u).event("emission","emit",1,100)
    s=s.event("fund-alice","fund","synthetic_funding","wallet:alice",1000*u)
    s=s.event("fee","fee","alice")
    s=s.event("rare","find",1,195,[("alice",True,1),("alice",True,1),("bob",True,1),("failed",False,1)],10*u)
    s=s.event("voluntary","fund","synthetic_funding","wallet:donor",100*u)
    s=s.event("donation","donate","donor",100*u)
    s=s.event("help","help","settlement-1","project",100*u)
    return e.string_integers({"schema":VERSION,"status":"SYNTHETIC_OFFLINE_ONLY","denom":DENOM,
        "shares":SHARES,"humanity_settlement_burn_percent":HUMANITY_BURN_PERCENT,"gross_units":s.gross,"burned_units":s.burned,"net_units":sum(s.balances.values()),
        "balances":s.balances,"audit":s.audit,"rarity_threshold_exclusive":190,"verified_genesis_score_counts_reference": {"195":376,"200":1,"220":1},
        "note":"Not live rewards, no authorization, authenticated evidence or economic activation"})


if __name__=="__main__":
    print(json.dumps(demo(),indent=2,sort_keys=True))
