#!/usr/bin/env python3
"""Read-only compiled architecture, upgrade dependency and native migration review."""
import argparse
from pathlib import Path
import json
from block_evidence import ROOT,number,require,digest
from native_migration_inventory import unique,inspect
from native_migration_modules import project

SCHEMA="inpinity.production-readiness.v1"
PINS={"github.com/cosmos/cosmos-sdk":"v0.55.2","github.com/cometbft/cometbft":"v0.40.1",
      "github.com/cosmos/ibc-go/v11":"v11.2.0"}
REQUIRED={"auth","bank","staking","mint","distribution","gov","upgrade","pyramid","chain","ibc","transfer","interchainaccounts"}
CANDIDATES={"creator","tokenfactory","citizen","ai","subbatch","guardian","recovery","evolution","poc","evm"}
# Review dependencies, not an automatically executable upgrade schedule.
GATES={
 "preserve_identity":([],["trusted canonical genesis and current AppHash","independent backup and replay"]),
 "native_unit_decision":(["preserve_identity"],["base/display denomination and decimals","conversion factor and historic gross issuance"]),
 "native_state_upgrade":(["native_unit_decision"],["bank and staking conservation","F1 claims and rounding","power reduction and indexes","opaque IBC/authz/vesting state","coordinated upgrade/restart"]),
 "economic_activation":(["native_state_upgrade"],["approved emission and allocation policy","funded reserves and authority checks"]),
 "citizen_activation":(["native_state_upgrade"],["authenticated owner and lock semantics","escrow invariants"]),
 "creator_activation":(["citizen_activation","economic_activation"],["approved slot-claim rule","SDK message authorization","store install and replay"]),
 "tokenfactory_activation":(["creator_activation"],["namespace and supply enforcement","bank mint/burn permissions","fee and pool invariants"]),
 "external_ibc_activation":(["native_state_upgrade"],["trusted counterparty client and channel","escrow/voucher conservation","relayer/timeout/upgrade drills"]),
 "retire_scaffold":(["preserve_identity"],["review x/chain Params disposition","dependent CLI/proto/keeper audit","version-map and store migration","pre/post upgrade replay"]),
 "optional_evm":(["native_state_upgrade"],["separate ADR","execution/fee/address compatibility","replay and IBC security"]),
}

def schedule():
    pending=set(GATES);done=set();levels=[]
    while pending:
        ready=sorted(k for k in pending if set(GATES[k][0])<=done)
        require(ready,"dependency cycle")
        levels.append(ready);done.update(ready);pending.difference_update(ready)
    return levels

def compiled(doc):
    require(doc["scope"]=="disposable_compiled_app_not_live_state","not compiled observation")
    p=doc["profile"]
    require(p["schema"]=="inpinity.architecture-profile.v1","unknown profile")
    registered=p["registered_modules"];genesis=p["default_genesis_modules"];versions=p["compiled_versions"]
    require(type(registered) is list and len(registered)==len(set(registered)) and REQUIRED<=set(registered),"missing or duplicate registered modules")
    require(type(genesis) is list and len(genesis)==len(set(genesis)) and REQUIRED<=set(genesis)<=set(registered),"genesis wiring mismatch")
    require(type(versions) is dict and set(versions)<=set(registered) and versions.get("chain")==versions.get("pyramid")==1
            and all(type(v) is int and v>=0 for v in versions.values()),"module version mismatch")
    require(not set(registered)&CANDIDATES,"candidate activated: new architecture review required")
    require(p["account_prefix"]=="inpi" and p["coin_type"]==118 and p["default_bond_denom"]=="stake","unexpected compiled profile")
    require(doc["block_protocol"]==11 and all(doc["dependencies"].get(k)==v for k,v in PINS.items()),"dependency pin mismatch")
    require({"acc","bank","staking","mint","distribution","gov","upgrade","pyramid","chain","ibc","transfer"}<=set(p["verified_store_probes"]),"missing store probes")
    permissions=p["configured_module_permissions"]
    require("minter" in permissions["mint"] and set(permissions["transfer"])=={"minter","burner"} and not set(permissions)&CANDIDATES,"unexpected module permissions")
    return p

def state_review(doc,profile):
    state=doc["app_state"]
    require(set(state)==set(profile["default_genesis_modules"]),"state module set differs from compiled default Genesis")
    inventory=inspect(doc)
    projections=[]
    # These are the existing projection functions, not a new conversion.
    for factor in (1,10**18):
        result=project(doc,factor,18)
        require(result["upgrade_ready"] is False and result["state_written"] is False,"unsafe projection")
        projections.append({k:result[k] for k in ("source_voting_power","candidate_voting_power","power_safe_at_unchanged_reduction","staking_pools","blockers")}|{"factor":str(factor)})
    return {"scope":"supplied_genesis_or_export_not_live_state","state_sha256":digest(doc),
            "chain_id":inventory["chain_id"],"modules":inventory["modules"],
            "bond_denom":inventory["bond_denom"],"mint_denom":inventory["mint_denom"],
            "stake_units":inventory["stake_units"],"existing_inpi_units":inventory["existing_inpi_units"],
            "literal_denom_paths":inventory["literal_denom_paths"],"projections":projections}

def build(doc,state=None):
    p=compiled(doc)
    return {"schema":SCHEMA,"status":"REVIEW_REQUIRED_NOT_UPGRADE_AUTHORIZATION",
            "compiled_profile_sha256":digest(doc),"compiled_revision":doc["revision"],"compiled_modified":doc["modified"],
            "compiled_go":doc["go"],"dependencies":PINS,"registered_modules":p["registered_modules"],
            "compiled_versions":p["compiled_versions"],"default_genesis_modules":p["default_genesis_modules"],
            "verified_store_probes":p["verified_store_probes"],"configured_module_permissions":p["configured_module_permissions"],
            "candidate_modules_not_registered":sorted(CANDIDATES),
            "state_review":None if state is None else state_review(state,p),
            "gate_levels":schedule(),"gates":{k:{"depends_on":v[0],"required_evidence":v[1],"status":"NOT_AUTHORIZED"} for k,v in GATES.items()},
            "block_interval_target_seconds":6,"calendar_year_days":365,"blocks_per_model_year":5256000,
            "genesis_root_reference":ROOT,"compiled_profile_is_live":False,"upgrade_ready":False,
            "state_written":False,"consensus_changed":False,"scaffold_removal_authorized":False}

def load(path):
    with path.open("rb") as f:raw=f.read(64*1024*1024+1)
    require(len(raw)<=64*1024*1024,"oversized document")
    return json.loads(raw,object_pairs_hook=unique)

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--compiled",type=Path,required=True);p.add_argument("--state",type=Path)
    a=p.parse_args()
    print(json.dumps(build(load(a.compiled),load(a.state) if a.state else None),indent=2,sort_keys=True))

if __name__=="__main__":main()
