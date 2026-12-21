#!/usr/bin/env python3
"""Read-only integration inventory and cross-domain checks, never a release authorization."""
import argparse
import base64
import gzip
import hashlib
import io
import json
from pathlib import Path

from block_evidence import ROOT, NETWORK, require, digest, number, genesis_identity, rpc_client, status_height
import production_readiness as readiness
import documentation_audit as docs
import genesis_guard as guard
import rule_window
import economy_advanced
import crosschain_coverage
import event_portable
from guardian_attestation import verified_target

SCHEMA="inpinity.master-integration.v1"
REPO=Path(__file__).resolve().parents[2]
# Existing source/test references, not claims that those tests ran here.
COMPONENTS={
    "pyramid":("sdk_registered","pyramid",["chain/app/pyramid_production_genesis_test.go","chain/app/pyramid_restore_test.go","chain/x/pyramid/merkle/multiproof_test.go"]),
    "bank":("sdk_registered","bank",["chain/app/bank_supply_test.go"]),
    "scaffold":("sdk_registered","chain",["chain/app/architecture_profile_test.go"]),
    "ibc":("sdk_registered","ibc",["chain/app/ibc.go","chain/scripts/test_integration_labs.py"]),
    "creator":("isolated_sdk_candidate","creator",["chain/app/creator_upgrade_test.go","chain/x/creator/store/store_test.go"]),
    "citizen":("isolated_sdk_candidate","citizen",["chain/app/citizen_bank_test.go","chain/x/citizen/lock/lock_test.go"]),
    "ai":("isolated_sdk_candidate","ai",["chain/app/ai_knowledge_test.go","chain/x/ai/keeper/knowledge_tx_test.go"]),
    "tokenfactory":("policy_study","tokenfactory",["chain/x/tokenfactory/policy/lifecycle_test.go"]),
    "economy":("policy_study",None,["chain/scripts/test_economy_distribution.py","chain/scripts/test_economy_advanced.py"]),
    "subbatch":("offchain_proofs","subbatch",["chain/x/subbatch/merkle/archive_test.go","chain/scripts/node_restore.py"]),
    "guardian":("offchain_attestation","guardian",["chain/offchain/guardian/guardian.go","chain/offchain/guardian/qualification_test.go"]),
    "recovery":("offchain_tools","recovery",["chain/scripts/test_recovery_witness.py","chain/scripts/test_archive_deployment.py"]),
    "evolution":("offchain_tools","evolution",["chain/scripts/test_chain_evolution.py"]),
    "poc":("policy_study","poc",["chain/scripts/test_contribution_review.py"]),
    "evm":("not_integrated","evm",[]),
}
BLOCKERS={
    "public_sdk_testnet":["independent validator operators and key custody","published testnet genesis and peer configuration","measured load, monitoring and incident rehearsal","independent snapshot/state-sync and restore drill","explicit operator authorization; native stake profile or approved INPI migration"],
    "public_inpi_testnet":["public SDK testnet requirements","18-decimal native unit contract, base/display denom and funded emission implemented and approved","coordinated native state migration and replay","candidate module permissions and economic rules independently reviewed"],
    "mainnet":["public INPI testnet acceptance","external security audit and resolved findings","independent archive availability and trusted witnesses","approved upgrades and separate mainnet Genesis/allocation; old testchain preserved","explicit governance and operator release approval"],
}

def file_refs(paths):
    out=[]
    for rel in paths:
        path=REPO/rel
        require(path.is_file() and not path.is_symlink() and path.resolve().is_relative_to(REPO),"missing source reference")
        raw=path.read_bytes()
        require(len(raw)<=4*1024*1024,"reference too large")
        out.append({"path":rel,"sha256":hashlib.sha256(raw).hexdigest()})
    return out

def matrix(compiled):
    p=readiness.compiled(compiled)
    registered=set(p["registered_modules"])
    result={}
    for name,(scope,module,paths) in COMPONENTS.items():
        active=module in registered
        require(active==(scope=="sdk_registered"),"activation drift: "+name)
        result[name]={"implementation_scope":scope,"registered_in_compiled_app":active,
                      "references":file_refs(paths),"tests_executed_by_inventory":False,
                      "live_activation_verified":False}
    return result

