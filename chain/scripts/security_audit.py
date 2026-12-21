#!/usr/bin/env python3
"""Combine historical rule, signed header, bank supply and Genesis evidence without writes."""
import argparse
import json
from pathlib import Path
import sys
import block_evidence as b
import rule_window as rules
import supply_check as supply
import recovery_checkpoint as checkpoint
import genesis_integrity as genesis
import event_index as journal
import secret_guard
from guardian_attestation import verified_target
from native_migration_inventory import unique

SCHEMA="inpinity.security-audit.study.v1"

def bind_history(bundle,rule,bank,evidence,verified):
    body=b.verify(bundle)
    rows=body["records"]
    fingerprint=b.digest({k:v for k,v in body["genesis"].items() if k!="local_file_sha256"})
    first,last=rows[0]["height"],rows[-1]["height"]
    require=b.require
    require(rule["network"]==bank["network"]==verified["network"]==b.NETWORK,"network mismatch")
    require(rule["block_evidence_sha256"]==bank["block_evidence_sha256"]==bundle["evidence_sha256"],"different block observations")
    require(rule["count"]==len(rows) and bank["heights"]==[first,last] and bank["transitions"]==last-first,"window mismatch")
    require(verified["height"]==last and verified["following_height"]==last+1 and verified["block"]==rows[-1]["block_hash"],"signed anchor mismatch")
    require(3*verified["signed_power"]>2*verified["total_power"]>0,"commit quorum")
    require(len(verified["rows"])==len(rows)==len(evidence["headers"]),"signed window length")
    timeline=[];i=0
    segments=rule["segments"]
    require(type(segments) is list and 1<=len(segments)<=len(rows),"segment bound")
    for seg in segments:
        require(set(seg)=={"first","last","rules_sha256","protocol_version","app_version","parameter_app_version","consensus_hash","parameters_sha256"},"segment fields")
        core={k:v for k,v in seg.items() if k not in ("first","last","rules_sha256")}
        require(b.digest(core)==seg["rules_sha256"] and i<len(rows) and seg["first"]==rows[i]["height"] and seg["first"]<=seg["last"]<=last,"rule gap or digest")
        while i<len(rows) and rows[i]["height"]<=seg["last"]:
            r=rows[i];v=verified["rows"][i];h=evidence["headers"][i]
            require(v["height"]==r["height"] and v["block"]==r["block_hash"] and v["prior_app"]==r["prior_app_hash"],"signed history mismatch")
            require(b.hash32(h["consensus_hash"])==seg["consensus_hash"]
                    and b.number(h["version"]["block"])==r["block_version"]==seg["protocol_version"]
                    and b.number(h["version"].get("app",0))==r["app_version"]==seg["app_version"],"signed rule mismatch")
            timeline.append([r["height"],r["block_hash"],seg["rules_sha256"]]);i+=1
    require(i==len(rows) and b.digest(timeline)==rule["timeline_sha256"],"timeline mismatch")
    opening,closing=bank["opening"],bank["closing"]
    require(opening["denom"]==closing["denom"],"denom changed")
    for snap in (opening,closing):
        require(all(type(v) is int and v>=0 for v in [snap["supply"],snap["non_module_total"],*snap["module_balances"].values()]),"invalid balance")
        require(snap["supply"]==snap["non_module_total"]+sum(snap["module_balances"].values()),"bank conservation")
    require(all(type(bank[k]) is int and bank[k]>=0 for k in ("minted","burned")) and opening["supply"]+bank["minted"]-bank["burned"]==closing["supply"],"supply conservation")
    return {"first":first,"last":last,"fingerprint":fingerprint,"block_evidence_sha256":bundle["evidence_sha256"],
            "timeline_sha256":rule["timeline_sha256"],"segments":segments,
            "signed_anchor":{"height":last,"block":verified["block"],"app_hash":verified["app_hash_after_h"],
                             "signed_power":verified["signed_power"],"total_power":verified["total_power"]},
            "bank_observation":{"denom":opening["denom"],"opening":str(opening["supply"]),
                                "closing":str(closing["supply"]),"minted":str(bank["minted"]),"burned":str(bank["burned"])},
            "signed_headers_verified_relative_to_supplied_sets":True,
            "full_consensus_parameters_authenticated":False,"bank_state_proofs_verified":False,
            "historical_binary_authenticated":False,"independent_chain_trust":False}

