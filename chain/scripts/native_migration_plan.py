#!/usr/bin/env python3
"""Read-only bank conversion projection, not an SDK state migration."""
import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path

from native_migration_inventory import inspect, integer, require, unique

SCHEMA="inpinity.native-migration-plan.v1"


def digest(value):
    return hashlib.sha256(json.dumps(value,sort_keys=True,separators=(",",":")).encode()).hexdigest()


def balances(doc):
    return {b["address"]:{c["denom"]:integer(c["amount"]) for c in b["coins"] if integer(c["amount"])}
            for b in doc["app_state"]["bank"]["balances"]}


def normalize(rows):
    return {owner:{k:str(v) for k,v in sorted(coins.items()) if v}
            for owner,coins in sorted(rows.items()) if any(coins.values())}


def projected(doc, factor, decimals):
    inv=inspect(doc)
    require(type(factor) is int and factor in (1,10**18),"unsupported conversion factor")
    require(type(decimals) is int and decimals in (6,18),"unsupported display precision")
    require(inv["bond_denom"]==inv["mint_denom"]=="stake","unexpected source denomination")
    require(inv["bank_supply_declared"],"explicit bank supply required")
    require(bool(inv["chain_id"]),"missing chain identity")
    require(inv["existing_inpi_units"]=="0","target denomination collision")
    require(not any(m.get("base")=="inpi" for m in doc["app_state"]["bank"].get("denom_metadata",[])),
            "existing INPI metadata requires explicit reconciliation")
    before=balances(doc)
    after={}
    for owner,coins in before.items():
        dest=dict(coins)
        n=dest.pop("stake",0)*factor
        if n:dest["inpi"]=n
        after[owner]=dest
    new_supply=sum(c.get("inpi",0) for c in after.values())
    require(new_supply==int(inv["stake_units"])*factor,"projected supply mismatch")
    require(new_supply<=100_000_000_000*10**decimals,"projected INPI exceeds draft gross cap")
    return inv,before,after


def plan(doc, factor, decimals):
    inv,before,after=projected(doc,factor,decimals)
    untouched=normalize({a:{k:v for k,v in c.items() if k!="stake"} for a,c in before.items()})
    return {"schema":SCHEMA,"status":"BANK_PROJECTION_ONLY_UPGRADE_BLOCKED",
            "source_chain_id":inv["chain_id"],"source_initial_height":doc.get("initial_height"),
            "source_document_digest":digest(doc),"factor":str(factor),"display_decimals":decimals,
            "source_stake_units":inv["stake_units"],"target_inpi_units":str(int(inv["stake_units"])*factor),
            "source_bank_digest":digest(normalize(before)),"projected_bank_digest":digest(normalize(after)),
            "untouched_assets_digest":digest(untouched),
            "owners_with_stake":sum(c.get("stake",0)>0 for c in before.values()),
            "state_written":False,"upgrade_ready":False,
            "required_reviews":["bank balances and supply","staking tokens, shares, pools and indexes",
                "distribution decimals and outstanding liabilities","mint, governance, fees, authz and vesting",
                "IBC traces, escrow and opaque state","cap accounting including historic issuance",
                "same-chain coordinated handler, post-upgrade invariant checks, restart and independent replay"],
            "limitations":["does not infer factor or display precision","does not convert any SDK state",
                           "genesis input is not current state; use a trusted quiescent export for rehearsal"]}


def compare_bank(before_doc, after_doc, factor, decimals):
    """Check only the bank leg of a hypothetical conversion. No full-state approval."""
    _,_,expected=projected(before_doc,factor,decimals)
    inv=inspect(after_doc)
    require(inv["chain_id"]==before_doc["chain_id"],"chain identity changed")
    require(inv["stake_units"]=="0" and inv["bank_supply_declared"],"legacy supply or missing supply")
    require(normalize(balances(after_doc))==normalize(expected),"per-owner bank reconciliation failed")
    return {"bank_projection_match":True,"upgrade_ready":False}


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--input",type=Path,required=True)
    p.add_argument("--factor",type=int,choices=(1,10**18),required=True)
    p.add_argument("--decimals",type=int,choices=(6,18),required=True)
    args=p.parse_args()
    with args.input.open("rb") as f:raw=f.read(64*1024*1024+1)
    require(len(raw)<=64*1024*1024,"oversized export")
    doc=json.loads(raw,object_pairs_hook=unique)
    report=plan(doc,args.factor,args.decimals)
    report["input_sha256"]=hashlib.sha256(raw).hexdigest()
    print(json.dumps(report,indent=2,sort_keys=True))

if __name__=="__main__":main()