def verify_pyramid(state,artifacts):
    p=state["app_state"]["pyramid"]
    require(number(p["schema_version"])==1 and number(p["genesis_complete_rows"])==1000
            and number(p["genesis_slot_count"])==1000000
            and base64.b64decode(p["genesis_slot_root"],validate=True).hex()==ROOT,"Pyramid identity")
    for prefix,integer,digits in (("pi","3",artifacts.pi_digits),("phi","1",artifacts.phi_digits)):
        size=number(p[prefix+"_digits_uncompressed_length"])
        require(size in (999999,1000000) and p[prefix+"_integer_part"]==integer,"Pyramid digit descriptor")
        packed=base64.b64decode(p[prefix+"_digits_gzip"],validate=True)
        require(0<len(packed)<=2*1024*1024,"compressed bound")
        with gzip.GzipFile(fileobj=io.BytesIO(packed)) as stream:raw=stream.read(size+1)
        require(len(raw)==size and raw==digits[:size] and hashlib.sha256(raw).digest()==base64.b64decode(p[prefix+"_digits_sha256"],validate=True),"Pyramid digit drift")
    return guard.expected_identity(artifacts,ROOT)

def verify_economy(r):
    require(r["status"]=="SYNTHETIC_OFFLINE_ONLY" and r["live_execution"] is False
            and r["inflation_changed"] is False,"economy scope")
    require({k:int(v) for k,v in r["shares"].items()}=={"validators":45,"community":10,"chain_creator":10,
            "token_creator":13,"rarity":2,"burn":10,"humanity":10},"allocation candidate drift")
    require(int(r["humanity_burn_percent"])==10 and int(r["cap_units"])==100_000_000_000*10**18,"economic reference drift")
    gross,burned,net=(int(r[k]) for k in ("gross_units","burned_units","net_units"))
    require(0<=net<=gross<=int(r["cap_units"]) and burned>=0 and net+burned==gross
            and sum(int(v) for v in r["balances"].values())==net,"economy conservation")
    for ev in r["audit"]:
        require(sum(int(v) for v in ev["balance_deltas"].values())+int(ev["burn_delta"])==int(ev["gross_delta"]),"event conservation")
    return {"scope":"synthetic candidate","gross_units":str(gross),"burned_units":str(burned),"net_units":str(net),"report_sha256":digest(r)}

def verify_coverage(r):
    require(r["proofs_authenticated"] is False and r["execution_enabled"] is False,"coverage scope")
    require(int(r["native_free"])+sum(int(v) for v in r["escrow"].values())==int(r["native_supply"])==int(r["economic_supply"]),"native supply mismatch")
    for route,escrow in r["escrow"].items():
        pending=sum(int(v["units"]) for v in r["pending"].values() if v["route"]==route)
        require(int(escrow)==int(r["vouchers"].get(route,"0"))+pending,"voucher coverage")
    return {"scope":"synthetic candidate","report_sha256":digest(r),"native_supply":r["native_supply"]}

def local_fingerprint(state,rpc):
    local=genesis_identity(state)
    status_height(rpc)
    remote=rpc("genesis")["genesis"]
    require(genesis_identity(remote)==local,"local/RPC Genesis identity mismatch")
    # Same canonical fingerprint as event_index.live_window; preserve old pins.
    return digest({**local,"rpc_genesis_sha256":digest(remote)})

def bind_local(state,identity,db,head,directory,pin):
    expected=local_fingerprint(state,rpc_client(26657))
    j=event_portable.validate(event_portable.export_sqlite(db,head),head)
    target=verified_target(directory,pin)
    require(j["profile"]["network"]==target["network"]==NETWORK
            and j["profile"]["genesis_root"]==target["genesis_root"]==ROOT
            and j["profile"]["fingerprint"]==target["fingerprint"]==expected,"local evidence identity")
    return {"genesis_observed_height":guard.live_check(identity),"journal":j,"checkpoint":target,
            "independent_chain_trust":False,"continuous_history_proven":False,"live_module_registry_verified":False}

