#!/usr/bin/env python3
"""Offline external witness study. Never constructs payments or broadcasts."""
import argparse
from copy import deepcopy
from dataclasses import dataclass, field
import json
from pathlib import Path

import recovery_checkpoint as checkpoint
from block_evidence import require
from native_migration_inventory import unique
import witness_bitcoin as btc
import witness_ethereum as eth
import witness_batch as batch_study

SCHEMA="inpinity.external-witness.study.v1"
RETRY=21600
MAX_ATTEMPTS=5
NETWORKS=("bitcoin","ethereum")

def target(directory,expect):
    # Use the same fully reverified checkpoint target as the Guardian adapter.
    from guardian_attestation import verified_target
    t=verified_target(directory,expect)
    return dict(t,schema=SCHEMA,bitcoin_op_return_script=btc.op_return(expect).hex(),
                ethereum=eth.specification(),broadcast=False)

def combined(b,e):
    require(b in ("pending","confirmed","delayed","failed") and e in ("pending","finalized","delayed","failed"),"invalid statuses")
    if b=="confirmed" and e=="finalized":return "double-anchored"
    if b=="confirmed":return "single-anchored-btc"
    if e=="finalized":return "single-anchored-eth"
    if b==e=="failed":return "failed"
    if "delayed" in (b,e):return "delayed"
    return "pending"

@dataclass
class Lane:
    attempts:int=0
    last:int=0
    success:bool=False
    tx:str=""
    observed_at:int=0

@dataclass
class Journal:
    checkpoint_pin:str
    created:int
    now:int
    lanes:dict=field(default_factory=lambda:{n:Lane() for n in NETWORKS})
    events:dict=field(default_factory=dict)
    head:str=""

    @classmethod
    def open(cls,pin,created):
        btc.hexbytes(pin,32)
        require(type(created) is int and 0<created<2**63-10*RETRY,"invalid time")
        j=cls(pin,created,created)
        j.head=checkpoint.pin({"schema":SCHEMA,"checkpoint":pin,"created":created})
        return j

    def apply(self,event):
        """Synthetic scheduler journal; no actual submissions, observations or finality.
        A success fixture is not accepted by either production proof adapter.
        Exact event replay is idempotent, changed replay rejected.
        """
        require(set(event)=={"id","at","network","kind","tx"},"unknown event fields")
        key=event["id"];btc.hexbytes(key,32)
        raw=checkpoint.canonical(event)
        if key in self.events:
            require(self.events[key]==raw,"conflicting event replay")
            return self
        require(len(self.events)<10000,"journal limit")
        n=event["network"];kind=event["kind"];at=event["at"];tx=event["tx"]
        require(n in NETWORKS and type(at) is int and self.now<=at<2**63-RETRY,"invalid event order")
        btc.hexbytes(tx,32)
        j=deepcopy(self)
        lane=j.lanes[n]
        if kind=="attempt":
            require(not lane.success and lane.attempts<MAX_ATTEMPTS and
                    (not lane.attempts or at>=lane.last+RETRY),"retry not due or exhausted")
            lane.attempts+=1;lane.last=at;lane.tx=tx
        elif kind=="observed_success_fixture":
            require(lane.attempts>0 and tx==lane.tx and not lane.success,"unmatched observation")
            lane.success=True;lane.observed_at=at
        elif kind=="reorg_fixture":
            require(lane.success and lane.tx==tx,"no matching success to revoke")
            lane.success=False;lane.observed_at=at
        else:raise ValueError("unknown event kind")
        j.now=at
        j.events[key]=raw
        j.head=checkpoint.pin({"schema":SCHEMA,"previous":j.head,"event":event})
        return j

    def report(self,now):
        require(type(now) is int and self.now<=now<2**63,"invalid report time")
        statuses={}
        next_attempt={}
        for n,lane in self.lanes.items():
            due=lane.last+RETRY if lane.attempts else self.created
            if lane.success:status="confirmed" if n=="bitcoin" else "finalized"
            elif lane.attempts==MAX_ATTEMPTS and now>=due:status="failed"
            elif now>=self.created+RETRY:status="delayed"
            else:status="pending"
            statuses[n]=status
            next_attempt[n]=None if lane.success or lane.attempts==MAX_ATTEMPTS else max(due,now)
        return {"schema":SCHEMA,"mode":"SYNTHETIC_SCHEDULER_ONLY","checkpoint_sha256":self.checkpoint_pin,
                "statuses":statuses,"overall":combined(statuses["bitcoin"],statuses["ethereum"]),
                "attempts":{n:l.attempts for n,l in self.lanes.items()},"next_attempt_not_before":next_attempt,
                "head":self.head,"events":len(self.events),"broadcast":False,"consensus_changed":False}

def replay(pin,created,events,expected_head):
    j=Journal.open(pin,created)
    require(type(events) is list and len(events)<=10000,"invalid journal")
    for event in events:j=j.apply(event)
    require(j.head==expected_head,"journal head mismatch")
    return j

