#!/usr/bin/env python3
"""Build a public, pinned dashboard projection by replaying signed observations.

No private opening, archive, key, live RPC or execution authority.
"""
import argparse
import json
from pathlib import Path
import subprocess

import knowledge_observation as public
import private_genome_cycle as private
import recovery_checkpoint as cp
from knowledge import continuity as c, active_snapshot as local

SCHEMA="inpinity.knowledge-evolution.dashboard.v1"
MAX_SEGMENTS=8
MAX_INPUT=128*1024*1024


def require(ok,message):
    if not ok:raise ValueError(message)


def project(record,kind,height,network,authority):
    if record is None:return None
    require(record["ChainID"]==network and record["GenesisRoot"]==private.opening.GENESIS
            and record["Authority"]==authority,"record identity")
    w,i,p,g=(record[k] for k in ("WindowEnd","IncludedHeight","PreviousWindow","MissingWindows"))
    require(all(type(n) is int for n in (w,i,p,g)) and 0<=p<w<i<=height-1
            and w%100==p%100==0 and g==(w-p)//100-1,"record chronology")
    pin=record["RecordSHA256"];previous=record["PreviousRecordSHA256"]
    content=record["ContentSHA256"] if kind=="public" else record["CommitmentSHA256"]
    require(c.hash_ok(pin) and c.hash_ok(content) and (c.hash_ok(previous) if p else previous==""),
            "record pins")
    return {"window":str(w),"included":str(i),"previous_window":str(p),"missing_before":str(g),
            "record":pin,"previous_record":previous,"content":content}


def advance(old,new):
    if old is None:return
    require(new is not None and int(new["window"])>=int(old["window"]),"head rollback")
    if new["window"]==old["window"]:
        require(new==old,"immutable head changed")
    else:
        require(int(new["included"])>int(old["included"]) and
                int(new["previous_window"])>=int(old["window"]),"head chronology")
        if new["previous_window"]==old["window"]:
            require(new["previous_record"]==old["record"],"head predecessor mismatch")


def build(items,*,network,authority,anchor,anchor_height,trusting_seconds):
    require(isinstance(items,list) and 1<=len(items)<=MAX_SEGMENTS,"observation count")
    require(type(anchor_height) is int and 0<anchor_height<2**63 and c.hash_ok(anchor),"initial anchor")
    original=anchor;start=anchor_height;rows=[];last_time=None
    for item in items:
        require(isinstance(item,dict) and set(item)=={"through_height","as_of","public","private"},"observation fields")
        h=item["through_height"];at=item["as_of"]
        require(type(h) is int and 0<h-start<=128 and h<2**63,"observation range")
        time=private.datetime.fromisoformat(at.replace("Z","+00:00"))
        require(time.utcoffset() is not None and (last_time is None or time>=last_time),"observation time")
        args=dict(network=network,authority=authority,anchor=anchor,as_of=at,
                  trusting_seconds=trusting_seconds,last_height=h)
        evidence=item["public"]
        require(isinstance(evidence,list) and len(evidence)==2,"public peer pair")
        reports=[]
        for e in evidence:
            require(len(e["entries"])==h-start+1 and
                    str(e["entries"][0]["commit"]["signed_header"]["header"]["height"])==str(start),
                    "public header range")
            reports.append(public.verify(e,genesis=private.opening.GENESIS,**args))
        pub=reports[0]
        require(pub==reports[1],"public peer disagreement")
        pri=private.verify_pair(item["private"],anchor_height=start,**args)
        require(pub["last_block"]==pri["last_block"] and pub["app_hash"]==pri["app_hash"],
                "public/private observations must share one signed root")
        row={"header":str(h),"state_height":str(h-1),"block":pri["last_block"],"app_hash":pri["app_hash"],
             "public":project(pub["record"],"public",h,network,authority),
             "private":project(pri["record"],"private",h,network,authority)}
        if rows:
            for k in ("public","private"):advance(rows[-1][k],row[k])
        rows.append(row);anchor=row["block"];start=h;last_time=time
    return {"schema":SCHEMA,"network":network,"genesis":private.opening.GENESIS,"authority":authority,
            "anchor":original,"anchor_height":str(anchor_height),"rows":rows,
            "signed_observations_replayed_locally":True,"complete_history":False,
            "independent_anchor_authenticated":False,"latest_network_tip_verified":False,
            "private_opening_verified":False,"backup_availability_verified":False,
            "semantic_replay_verified":False,"active_knowledge":False,"execution_authorized":False}


def main():
    p=argparse.ArgumentParser(description=__doc__)
    for k in ("network","authority","anchor"):p.add_argument("--"+k,required=True)
    for k in ("anchor-height","trusting-seconds"):p.add_argument("--"+k,type=int,required=True)
    p.add_argument("--observations",type=Path,required=True)
    p.add_argument("--output",type=Path,required=True)
    a=p.parse_args()
    try:
        require(a.observations.is_file() and not a.observations.is_symlink(),"local evidence file")
        items=json.loads(cp.read(a.observations,MAX_INPUT),object_pairs_hook=local.unique)
        body=build(items,network=a.network,authority=a.authority,anchor=a.anchor,
                   anchor_height=a.anchor_height,trusting_seconds=a.trusting_seconds)
        local.write_new(a.output,body)
        print(json.dumps({"dashboard_sha256":c.pin(SCHEMA,body),"observations":len(body["rows"]),
                          "latest_network_tip_verified":False,"execution_authorized":False}))
    except (ValueError,TypeError,KeyError,OSError,EOFError,subprocess.SubprocessError) as exc:
        p.error("dashboard rejected ("+type(exc).__name__+")")


if __name__=="__main__":main()
