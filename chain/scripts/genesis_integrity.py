#!/usr/bin/env python3
"""Read-only Genesis audit, compact proof vectors and artifact reconstruction."""
import argparse
import hashlib
import json
import math
import re
import shutil
import tempfile
from pathlib import Path
import genesis_guard as g
import witness_batch
import recovery_checkpoint
from block_evidence import ROOT,require,digest
from native_migration_inventory import unique

SCHEMA="inpinity.genesis-integrity.study.v1"
FILES=("manifest.json","pi_int.txt","phi_int.txt","pi_dec.bin.gz","phi_dec.bin.gz")
def compact(vectors,count,root):
    require(type(count) is int and 1<=count<=1000000 and 1<=len(vectors)<=64,"invalid count")
    cap=1<<(count-1).bit_length()
    leaves=[];paths={}
    for v in vectors:
        r,p=v["row"],v["position"]
        require(type(r) is int and type(p) is int and 1<=r<=1000 and 1<=p<=2*r-1,"coordinate")
        i=(r-1)**2+p-1
        require(i<count and i not in paths and len(v["siblings"])==cap.bit_length()-1,"duplicate or invalid path")
        paths[i]=v["siblings"]
        leaves.append({k:v[k] for k in ("row","position","pi","phi")})
    frontier={cap+i for i in paths};helpers={}
    # Independently derive required positions from legacy sibling paths.
    available={}
    for i,path in paths.items():
        node=cap+i
        for h in path:
            require(node^1 not in available or available[node^1]==h,"inconsistent paths")
            available[node^1]=h;node//=2
    while frontier!={1}:
        for i in frontier:
            if i^1 not in frontier:helpers[i^1]=available[i^1]
        frontier={i//2 for i in frontier}
    out={"version":1,"encoding_version":1,"count":count,"root":root,
         "leaves":sorted(leaves,key=lambda v:(v["row"],v["position"])),
         "nodes":[{"index":i,"hash":helpers[i]} for i in sorted(helpers)]}
    verify(out,root,count,[(v["row"],v["position"]) for v in leaves])
    return out

def verify(doc,root,count,coords):
    require(type(doc) is dict and set(doc)=={"version","encoding_version","count","root","leaves","nodes"},
            "compact fields")
    require(type(count) is int and 1<=count<=1000000 and
            all(type(doc[k]) is int for k in ("version","encoding_version","count")) and
            doc["version"]==doc["encoding_version"]==1 and doc["count"]==count and
            type(root) is str and re.fullmatch(r"[0-9a-f]{64}",root) and doc["root"]==root,
            "descriptor")
    require(type(coords) in (list,tuple) and 1<=len(coords)<=64 and
            all(type(c) is tuple and len(c)==2 and all(type(v) is int for v in c) for c in coords) and
            len(set(coords))==len(coords),"requested coordinates")
    require(type(doc["leaves"]) is list and len(doc["leaves"])==len(coords) and
            all(type(v) is dict and set(v)=={"row","position","pi","phi"} for v in doc["leaves"]),
            "compact leaves")
    require([(v["row"],v["position"]) for v in doc["leaves"]]==sorted(coords),"requested leaves")
    cap=1<<(count-1).bit_length();front={}
    for v in doc["leaves"]:
        r,p,pi,phi=(v[k] for k in ("row","position","pi","phi"))
        require(all(type(x) is int for x in (r,p,pi,phi)) and 1<=r<=1000 and 1<=p<=2*r-1,"coordinate")
        i=(r-1)**2+p-1
        require(i<count and 0<=pi<=9 and 0<=phi<=9 and (i!=0 or (pi,phi)==(3,1)),"digit/index")
        front[cap+i]=g.reference.slot_leaf_hash(r,p,pi,phi)
    helpers={};last=1
    require(type(doc["nodes"]) is list and len(doc["nodes"])<=1280,"helper bound")
    for n in doc["nodes"]:
        require(type(n) is dict and set(n)=={"index","hash"},"helper fields")
        i=n["index"];h=n["hash"]
        require(type(i) is int and last<i<2*cap and type(h) is str and
                re.fullmatch(r"[0-9a-f]{64}",h),"helper index/hash")
        raw=bytes.fromhex(h);require(raw.hex()==h,"helper hex")
        helpers[i]=raw;last=i
    while set(front)!={1}:
        nxt={}
        for i in sorted(front):
            if i//2 in nxt:continue
            other=front.get(i^1)
            if other is None:
                require(i^1 in helpers,"missing helper")
                other=helpers.pop(i^1)
            nxt[i//2]=g.reference.internal_hash(front[i],other) if i%2==0 else g.reference.internal_hash(other,front[i])
        front=nxt
    require(not helpers and front[1].hex()==root,"root or extra helper")
    return True

def artifact_hashes(directory):
    hashes={}
    for name in FILES:
        path=directory/name
        with path.open("rb") as f:raw=f.read(4*1024*1024+1)
        require(len(raw)<=4*1024*1024,"artifact too large")
        hashes[name]=hashlib.sha256(raw).hexdigest()
    return hashes

def recover(directory,expected,root):
    require(artifact_hashes(directory)==expected,"archive pin mismatch")
    with tempfile.TemporaryDirectory() as folder:
        target=Path(folder)
        for name in FILES:shutil.copyfile(directory/name,target/name)
        require(artifact_hashes(target)==expected,"copy mismatch")
        a=g.reference.load_genesis_artifacts(target)
        require(g.reference.compute_genesis_root(a).hex()==root,"reconstructed root mismatch")
        return {"artifact_bytes_reconstructed":True,"root":root,"independent_storage_proven":False,"state_recovered":False}

def audit(directory,live=False,expected_artifact_set=None):
    hashes=artifact_hashes(directory)
    artifact_pin=digest(hashes)
    if expected_artifact_set is not None:
        require(type(expected_artifact_set) is str and expected_artifact_set==artifact_pin,
                "external artifact set pin mismatch")
    a=g.reference.load_genesis_artifacts(directory)
    contract=json.loads((g.REPO/"chain/app/testdata/genesis_contract_v1.json").read_bytes(),object_pairs_hook=unique)
    require(a.manifest==contract["production"],"production manifest differs from pinned contract")
    identity=g.expected_identity(a,ROOT)
    require(identity["slot_count"]==1000000 and identity["complete_rows"]==1000,"production geometry")
    vectors=g.vectors(a,g.COORDS,ROOT)
    proof=compact(vectors,1000000,ROOT)
    archive=recover(directory,hashes,ROOT)
    require(artifact_hashes(directory)==hashes,"artifact set changed during audit")
    domains=["inpinity.slot.v1","inpinity.padding.v1","inpinity.internal.v1",
             "inpinity.recovery-checkpoint.study.v1"+chr(0),
             *[witness_batch.SCHEMA+"."+part+chr(0) for part in ("leaf","node","root")]]
    # These are known format domains, not an exhaustive audit of every hash in the repository.
    sample={"fixture":1}
    require(recovery_checkpoint.pin(sample)==hashlib.sha256(domains[3].encode()+recovery_checkpoint.canonical(sample)).hexdigest(),"checkpoint domain mismatch")
    for part,label in zip(("leaf","node","root"),domains[4:]):
        require(witness_batch.h(part,b"sample")==hashlib.sha256(label.encode()+b"sample").digest(),"witness domain mismatch")
    require(all(not b.startswith(a) for a in domains for b in domains if a!=b),"domain prefix collision")
    return {"schema":SCHEMA,"identity":identity,"artifact_sha256":hashes,"artifact_set_sha256":digest(hashes),
            "capacity":1048576,"padding_leaves":48576,"depth":20,"compact":proof,
            "legacy_hashes":len(vectors)*20,"compact_hashes":len(proof["nodes"]),
            "hash_bytes_only":32*len(proof["nodes"]),"archive":archive,"domain_labels":domains,
            "live_observed_height":g.live_check(identity) if live else None,
            "consensus_changed":False,"root_changed":False,"format_frozen":False,"ownership_verified":False}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--output",type=Path,required=True);p.add_argument("--live",action="store_true")
    p.add_argument("--expect-artifact-set",help="Separately obtained artifact-set SHA-256")
    args=p.parse_args()
    result=audit(g.reference.DEFAULT_GENESIS_DIR,args.live,args.expect_artifact_set)
    with args.output.open("x") as f:json.dump(result,f,indent=2,sort_keys=True)
    print(json.dumps({k:v for k,v in result.items() if k!="compact"},indent=2,sort_keys=True))

if __name__=="__main__":main()
