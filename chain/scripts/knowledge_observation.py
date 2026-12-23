#!/usr/bin/env python3
"""Read-only proof-backed scheduler observation, not an automatic submitter."""
import argparse
import base64
import hashlib
import json
from pathlib import Path
import subprocess
import sys

from block_evidence import require, hash32, number, rpc_client
from native_migration_inventory import unique
import recovery_checkpoint as cp

sys.path.insert(0,str(cp.CHAIN/"ai-engine"))
from knowledge import continuity as c, continuity_pages as pages, continuity_scheduler as scheduler

SCHEMA="inpinity.knowledge-observation.plan.v1"


def state_query(rpc,key,height,*,allow_absence=False,allow_either=False):
    require(not (allow_absence and allow_either),"ambiguous state query mode")
    response=rpc("abci_query",path=json.dumps("/store/ai/key"),
                 data="0x"+key.hex(),height=height,prove="true")["response"]
    require(number(response.get("code",0))==0 and number(response["height"])==height,"AI state query")
    require(base64.b64decode(response["key"],validate=True)==key,"AI state key mismatch")
    require(response.get("proofOps"),"AI state proof required")
    value=response.get("value")
    if allow_absence:
        require(value is None or value=="","checkpoint namespace lower bound must be absent")
    elif not allow_either:
        require(value,"nonempty AI head/record proof required")
    return {"Key":response["key"],"Value":value,"Proof":response["proofOps"]}


def capture(rpc,network,anchor_height,last_height,witness,*,empty=False):
    require(type(anchor_height) is int and type(last_height) is int
            and 0<anchor_height<last_height<2**63 and last_height-anchor_height<=128,"adjacent window budget")
    status=rpc("status")
    require(status["node_info"]["network"]==network and status["sync_info"]["catching_up"] is False
            and number(status["sync_info"]["latest_block_height"])>last_height,
            "requested signed header is not historical on selected node")
    entries=[]
    total=0
    for height in range(anchor_height,last_height+1):
        row={"commit":rpc("commit",height=height),"validators":cp.validators(rpc,height)}
        total+=len(cp.canonical(row))
        require(total<=cp.MAX_EVIDENCE,"header evidence budget")
        entries.append(row)
    state_height=last_height-1
    if empty:
        require(witness is None,"empty observation must not include a study witness")
        absence=state_query(rpc,b"\x07",state_height,allow_absence=True)
        evidence={"entries":entries,"head":absence,"record":None,"witness":None}
        require(len(cp.canonical(evidence))<=cp.MAX_EVIDENCE,"observation evidence budget")
        return evidence
    require(isinstance(witness,dict),"study witness required")
    head=state_query(rpc,b"\x07"+bytes(8),state_height)
    raw=base64.b64decode(head["Value"],validate=True)
    require(len(raw)==8,"invalid head pointer length")
    window=int.from_bytes(raw,"big")
    require(0<window<state_height and window%100==0,"invalid head window")
    record=state_query(rpc,b"\x07"+raw,state_height)
    evidence={"entries":entries,"head":head,"record":record,"witness":witness}
    require(len(cp.canonical(evidence))<=cp.MAX_EVIDENCE,"observation evidence budget")
    return evidence


def verify(evidence,*,anchor,network,genesis,authority,as_of,trusting_seconds,last_height):
    require(hash32(anchor)==anchor and hash32(genesis)==genesis and
            type(last_height) is int and 1<last_height<2**63 and
            type(trusting_seconds) is int and 0<trusting_seconds<=14*86400,"invalid observation policy")
    raw=cp.canonical(evidence)
    require(len(raw)<=cp.MAX_EVIDENCE,"observation evidence budget")
    command=["go","run","-mod=readonly","./cmd/checkpointverify","--knowledge-head",
             anchor,network,genesis,authority,as_of,str(trusting_seconds),str(last_height)]
    out=subprocess.run(command,cwd=cp.CHAIN,input=raw,stdout=subprocess.PIPE,check=True,timeout=120)
    report=json.loads(out.stdout,object_pairs_hook=unique)
    require(report["schema"]=="inpinity.knowledge-head-observation.study.v1" and
            report["anchor"]==anchor and report["network"]==network and
            report["expected_genesis_root"]==genesis and report["authority"]==authority and
            report["verified_through_height"]==str(last_height) and report["state_height"]==str(last_height-1) and
            report["header_lineage_verified_relative_to_anchor"] is True,"unexpected verifier output")
    empty=evidence.get("record") is None and evidence.get("witness") is None
    require(report["nonempty_head_verified_relative_to_anchor"] is (not empty) and
            report["checkpoint_prefix_empty_verified_relative_to_anchor"] is empty and
            report["empty_head_verified"] is empty and
            ((report["record"] is None) if empty else isinstance(report["record"],dict)),
            "unexpected observation proof classification")
    for flag in ("independent_anchor_authenticated","genesis_state_proof_verified","latest_network_tip_verified",
                 "semantic_replay_verified","active_knowledge"):
        require(report[flag] is False,"unexpected verifier authority")
    return report


