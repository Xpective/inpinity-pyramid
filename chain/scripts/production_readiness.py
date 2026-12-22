#!/usr/bin/env python3
"""Read-only compiled architecture, upgrade dependency and native migration review."""
import argparse
from pathlib import Path
import json
import hashlib
import subprocess
from collections import defaultdict
from itertools import combinations
from block_evidence import ROOT,number,require,digest
from native_migration_inventory import unique,inspect
from native_migration_modules import project

SCHEMA="inpinity.production-readiness.v1"
PINS={"github.com/cosmos/cosmos-sdk":"v0.55.2","github.com/cometbft/cometbft":"v0.40.1",
      "github.com/cosmos/ibc-go/v11":"v11.2.0"}
REQUIRED={"auth","bank","staking","mint","distribution","gov","upgrade","pyramid","chain","ibc","transfer","interchainaccounts"}
CANDIDATES={"creator","creator_fixture","tokenfactory","citizen","ai","subbatch","guardian","recovery","evolution","poc","evm","inpinity_monetary"}


def candidate_name(name):
    return name in CANDIDATES or name.startswith("inpinity_monetary_")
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
    require(not any(candidate_name(name) for name in registered),"candidate activated: new architecture review required")
    require(p["account_prefix"]=="inpi" and p["coin_type"]==118 and p["default_bond_denom"]=="stake","unexpected compiled profile")
    require(doc["block_protocol"]==11 and all(doc["dependencies"].get(k)==v for k,v in PINS.items()),"dependency pin mismatch")
    require({"acc","bank","staking","mint","distribution","gov","upgrade","pyramid","chain","ibc","transfer"}<=set(p["verified_store_probes"]),"missing store probes")
    permissions=p["configured_module_permissions"]
    require("minter" in permissions["mint"] and set(permissions["transfer"])=={"minter","burner"}
            and not any(candidate_name(name) for name in permissions),"unexpected module permissions")
    require(not any(candidate_name(name) for name in p["verified_store_probes"]),"candidate store probe: new architecture review required")
    return p

def state_module_coverage(state,profile,consensus=None):
    expected=set(profile["default_genesis_modules"])
    actual=set(state)
    # SDK ExportGenesis omits registered stateless modules with version zero.
    # Only known stateless names are allowed; consensus is separately exported.
    optional={k for k in ("runtime","06-solomachine","07-tendermint")
              if profile["compiled_versions"].get(k)==0}
    missing=expected-actual
    if "consensus" in missing:
        require(profile["compiled_versions"].get("consensus")==1 and isinstance(consensus,dict)
                and isinstance(consensus.get("block"),dict) and bool(consensus["block"]),
                "missing separately exported consensus parameters")
        optional.add("consensus")
    require(not actual-expected and missing<=optional,
            "state module coverage mismatch: missing="+str(sorted(missing))+" extra="+str(sorted(actual-expected)))
    return sorted(missing)

def state_review(doc,profile):
    state=doc["app_state"]
    modern=doc.get("consensus",{}).get("params")
    legacy=doc.get("consensus_params")
    require(not modern or not legacy or modern==legacy,"conflicting consensus parameters")
    omitted=state_module_coverage(state,profile,modern or legacy)
    inventory=inspect(doc)
    projections=[]
    # These are the existing projection functions, not a new conversion.
    for factor in (1,10**18):
        result=project(doc,factor,18)
        require(result["upgrade_ready"] is False and result["state_written"] is False,"unsafe projection")
        projections.append({k:result[k] for k in ("source_voting_power","candidate_voting_power","power_safe_at_unchanged_reduction","staking_pools","blockers")}|{"factor":str(factor)})
    return {"scope":"supplied_genesis_or_export_not_live_state","state_sha256":digest(doc),
            "chain_id":inventory["chain_id"],"modules":inventory["modules"],"omitted_stateless_default_modules":[k for k in omitted if k!="consensus"],
            "consensus_parameters_external_to_app_state":"consensus" in omitted,
            "bond_denom":inventory["bond_denom"],"mint_denom":inventory["mint_denom"],
            "stake_units":inventory["stake_units"],"existing_inpi_units":inventory["existing_inpi_units"],
            "literal_denom_paths":inventory["literal_denom_paths"],"projections":projections}

def outage_matrix(weights):
    # Enumerate small sets of unavailable signers, not Byzantine attacks.
    require(type(weights) in (tuple,list) and 1<=len(weights)<=12
            and all(type(w) is int and w>0 for w in weights),"invalid outage weights")
    total=sum(weights);quorum=2*total//3+1
    rows=[]
    for n in range(len(weights)+1):
        for offline in combinations(range(len(weights)),n):
            active=total-sum(weights[i] for i in offline)
            rows.append({"offline":list(offline),"active_power":active,"quorum_possible":active>=quorum})
    return {"weights":list(weights),"total_power":total,"required_power":quorum,
            "scenarios":rows,"liveness_guaranteed":False,"consensus_changed":False}

def source_inventory(doc):
    root=Path(__file__).resolve().parents[2]
    def git(*args):
        return subprocess.check_output(["git",*args],cwd=root,timeout=30)
    revision=git("rev-parse","HEAD").decode().strip()
    clean=not git("status","--porcelain","--untracked-files=no").strip()
    files=git("ls-files","-z","chain/app","chain/x","chain/proto","chain/cmd/chaind").decode().split(chr(0))
    groups=defaultdict(list);references=[];hashes={}
    for rel in sorted(filter(None,files)):
        path=root/rel
        require(path.is_file() and not path.is_symlink(),"missing or linked tracked source")
        if path.suffix not in (".go",".proto"):continue
        raw=path.read_bytes()
        require(len(raw)<=32*1024*1024,"oversized source")
        hashes[rel]=hashlib.sha256(raw).hexdigest()
        parts=Path(rel).parts
        group=parts[2] if parts[1]=="x" else parts[1]
        groups[group].append(rel)
        if b"/chain/x/chain/" in raw or b"inpinity.chain.v1" in raw or b"ChainKeeper" in raw or b"chainmoduletypes" in raw:
            references.append(rel)
    return {"checkout":revision,"tracked_checkout_clean":clean,
            "compiled_revision_matches_clean_checkout":clean and doc["revision"]==revision and doc["modified"]=="false",
            "tracked_source_count":len(hashes),"source_digest":digest(hashes),
            "groups":{k:{"files":len(v),"tests":sum(p.endswith("_test.go") for p in v)} for k,v in sorted(groups.items())},
            "scaffold_reference_candidates":references,
            "scope":"tracked Go/proto text candidates; not a complete semantic dependency analysis"}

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
            "outage_examples":[outage_matrix([100]*4),outage_matrix([80,80,80,120])],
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
    p.add_argument("--source-inventory",action="store_true")
    a=p.parse_args()
    doc=load(a.compiled)
    out=build(doc,load(a.state) if a.state else None)
    if a.source_inventory:out["source_inventory"]=source_inventory(doc)
    print(json.dumps(out,indent=2,sort_keys=True))

if __name__=="__main__":main()
