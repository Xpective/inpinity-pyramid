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

def report(tip,checkpoints,restores):
    body={"schema":"inpinity.recovery-scheduler.study.v1","observed_tip":tip,
          "checkpoints":missing(tip,1000,checkpoints),"restore_drills":missing(tip,10000,restores),
          "evidence_authenticated":False,"automatic_execution":False,"data_deleted":False}
    return {"body":body,"report_sha256":digest(body)}
if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--tip",type=int,required=True)
    p.add_argument("--checkpoint",type=int,action="append",default=[]);p.add_argument("--restore",type=int,action="append",default=[])
    a=p.parse_args();print(json.dumps(report(a.tip,a.checkpoint,a.restore),indent=2))
