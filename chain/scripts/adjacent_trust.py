#!/usr/bin/env python3
"""Verify consecutive signed headers relative to a retained checkpoint pin.
No independent trust acquisition, state sync, or chain modification."""
import argparse
from datetime import datetime,timezone
import json
from pathlib import Path
import subprocess
from copy import deepcopy
import recovery_checkpoint as cp
from block_evidence import require,hash32,number,digest,rpc_client,status_height,NETWORK
from native_migration_inventory import unique

def entry(commit,validators):
    return {"commit":commit,"validators":validators}

def verify(network,anchor,entries,as_of,trusting_seconds=14*86400):
    require(hash32(anchor)==anchor and type(entries) is list and 2<=len(entries)<=129,"anchor/window")
    doc={"network":network,"as_of":as_of,"trusting_seconds":trusting_seconds,"entries":entries}
    raw=cp.canonical(doc);require(len(raw)<=cp.MAX_EVIDENCE,"evidence size")
    result=subprocess.run(["go","run","-mod=readonly","./cmd/checkpointverify","--adjacent",anchor],
        cwd=cp.CHAIN,input=raw,stdout=subprocess.PIPE,check=True,timeout=120)
    report=json.loads(result.stdout,object_pairs_hook=unique)
    require(report["network"]==network and report["anchor"]==anchor and report["verified_relative_to_anchor"] is True
            and report["independent_anchor_authenticated"] is False and report["state_sync_verified"] is False
            and report["transitions"]==len(entries)-1,"unexpected adjacent verifier result")
    return report

def checkpoint_entries(evidence):
    return [entry(evidence["commit"],evidence["validators"]),entry(evidence["following_commit"],evidence["following_validators"])]

def capture(directory,pin,additional=0):
    require(type(additional) is int and 0<=additional<=32,"additional transitions")
    bundle=json.loads(cp.read(directory/"checkpoint.json",65536),object_pairs_hook=unique)
    evidence=json.loads(cp.read(directory/"headers.json",cp.MAX_EVIDENCE),object_pairs_hook=unique)
    verified=cp.verify(bundle,evidence,cp.read(directory/"isbp.json",64*1024*1024),pin)["body"]
    point=verified["checkpoint"];anchor=point["block"]
    entries=checkpoint_entries(evidence)
    if additional:
        rpc=rpc_client(26657);tip=status_height(rpc)
        require(point["network"]==NETWORK and tip>point["height"]+1+additional,"historical headers not available")
        for h in range(point["height"]+2,point["height"]+2+additional):
            entries.append(entry(rpc("commit",height=h),cp.validators(rpc,h)))
    at=datetime.now(timezone.utc).isoformat()
    report=verify(point["network"],anchor,entries,at)
    require(report["first_height"]==point["height"] and report["last_height"]==point["height"]+1+additional,"height mismatch")
    if not additional:require(report["app_hash_before_last"]==point["app_hash"] and report["last_block"]==verified["following_block"],"checkpoint successor mismatch")
    body={"schema":"inpinity.adjacent-trust.study.v1","checkpoint_sha256":pin,"verification_time":at,
          "evidence_sha256":digest(entries),"verification":report,"light_client_skipping_verified":False,
          "independent_chain_trust":False,"state_sync_verified":False,"production_authorized":False}
    return {"body":body,"report_sha256":digest(body)}

def exercise(bundle,evidence):
    # The disposable archive is the explicit relative trust fixture; no
    # claim that the fixture itself is an independent mainnet trust root.
    c=bundle["body"];point=c["checkpoint"];entries=checkpoint_entries(evidence)
    now=datetime.now(timezone.utc).isoformat()
    out=verify(point["network"],point["block"],entries,now)
    require(out["first_height"]==point["height"] and out["last_height"]==point["height"]+1
            and out["app_hash_before_last"]==point["app_hash"],"adjacent checkpoint mismatch")
    for anchor,rows,at in [("0"*64,entries,now),(point["block"],[entries[0],entries[0]],now),
                           (point["block"],entries,"2099-01-01T00:00:00Z")]:
        try:verify(point["network"],anchor,rows,at)
        except subprocess.CalledProcessError:pass
        else:raise ValueError("invalid adjacent trust accepted")
    return out

if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--directory",required=True,type=Path)
    p.add_argument("--expect",required=True);p.add_argument("--additional",type=int,default=0)
    a=p.parse_args();print(json.dumps(capture(a.directory,a.expect,a.additional),indent=2,sort_keys=True))
