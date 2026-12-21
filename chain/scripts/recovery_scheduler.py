#!/usr/bin/env python3
"""Read-only missing-boundary report. Heights are supplied observations, not proof."""
import argparse
import json
from block_evidence import require,digest

def missing(tip,interval,verified):
    require(type(tip) is int and 0<=tip<2**63 and interval in (1000,10000),"height")
    # H+1 must exist, and be historical relative to observed tip.
    end=max(0,tip-2)//interval
    require(type(verified) is list and len(verified)<=10000 and all(type(h) is int and h>0 and h%interval==0 and h//interval<=end for h in verified),"boundary list")
    require(len(verified)==len(set(verified)),"duplicate boundary")
    cursor=1;ranges=[]
    for n in sorted(h//interval for h in verified)+[end+1]:
        if cursor<n:ranges.append({"first":cursor*interval,"last":(n-1)*interval,"count":n-cursor})
        cursor=n+1
    return {"interval":interval,"latest_eligible":end*interval,"missing_count":sum(r["count"] for r in ranges),
            "missing_ranges":ranges,"next_boundary":(end+1)*interval}

def verify_targets(entries,network,fingerprint):
    from pathlib import Path
    from guardian_attestation import verified_target
    from block_evidence import ROOT,hash32
    require(len(entries)<=64 and type(network) is str and bool(network)
            and hash32(fingerprint)==fingerprint,"expected identity")
    targets=[]
    for directory,pin in entries:
        target=verified_target(Path(directory),pin)
        require(target["network"]==network and target["fingerprint"]==fingerprint and target["genesis_root"]==ROOT,"checkpoint identity mismatch")
        targets.append(target)
    return targets

def report(tip,checkpoints,restores,targets=()):
    body={"schema":"inpinity.recovery-scheduler.study.v1","observed_tip":tip,
          "checkpoints":missing(tip,1000,checkpoints+[t["height"] for t in targets]),
          "restore_drills":missing(tip,10000,restores),
          "supplied_checkpoint_heights":checkpoints,"supplied_restore_heights":restores,
          "reverified_relative_checkpoints":list(targets),
          "scope":"missing from supplied inventory, not proof of global absence",
          "evidence_authenticated":False,"automatic_execution":False,"data_deleted":False}
    return {"body":body,"report_sha256":digest(body)}
if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--tip",type=int,required=True)
    p.add_argument("--checkpoint",type=int,action="append",default=[]);p.add_argument("--restore",type=int,action="append",default=[])
    p.add_argument("--verified-checkpoint",nargs=2,action="append",default=[],metavar=("DIRECTORY","PIN"))
    p.add_argument("--expect-network");p.add_argument("--expect-fingerprint")
    a=p.parse_args()
    require(bool(a.verified_checkpoint)==bool(a.expect_network)==bool(a.expect_fingerprint),"checkpoint and identity must be paired")
    targets=verify_targets(a.verified_checkpoint,a.expect_network,a.expect_fingerprint) if a.verified_checkpoint else []
    print(json.dumps(report(a.tip,a.checkpoint,a.restore,targets),indent=2))
