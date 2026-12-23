#!/usr/bin/env python3
"""Explicit one-shot private knowledge cycle. No signer or broadcaster.

A fresh per-window directory retains completed steps, including private
plaintext. Use protected storage. Incomplete runs require operator review.
"""
import argparse
from contextlib import contextmanager
import fcntl
import os
import stat
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess

import private_genome_cycle as cycle
from knowledge import (active_snapshot as local, continuity as c,
                       coordinated_genome as coordinated, encrypted_genome as encrypted,
                       unified_genome as unified)
import knowledge_health as health

SCHEMA="inpinity.private-knowledge-orchestrator.v1"
STAGE=SCHEMA+".stage"
MAX_CONFIG=128*1024


def require(ok,message):
    if not ok:raise ValueError(message)


def private_root(path):
    p=Path(path)
    require(p.is_dir() and not p.is_symlink() and p.stat().st_mode&0o077==0,
            "existing private cycle directory required")
    return p


@contextmanager
def locked(folder):
    """Single cooperating writer on a protected local Unix filesystem."""
    fd=os.open(folder/".cycle.lock",os.O_RDWR|os.O_CREAT|os.O_NOFOLLOW,0o600)
    try:
        info=os.fstat(fd)
        require(stat.S_ISREG(info.st_mode) and info.st_mode&0o077==0 and info.st_nlink==1,
                "private cycle lock required")
        fcntl.flock(fd,fcntl.LOCK_EX|fcntl.LOCK_NB)
        yield
    finally:
        os.close(fd)


def recipient_for(identity):
    key=encrypted.native_identity(identity)
    exe=shutil.which("age-keygen")
    require(exe is not None,"age-keygen required")
    result=subprocess.run([exe,"-y",str(key)],capture_output=True,timeout=20,check=True)
    require(len(result.stdout)<=256,"recipient output budget")
    return result.stdout.decode("ascii").strip()


def capture_args(config):
    keys={"databases","expected_lesson_head","expected_memory_checkpoint",
          "recall_artifacts","dictionary_sources","model_reports","browser_export"}
    require(isinstance(config,dict) and set(config)==keys,"capture configuration shape")
    require(isinstance(config["databases"],dict) and set(config["databases"])==set(coordinated.DATABASES),
            "four selected databases required")
    require(c.hash_ok(config["expected_lesson_head"]) and c.hash_ok(config["expected_memory_checkpoint"]),
            "original detached ledger pins required")
    def path(v):
        require(isinstance(v,str) and 0<len(v)<=4096 and Path(v).is_absolute(),"explicit absolute input path required")
        return Path(v)
    sources=config["dictionary_sources"];models=config["model_reports"]
    require(isinstance(sources,dict) and 1<=len(sources)<=64 and all(isinstance(k,str) for k in sources),
            "selected dictionary sources")
    require(isinstance(models,list) and 1<=len(models)<=64,"selected model reports")
    return dict(databases={k:path(v) for k,v in config["databases"].items()},
                expected_lesson_head=config["expected_lesson_head"],
                expected_memory_checkpoint=config["expected_memory_checkpoint"],
                recall_artifacts=path(config["recall_artifacts"]),
                dictionary_sources={k:str(path(v)) for k,v in sources.items()},
                model_reports=[path(v) for v in models],
                browser_export=path(config["browser_export"]) if config["browser_export"] is not None else None)