def local_plan(report,archive,tail):
    """Only call with the just-returned verifier result, never imported reports."""
    record=report["record"]
    height=number(report["verified_through_height"])
    require(number(report["state_height"])==height-1,"observation height mismatch")
    if record is None:
        require(report["empty_head_verified"] is True and
                report["checkpoint_prefix_empty_verified_relative_to_anchor"] is True and
                report["nonempty_head_verified_relative_to_anchor"] is False,
                "empty namespace not proven")
        p=scheduler.plan(network=report["network"],genesis=report["expected_genesis_root"],
                         observed_tip=height,archive_root=archive,tail=tail,
                         keeper_window=0,keeper_record="")
        return {"schema":SCHEMA,"observation":report,"scheduler_plan":p,
                "reconciliation":"checkpoint_namespace_empty_at_observed_state",
                "effective_action":p["action"],"historical_state_only":True,
                "latest_network_tip_verified":False,"execution_authorized":False,
                "signed":False,"broadcast":False}
    window=number(record["WindowEnd"])
    require(number(report["state_height"])==height-1 and number(record["IncludedHeight"])<=height-1,
            "record height mismatch")
    p=scheduler.plan(network=report["network"],genesis=report["expected_genesis_root"],
                     observed_tip=height,archive_root=archive,tail=tail,
                     keeper_window=window,keeper_record=record["RecordSHA256"])
    reconciliation="archive_behind_or_missing"
    if number(p["archive_window"])>=window:
        try:
            selected=pages.verify(archive,tail,window=str(window))["selected"]["passport"]
        except ValueError as exc:
            if str(exc)!="requested window not recorded":
                raise
            reconciliation="recorded_window_missing_locally"
        else:
            reconciliation=("passport_and_content_match" if
                            selected["passport_sha256"]==record["PassportSHA256"] and
                            selected["content_sha256"]==record["ContentSHA256"]
                            else "passport_or_content_conflict")
    # Keep the original scheduler plan digest intact. Do not expose a
    # conflicting plan as an actionable unsigned work authorization.
    action=p["action"] if reconciliation=="passport_and_content_match" else "reconcile_archive"
    body={"schema":SCHEMA,"observation":report,"scheduler_plan":p,
          "reconciliation":reconciliation,"effective_action":action,
          "historical_state_only":True,"latest_network_tip_verified":False,
          "execution_authorized":False,"signed":False,"broadcast":False}
    return body


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    source=parser.add_mutually_exclusive_group(required=True)
    source.add_argument("--evidence",type=Path)
    source.add_argument("--rpc-port",type=int)
    parser.add_argument("--anchor-height",type=int)
    parser.add_argument("--witness",type=Path)
    parser.add_argument("--empty",action="store_true",help="request a whole checkpoint namespace absence proof (RPC mode)")
    parser.add_argument("--anchor",required=True)
    parser.add_argument("--network",required=True)
    parser.add_argument("--genesis",required=True)
    parser.add_argument("--authority",required=True)
    parser.add_argument("--as-of",required=True)
    parser.add_argument("--trusting-seconds",type=int,required=True)
    parser.add_argument("--last-height",type=int,required=True)
    parser.add_argument("--archive",required=True,type=Path)
    parser.add_argument("--tail",required=True)
    args=parser.parse_args()
    try:
        if args.evidence:
            require(args.anchor_height is None and args.witness is None and not args.empty,"offline inputs only")
            evidence=json.loads(cp.read(args.evidence,cp.MAX_EVIDENCE),object_pairs_hook=unique)
        else:
            require(args.anchor_height is not None and (args.empty != (args.witness is not None)),
                    "anchor height and exactly one of --empty or --witness required")
            witness=None if args.empty else json.loads(cp.read(args.witness,65536),object_pairs_hook=unique)
            evidence=capture(rpc_client(args.rpc_port),args.network,args.anchor_height,args.last_height,witness,empty=args.empty)
        report=verify(evidence,anchor=args.anchor,network=args.network,genesis=args.genesis,
                      authority=args.authority,as_of=args.as_of,trusting_seconds=args.trusting_seconds,
                      last_height=args.last_height)
        body=local_plan(report,args.archive,args.tail)
        body["evidence_sha256"]=hashlib.sha256(cp.canonical(evidence)).hexdigest()
        body["verification_time"]=args.as_of
        body["trusting_seconds"]=args.trusting_seconds
        print(json.dumps({"body":body,"observation_plan_sha256":c.pin(SCHEMA,body)},indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,subprocess.SubprocessError) as exc:
        parser.error(str(exc))


if __name__=="__main__":
    main()
