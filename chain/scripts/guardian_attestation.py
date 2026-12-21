#!/usr/bin/env python3
"""Verify the existing checkpoint archive first; then optional Guardian signatures.
No production keys, no registry enrollment or consensus actions.
"""
import argparse
from datetime import datetime, timezone
import hashlib
import json
from pathlib import Path
import subprocess

import recovery_checkpoint as checkpoint
from block_evidence import require, hash32
from native_migration_inventory import unique

def load(path,limit):
    return json.loads(checkpoint.read(path,limit),object_pairs_hook=unique)

def verified_target(directory,expect):
    bundle=load(directory/"checkpoint.json",65536)
    evidence=load(directory/"headers.json",checkpoint.MAX_EVIDENCE)
    raw=checkpoint.read(directory/"isbp.json",64*1024**2)
    body=checkpoint.verify(bundle,evidence,raw,expect)["body"]
    require(body["schedule"]=="1000-block","scheduled checkpoint required")
    when=datetime.fromisoformat(body["block_time"].replace("Z","+00:00"))
    require(when.tzinfo is not None,"missing timezone")
    epoch=datetime(1970,1,1,tzinfo=timezone.utc)
    elapsed=when-epoch
    return {"network":body["checkpoint"]["network"],"genesis_root":body["genesis_root"],
            "fingerprint":body["fingerprint"],"height":body["checkpoint"]["height"],
            "block_time":elapsed.days*86400+elapsed.seconds,"checkpoint_sha256":expect}

def go(args,payload):
    result=subprocess.run(["go","run","-mod=readonly","./cmd/guardianverify",*args],
        cwd=checkpoint.CHAIN,input=json.dumps(payload,separators=(",",":")).encode(),
        stdout=subprocess.PIPE,check=True,timeout=120)
    return json.loads(result.stdout,object_pairs_hook=unique)

def verify_attestation(bundle,target,head):
    require(bundle["target"]==target,"attestation target differs from independently verified checkpoint")
    require(hash32(head)==head,"independent registry pin required")
    return go(["verify",head,target["checkpoint_sha256"]],bundle)

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("action",choices=("demo","verify"))
    p.add_argument("--directory",type=Path,required=True)
    p.add_argument("--expect",required=True)
    p.add_argument("--attestation",type=Path,required=True)
    p.add_argument("--registry-head")
    a=p.parse_args()
    target=verified_target(a.directory,a.expect)
    if a.action=="demo":
        require(a.registry_head is None,"demo generates a new synthetic registry")
        bundle=go(["demo"],target)
        # Registry field order comes from the fixed Go structure. No map
        # sorting: the original Go wire order is preserved by JSON decoding.
        r=bundle["history"][-1]
        head=hashlib.sha256(b"inpinity.guardian.study.v1.registry\x00"+
            json.dumps(r,separators=(",",":"),ensure_ascii=True).encode()).hexdigest()
        report=verify_attestation(bundle,target,head)
        require(report["attested"],"demo threshold failed")
        empty=dict(bundle,votes=[])
        offline=verify_attestation(empty,target,head)
        require(not offline["attested"] and offline["valid_signatures"]==0,"offline threshold failed")
        with a.attestation.open("x",encoding="utf-8") as f:json.dump(bundle,f,indent=2)
        print(json.dumps({"mode":"SYNTHETIC_GUARDIANS_ONLY","registry_head":head,
            "report":report,"all_guardians_offline":offline},indent=2))
    else:
        require(a.registry_head is not None,"--registry-head required")
        bundle=load(a.attestation,4*1024*1024)
        print(json.dumps(verify_attestation(bundle,target,a.registry_head),indent=2))

if __name__=="__main__":main()