def run(report,known_record,expected_plan,*,root,config,expected_config,primary,recovery):
    # The CLI obtains report from actual signed evidence verification.
    # This internal entry point is not a verifier of arbitrary reports.
    p=cycle.plan(report,known_record)
    require(p["action"]=="prepare_verified_backup" and p["plan_sha256"]==expected_plan,
            "reviewed eligible plan required")
    require(c.hash_ok(expected_config) and c.pin(SCHEMA+".config",config)==expected_config,
            "reviewed capture configuration pin required")
    args=capture_args(config)
    root=private_root(root)
    encrypted.executable()
    recipients=encrypted.recipients([recipient_for(primary),recipient_for(recovery)])
    require(len(recipients)==2,"distinct primary and recovery recipients required")
    folder=root/str(p["target_window"])
    # The root must be dedicated to one network/authority. Existing
    # windows (including partial work) are never replaced or removed.
    folder.mkdir(mode=0o700,exist_ok=False)
    with locked(folder):
        previous="";stage_no=0
        def stage(name,payload):
            nonlocal previous,stage_no
            stage_no+=1
            body={"schema":STAGE,"stage":name,"ordinal":stage_no,"previous_sha256":previous,
                  "plan_sha256":expected_plan,"payload":payload}
            pin=c.pin(STAGE,body)
            local.write_new(folder/(str(stage_no).zfill(2)+"-"+name+".json"),body)
            previous=pin
        # Deliberately retain successful stages on any exception. No automatic
        # cleanup or restart can silently regenerate an already prepared nonce.
        stage("reserved",{"plan":p,"config_sha256":expected_config})
        captured=coordinated.capture(**args,destination=folder/"package")
        cp,mp=captured["capture_sha256"],captured["manifest_sha256"]
        stage("captured",{"capture_sha256":cp,"manifest_sha256":mp})
        sealed=encrypted.seal(folder/"package",cp,mp,recipients,folder/"backup.age")
        cipher=sealed["ciphertext_sha256"]
        stage("sealed",{"ciphertext_sha256":cipher})
        # Two distinct identities must independently decrypt and replay the
        # exact ciphertext. The original source package remains protected.
        a=health.inspect_encrypted(folder/"backup.age",cipher,cp,mp,primary)
        b=health.inspect_encrypted(folder/"backup.age",cipher,cp,mp,recovery)
        require(a["components"]==b["components"]==health.project(captured["components"],"encrypted")["components"],
                "recovery component disagreement")
        health_pin=health.publish(folder/"health.json",b)["health_sha256"]
        stage("recovered",{"primary_replay_verified":True,"recovery_replay_verified":True,
                           "health_sha256":health_pin})
        outbox=folder/"outbox";outbox.mkdir(mode=0o700)
        work=cycle.prepare(report,known_record,expected_plan,outbox=outbox,archive=folder/"backup.age",
                           ciphertext=cipher,capture=cp,manifest=mp,identity=primary)
        require(work["archive_replay_verified_at_preparation"] is True and work["signed"] is False
                and work["broadcast"] is False,"outbox preparation profile")
        stage("prepared",{"work_sha256":work["work_sha256"],"commitment_sha256":work["commitment_sha256"]})
        receipt={"schema":SCHEMA,"window_end":work["window_end"],"plan_sha256":expected_plan,
                 "last_stage_sha256":previous,"work_sha256":work["work_sha256"],
                 "commitment_sha256":work["commitment_sha256"],"health_sha256":health_pin,
                 "dual_recipient_replay_verified":True,"historical_observation_only":True,
                 "fresh_reconciliation_required":True,"signed":False,"broadcast":False,
                 "execution_authorized":False,"stored_on_chain":False}
        local.write_new(folder/"CYCLE.json",receipt)
        return dict(receipt,cycle_sha256=c.pin(SCHEMA,receipt))


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--evidence",required=True,type=Path,action="append")
    for k in ("network","authority","anchor","as-of","known-record","expect-plan","expect-config"):
        parser.add_argument("--"+k,required=True)
    for k in ("anchor-height","last-height","trusting-seconds"):
        parser.add_argument("--"+k,required=True,type=int)
    for k in ("root","config","primary","recovery"):
        parser.add_argument("--"+k,required=True,type=Path)
    a=parser.parse_args()
    try:
        require(len(a.evidence)==2,"two private evidence files required")
        config,_=cycle.read_json(a.config,MAX_CONFIG)
        evidence=[cycle.read_json(path,cycle.cp.MAX_EVIDENCE)[0] for path in a.evidence]
        report=cycle.verify_pair(evidence,network=a.network,authority=a.authority,anchor=a.anchor,
                    anchor_height=a.anchor_height,last_height=a.last_height,as_of=a.as_of,
                    trusting_seconds=a.trusting_seconds)
        result=run(report,a.known_record,a.expect_plan,root=a.root,config=config,
                   expected_config=a.expect_config,primary=a.primary,recovery=a.recovery)
        print(json.dumps(result,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,EOFError,sqlite3.Error,subprocess.SubprocessError) as exc:
        parser.error("knowledge orchestration stopped ("+type(exc).__name__+"); inspect protected stage files")


if __name__=="__main__":main()
