#!/usr/bin/env python3
"""Immutable, bounded observation journal. Replay proofs, not cached trust.

The operator retains the initial policy and returned tail independently.
No automatic head selection, current-time trust assertion or submission.
"""
import argparse
from datetime import datetime
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile

import knowledge_observation as obs
from block_evidence import require, number
from native_migration_inventory import unique
from knowledge import continuity as c
import recovery_checkpoint as cp

POLICY="inpinity.knowledge-observation-journal.policy.v1"
SEGMENT="inpinity.knowledge-observation-journal.segment.v1"
MAX_SEGMENTS=64
MAX_SEGMENT_BYTES=2*cp.MAX_EVIDENCE+65536
MAX_TOTAL_BYTES=128*1024*1024


def policy(network,genesis,authority,anchor_height,anchor,trusting_seconds):
    require(isinstance(network,str) and re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,95}",network)
            and c.hash_ok(genesis) and c.hash_ok(anchor)
            and isinstance(authority,str) and 0<len(authority)<=255
            and type(anchor_height) is int and 0<anchor_height<2**63-1
            and type(trusting_seconds) is int and 0<trusting_seconds<=14*86400,"invalid journal policy")
    return {"schema":POLICY,"network":network,"genesis":genesis,"authority":authority,
            "anchor_height":anchor_height,"anchor":anchor,"trusting_seconds":trusting_seconds}


def check_policy(p):
    require(isinstance(p,dict) and p==policy(p["network"],p["genesis"],p["authority"],
            p["anchor_height"],p["anchor"],p["trusting_seconds"]),"journal policy mismatch")
    return c.pin(POLICY,p)


def timestamp(value):
    require(isinstance(value,str) and len(value)<=64,"verification timestamp")
    parsed=datetime.fromisoformat(value.replace("Z","+00:00"))
    require(parsed.utcoffset() is not None,"timezone required")
    return parsed


def directory(root,create=False):
    root=Path(root)
    require(not root.is_symlink(),"journal symlink")
    if create:
        root.mkdir(mode=0o700,parents=False,exist_ok=True)
    require(root.is_dir(),"journal directory missing")
    return root


def read(root,pin):
    require(c.hash_ok(pin),"invalid segment pin")
    path=directory(root)/(pin+".json")
    require(path.is_file() and not path.is_symlink(),"missing segment")
    raw=cp.read(path,MAX_SEGMENT_BYTES)
    body=json.loads(raw,object_pairs_hook=unique)
    require(cp.canonical(body)==raw and c.pin(SEGMENT,body)==pin,"segment encoding or digest")
    return body,len(raw)


def publish(root,body):
    raw=cp.canonical(body)
    require(len(raw)<=MAX_SEGMENT_BYTES,"segment byte budget")
    pin=c.pin(SEGMENT,body)
    root=directory(root,True)
    with tempfile.NamedTemporaryFile(dir=root) as tmp:
        tmp.write(raw);tmp.flush();os.fsync(tmp.fileno())
        try:
            os.link(tmp.name,root/(pin+".json"))
        except FileExistsError:
            pass
    require(cp.canonical(read(root,pin)[0])==raw,"conflicting segment")
    fd=os.open(root,os.O_RDONLY)
    try:os.fsync(fd)
    finally:os.close(fd)
    return pin,len(raw)


def initial(p):
    return {"height":p["anchor_height"],"block":p["anchor"],"report":None,
            "as_of":None,"segments":0,"bytes":0,"tail":""}


def replay_segment(p,previous,body):
    require(isinstance(body,dict) and set(body)=={"schema","policy_sha256","previous_sha256",
            "sequence","from_height","from_hash","through_height","as_of","evidence","report"},
            "segment envelope")
    end=body["through_height"]
    require(body["schema"]==SEGMENT and body["policy_sha256"]==check_policy(p)
            and body["previous_sha256"]==previous["tail"]
            and type(body["sequence"]) is int and body["sequence"]==previous["segments"]+1
            and type(body["from_height"]) is int and body["from_height"]==previous["height"]
            and body["from_hash"]==previous["block"]
            and type(end) is int and 0<end-previous["height"]<=128 and end<2**63,
            "segment lineage")
    now=timestamp(body["as_of"])
    require(previous["as_of"] is None or now>=timestamp(previous["as_of"]),"verification time reversed")
    evidence=body["evidence"]
    require(isinstance(evidence,list) and len(evidence)==2,"two evidence captures required")
    reports=[]
    for e in evidence:
        require(isinstance(e,dict) and len(e["entries"])==end-previous["height"]+1
                and number(e["entries"][0]["commit"]["signed_header"]["header"]["height"])==previous["height"],
                "header sequence length or start")
        reports.append(obs.verify(e,anchor=previous["block"],network=p["network"],
                       genesis=p["genesis"],authority=p["authority"],as_of=body["as_of"],
                       trusting_seconds=p["trusting_seconds"],last_height=end))
    report=reports[0]
    require(report==reports[1] and report==body["report"] and c.hash_ok(report["last_block"])
            and c.hash_ok(report["app_hash"]),"peer or stored report mismatch")
    before=previous["report"]
    if before is not None and before["record"] is not None:
        old=before["record"];new=report["record"]
        require(new is not None and number(new["WindowEnd"])>=number(old["WindowEnd"])
                and number(new["IncludedHeight"])>=number(old["IncludedHeight"]),"keeper observation rollback")
        if new["WindowEnd"]==old["WindowEnd"]:
            require(new==old,"immutable keeper record changed")
        elif new["PreviousWindow"]==old["WindowEnd"]:
            require(new["PreviousRecordSHA256"]==old["RecordSHA256"],"observed predecessor mismatch")
    return {"height":end,"block":report["last_block"],"report":report,"as_of":body["as_of"],
            "segments":body["sequence"],"bytes":previous["bytes"],"tail":c.pin(SEGMENT,body)}


