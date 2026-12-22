#!/usr/bin/env python3
"""Off-chain checkpoint candidate, linked to the existing ISBP archive.
Requires a separately retained digest for offline verification. Not a light client.
"""
import argparse
import base64
from copy import deepcopy
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile

import block_evidence as blocks
from block_evidence import require, number, hash32
import recovery_witness as witness
import subbatch_archive as archive
from native_migration_inventory import unique

SCHEMA="inpinity.recovery-checkpoint.study.v1"
CHAIN=Path(__file__).resolve().parents[1]
INTERVAL=1000
MAX_EVIDENCE=32*1024*1024

def canonical(v):
    return json.dumps(v,sort_keys=True,separators=(",",":"),ensure_ascii=True,allow_nan=False).encode()

def pin(v):
    return hashlib.sha256(b"inpinity.recovery-checkpoint.study.v1\x00"+canonical(v)).hexdigest()

def read(path,limit):
    with path.open("rb") as f:raw=f.read(limit+1)
    require(len(raw)<=limit,"input too large")
    return raw

def validators(rpc,h):
    rows=[]
    total=None
    for page in range(1,11):
        v=rpc("validators",height=h,page=page,per_page=100)
        require(number(v["block_height"])==h,"validator height mismatch")
        if total is None:total=number(v["total"])
        require(1<=total<=1000 and number(v["total"])==total,"invalid validator total")
        part=v["validators"]
        require(type(part) is list and len(part)==number(v["count"])==min(100,total-len(rows)),"incomplete validator page")
        rows.extend(part)
        if len(rows)==total:return rows
    raise ValueError("too many validators")

def capture(rpc,network,records):
    require(1<=len(records)<=1000,"invalid checkpoint window")
    h=number(records[-1]["height"])
    require(number(rpc("status")["sync_info"]["latest_block_height"])>h+1,"H+1 not historical")
    headers=[]
    results=[]
    for r in records:
        res=rpc("block",height=r["height"])
        require(hash32(res["block_id"]["hash"])==r["block_hash"],"header changed")
        headers.append(res["block"]["header"])
        if res["block"]["data"]["txs"]:
            result=rpc("block_results",height=r["height"])
            results.append({"height":result["height"],"txs_results":result["txs_results"]})
        else:
            results.append({"height":str(r["height"]),"txs_results":[]})
    return {"network":network,"headers":headers,"results":results,"commit":rpc("commit",height=h),
            "following_commit":rpc("commit",height=h+1),"validators":validators(rpc,h),
            "following_validators":validators(rpc,h+1)}

def verify_headers(evidence):
    raw=canonical(evidence)
    require(len(raw)<=MAX_EVIDENCE,"oversized proof")
    result=subprocess.run(["go","run","-mod=readonly","./cmd/checkpointverify"],
        cwd=CHAIN,input=raw,stdout=subprocess.PIPE,check=True,timeout=120)
    return json.loads(result.stdout,object_pairs_hook=unique)

def bind(evidence,raw,fingerprint,*,scheduled):
    """Reuse the existing independent SQLite/index reconstruction, never mutate an archive."""
    require(type(scheduled) is bool and hash32(fingerprint)==fingerprint,"invalid checkpoint profile")
    v=verify_headers(evidence)
    require(v["network"]==evidence["network"] and v["following_height"]==v["height"]+1,"invalid verified link")
    require(not scheduled or v["height"]%INTERVAL==0,"not a checkpoint boundary")
    require(len(raw)<=64*1024**2,"archive too large")
    doc=json.loads(raw,object_pairs_hook=unique)
    require(doc["schema"]=="inpinity.isbp.archive.v0" and doc["network"]==v["network"]
            and doc["fingerprint"]==fingerprint,"archive identity mismatch")
    rows=v["rows"]
    require(len(doc["blocks"])==len(rows)>0 and rows[-1]["height"]==v["height"],"archive window mismatch")
    for a,b in zip(doc["blocks"],rows):
        require(all(a[k]==b[k] for k in ("height","block","prior_app","data_hash")),"archive header mismatch")
        require(a["codes"]==b["codes"] and len(a["txs"])==len(b["codes"]),"archive execution code mismatch")
    with tempfile.TemporaryDirectory() as folder:
        index=archive.publish(raw,Path(folder)/"index.sqlite")
    base=witness.checkpoint(v["network"],{"height":v["height"],"block_hash":v["block"]},
        {"height":v["following_height"],"previous_block_hash":v["block"],"prior_app_hash":v["app_hash_after_h"]})
    body={"schema":SCHEMA,"status":"OFFCHAIN_CHECKPOINT_CANDIDATE","schedule":"1000-block" if scheduled else "disposable-drill",
        "checkpoint":base,"observed_at_header":v["following_height"],"stored_on_chain":False,
        "genesis_root":blocks.ROOT,"fingerprint":fingerprint,"block_time":v["block_time"],
        "protocol":{"block":v["block_version"],"app":v["app_version"]},
        "following_block":v["following_block"],"validator_set_hash":v["validator_set_hash"],
        "following_validator_set_hash":v["following_validator_set_hash"],
        "commit_signatures_hash":v["commit_signatures_hash"],"following_commit_signatures_hash":v["following_commit_signatures_hash"],
        "commit_round":v["commit_round"],"signed_power":v["signed_power"],"total_power":v["total_power"],
        "last_results_hash_after_h":v["last_results_hash"],
        "archive":{"sha256":hashlib.sha256(raw).hexdigest(),"index_sha256":index["index_sha256"],
            "roots_sha256":index["roots_sha256"],"first_height":rows[0]["height"],"last_height":v["height"],
            "blocks":index["blocks"],"occupied":index["occupied"],"transactions":len(index["transactions"])},
        "trust":"commit signatures verified against supplied sets; independent canonical chain trust still required",
        "execution_results_authenticated_relative_to_headers":True,"state_replay_verified_by_checkpoint":False}
    return {"body":body,"checkpoint_sha256":pin(body)}

