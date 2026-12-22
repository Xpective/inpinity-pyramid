#!/usr/bin/env python3
"""Materialized in-memory native migration draft, never a runnable Genesis.
Only the explicitly known JSON fields are transformed. SDK import/replay,
opaque state and historical issuance remain release blockers."""
import argparse
from copy import deepcopy
from fractions import Fraction
import json
from pathlib import Path
import base64
from block_evidence import ROOT,digest,require
from native_migration_inventory import inspect,integer,unique
from native_migration_modules import decimal,MAX_TOTAL_POWER
from native_migration_plan import balances,normalize

SCHEMA="inpinity.native-migration-draft.v1"
TARGET="uinpi"
FACTORS=(10**12,10**18)
CAP=10**29

def draft(source,factor):
    require(type(factor) is int and factor in FACTORS,"explicit supported conversion factor")
    inv=inspect(source);require(inv["bond_denom"]==inv["mint_denom"]=="stake" and inv["bank_supply_declared"],"source profile")
    require(inv["existing_inpi_units"]=="0","existing inpi")
    state=source["app_state"]
    root=base64.b64decode(state["pyramid"]["genesis_slot_root"],validate=True).hex()
    require(root==ROOT,"Genesis root")
    old=balances(source)
    require(not any(TARGET in v or "inpi" in v for v in old.values()),"target denomination collision")
    copied=deepcopy(source);s=copied["app_state"];changes=[]
    def change(obj,key,path,value):
        if obj[key]!=value:
            changes.append({"path":path,"before":obj[key],"after":value});obj[key]=value
    def scale(obj,key,path,is_decimal=False):
        if is_decimal:
            q=decimal(obj[key])*factor*10**18
            require(q.denominator==1 and 0<=q<2**256,"decimal conversion overflow")
            v=str(q.numerator//10**18)+"."+str(q.numerator%10**18).zfill(18)
        else:
            amount=integer(obj[key])*factor
            require(amount<2**256,"coin overflow");v=str(amount)
        change(obj,key,path,v)
    def coins(items,path,dec=False,ratio=False):
        require(type(items) is list,"coin list")
        seen=set()
        for i,c in enumerate(items):
            den=c["denom"];require(den not in seen and den not in ("inpi",TARGET),"denom collision")
            seen.add(den)
            if den=="stake":
                change(c,"denom",f"{path}[{i}].denom",TARGET)
                if not ratio:scale(c,"amount",f"{path}[{i}].amount",dec)
    for i,b in enumerate(s["bank"]["balances"]):coins(b["coins"],f"bank.balances[{i}].coins")
    coins(s["bank"]["supply"],"bank.supply")
    metadata=s["bank"].get("denom_metadata",[])
    for m in metadata:
        require(m["base"] not in (TARGET,"inpi") and all(x["denom"] not in (TARGET,"inpi") and not set(x.get("aliases",[])).intersection({TARGET,"inpi"}) for x in m["denom_units"]),"metadata collision")
    s["bank"]["denom_metadata"]=[m for m in metadata if m["base"]!="stake"]+[{"base":TARGET,"display":"inpi","name":"Inpinity candidate","symbol":"INPI","description":"Draft migration only","uri":"","uri_hash":"",
        "denom_units":[{"denom":TARGET,"exponent":0,"aliases":[]},{"denom":"inpi","exponent":18,"aliases":[]}]}]
    staking=s["staking"];mint=s["mint"];gov=s.get("gov",{});dist=s.get("distribution",{})
    change(staking["params"],"bond_denom","staking.params.bond_denom",TARGET)
    if staking["params"].get("key_rotation_fee"):coins([staking["params"]["key_rotation_fee"]],"staking.params.key_rotation_fee")
    change(mint["params"],"mint_denom","mint.params.mint_denom",TARGET)
    # Annual provisions are amounts; inflation/rates are dimensionless.
    if "annual_provisions" in mint.get("minter",{}):scale(mint["minter"],"annual_provisions","mint.minter.annual_provisions",True)
    powers=[];bonded=0;not_bonded=0
    for i,v in enumerate(staking.get("validators",[])):
        before=integer(v["tokens"]);status=v["status"]
        require(status in ("BOND_STATUS_BONDED","BOND_STATUS_UNBONDED","BOND_STATUS_UNBONDING"),"validator status")
        scale(v,"tokens",f"staking.validators[{i}].tokens")
        if "min_self_delegation" in v:scale(v,"min_self_delegation",f"staking.validators[{i}].min_self_delegation")
        if status=="BOND_STATUS_BONDED":
            bonded+=before
            powers.append({"validator":v.get("operator_address",str(i)),"source":str(before//10**6),"target":str(before*factor//10**18)})
        else:not_bonded+=before
    for i,u in enumerate(staking.get("unbonding_delegations",[])):
        for j,x in enumerate(u["entries"]):
            not_bonded+=integer(x["balance"])
            for key in ("initial_balance","balance"):scale(x,key,f"staking.unbonding_delegations[{i}].entries[{j}].{key}")
    for i,u in enumerate(staking.get("redelegations",[])):
        for j,x in enumerate(u["entries"]):scale(x,"initial_balance",f"staking.redelegations[{i}].entries[{j}].initial_balance")
    coins(dist.get("fee_pool",{}).get("community_pool",[]),"distribution.community_pool",True)
    for group,nested,field in (("outstanding_rewards",None,"outstanding_rewards"),
      ("validator_accumulated_commissions","accumulated","commission"),("validator_current_rewards","rewards","rewards"),
      ("validator_historical_rewards","rewards","cumulative_reward_ratio")):
        for i,x in enumerate(dist.get(group,[])):
            obj=x if nested is None else x[nested]
            coins(obj[field],f"distribution.{group}[{i}].{field}",True,group=="validator_historical_rewards")
    for i,x in enumerate(dist.get("delegator_starting_infos",[])):
        scale(x["starting_info"],"stake",f"distribution.delegator_starting_infos[{i}].starting_info.stake",True)
    for k in ("min_deposit","expedited_min_deposit"):coins(gov.get("params",{}).get(k,[]),"gov.params."+k)
    for group,k in (("deposits","amount"),("proposals","total_deposit")):
        for i,x in enumerate(gov.get(group,[])):coins(x.get(k,[]),f"gov.{group}[{i}].{k}")
    after=balances(copied)
    expected={a:{**{k:v for k,v in c.items() if k!="stake"},**({TARGET:c["stake"]*factor} if c.get("stake") else {})} for a,c in old.items()}
    require(normalize(after)==normalize(expected),"per-owner migration mismatch")
    new_inv=inspect(copied)
    supply=sum(x.get(TARGET,0) for x in after.values())
    require(supply==int(inv["stake_units"])*factor<=CAP and new_inv["stake_units"]=="0","supply mismatch")
    modules={a["name"]:a["base_account"]["address"] for a in s["auth"]["accounts"] if a.get("@type")=="/cosmos.auth.v1beta1.ModuleAccount"}
    pools={}
    for name,value in (("bonded_tokens_pool",bonded),("not_bonded_tokens_pool",not_bonded)):
        got=after.get(modules.get(name),{}).get(TARGET,0)
        pools[name]={"expected":str(value*factor),"observed":str(got),"matches":name in modules and got==value*factor}
    require(s["pyramid"]==state["pyramid"] and copied["chain_id"]==source["chain_id"],"identity changed")
    residual=[]
    def scan(value,path):
        if isinstance(value,dict):
            for k,v in value.items():scan(v,path+"."+k)
        elif isinstance(value,list):
            for i,v in enumerate(value):scan(v,path+f"[{i}]")
        elif value=="stake":residual.append(path)
    scan(s,"app_state")
    target_power=sum(int(x["target"]) for x in powers)
    blockers=["source unit interpretation and target factor require explicit approval","historical gross issuance not reconstructed",
              "SDK import, same-chain store/index migration and F1 replay not performed",
              "opaque Any, IBC escrow/traces, fee grants, vesting and governance messages require semantic migration",
              "authenticated governance activation and independent recovery rehearsal required"]
    if residual:blockers.append("unconverted literal stake references")
    if not powers or not all(v["matches"] for v in pools.values()):blockers.append("staking pools or validators not reconciled")
    if any(x["source"]!=x["target"] for x in powers):blockers.append("validator power would change")
    if target_power>MAX_TOTAL_POWER:blockers.append("CometBFT power limit exceeded")
    body={"schema":SCHEMA,"network":source["chain_id"],"genesis_root":ROOT,"source_state_sha256":digest(source),
          "draft_state_sha256":digest(copied),"source_denom":"stake","target_denom":TARGET,"display_decimals":18,
          "factor":str(factor),"source_precision_assumption":6 if factor==10**12 else 0,
          "source_supply":inv["stake_units"],"target_supply":str(supply),"bank_owner_reconciled":True,
          "staking_pools":pools,"validator_powers":powers,"power_preserved":bool(powers) and all(x["source"]==x["target"] for x in powers),
          "target_total_power":str(target_power),"remaining_stake_paths":residual,"changed_fields":len(changes),
          "changes_sha256":digest(changes),"blockers":blockers,"sdk_import_verified":False,
          "live_state_written":False,"upgrade_authorized":False}
    return copied,{"body":body,"report_sha256":digest(body)}

def load(path):
    with path.open("rb") as f:raw=f.read(64*1024*1024+1)
    require(len(raw)<=64*1024*1024,"oversized state")
    return json.loads(raw,object_pairs_hook=unique)

if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--input",type=Path,required=True)
    p.add_argument("--factor",type=int,choices=FACTORS,required=True)
    a=p.parse_args();_,report=draft(load(a.input),a.factor);print(json.dumps(report,indent=2,sort_keys=True))