def build(compiled,state,network,*,local=None):
    require(state["chain_id"]==network,"state network mismatch")
    reviewed=readiness.build(compiled,state)
    scope=reviewed["state_review"]
    require(scope["bond_denom"]==scope["mint_denom"]=="stake","native profile changed")
    gov=state["app_state"]["gov"]["params"]
    require(bool(gov["min_deposit"]) and all(c["denom"]=="stake" for c in gov["min_deposit"]+gov.get("expedited_min_deposit",[])),"governance denom mismatch")
    reference=rule_window.local_reference()
    artifacts=guard.reference.load_genesis_artifacts(guard.reference.DEFAULT_GENESIS_DIR)
    require(guard.reference.compute_genesis_root(artifacts).hex()==ROOT,"canonical root mismatch")
    identity=verify_pyramid(state,artifacts)
    documents,manifest=docs.read_markdown(REPO,docs.tracked_markdown(REPO))
    documentation=docs.audit(documents)
    require(not documentation["problems"],"documentation audit failed")
    inventory=readiness.source_inventory(compiled)
    require(inventory["compiled_revision_matches_clean_checkout"],"compiled revision must match clean tracked checkout")
    body={"schema":SCHEMA,"revision":inventory["checkout"],"network":network,"genesis_root":ROOT,
          "source_inventory":inventory,"documentation":documentation,"markdown_manifest_sha256":digest(manifest),
          "compiled_profile_sha256":reviewed["compiled_profile_sha256"],"registered_modules":reviewed["registered_modules"],
          "compiled_versions":reviewed["compiled_versions"],"components":matrix(compiled),
          "state_review":scope,"state_scope":"supplied genesis or export; not live state",
          "critical_production_plan":{"reference":file_refs(["docs/CRITICAL_PRODUCTION_MASTERPLAN_V1.md"])[0],
                                      "target_native_decimals":18,"live_test_denom":"stake",
                                      "continuous_rarity_epochs_target":True,"row_halving_formula_approved":False,
                                      "all_production_gates_remain_blocked":True},
          "constitution":{"pyramid_first":True,"consensus_engine":"CometBFT","block_protocol":11,
                          "guardian_consensus_authority":False,"canonical_genesis":identity,"rule_reference":reference,
                          "adr_references":file_refs(["docs/ADR-0001-PYRAMID-FIRST.md","docs/ADR-0002-GENESIS-DATA-AVAILABILITY.md"]),
                          "formal_encoding_freeze":False},
          "invariants":{"economy":verify_economy(economy_advanced.demo()),"coverage":verify_coverage(crosschain_coverage.demo()),
                        "sdk_state_review_passed":True,"shared_onchain_execution_verified":False},
          "local_evidence":None if local is None else bind_local(state,identity,*local),
          "release_gates":{k:{"status":"BLOCKED","remaining_review_requirements":v} for k,v in BLOCKERS.items()},
          "production_authorized":False,"public_testnet_authorized":False,"native_upgrade_authorized":False,
          "consensus_changed":False,"state_written":False}
    return {"body":body,"report_sha256":digest(body)}

def verify(report,pin):
    require(set(report)=={"body","report_sha256"} and digest(report["body"])==report["report_sha256"]==pin,"report pin mismatch")
    b=report["body"]
    require(b["schema"]==SCHEMA and b["genesis_root"]==ROOT
            and set(b["release_gates"])==set(BLOCKERS)
            and all(v["status"]=="BLOCKED" for v in b["release_gates"].values())
            and all(b[k] is False for k in ("production_authorized","public_testnet_authorized","native_upgrade_authorized","consensus_changed","state_written")),"unsafe report")
    return b

def main():
    p=argparse.ArgumentParser(description=__doc__);sub=p.add_subparsers(dest="action",required=True)
    c=sub.add_parser("capture")
    for k in ("compiled","state","output"):c.add_argument("--"+k,type=Path,required=True)
    c.add_argument("--network",required=True);c.add_argument("--database",type=Path);c.add_argument("--expect-head")
    c.add_argument("--checkpoint-directory",type=Path);c.add_argument("--checkpoint-pin")
    v=sub.add_parser("verify");v.add_argument("path",type=Path);v.add_argument("--expect",required=True)
    a=p.parse_args()
    if a.action=="verify":
        b=verify(readiness.load(a.path),a.expect)
        print(json.dumps({"digest_verified":True,"revision":b["revision"],"release_gates":b["release_gates"]},indent=2));return
    local=(a.database,a.expect_head,a.checkpoint_directory,a.checkpoint_pin)
    require(all(v is None for v in local) or all(v is not None for v in local),"local evidence must be supplied together")
    report=build(readiness.load(a.compiled),readiness.load(a.state),a.network,local=local if a.database else None)
    with a.output.open("x") as f:json.dump(report,f,indent=2,sort_keys=True)
    print(json.dumps(report,indent=2,sort_keys=True))
if __name__=="__main__":main()