def demo(pin):
    j=Journal.open(pin,100)
    for i,n,k,at in [(1,"bitcoin","attempt",100),(2,"ethereum","attempt",100),
                     (3,"bitcoin","observed_success_fixture",200),(4,"ethereum","observed_success_fixture",300)]:
        j=j.apply({"id":f"{i:064x}","at":at,"network":n,"kind":k,"tx":"a"*64 if n=="bitcoin" else "b"*64})
    before=j.report(300)
    j=j.apply({"id":f"{5:064x}","at":400,"network":"bitcoin","kind":"reorg_fixture","tx":"a"*64})
    events=[json.loads(raw) for raw in j.events.values()]
    restored=replay(pin,100,events,j.head)
    require(restored.report(400)==j.report(400),"journal replay mismatch")
    return {"before":before,"after_reorg":j.report(400),"batch_example":batch_study.demo(pin),"journal":{"checkpoint_sha256":pin,"created":100,
            "events":events,"head":j.head},"replay_verified":True}

def simulation(interval=6,batch=144,btc_sats=2000,eth_wei=1000000000000000):
    require(type(interval) is int and 1<=interval<=60 and type(batch) is int and 1<=batch<=10000,"invalid simulation")
    for n in (btc_sats,eth_wei):require(type(n) is int and 0<=n<=10**24,"invalid fee assumption")
    rows=[]
    for years in (4,20,250,1000):
        blocks=years*365*86400//interval
        count=blocks//1000
        grouped=count//batch # completed batches only
        rows.append({"years":years,"blocks":blocks,"checkpoints":count,
                     "raw_hash_bytes":count*32,"direct_transactions_per_network":count,
                     "grouped_transactions_per_network":grouped,"unanchored_tail_checkpoints":count%batch,
                     "direct_btc_fee_sats":str(count*btc_sats),"grouped_btc_fee_sats":str(grouped*btc_sats),
                     "direct_eth_fee_wei":str(count*eth_wei),"grouped_eth_fee_wei":str(grouped*eth_wei)})
    return {"schema":SCHEMA,"status":"HYPOTHETICAL_FEES_NOT_MARKET_QUOTES","interval_seconds":interval,
            "batch_size":batch,"batch_interval_seconds":batch*1000*interval,
            "bitcoin_fee_sats_per_transaction":str(btc_sats),"ethereum_fee_wei_per_transaction":str(eth_wei),
            "rows":rows,"batch_policy_active":False}

def load(path):
    return json.loads(checkpoint.read(path,32*1024*1024),object_pairs_hook=unique)

def main():
    p=argparse.ArgumentParser(description=__doc__)
    sub=p.add_subparsers(dest="action",required=True)
    t=sub.add_parser("prepare")
    t.add_argument("--directory",type=Path,required=True);t.add_argument("--expect",required=True)
    b=sub.add_parser("bitcoin-proof")
    b.add_argument("--proof",type=Path,required=True);b.add_argument("--expect",required=True)
    b.add_argument("--trusted-tip",required=True);b.add_argument("--network",choices=("bitcoin-mainnet","bitcoin-regtest-fixture"),required=True)
    e=sub.add_parser("ethereum-proof")
    e.add_argument("--proof",type=Path,required=True);e.add_argument("--expect",required=True)
    e.add_argument("--chain-id",type=int,required=True);e.add_argument("--contract",required=True);e.add_argument("--beacon-trust-root",required=True)
    d=sub.add_parser("demo");d.add_argument("--expect",required=True)
    j=sub.add_parser("journal-verify");j.add_argument("--journal",type=Path,required=True);j.add_argument("--expect-head",required=True);j.add_argument("--now",type=int,required=True)
    s=sub.add_parser("simulate");s.add_argument("--interval",type=int,default=6);s.add_argument("--batch",type=int,default=144)
    s.add_argument("--btc-sats",type=int,default=2000);s.add_argument("--eth-wei",type=int,default=10**15)
    a=p.parse_args()
    if a.action=="prepare":r=target(a.directory,a.expect)
    elif a.action=="bitcoin-proof":r=btc.verify(load(a.proof),a.expect,trusted_tip=a.trusted_tip,network=a.network)
    elif a.action=="ethereum-proof":r=eth.inspect(load(a.proof),a.expect,chain_id=a.chain_id,contract=a.contract,beacon_trust_root=a.beacon_trust_root)
    elif a.action=="demo":r=demo(a.expect)
    elif a.action=="journal-verify":
        d=load(a.journal)
        require(d["head"]==a.expect_head,"journal head differs from pin")
        r=replay(d["checkpoint_sha256"],d["created"],d["events"],a.expect_head).report(a.now)
    else:r=simulation(a.interval,a.batch,a.btc_sats,a.eth_wei)
    print(json.dumps(r,indent=2,sort_keys=True))
if __name__=="__main__":main()
