#!/usr/bin/env python3
"""Bind a reverified checkpoint to separately pinned local build/Genesis evidence.
Not a light client; an operator pin is not automatically independent trust."""
import argparse
import json
from pathlib import Path
import re
from block_evidence import ROOT,NETWORK,require,digest,hash32
import master_integration as master
import recovery_checkpoint as cp
import production_readiness as ready
from native_migration_inventory import unique

SCHEMA="inpinity.genesis-trust.study.v1"

def bind(checkpoint,master_report,master_pin,compiled,checkpoint_pin,expected_validator=None):
    b=master.verify(master_report,master_pin)
    c=checkpoint["body"];target=c["checkpoint"]
    require(checkpoint["checkpoint_sha256"]==checkpoint_pin==cp.pin(c),"checkpoint pin")
    local=b["local_evidence"];require(local is not None,"local evidence required")
    t=local["checkpoint"];j=local["journal"]["profile"]
    require(b["network"]==t["network"]==j["network"]==target["network"]==NETWORK
            and b["genesis_root"]==t["genesis_root"]==j["genesis_root"]==target["root"]==c["genesis_root"]==ROOT
            and c["fingerprint"]==t["fingerprint"]==j["fingerprint"]
            and t["height"]==target["height"] and t["checkpoint_sha256"]==checkpoint_pin,"identity mismatch")
    ready.compiled(compiled)
    require(digest(compiled)==b["compiled_profile_sha256"] and compiled["revision"]==b["revision"]
            and compiled["modified"] is False and b["source_inventory"]["compiled_revision_matches_clean_checkout"] is True,
            "build evidence mismatch")
    require(type(b["revision"]) is str and re.fullmatch("[a-f0-9]{40}",b["revision"]),"revision")
    require(3*c["signed_power"]>2*c["total_power"]>0,"quorum")
    for v in (target["block"],target["app_hash"],c["validator_set_hash"],c["following_validator_set_hash"],c["following_block"]):
        require(hash32(v)==v,"anchor hash")
    if expected_validator is not None:
        require(hash32(expected_validator)==expected_validator==c["validator_set_hash"],"external validator pin mismatch")
    body={"schema":SCHEMA,"network":NETWORK,"genesis_root":ROOT,"fingerprint":c["fingerprint"],
          "height":target["height"],"block_hash":target["block"],"app_hash":target["app_hash"],
          "following_block_hash":c["following_block"],"validator_set_hash":c["validator_set_hash"],
          "following_validator_set_hash":c["following_validator_set_hash"],"signed_power":c["signed_power"],"total_power":c["total_power"],
          "checkpoint_sha256":checkpoint_pin,"master_sha256":master_pin,"compiled_profile_sha256":digest(compiled),
          "compiled_revision":b["revision"],"archive":c["archive"],
          "operator_checkpoint_pin_checked":True,"optional_validator_pin_checked":expected_validator is not None,
          "historical_binary_authenticated":False,"independent_chain_trust":False,"light_client_verified":False,
          "state_sync_authorized":False,"production_authorized":False}
    return {"body":body,"certificate_sha256":digest(body)}

def capture(directory,checkpoint_pin,master_path,master_pin,compiled_path,expected_validator=None):
    bundle=json.loads(cp.read(directory/"checkpoint.json",65536),object_pairs_hook=unique)
    evidence=json.loads(cp.read(directory/"headers.json",cp.MAX_EVIDENCE),object_pairs_hook=unique)
    archive=cp.read(directory/"isbp.json",64*1024*1024)
    verified=cp.verify(bundle,evidence,archive,checkpoint_pin)
    return bind(verified,ready.load(master_path),master_pin,ready.load(compiled_path),checkpoint_pin,expected_validator)

def verify(doc,pin):
    require(set(doc)=={"body","certificate_sha256"} and digest(doc["body"])==doc["certificate_sha256"]==hash32(pin)==pin,"certificate pin")
    b=doc["body"]
    require(b["schema"]==SCHEMA and b["network"]==NETWORK and b["genesis_root"]==ROOT
            and all(b[k] is False for k in ("historical_binary_authenticated","independent_chain_trust","light_client_verified","state_sync_authorized","production_authorized")),"unsafe certificate")
    return b

def main():
    p=argparse.ArgumentParser(description=__doc__);sub=p.add_subparsers(dest="action",required=True)
    c=sub.add_parser("capture")
    for name in ("directory","master","compiled","output"):c.add_argument("--"+name,type=Path,required=True)
    c.add_argument("--checkpoint-pin",required=True);c.add_argument("--master-pin",required=True);c.add_argument("--expect-validator")
    v=sub.add_parser("verify");v.add_argument("path",type=Path);v.add_argument("--expect",required=True)
    a=p.parse_args()
    if a.action=="verify":
        b=verify(ready.load(a.path),a.expect);print(json.dumps({"digest_verified":True,"height":b["height"],"independent_chain_trust":False},indent=2));return
    doc=capture(a.directory,a.checkpoint_pin,a.master,a.master_pin,a.compiled,a.expect_validator)
    with a.output.open("x") as f:json.dump(doc,f,indent=2,sort_keys=True)
    print(json.dumps(doc,indent=2,sort_keys=True))
if __name__=="__main__":main()
