#!/usr/bin/env python3
"""Explicit proof-backed private knowledge outbox. Never signs or broadcasts."""
import argparse
import json
from pathlib import Path
import re
import shutil
import subprocess
from datetime import datetime

import recovery_checkpoint as cp
import knowledge_observation  # existing local AI module path
from knowledge import continuity as c, active_snapshot as local, private_genome_commitment as opening

PLAN="inpinity.private-genome-cycle.plan.v1"
WORK="inpinity.private-genome-cycle.work.v1"
MAX_WORK=64*1024


def require(ok,message):
    if not ok:raise ValueError(message)


def verify_pair(evidence,*,network,authority,anchor,anchor_height,last_height,as_of,trusting_seconds):
    require(isinstance(evidence,list) and len(evidence)==2 and c.hash_ok(anchor) and
            re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,95}",network) and
            re.fullmatch(r"[a-z0-9]{1,255}",authority) and
            type(anchor_height) is int and type(last_height) is int and
            0<anchor_height<last_height<2**63 and last_height-anchor_height<=128 and
            type(trusting_seconds) is int and 0<trusting_seconds<=14*86400,
            "invalid private observation policy")
    require(isinstance(as_of,str) and len(as_of)<=64 and datetime.fromisoformat(as_of.replace("Z","+00:00")).utcoffset() is not None,
            "explicit verification time required")
    reports=[]
    for e in evidence:
        require(isinstance(e,dict) and set(e)=={"entries","head","record"} and
                isinstance(e["entries"],list) and len(e["entries"])==last_height-anchor_height+1 and
                str(e["entries"][0]["commit"]["signed_header"]["header"]["height"])==str(anchor_height),
                "private evidence range")
        raw=cp.canonical(e)
        require(len(raw)<=cp.MAX_EVIDENCE,"evidence size")
        result=subprocess.run(["go","run","-mod=readonly","./cmd/checkpointverify","--private-genome-head",
                    anchor,network,opening.GENESIS,authority,as_of,str(trusting_seconds),str(last_height)],
                    input=raw,cwd=cp.CHAIN,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=120)
        require(result.returncode==0 and 0<len(result.stdout)<=MAX_WORK,"private head verifier rejected evidence")
        reports.append(json.loads(result.stdout,object_pairs_hook=local.unique))
    r=reports[0]
    require(r==reports[1] and r["schema"]=="inpinity.private-genome-head-observation.study.v1" and
            r["network"]==network and r["expected_genesis_root"]==opening.GENESIS and r["authority"]==authority and
            r["anchor"]==anchor and r["verified_through_height"]==str(last_height) and
            r["state_height"]==str(last_height-1) and c.hash_ok(r["last_block"]) and c.hash_ok(r["app_hash"]) and
            r["header_lineage_verified_relative_to_anchor"] is True,"peer observation mismatch")
    empty=r["record"] is None
    require(r["private_prefix_empty_verified_relative_to_anchor"] is empty and
            r["empty_head_verified"] is empty and
            r["nonempty_head_verified_relative_to_anchor"] is (not empty),"private proof classification")
    for flag in ("independent_anchor_authenticated","latest_network_tip_verified","private_opening_verified",
                 "backup_availability_verified","genesis_state_proof_verified"):
        require(r[flag] is False,"unexpected proof claim")
    return dict(r,anchor_height=anchor_height)


def head(report):
    r=report["record"]
    if r is None:return 0,""
    return r["WindowEnd"],r["RecordSHA256"]


def plan(report,known_record):
    """Internal pure policy: use only a freshly returned verify_pair report."""
    require(known_record=="" or c.hash_ok(known_record),"explicit local predecessor required")
    h=int(report["verified_through_height"])
    w,pin=head(report)
    eligible=max(0,h-2)//100*100
    require(type(w) is int and 0<=w<=eligible and w%100==0,"head outside eligible history")
    target=eligible if eligible>w and h<eligible+100 else 0
    if pin!=known_record:action="reconcile_head"
    elif target:action="prepare_verified_backup"
    else:action="idle"
    body={"schema":PLAN,"network":report["network"],"genesis_root":report["expected_genesis_root"],
          "authority":report["authority"],"observed_header":h,"observed_block":report["last_block"],
          "observed_app_hash":report["app_hash"],"head_window":w,"head_record":pin,
          "known_record":known_record,"target_window":target if action=="prepare_verified_backup" else 0,
          "missing_windows":(target-w)//100-1 if action=="prepare_verified_backup" else 0,
          "action":action,"historical_observation_only":True,"execution_authorized":False,
          "signed":False,"broadcast":False}
    return dict(body,plan_sha256=c.pin(PLAN,body))


def read_json(path,limit):
    path=Path(path)
    require(path.is_file() and not path.is_symlink(),"expected local regular file")
    raw=cp.read(path,limit)
    return json.loads(raw,object_pairs_hook=local.unique),raw


def work_pin(body):
    return c.pin(WORK,body)


def message(request):
    return {"@type":"/inpinity.ai.v1.MsgSubmitPrivateGenome","authority":request["authority"],
            "window_end":request["window_end"],"expected_previous_record_sha256":request["expected_previous_record_sha256"],
            "commitment_sha256":request["commitment_sha256"]}


