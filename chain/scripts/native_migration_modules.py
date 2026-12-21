#!/usr/bin/env python3
"""Read-only SDK export module projection; no store writes or upgrade handler."""
import argparse
from fractions import Fraction
import hashlib
import json
from pathlib import Path
import re

from native_migration_plan import plan, digest, balances
from native_migration_inventory import integer, require, unique

SCHEMA="inpinity.native-module-projection.v1"
DEFAULT_POWER_REDUCTION=10**6  # SDK v0.55.2; current app config uses default.
MAX_TOTAL_POWER=(2**63-1)//8  # CometBFT MaxTotalVotingPower.


def decimal(s):
    require(isinstance(s,str) and re.fullmatch(r"(0|[1-9][0-9]{0,77})(\.[0-9]{1,18})?",s),"invalid SDK decimal")
    return Fraction(s)


def exact(q):
    return str(q.numerator) if q.denominator==1 else f"{q.numerator}/{q.denominator}"


def project(doc,factor,decimals):
    bank=plan(doc,factor,decimals)
    state=doc["app_state"]
    staking=state["staking"]
    d=state.get("distribution",{})
    gov=state.get("gov",{})
    rows=[]
    blockers=[]
    def record(path,value,kind,scale=factor):
        n=decimal(value) if kind=="decimal" else Fraction(integer(value))
        rows.append({"path":path,"kind":kind,"before":exact(n),"projected":exact(n*scale)})
    def coins(path,values,kind):
        require(isinstance(values,list),"invalid coin list")
        seen=set()
        for c in values:
            denom=c["denom"]
            require(denom not in seen,"duplicate coin denomination")
            seen.add(denom)
            if denom=="inpi":blockers.append("existing inpi reference: "+path)
            if denom=="stake":record(path+".stake",c["amount"],kind)
    validators=staking.get("validators",[])
    require(len(validators)<=10000,"too many validators")
    bonded=0
    unbonded=0
    projected_power=0
    source_power=0
    powers=[]
    for i,v in enumerate(validators):
        path=f"staking.validators[{i}]"
        n=integer(v["tokens"])
        record(path+".tokens",v["tokens"],"integer")
        if "min_self_delegation" in v:record(path+".min_self_delegation",v["min_self_delegation"],"integer")
        # Candidate keeps delegation shares unchanged, not token units.
        if "delegator_shares" in v:record(path+".delegator_shares",v["delegator_shares"],"decimal",1)
        if v["status"]=="BOND_STATUS_BONDED":
            bonded+=n
            old=n//DEFAULT_POWER_REDUCTION
            new=n*factor//DEFAULT_POWER_REDUCTION
            source_power+=old
            projected_power+=new
            powers.append({"validator":i,"source":str(old),"unchanged_reduction_candidate":str(new)})
        elif v["status"] in ("BOND_STATUS_UNBONDED","BOND_STATUS_UNBONDING"):unbonded+=n
        else:blockers.append("unknown validator status: "+path)
    for i,r in enumerate(staking.get("delegations",[])):
        record(f"staking.delegations[{i}].shares",r["shares"],"decimal",1)
    for i,r in enumerate(staking.get("unbonding_delegations",[])):
        for j,e in enumerate(r["entries"]):
            p=f"staking.unbonding_delegations[{i}].entries[{j}]"
            record(p+".initial_balance",e["initial_balance"],"integer")
            record(p+".balance",e["balance"],"integer")
            unbonded+=integer(e["balance"])
    for i,r in enumerate(staking.get("redelegations",[])):
        for j,e in enumerate(r["entries"]):
            p=f"staking.redelegations[{i}].entries[{j}]"
            record(p+".initial_balance",e["initial_balance"],"integer")
            record(p+".shares_dst",e["shares_dst"],"decimal",1)
    fee=staking["params"].get("key_rotation_fee")
    if fee is not None:coins("staking.params.key_rotation_fee",[fee],"integer")
    # Distribution ratios are per token-stake, so same-factor token and
    # reward conversion preserves the ratio. This is a projection, not an
    # assertion about SDK F1 rounding or historical/slash invariants.
    coins("distribution.fee_pool.community_pool",d.get("fee_pool",{}).get("community_pool",[]),"decimal")
    for group,nested,field in (("outstanding_rewards",None,"outstanding_rewards"),
        ("validator_accumulated_commissions","accumulated","commission"),
        ("validator_current_rewards","rewards","rewards")):
        for i,r in enumerate(d.get(group,[])):
            obj=r if nested is None else r.get(nested,{})
            if field not in obj:blockers.append("unrecognized distribution record: "+group)
            else:coins(f"distribution.{group}[{i}].{field}",obj[field],"decimal")
    for i,r in enumerate(d.get("validator_historical_rewards",[])):
        ratios=r.get("rewards",{}).get("cumulative_reward_ratio")
        if ratios is None:blockers.append("unrecognized historical reward record")
        else:
            for c in ratios:
                if c["denom"]=="stake":record(f"distribution.historical[{i}].ratio",c["amount"],"decimal",1)
                elif c["denom"]=="inpi":blockers.append("existing INPI reward ratio")
    for i,r in enumerate(d.get("delegator_starting_infos",[])):
        info=r.get("starting_info",{})
        if "stake" in info:record(f"distribution.starting[{i}].stake",info["stake"],"decimal")
        else:blockers.append("unrecognized delegator starting info")
    params=gov.get("params",{})
    for k in ("min_deposit","expedited_min_deposit"):coins("gov.params."+k,params.get(k,[]),"integer")
    for group,field in (("deposits","amount"),("proposals","total_deposit")):
        for i,r in enumerate(gov.get(group,[])):coins(f"gov.{group}[{i}].{field}",r.get(field,[]),"integer")
    # Check source pool balances when module-account addresses are present.
    accounts={}
    for a in state.get("auth",{}).get("accounts",[]):
        if a.get("@type")=="/cosmos.auth.v1beta1.ModuleAccount":
            name=a["name"]
            require(name not in accounts,"duplicate module name")
            accounts[name]=a["base_account"]["address"]
    source=balances(doc)
    pools={}
    for name,want in (("bonded_tokens_pool",bonded),("not_bonded_tokens_pool",unbonded)):
        got=source.get(accounts.get(name),{}).get("stake",0) if name in accounts else None
        pools[name]={"expected_source":str(want),"observed_source":None if got is None else str(got),
                     "projected_expected":str(want*factor),"matches":None if got is None else got==want}
        if got is None or got!=want:blockers.append("source staking pool not reconciled: "+name)
    if not validators:blockers.append("no exported validators: genesis is not committed staking state")
    if projected_power>MAX_TOTAL_POWER:blockers.append("projected voting power exceeds CometBFT limit at unchanged reduction")
    blockers.extend(["power reduction and staking indexes need coordinated verification",
        "distribution F1 reward claims and slash rounding not replayed",
        "opaque state, IBC, vesting, governance messages and other indexes not converted",
        "historical gross issuance, factor and display precision undecided",
        "same-chain SDK upgrade handler and post-upgrade replay not implemented"])
    return {"schema":SCHEMA,"status":"READ_ONLY_MODULE_PROJECTION","bank":bank,
        "parameter_targets":{"staking.bond_denom":"inpi","mint.mint_denom":"inpi"},
        "field_count":len(rows),"projected_fields_digest":digest(rows),"staking_pools":pools,
        "source_voting_power":str(source_power),"candidate_voting_power":str(projected_power),
        "default_power_reduction":str(DEFAULT_POWER_REDUCTION),"comet_max_total_power":str(MAX_TOTAL_POWER),
        "power_safe_at_unchanged_reduction":bool(validators) and projected_power<=MAX_TOTAL_POWER,
        "validator_power_projection":powers,"blockers":sorted(set(blockers)),"upgrade_ready":False,"state_written":False}


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--input",type=Path,required=True)
    p.add_argument("--factor",type=int,choices=(1,10**18),required=True)
    p.add_argument("--decimals",type=int,choices=(6,18),required=True)
    a=p.parse_args()
    with a.input.open("rb") as f:raw=f.read(64*1024*1024+1)
    require(len(raw)<=64*1024*1024,"oversized export")
    out=project(json.loads(raw,object_pairs_hook=unique),a.factor,a.decimals)
    out["input_sha256"]=hashlib.sha256(raw).hexdigest()
    print(json.dumps(out,indent=2,sort_keys=True))

if __name__=="__main__":main()
