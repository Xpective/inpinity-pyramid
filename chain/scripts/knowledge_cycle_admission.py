#!/usr/bin/env python3
"""Two-step manual admission review. Never constructs a signed transaction.

Historical signed evidence, local clock and selected storage are explicit
trust boundaries. A review pin is not a signature or execution permission.
"""
import argparse
from datetime import datetime, timezone, timedelta
import json
from pathlib import Path
import sqlite3
import subprocess

import knowledge_cycle_orchestrator as g
import knowledge_cycle_resume as resume
import knowledge_cycle_replica as replica
import private_genome_cycle as cycle
import knowledge_scoped_admission as scoped
from knowledge import continuity as c

SCHEMA="inpinity.private-knowledge-admission-review.v1"
EVIDENCE=SCHEMA+".evidence"
MAX_AGE_SECONDS=180
MIN_REMAINING_BLOCKS=12
require=g.require


def utc_now():
    return datetime.now(timezone.utc)


def observation_time(evidence):
    require(isinstance(evidence,list) and len(evidence)==2,"two private evidence inputs")
    values=[]
    for e in evidence:
        raw=e["entries"][-1]["commit"]["signed_header"]["header"]["time"]
        require(isinstance(raw,str) and len(raw)<=64,"header time")
        t=datetime.fromisoformat(raw.replace("Z","+00:00"))
        require(t.utcoffset() is not None,"timezone-aware header required")
        values.append(t.astimezone(timezone.utc))
    require(values[0]==values[1],"header time disagreement")
    return values[0]


def check_fresh(t,now):
    require(t<=now and now-t<timedelta(seconds=MAX_AGE_SECONDS),"observation too old or in future")


