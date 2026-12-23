#!/usr/bin/env python3
"""Explicit read-only collection of same-root public/private observations.

Two selected loopback RPC endpoints. Never trusts a reported tip, chooses
a trust anchor, signs, or opens private recovery data.
"""
import argparse
import base64
from datetime import datetime
import json
import os
from pathlib import Path
import re
import shutil
import subprocess

from block_evidence import number, rpc_client, require
import knowledge_observation as obs
import knowledge_evolution_dashboard as dashboard
import recovery_checkpoint as cp
from knowledge import continuity as c, active_snapshot as local

MAX_WITNESSES=64
MAX_WITNESS_BYTES=65536


def policy(network,authority,anchor,anchor_height,as_of,trusting_seconds):
    require(isinstance(network,str) and re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,95}",network)
            and isinstance(authority,str) and re.fullmatch(r"[a-z0-9]{1,255}",authority)
            and c.hash_ok(anchor) and type(anchor_height) is int and 0<anchor_height<2**63-2
            and type(trusting_seconds) is int and 0<trusting_seconds<=14*86400,
            "invalid collection policy")
    require(isinstance(as_of,str) and len(as_of)<=64 and
            datetime.fromisoformat(as_of.replace("Z","+00:00")).utcoffset() is not None,
            "explicit verification time required")


def tip(rpc,network):
    s=rpc("status")
    require(s["node_info"]["network"]==network and s["sync_info"]["catching_up"] is False,
            "wrong network or catching up")
    return number(s["sync_info"]["latest_block_height"])


def select_height(tips,start,end=None):
    require(len(tips)==2 and all(type(h) is int and 0<h<2**63 for h in tips)
            and type(start) is int and 0<start<2**63-2,"height policy")
    historical=min(tips)-1
    chosen=min(historical,start+128) if end is None else end
    require(type(chosen) is int and start<chosen<=historical and chosen-start<=128,
            "no eligible shared historical header in range")
    return chosen


def check_witnesses(witnesses):
    require(isinstance(witnesses,dict) and len(witnesses)<=MAX_WITNESSES,"witness map budget")
    for pin,w in witnesses.items():
        require(c.hash_ok(pin) and isinstance(w,dict) and len(cp.canonical(w))<=MAX_WITNESS_BYTES,
                "witness map entry")
    return witnesses


def capture_namespace(rpc,prefix,height,witnesses):
    # An absent pointer is only a discovery hint. Obtain the actual
    # whole-prefix absence proof; never treat an RPC error as absence.
    head=obs.state_query(rpc,prefix+bytes(8),height,allow_either=True)
    value=head["Value"]
    public=prefix==b"\x07"
    if value is None or value=="":
        evidence={"head":obs.state_query(rpc,prefix,height,allow_absence=True),"record":None}
        if public:evidence["witness"]=None
        return evidence
    raw=base64.b64decode(value,validate=True)
    require(len(raw)==8,"invalid head pointer")
    window=int.from_bytes(raw,"big")
    require(0<window<height and window%100==0,"invalid head window")
    record=obs.state_query(rpc,prefix+raw,height)
    evidence={"head":head,"record":record}
    if public:
        raw_record=base64.b64decode(record["Value"],validate=True)
        require(0<len(raw_record)<=4096,"public record byte budget")
        data=json.loads(raw_record,object_pairs_hook=local.unique)
        pin=data["IndexSHA256"]
        require(c.hash_ok(pin) and pin in witnesses,"missing witness for observed public index")
        evidence["witness"]=witnesses[pin]
    return evidence


def capture_pair(rpc,network,start,end,witnesses):
    require(type(start) is int and type(end) is int and 0<start<end<2**63 and end-start<=128,
            "header range")
    require(tip(rpc,network)>end,"selected header is not historical")
    entries=[];size=0
    for height in range(start,end+1):
        row={"commit":rpc("commit",height=height),"validators":cp.validators(rpc,height)}
        size+=len(cp.canonical(row))
        require(size<=cp.MAX_EVIDENCE,"header evidence budget")
        entries.append(row)
    result=[]
    for prefix in (b"\x07",b"\x08"):
        e={"entries":entries,**capture_namespace(rpc,prefix,end-1,witnesses)}
        require(len(cp.canonical(e))<=cp.MAX_EVIDENCE,"observation evidence budget")
        result.append(e)
    return result


