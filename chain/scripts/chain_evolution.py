#!/usr/bin/env python3
"""Pinned, read-only chain evolution reports. Not the AI's learning engine."""
import argparse
from collections import Counter
import json
import os
from pathlib import Path
import tempfile

import block_evidence as b
import event_index as index
import rarity_lab as rarity
import contribution_review as contributions
import economy_advanced as economy
import witness_external as witness
from native_migration_inventory import unique

SCHEMA="inpinity.chain-evolution.study.v1"
INTERVAL=1000

def load(path,limit=8_000_000):
    with path.open("rb") as f:raw=f.read(limit+1)
    b.require(len(raw)<=limit,"input too large")
    return json.loads(raw,object_pairs_hook=unique)

def window(path,height,expected,parent_window=None):
    b.require(type(height) is int and INTERVAL<=height<2**63 and height%INTERVAL==0,"not a report boundary")
    b.require(b.hash32(expected)==expected,"journal pin required")
    db=index.open_read(path)
    try:
        db.execute("BEGIN")
        p,first,last,count,head=index.audit_db(db,expected)
        b.require(p["network"]==b.NETWORK and last is not None and last["height"]>=height,"boundary not yet indexed")
        start=height-INTERVAL+1
        if parent_window is not None:
            b.require(parent_window["end"]==height-INTERVAL and parent_window["profile"]==p,"parent window mismatch")
            prior=db.execute("SELECT head FROM journal WHERE height=?",(height-INTERVAL,)).fetchone()
            b.require(prior is not None and prior[0]==parent_window["window_end_head"],"parent journal history differs")
        rows=db.execute("SELECT height,body,head FROM journal WHERE height>=? AND height<=? ORDER BY height",(start,height))
        txs=failed=event_blocks=0;types=Counter();observed=0;first_seen=None;last_head=None
        for h,body,stored in rows:
            r=json.loads(body,object_pairs_hook=unique)
            if first_seen is None:first_seen=h
            observed+=1;last_head=stored
            txs+=len(r["transactions"]);failed+=sum(t["code"]!=0 for t in r["transactions"])
            if r["block_events"] is not None:
                event_blocks+=1
                for evs in r["block_events"].values():types.update(e["type"] for e in evs)
                for t in r["transactions"]:types.update(e["type"] for e in t["events"] or [])
        b.require(observed>0,"requested window absent")
        return {"profile":p,"start":start,"end":height,"observed_blocks":observed,"first_observed":first_seen,
                "missing_blocks":INTERVAL-observed,"complete":observed==INTERVAL,"transactions":txs,"failed":failed,
                "event_metadata_blocks":event_blocks,"event_types":dict(sorted(types.items())),
                "window_end_head":last_head,"audited_journal_head":head,"independent_chain_trust":False}
    finally:db.close()

def contribution_report(doc):
    r=contributions.replay(doc)
    # Keep domain counts separate: no aggregate PoC score or voting power.
    totals={d:{"accepted":0,"fresh":0,"milestones":0} for d in contributions.DOMAINS}
    for profile in r["profiles"].values():
        for domain,counts in profile.items():
            for k,n in counts.items():totals[domain][k]+=n
    return {"source":"unverified_review_fixture","report_sha256":r["report_sha256"],"domains":totals,
            "simulated_bounty_approved":r["simulated"]["approved"],"identity_authenticated":False,
            "poc_multiplier":None,"validator_power_changed":False}

def verify(doc,expected):
    b.require(b.hash32(expected)==expected and set(doc)=={"body","report_sha256"},"invalid report envelope")
    body=doc["body"]
    b.require(body["schema"]==SCHEMA and body["genesis_root"]==b.ROOT and
              b.digest(body)==expected==doc["report_sha256"],"report pin mismatch")
    b.require(all(body[k] is False for k in ("consensus_changed","genesis_changed","reward_reserved","policy_activated")),"unsafe report")
    return body

def build(path,height,head,census,contribution,weights,previous=None,previous_pin=None):
    prior=None;parent_window=None
    if previous is not None:
        p=verify(previous,previous_pin)
        b.require(p["height"]+INTERVAL==height,"report lineage mismatch")
        parent_window=p["window"];prior=previous_pin
    else:b.require(previous_pin is None,"missing parent report")
    observed=window(path,height,head,parent_window)
    if parent_window is not None:
        b.require(parent_window["profile"]==observed["profile"],"report profile mismatch")
    lab=rarity.compare(census,weights)
    poc=contribution_report(contribution)
    fixture=economy.demo()
    body={"schema":SCHEMA,"height":height,"genesis_root":b.ROOT,"previous_report":prior,
          "window":observed,"rarity_lab":lab,"rarity_census_sha256":b.digest(census),
          "contribution":poc,"economy":{"source":"synthetic_offline_only","gross_units":fixture["gross_units"],
                "burned_units":fixture["burned_units"],"balances":fixture["balances"],
                "live_pool_growth":None,"live_creator_slot_count":None},
          "long_horizon":witness.simulation(),"consensus_changed":False,"genesis_changed":False,
          "reward_reserved":False,"policy_activated":False,
          "recommendations":(["complete_missing_block_window"] if not observed["complete"] else [])+
                ["authenticate_contribution_sources","compare_rarity_candidate_without_activation",
                 "obtain_independent_external_witness_proofs","verify_live_creator_and_pool_state"]}
    # JSON object keys must have one canonical representation before hashing.
    body=json.loads(json.dumps(body,sort_keys=True))
    return {"body":body,"report_sha256":b.digest(body)}

def publish(path,doc):
    b.require(path.parent.is_dir() and not path.exists() and not path.is_symlink(),"report path exists or missing parent")
    with tempfile.TemporaryDirectory(dir=path.parent) as tmp:
        staged=Path(tmp)/"report.json"
        staged.write_text(json.dumps(doc,indent=2,sort_keys=True)+"\n")
        os.chmod(staged,0o600)
        os.link(staged,path)

def main():
    p=argparse.ArgumentParser(description=__doc__)
    sub=p.add_subparsers(dest="action",required=True)
    c=sub.add_parser("report")
    c.add_argument("--database",type=Path,default=index.DEFAULT_DB);c.add_argument("--height",type=int,required=True);c.add_argument("--expect-head",required=True)
    c.add_argument("--rarity-census",type=Path,required=True);c.add_argument("--contributions",type=Path,required=True)
    c.add_argument("--weights",type=int,nargs=8,default=[0,3000,3000,10500,2500,500,1500,2000])
    c.add_argument("--previous",type=Path);c.add_argument("--previous-pin");c.add_argument("--output",type=Path,required=True)
    v=sub.add_parser("verify");v.add_argument("path",type=Path);v.add_argument("--expect",required=True)
    a=p.parse_args()
    if a.action=="verify":
        body=verify(load(a.path),a.expect)
        result={"report_sha256":a.expect,"height":body["height"],"verified_digest":True,"window":body["window"]}
    else:
        doc=build(a.database,a.height,a.expect_head,load(a.rarity_census),load(a.contributions),a.weights,
                  load(a.previous) if a.previous else None,a.previous_pin)
        publish(a.output,doc)
        body=doc["body"]
        result={"report_sha256":doc["report_sha256"],"height":body["height"],"window":body["window"],
                "rarity_lab":body["rarity_lab"],"contribution":body["contribution"],"recommendations":body["recommendations"]}
    print(json.dumps(result,indent=2,sort_keys=True))
if __name__=="__main__":main()
