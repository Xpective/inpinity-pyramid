#!/usr/bin/env python3
"""Read-only inventory of an SDK export/genesis. Never rewrites state."""
import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import re

SCHEMA="inpinity.native-migration-inventory.v1"

def require(ok,msg):
    if not ok: raise ValueError(msg)

def unique(pairs):
    out={}
    for k,v in pairs:
        require(k not in out,"duplicate JSON key")
        out[k]=v
    return out

def integer(s):
    require(isinstance(s,str) and re.fullmatch(r"0|[1-9][0-9]{0,77}",s),"invalid coin amount")
    return int(s)

def inspect(doc):
    state=doc["app_state"]
    require(isinstance(state,dict),"missing app state")
    bank=state["bank"]
    totals=Counter()
    owners=set()
    for b in bank["balances"]:
        owner=b["address"]
        require(isinstance(owner,str) and owner and owner not in owners,"duplicate bank owner")
        owners.add(owner)
        seen=set()
        for c in b["coins"]:
            denom=c["denom"]
            require(denom not in seen,"duplicate account denom")
            seen.add(denom)
            totals[denom]+=integer(c["amount"])
    declared={}
    for c in bank.get("supply",[]):
        require(c["denom"] not in declared,"duplicate supply denomination")
        declared[c["denom"]]=integer(c["amount"])
    require(not declared or {k:v for k,v in totals.items() if v}=={k:v for k,v in declared.items() if v},"bank supply mismatch")
    hits=Counter()
    def scan(value,path):
        if isinstance(value,dict):
            for k,v in value.items():
                scan(v,path+(k,))
                if k in ("stake","inpi"):hits[".".join(path+("<denom-key>",))]+=1
        elif isinstance(value,list):
            for x in value:scan(x,path+("[]",))
        elif isinstance(value,str) and value in ("stake","inpi"):
            hits[".".join(path)]+=1
    for module,data in state.items():scan(data,(module,))
    stake=totals["stake"]
    return {"schema":SCHEMA,"status":"INVENTORY_ONLY_NOT_MIGRATION",
            "chain_id":doc.get("chain_id"),"modules":sorted(state),
            "bond_denom":state["staking"]["params"]["bond_denom"],
            "mint_denom":state["mint"]["params"]["mint_denom"],
            "stake_units":str(stake),"existing_inpi_units":str(totals["inpi"]),
            "bank_owner_count":len(owners),"bank_supply_declared":bool(declared),
            "literal_denom_paths":dict(sorted(hits.items())),
            "candidate_1_to_1_base_units":str(stake),
            "candidate_1_to_10pow18_base_units":str(stake*10**18),
            "blockers":["precision and conversion not approved","inventory cannot see opaque Any/IBC data or internal indexes",
                        "bank, staking, distribution decimal claims, gov, mint, fees, authz, vesting, IBC and all module invariants need coordinated upgrade",
                        "no state writes, no exported-chain restart"]}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--input",type=Path,required=True)
    a=p.parse_args()
    with a.input.open("rb") as f:raw=f.read(64*1024*1024+1)
    require(len(raw)<=64*1024*1024,"oversized export")
    out=inspect(json.loads(raw,object_pairs_hook=unique))
    out["input_sha256"]=hashlib.sha256(raw).hexdigest()
    print(json.dumps(out,indent=2,sort_keys=True))

if __name__=="__main__":main()