def acquire(sources,*,network,authority,anchor,anchor_height,as_of,trusting_seconds,witnesses,last_height=None):
    policy(network,authority,anchor,anchor_height,as_of,trusting_seconds)
    check_witnesses(witnesses)
    require(isinstance(sources,(list,tuple)) and len(sources)==2,"two RPC sources required")
    height=select_height([tip(r,network) for r in sources],anchor_height,last_height)
    pairs=[capture_pair(r,network,anchor_height,height,witnesses) for r in sources]
    items=[{"through_height":height,"as_of":as_of,"public":[p[0] for p in pairs],
            "private":[p[1] for p in pairs]}]
    require(len(cp.canonical(items))<=dashboard.MAX_INPUT,"aggregate evidence budget")
    # Actual existing Go proof verifiers run here. Discovery values never
    # bypass signed header, IAVL, or witness verification.
    body=dashboard.build(items,network=network,authority=authority,anchor=anchor,
                         anchor_height=anchor_height,trusting_seconds=trusting_seconds)
    return items,body


def publish(destination,items,body):
    destination=Path(destination)
    raw=cp.canonical(items)
    require(len(raw)<=dashboard.MAX_INPUT,"evidence byte budget")
    destination.mkdir(mode=0o700,parents=False,exist_ok=False)
    try:
        # Only a new directory is ever modified. A crash may leave an
        # incomplete directory, which has no final collection receipt.
        path=destination/"observations.json"
        with os.fdopen(os.open(path,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600),"wb") as f:
            f.write(raw);f.flush();os.fsync(f.fileno())
        local.write_new(destination/"dashboard.json",body)
        result={"schema":"inpinity.knowledge-evolution.collection.v1",
                "observations_sha256":c.pin("inpinity.knowledge-evolution.observations.v1",items),
                "dashboard_sha256":c.pin(dashboard.SCHEMA,body),
                "verified_through_height":body["rows"][-1]["header"],
                "latest_network_tip_verified":False,"independent_anchor_authenticated":False,
                "execution_authorized":False}
        local.write_new(destination/"COLLECTION.json",result)
        fd=os.open(destination.parent,os.O_RDONLY)
        try:os.fsync(fd)
        finally:os.close(fd)
        return result
    except BaseException:
        shutil.rmtree(destination)
        raise


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--rpc-port",type=int,required=True,action="append")
    for k in ("network","authority","anchor","as-of"):p.add_argument("--"+k,required=True)
    for k in ("anchor-height","trusting-seconds"):p.add_argument("--"+k,type=int,required=True)
    p.add_argument("--last-height",type=int)
    p.add_argument("--witness-map",type=Path)
    p.add_argument("--output",type=Path,required=True)
    a=p.parse_args()
    try:
        require(len(a.rpc_port)==2 and len(set(a.rpc_port))==2,"two distinct local RPC ports required")
        witnesses={}
        if a.witness_map is not None:
            require(a.witness_map.is_file() and not a.witness_map.is_symlink(),"local witness map")
            witnesses=json.loads(cp.read(a.witness_map,MAX_WITNESSES*MAX_WITNESS_BYTES+65536),
                                 object_pairs_hook=local.unique)
        items,body=acquire([rpc_client(port) for port in a.rpc_port],network=a.network,authority=a.authority,
                anchor=a.anchor,anchor_height=a.anchor_height,as_of=a.as_of,trusting_seconds=a.trusting_seconds,
                witnesses=witnesses,last_height=a.last_height)
        print(json.dumps(publish(a.output,items,body),indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,EOFError,subprocess.SubprocessError) as exc:
        p.error("knowledge collection rejected ("+type(exc).__name__+")")


if __name__=="__main__":main()