def verify(root,p,tail):
    check_policy(p)
    require(c.hash_ok(tail),"external tail required")
    pins=[];cursor=tail;total=0
    while cursor:
        require(len(pins)<MAX_SEGMENTS,"journal scan budget")
        body,size=read(root,cursor);total+=size
        require(total<=MAX_TOTAL_BYTES,"journal byte budget")
        pins.append(cursor)
        cursor=body["previous_sha256"]
    state=initial(p)
    for pin in reversed(pins):
        body,size=read(root,pin)
        state=replay_segment(p,state,body);state["bytes"]+=size
        require(state["tail"]==pin and state["bytes"]<=MAX_TOTAL_BYTES,"replay pin or byte budget")
    return state


def append(root,p,expected,items):
    """Append explicit evidence pairs; no automatic mutable HEAD or fork choice.

    On failure published objects may be unreferenced; caller's tail is unchanged.
    """
    check_policy(p)
    state=verify(root,p,expected) if expected else initial(p)
    require(isinstance(items,list) and 1<=len(items)<=MAX_SEGMENTS-state["segments"],"segment count budget")
    for item in items:
        end=item["through_height"];at=item["as_of"];evidence=item["evidence"]
        require(type(end) is int and 0<end-state["height"]<=128 and end<2**63,"segment range")
        require(isinstance(evidence,list) and len(evidence)==2,"two evidence captures required")
        # Obtain a fresh report from the actual verifier, then replay both
        # captures before publishing. Reports supplied by callers are ignored.
        report=obs.verify(evidence[0],anchor=state["block"],network=p["network"],genesis=p["genesis"],
                          authority=p["authority"],as_of=at,trusting_seconds=p["trusting_seconds"],last_height=end)
        body={"schema":SEGMENT,"policy_sha256":check_policy(p),"previous_sha256":state["tail"],
              "sequence":state["segments"]+1,"from_height":state["height"],"from_hash":state["block"],
              "through_height":end,"as_of":at,"evidence":evidence,"report":report}
        next_state=replay_segment(p,state,body)
        size=len(cp.canonical(body))
        require(size<=MAX_SEGMENT_BYTES and state["bytes"]+size<=MAX_TOTAL_BYTES,"journal byte budget")
        pin,size=publish(root,body)
        require(pin==next_state["tail"],"publication mismatch")
        next_state["bytes"]+=size;state=next_state
    return state


def summary(p,state):
    return {"schema":"inpinity.knowledge-observation-journal.review.v1","policy_sha256":check_policy(p),
            "tail_sha256":state["tail"],"segments":state["segments"],"bytes":state["bytes"],
            "verified_through_height":str(state["height"]),"last_block":state["block"],
            "last_verification_time":state["as_of"],"observation":state["report"],
            "historical_replay_verified":True,"current_freshness_verified":False,
            "independent_anchor_authenticated":False,"independent_peer_identity_verified":False,
            "execution_authorized":False,"active_knowledge":False}


def load(path,limit):
    require(not path.is_symlink() and path.is_file(),"invalid input file")
    return json.loads(cp.read(path,limit),object_pairs_hook=unique)


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root",type=Path,required=True)
    parser.add_argument("--policy",type=Path,required=True)
    parser.add_argument("--expect-policy",required=True)
    parser.add_argument("--expect",required=True,help="independently retained tail; empty only for new lineage")
    sub=parser.add_subparsers(dest="action",required=True)
    sub.add_parser("verify")
    a=sub.add_parser("append")
    a.add_argument("--primary",type=Path,required=True)
    a.add_argument("--peer",type=Path,required=True)
    a.add_argument("--through-height",type=int,required=True)
    a.add_argument("--as-of",required=True)
    args=parser.parse_args()
    try:
        p=load(args.policy,65536)
        require(check_policy(p)==args.expect_policy,"external policy pin mismatch")
        if args.action=="verify":
            state=verify(args.root,p,args.expect)
        else:
            state=append(args.root,p,args.expect,[{"through_height":args.through_height,"as_of":args.as_of,
                "evidence":[load(args.primary,cp.MAX_EVIDENCE),load(args.peer,cp.MAX_EVIDENCE)]}])
        print(json.dumps(summary(p,state),indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,subprocess.SubprocessError) as exc:
        parser.error(str(exc))


if __name__=="__main__":
    main()