def review(evidence,*,source,replica_dir,expected_cycle,expected_replica,primary,recovery,
           network,authority,anchor,anchor_height,last_height,trusting_seconds,
           expected_review=None,allow_same_device_test=False,policy_evidence=None,operator=None):
    require((policy_evidence is None)==(operator is None),"both policy evidence and operator required")
    require(c.hash_ok(expected_cycle) and c.hash_ok(expected_replica),"independent retained pins required")
    require(expected_review is None or c.hash_ok(expected_review),"review pin")
    source=g.private_root(source);replica_dir=g.private_root(replica_dir)
    require(source.resolve()!=replica_dir.resolve() and
            not replica_dir.resolve().is_relative_to(source.resolve()) and
            not source.resolve().is_relative_to(replica_dir.resolve()),"separate replica directory required")
    different=source.stat().st_dev!=replica_dir.stat().st_dev
    require(different or allow_same_device_test is True,"separate filesystem device required")
    require(g.recipient_for(primary)!=g.recipient_for(recovery),"distinct recovery identities required")
    with g.locked(source):
        rows,stage=resume.stages(source)
        require(len(rows)==5,"complete original cycle required")
        receipt=resume.read_private(source/"CYCLE.json")
        require(c.pin(g.SCHEMA,receipt)==expected_cycle and receipt["last_stage_sha256"]==stage
                and receipt["window_end"]==source.name,"cycle identity")
        work_dir=source/"outbox"/receipt["window_end"]
        work=cycle.load_work(work_dir,receipt["work_sha256"])
        opening=cycle.opening.read_opening(work_dir/"opening.json")
        cipher,cp,mp=replica.validate_capsule({"schema":replica.CAPSULE,"cycle":receipt,
                                               "work":work,"opening":opening},expected_cycle)
        require(rows[1]["payload"]=={"capture_sha256":cp,"manifest_sha256":mp}
                and rows[2]["payload"]=={"ciphertext_sha256":cipher}
                and rows[4]["payload"]=={"work_sha256":receipt["work_sha256"],
                                         "commitment_sha256":receipt["commitment_sha256"]},
                "completed stage artifact binding")
        plan=work["plan"]
        require(network==plan["network"] and authority==plan["authority"] and
                anchor==plan["observed_block"] and anchor_height==plan["observed_header"] and
                type(last_height) is int and last_height>anchor_height,"fresh linked observation required")
        target=int(receipt["window_end"])
        remaining=target+100-last_height
        require(remaining>=MIN_REMAINING_BLOCKS,"insufficient observed admission margin")
        t=observation_time(evidence)
        check_fresh(t,utc_now())
        # Authenticate the original ciphertext and opening, not merely
        # the previous successful cycle receipt.
        checked=cycle.opening.verify(opening,receipt["commitment_sha256"],source/"backup.age",primary)
        require(checked["private_opening_verified"] is True and checked["archive_replay_verified"] is True,
                "original encrypted recovery failed")
        copied=replica.verify(replica_dir,expected_replica,expected_cycle,recovery)
        require(copied["encrypted_metadata_verified"] is True and copied["archive_replay_verified"] is True
                and copied["commitment_sha256"]==receipt["commitment_sha256"]
                and copied["window_end"]==receipt["window_end"]
                and (copied["different_source_device_observed_at_export"] is True or allow_same_device_test is True),
                "replica recovery policy failed")
        # Use the actual clock at verification, not a caller-supplied
        # historic as-of time. Recheck after the potentially slow replay.
        report=cycle.verify_pair(evidence,network=network,authority=authority,anchor=anchor,
                    anchor_height=anchor_height,last_height=last_height,as_of=utc_now().isoformat(),
                    trusting_seconds=trusting_seconds)
        require(report["verified_through_height"]==str(last_height),"observation height mismatch")
        result=cycle.reconcile(report,work_dir,receipt["work_sha256"])
        require(result["action"]=="pending_manual_approval" and result["unsigned_message"]==work["message"],
                "commitment no longer pending")
        check_fresh(t,utc_now())
        body={"schema":SCHEMA,"cycle_sha256":expected_cycle,"replica_sha256":expected_replica,
              "work_sha256":receipt["work_sha256"],"evidence_sha256":c.pin(EVIDENCE,evidence),
              "network":network,"authority":authority,"window_end":receipt["window_end"],
              "commitment_sha256":receipt["commitment_sha256"],"previous_record":work["request"]["expected_previous_record_sha256"],
              "observed_header":str(last_height),"observed_block":report["last_block"],"observed_app_hash":report["app_hash"],
              "anchor":anchor,"anchor_height":str(anchor_height),"trusting_seconds":trusting_seconds,
              "observed_header_time":t.isoformat(),"review_expires_at":(t+timedelta(seconds=MAX_AGE_SECONDS)).isoformat(),
              "remaining_blocks_at_observation":remaining,"minimum_remaining_blocks":MIN_REMAINING_BLOCKS,
              "original_replay_verified":True,"replica_replay_verified":True,
              "different_source_device_observed_now":different,
              "same_device_fixture_mode":allow_same_device_test,
              "latest_network_tip_verified":False,"physical_independence_verified":False,
              "account_sequence_verified":False,"fee_verified":False,"execution_authorized":False,
              "signed":False,"broadcast":False}
        # Existing legacy fixture review remains byte-compatible. A scoped
        # review cannot fall back to the legacy message on a failed proof.
        message=work["message"]
        if policy_evidence is not None:
            require(observation_time(policy_evidence)==t,"policy observation time differs")
            observed=scoped.verify(policy_evidence,network=network,authority=authority,anchor=anchor,
                       anchor_height=anchor_height,last_height=last_height,as_of=utc_now().isoformat(),
                       trusting_seconds=trusting_seconds)
            fields,message=scoped.prepare(observed,report,work["request"],operator,MIN_REMAINING_BLOCKS)
            check_fresh(t,utc_now())
            body.update(fields,schema=scoped.SCHEMA,policy_evidence_sha256=c.pin(scoped.EVIDENCE,policy_evidence))
        pin=c.pin(body["schema"],body)
        response=dict(body,review_sha256=pin)
        if expected_review is not None:
            require(pin==expected_review,"review changed; repeat manual review")
            # No fee, sequence, account number, signature, or transaction
            # envelope. A separate SDK signer must review these itself.
            response["unsigned_message"]=message
        return response


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--evidence",type=Path,required=True,action="append")
    for k in ("source","replica-dir","primary","recovery"):p.add_argument("--"+k,type=Path,required=True)
    for k in ("expect-cycle","expect-replica","network","authority","anchor"):p.add_argument("--"+k,required=True)
    for k in ("anchor-height","last-height","trusting-seconds"):p.add_argument("--"+k,type=int,required=True)
    p.add_argument("--policy-evidence",type=Path,action="append",help="two same-state policy proofs for scoped mode")
    p.add_argument("--operator",help="canonical delegated Inpinity SDK signer address")
    p.add_argument("--expect-review",help="repeat all checks before revealing the reviewed unsigned message")
    a=p.parse_args()
    try:
        require(len(a.evidence)==2,"two private evidence inputs")
        evidence=[cycle.read_json(path,cycle.cp.MAX_EVIDENCE)[0] for path in a.evidence]
        policy_evidence=None if a.policy_evidence is None else [cycle.read_json(path,cycle.cp.MAX_EVIDENCE)[0] for path in a.policy_evidence]
        result=review(evidence,source=a.source,replica_dir=a.replica_dir,expected_cycle=a.expect_cycle,
                    expected_replica=a.expect_replica,primary=a.primary,recovery=a.recovery,
                    network=a.network,authority=a.authority,anchor=a.anchor,anchor_height=a.anchor_height,
                    last_height=a.last_height,trusting_seconds=a.trusting_seconds,expected_review=a.expect_review,
                    policy_evidence=policy_evidence,operator=a.operator)
        print(json.dumps(result,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,EOFError,sqlite3.Error,subprocess.SubprocessError) as exc:
        p.error("manual admission review stopped ("+type(exc).__name__+")")


if __name__=="__main__":main()