def load_work(folder,expected):
    folder=Path(folder)
    require(folder.is_dir() and not folder.is_symlink() and folder.stat().st_mode&0o077==0,
            "private outbox directory required")
    body,raw=read_json(folder/"work.json",MAX_WORK)
    require(c.hash_ok(expected) and c.canonical(body)==raw and work_pin(body)==expected and
            set(body)=={"schema","plan","request","message"} and body["schema"]==WORK,"work pin or encoding")
    p=body["plan"];r=body["request"]
    require(isinstance(p,dict) and p.get("schema")==PLAN and p.get("action")=="prepare_verified_backup" and
            c.pin(PLAN,{k:v for k,v in p.items() if k!="plan_sha256"})==p["plan_sha256"] and
            r["chain_id"]==p["network"] and r["genesis_root"]==p["genesis_root"] and
            r["authority"]==p["authority"] and r["window_end"]==str(p["target_window"]) and
            r["expected_previous_record_sha256"]==p["head_record"],"work plan mismatch")
    private=opening.read_opening(folder/"opening.json")
    require(opening.public_request(private,r["commitment_sha256"])==r and message(r)==body["message"],
            "outbox opening or public allowlist mismatch")
    return body


def prepare(report,known_record,expected_plan,*,outbox,archive,ciphertext,capture,manifest,identity):
    p=plan(report,known_record)
    require(p["plan_sha256"]==expected_plan and p["action"]=="prepare_verified_backup","stale or ineligible plan")
    root=Path(outbox)
    require(root.is_dir() and not root.is_symlink() and root.stat().st_mode&0o077==0,
            "existing private outbox root required")
    folder=root/str(p["target_window"])
    # Exclusive per-window reservation: no replacement of previous
    # nonce after retry or crash. Operator must reconcile existing work.
    folder.mkdir(mode=0o700,exist_ok=False)
    try:
        private=opening.prepare(archive=archive,ciphertext=ciphertext,capture=capture,manifest=manifest,
                                identity=identity,network=p["network"],authority=p["authority"],
                                window=str(p["target_window"]),previous=p["head_record"])
        request=opening.public_request(private,private["commitment_sha256"])
        body={"schema":WORK,"plan":p,"request":request,"message":message(request)}
        local.write_new(folder/"opening.json",private)
        local.write_new(folder/"work.json",body)
        pin=work_pin(body)
        load_work(folder,pin)
        return {"work_sha256":pin,"window_end":request["window_end"],"commitment_sha256":request["commitment_sha256"],
                "archive_replay_verified_at_preparation":True,"signed":False,"broadcast":False,"execution_authorized":False}
    except BaseException:
        shutil.rmtree(folder)
        raise


def reconcile(report,folder,expected):
    body=load_work(folder,expected)
    r=body["request"];p=body["plan"]
    require(report["network"]==r["chain_id"] and report["expected_genesis_root"]==r["genesis_root"] and
            report["authority"]==r["authority"],"outbox belongs to another identity")
    h=int(report["verified_through_height"])
    require(h>=p["observed_header"] and (h!=p["observed_header"] or report["last_block"]==p["observed_block"]),
            "outbox observation rollback or conflict")
    if h>p["observed_header"]:
        require(report["anchor"]==p["observed_block"] and report["anchor_height"]==p["observed_header"],
                "reconciliation requires a header chain from the original work observation")
    w,pin=head(report);target=int(r["window_end"])
    require(w>=p["head_window"],"head rollback")
    current=report["record"]
    if w==target:
        matched=current["CommitmentSHA256"]==r["commitment_sha256"] and current["PreviousRecordSHA256"]==r["expected_previous_record_sha256"]
        action="included_at_observed_head" if matched else "conflicting_commitment"
    elif w>target:action="historical_record_proof_required"
    elif pin!=r["expected_previous_record_sha256"]:action="predecessor_changed"
    elif h>=target+100:action="expired"
    else:action="pending_manual_approval"
    result={"work_sha256":expected,"action":action,"window_end":r["window_end"],"observed_header":h,
            "observed_head_record":pin,"stored_at_observed_head":action=="included_at_observed_head",
            "transaction_inclusion_verified":False,"archive_replay_verified_now":False,
            "latest_network_tip_verified":False,"execution_authorized":False,"signed":False,"broadcast":False}
    # This is a message body, not a signed tx or authorization. Only
    # expose for manual review when predecessor and deadline still fit.
    if action=="pending_manual_approval":result["unsigned_message"]=body["message"]
    return result


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--evidence",required=True,type=Path,action="append")
    for k in ("network","authority","anchor","as-of"):parser.add_argument("--"+k,required=True)
    for k in ("anchor-height","last-height","trusting-seconds"):parser.add_argument("--"+k,required=True,type=int)
    sub=parser.add_subparsers(dest="action",required=True)
    a=sub.add_parser("plan");a.add_argument("--known-record",required=True)
    a=sub.add_parser("prepare")
    for k in ("known-record","expect-plan","ciphertext","capture","manifest"):a.add_argument("--"+k,required=True)
    for k in ("outbox","archive","identity"):a.add_argument("--"+k,required=True,type=Path)
    a=sub.add_parser("reconcile");a.add_argument("--work",required=True,type=Path);a.add_argument("--expect-work",required=True)
    args=parser.parse_args()
    try:
        require(len(args.evidence)==2,"two evidence inputs required")
        evidence=[read_json(path,cp.MAX_EVIDENCE)[0] for path in args.evidence]
        report=verify_pair(evidence,network=args.network,authority=args.authority,anchor=args.anchor,
                    anchor_height=args.anchor_height,last_height=args.last_height,as_of=args.as_of,trusting_seconds=args.trusting_seconds)
        if args.action=="plan":result=plan(report,args.known_record)
        elif args.action=="prepare":
            result=prepare(report,args.known_record,args.expect_plan,outbox=args.outbox,archive=args.archive,
                           ciphertext=args.ciphertext,capture=args.capture,manifest=args.manifest,identity=args.identity)
        else:result=reconcile(report,args.work,args.expect_work)
        print(json.dumps(result,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,EOFError,subprocess.SubprocessError) as exc:
        # Never output private opening fields or raw subprocess messages.
        parser.error("private cycle rejected ("+type(exc).__name__+")")


if __name__=="__main__":
    main()