def observe(path,start):
    rpc=b.rpc_client(26657)
    bundle=b.capture(rpc,path,start=start,count=100)
    rows=b.verify(bundle)["records"]
    rule=rules.observe(rpc,path,start=rows[0]["height"])
    bank=supply.audit(rpc,path,start=rows[0]["height"])
    evidence=checkpoint.capture(rpc,b.NETWORK,rows)
    verified=checkpoint.verify_headers(evidence)
    return bind_history(bundle,rule,bank,evidence,verified)

def seal(body):
    return {"body":body,"report_sha256":b.digest(body)}

def verify(doc,pin):
    b.require(b.hash32(pin)==pin and set(doc)=={"body","report_sha256"} and doc["report_sha256"]==pin==b.digest(doc["body"]),"report pin mismatch")
    body=doc["body"]
    b.require(body["schema"]==SCHEMA and body["genesis_root"]==b.ROOT and all(body[k] is False for k in ("consensus_changed","state_written","production_authorized")),"unsafe report")
    return body

def bind_identity(observed,j,target):
    b.require(j["profile"]["network"]==b.NETWORK and j["profile"]["genesis_root"]==b.ROOT
              and j["profile"]["fingerprint"]==observed["fingerprint"] and j["external_pin_checked"] is True,"journal identity or pin")
    if target is not None:
        b.require(target["network"]==b.NETWORK and target["genesis_root"]==b.ROOT
                  and target["fingerprint"]==observed["fingerprint"] and target["height"]<observed["first"],
                  "checkpoint identity or historical boundary")

def build(path,start,journal_path,head,baseline,checkpoint_dir=None,checkpoint_pin=None):
    integrity=genesis.audit(genesis.g.reference.DEFAULT_GENESIS_DIR,live=True)
    observed=observe(path,start)
    j=journal.audit(journal_path,head)
    b.require((checkpoint_dir is None)==(checkpoint_pin is None),"checkpoint arguments must be paired")
    target=verified_target(checkpoint_dir,checkpoint_pin) if checkpoint_dir is not None else None
    bind_identity(observed,j,target)
    scan=secret_guard.report(baseline=baseline)
    return seal({"schema":SCHEMA,"genesis_root":b.ROOT,"artifact_set_sha256":integrity["artifact_set_sha256"],
                 "genesis_observed_height":integrity["live_observed_height"],"history":observed,"journal":j,
                 "reverified_earlier_checkpoint":target,"continuous_history_to_checkpoint_proven":False,
                 "secret_scan":scan,"claim_execution":"not observed; separate isolated SDK tests required",
                 "status":"REVIEW_REQUIRED","consensus_changed":False,"state_written":False,"production_authorized":False})

def main():
    p=argparse.ArgumentParser(description=__doc__);sub=p.add_subparsers(dest="action",required=True)
    c=sub.add_parser("capture");c.add_argument("--genesis",type=Path,required=True);c.add_argument("--start",type=int,required=True)
    c.add_argument("--database",type=Path,default=journal.DEFAULT_DB);c.add_argument("--expect-head",required=True)
    c.add_argument("--baseline",default=secret_guard.BASELINE);c.add_argument("--output",type=Path,required=True)
    c.add_argument("--checkpoint-directory",type=Path);c.add_argument("--checkpoint-pin")
    v=sub.add_parser("verify");v.add_argument("path",type=Path);v.add_argument("--expect",required=True)
    a=p.parse_args()
    try:
        if a.action=="capture":
            doc=build(a.genesis,a.start,a.database,a.expect_head,a.baseline,a.checkpoint_directory,a.checkpoint_pin)
            with a.output.open("x") as f:json.dump(doc,f,indent=2,sort_keys=True)
            print(json.dumps(doc,indent=2,sort_keys=True))
        else:
            body=verify(json.loads(checkpoint.read(a.path,8*1024*1024),object_pairs_hook=unique),a.expect)
            print(json.dumps({"digest_verified":True,"report_sha256":a.expect,"history":body["history"],"production_authorized":False},indent=2))
    except Exception:
        # Remote error payloads can contain arbitrary strings. Do not print them here.
        print("Security audit failed; run individual read-only checks to diagnose locally.",file=sys.stderr);return 1
    return 0
if __name__=="__main__":sys.exit(main())