def verify(bundle,evidence,raw,expect):
    require(hash32(expect)==expect and bundle["checkpoint_sha256"]==expect and pin(bundle["body"])==expect,"checkpoint pin mismatch")
    b=bundle["body"]
    actual=bind(evidence,raw,b["fingerprint"],scheduled=b["schedule"]=="1000-block")
    require(actual==bundle,"recomputed checkpoint differs")
    return actual

def exercise(rpc,other,network,fingerprint,records,raw):
    """Signed transactions from the existing disposable restore drill."""
    import time
    deadline=time.monotonic()+30
    while min(number(r("status")["sync_info"]["latest_block_height"]) for r in (rpc,other))<=records[-1]["height"]+1:
        require(time.monotonic()<deadline,"checkpoint successor unavailable")
        time.sleep(.2)
    a=capture(rpc,network,records)
    b=capture(other,network,records)
    bundle=bind(a,raw,fingerprint,scheduled=False)
    require(bind(b,raw,fingerprint,scheduled=False)==bundle,"independent peer checkpoint differs")
    # Use real commit bytes; even though the archive and headers are unchanged,
    # changing a signature must be rejected by the pinned CometBFT verifier.
    corrupted=deepcopy(a)
    signatures=corrupted["commit"]["signed_header"]["commit"]["signatures"]
    for s in signatures:
        if number(s["block_id_flag"])==2:
            sig=bytearray(base64.b64decode(s["signature"],validate=True));sig[0]^=1
            s["signature"]=base64.b64encode(sig).decode()
            break
    else:raise ValueError("no signed vote")
    try:verify_headers(corrupted)
    except subprocess.CalledProcessError:pass
    else:raise ValueError("invalid signature accepted")
    corrupted=deepcopy(a)
    for result in corrupted["results"]:
        if result["txs_results"]:
            tx=result["txs_results"][0]
            tx["code"]=(number(tx.get("code",0))+1)%(2**32)
            break
    else:raise ValueError("no execution result fixture")
    try:verify_headers(corrupted)
    except subprocess.CalledProcessError:pass
    else:raise ValueError("invalid execution result accepted")
    from authentic_receipts import exercise as receipt_exercise
    print("PASS committed block receipts",json.dumps(receipt_exercise(bundle,a,raw)),flush=True)
    from adjacent_trust import exercise as trust_exercise
    print("PASS adjacent signed header verification relative to pinned fixture",json.dumps(trust_exercise(bundle,a)),flush=True)
    from knowledge_anchor import exercise as knowledge_exercise
    print("PASS signed knowledge association relative to pinned successor",json.dumps(knowledge_exercise(rpc,other,network)),flush=True)
    from event_index import exercise as index_exercise
    print("PASS signed event journal restart and independent rebuild",json.dumps(index_exercise(bundle,a,raw)),flush=True)
    print("PASS signed checkpoint H/H+1, peer, corrupted signature and execution result rejected",json.dumps(bundle),flush=True)
    return bundle

def main():
    p=argparse.ArgumentParser(description=__doc__)
    sub=p.add_subparsers(dest="action",required=True)
    c=sub.add_parser("capture")
    c.add_argument("--genesis",type=Path,required=True)
    c.add_argument("--output",type=Path,required=True)
    c.add_argument("--height",type=int)
    c.add_argument("--count",type=int,default=1000)
    c.add_argument("--rpc-port",type=int,default=26657)
    v=sub.add_parser("verify")
    v.add_argument("directory",type=Path)
    v.add_argument("--expect",required=True)
    a=p.parse_args()
    if a.action=="capture":
        rpc=blocks.rpc_client(a.rpc_port)
        tip=blocks.status_height(rpc)
        h=a.height if a.height is not None else (tip-2)//INTERVAL*INTERVAL
        require(100<=a.count<=1000 and h%INTERVAL==0 and h+1<tip,"invalid historical checkpoint range")
        body=blocks.verify(blocks.capture(rpc,a.genesis,start=h-a.count+1,count=a.count))
        # Live capture uses the canonical Genesis observation fingerprint;
        # existing drill archives keep their original release fingerprint.
        fingerprint=blocks.digest({k:v for k,v in body["genesis"].items() if k!="local_file_sha256"})
        e=capture(rpc,blocks.NETWORK,body["records"])
        raw=archive.serialize(archive.capture(rpc,blocks.NETWORK,fingerprint,body["records"]))
        bundle=bind(e,raw,fingerprint,scheduled=True)
        a.output.mkdir(mode=0o700)
        for name,data in (("checkpoint.json",canonical(bundle)),("headers.json",canonical(e)),("isbp.json",raw)):
            with (a.output/name).open("xb") as out:out.write(data)
    else:
        directory=a.directory
        bundle=json.loads(read(directory/"checkpoint.json",65536),object_pairs_hook=unique)
        e=json.loads(read(directory/"headers.json",MAX_EVIDENCE),object_pairs_hook=unique)
        raw=read(directory/"isbp.json",64*1024**2)
        bundle=verify(bundle,e,raw,a.expect)
    print(json.dumps(bundle,indent=2,sort_keys=True))

if __name__=="__main__":main()
