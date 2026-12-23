#!/usr/bin/env python3
"""Explicit encrypted replica export, verification and isolated restoration.

No private keys are copied. The original opening/work are encrypted in a
separate age capsule; the original Genome ciphertext is never re-encrypted.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess
import tempfile

import knowledge_cycle_orchestrator as g
import knowledge_cycle_resume as resume
import private_genome_cycle as cycle
from knowledge import active_snapshot as local, continuity as c

SCHEMA="inpinity.private-knowledge-replica.v1"
CAPSULE=SCHEMA+".capsule"
MAX_CAPSULE=512*1024
require=g.require
enc=g.encrypted


def copy_cipher(source,target,expected):
    enc.regular(source)
    h=hashlib.sha256();size=0
    with source.open("rb") as src, os.fdopen(os.open(target,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600),"wb") as dst:
        for chunk in iter(lambda:src.read(enc.CHUNK),b""):
            size+=len(chunk);require(size<=enc.MAX_CIPHER,"ciphertext budget")
            h.update(chunk);dst.write(chunk)
        require(size>0 and h.hexdigest()==expected,"source ciphertext mismatch")
        dst.flush();os.fsync(dst.fileno())
    require(enc.digest(target,enc.MAX_CIPHER)==(size,expected),"replica copy mismatch")


def seal_capsule(body,recipients,path):
    raw=c.canonical(body)
    require(0<len(raw)<=MAX_CAPSULE//2,"capsule budget")
    args=[enc.executable(),"--encrypt"]
    for recipient in enc.recipients(recipients):args.extend(("-r",recipient))
    with os.fdopen(os.open(path,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600),"wb") as f:
        subprocess.run(args,input=raw,stdout=f,stderr=subprocess.DEVNULL,check=True,timeout=60)
        f.flush();os.fsync(f.fileno())
    return enc.digest(path,MAX_CAPSULE)[1]


def open_capsule(path,pin,identity):
    require(enc.digest(path,MAX_CAPSULE)[1]==pin,"capsule ciphertext mismatch")
    # Read bounded ciphertext once and authenticate those exact bytes.
    with path.open("rb") as f:raw=f.read(MAX_CAPSULE+1)
    require(len(raw)<=MAX_CAPSULE and hashlib.sha256(raw).hexdigest()==pin,"capsule changed")
    result=subprocess.run([enc.executable(),"--decrypt","-i",str(enc.native_identity(identity))],
                          input=raw,capture_output=True,timeout=60)
    require(result.returncode==0 and 0<len(result.stdout)<=MAX_CAPSULE//2,"capsule authentication failed")
    body=json.loads(result.stdout,object_pairs_hook=local.unique)
    require(c.canonical(body)==result.stdout,"capsule encoding")
    return body


def validate_capsule(body,expected_cycle):
    require(isinstance(body,dict) and set(body)=={"schema","cycle","work","opening"}
            and body["schema"]==CAPSULE,"capsule profile")
    receipt=body["cycle"];work=body["work"];opening=body["opening"]
    require(c.hash_ok(expected_cycle) and c.pin(g.SCHEMA,receipt)==expected_cycle,"original cycle pin")
    require(set(receipt)=={"schema","window_end","plan_sha256","last_stage_sha256","work_sha256",
              "commitment_sha256","health_sha256","dual_recipient_replay_verified","historical_observation_only",
              "fresh_reconciliation_required","signed","broadcast","execution_authorized","stored_on_chain"}
            and receipt["schema"]==g.SCHEMA and
            all(receipt[k] is True for k in ("dual_recipient_replay_verified","historical_observation_only","fresh_reconciliation_required"))
            and all(receipt[k] is False for k in ("signed","broadcast","execution_authorized","stored_on_chain"))
            and all(c.hash_ok(receipt[k]) for k in ("plan_sha256","last_stage_sha256","work_sha256","commitment_sha256","health_sha256")),
            "original completion profile")
    # Reuse the existing work and opening verifier in a protected temporary
    # directory. No persistent plaintext metadata on the replica medium.
    with tempfile.TemporaryDirectory(prefix=".inpinity-replica-") as tmp:
        folder=Path(tmp)
        local.write_new(folder/"opening.json",opening);local.write_new(folder/"work.json",work)
        cycle.load_work(folder,receipt["work_sha256"])
    require(work["plan"]["plan_sha256"]==receipt["plan_sha256"]
            and work["request"]["window_end"]==receipt["window_end"]
            and work["request"]["commitment_sha256"]==receipt["commitment_sha256"],"cycle/work binding")
    return opening["fields"][6:9]


def verify(folder,expected,expected_cycle,identity,destination=None):
    folder=g.private_root(folder)
    require({p.name for p in folder.iterdir()}=={"backup.age","metadata.age","REPLICA.json"},"replica layout")
    for p in folder.iterdir():
        enc.regular(p);require(p.stat().st_mode&0o077==0,"private replica file")
    receipt=resume.read_private(folder/"REPLICA.json")
    require(c.hash_ok(expected) and c.pin(SCHEMA,receipt)==expected and
            set(receipt)=={"schema","cycle_sha256","capsule_sha256","ciphertext_sha256",
                          "different_source_device_observed","two_recipient_replays_at_export",
                          "continuous_availability_verified","stored_on_chain"} and receipt["schema"]==SCHEMA
            and receipt["cycle_sha256"]==expected_cycle and type(receipt["different_source_device_observed"]) is bool
            and receipt["two_recipient_replays_at_export"] is True
            and receipt["continuous_availability_verified"] is False and receipt["stored_on_chain"] is False,
            "replica receipt or detached pin")
    body=open_capsule(folder/"metadata.age",receipt["capsule_sha256"],identity)
    cipher,cp,mp=validate_capsule(body,expected_cycle)
    require(cipher==receipt["ciphertext_sha256"],"original ciphertext binding")
    if destination is None:
        checked=enc.open_vault(folder/"backup.age",cipher,cp,mp,identity)
    else:
        dest=Path(destination)
        parent=g.private_root(dest.parent)
        require(not dest.resolve().is_relative_to(folder.resolve()),"restore outside replica")
        dest.mkdir(mode=0o700,exist_ok=False)
        try:
            checked=enc.open_vault(folder/"backup.age",cipher,cp,mp,identity,dest/"package")
            g.coordinated.verify(dest/"package",cp,mp,dest/"state")
            out=dest/"work";out.mkdir(mode=0o700)
            local.write_new(out/"opening.json",body["opening"]);local.write_new(out/"work.json",body["work"])
            local.write_new(dest/"CYCLE.json",body["cycle"])
            cycle.load_work(out,body["cycle"]["work_sha256"])
            enc.sync_directory(dest);enc.sync_directory(parent)
        except BaseException:
            shutil.rmtree(dest);raise
    require(checked["age_authenticated"] is True and checked["component_replay_verified"] is True,"recovery replay")
    return {"replica_sha256":expected,"cycle_sha256":expected_cycle,
            "commitment_sha256":body["cycle"]["commitment_sha256"],"window_end":body["cycle"]["window_end"],
            "encrypted_metadata_verified":True,"archive_replay_verified":True,
            "restored_to_isolated_directory":destination is not None,
            "different_source_device_observed_at_export":receipt["different_source_device_observed"],
            "continuous_availability_verified":False,"chain_admission_verified":False,"live_activation":False}


def create(source,destination,expected_cycle,primary,recovery,*,allow_same_device=False):
    source=g.private_root(source);destination=Path(destination)
    parent=g.private_root(destination.parent)
    require(not destination.resolve().is_relative_to(source.resolve()) and not source.resolve().is_relative_to(destination.resolve()),
            "replica outside source cycle")
    different=source.stat().st_dev!=parent.stat().st_dev
    require(different or allow_same_device is True,"different filesystem device required")
    recipients=enc.recipients([g.recipient_for(primary),g.recipient_for(recovery)])
    with g.locked(source):
        rows,stage=resume.stages(source)
        require(len(rows)==5,"completed cycle required")
        receipt=resume.read_private(source/"CYCLE.json")
        require(c.hash_ok(expected_cycle) and c.pin(g.SCHEMA,receipt)==expected_cycle and
                receipt["last_stage_sha256"]==stage and receipt["window_end"]==source.name,
                "cycle stage binding")
        work_dir=source/"outbox"/receipt["window_end"]
        work=cycle.load_work(work_dir,receipt["work_sha256"])
        opening=cycle.opening.read_opening(work_dir/"opening.json")
        body={"schema":CAPSULE,"cycle":receipt,"work":work,"opening":opening}
        cipher,cp,mp=validate_capsule(body,expected_cycle)
        require(rows[1]["payload"]=={"capture_sha256":cp,"manifest_sha256":mp}
                and rows[2]["payload"]=={"ciphertext_sha256":cipher}
                and rows[0]["plan_sha256"]==receipt["plan_sha256"]
                and rows[3]["payload"]["health_sha256"]==receipt["health_sha256"]
                and rows[4]["payload"]=={"work_sha256":receipt["work_sha256"],"commitment_sha256":receipt["commitment_sha256"]},
                "completed stage artifact binding")
        destination.mkdir(mode=0o700,exist_ok=False)
        try:
            copy_cipher(source/"backup.age",destination/"backup.age",cipher)
            capsule_pin=seal_capsule(body,recipients,destination/"metadata.age")
            for key in (primary,recovery):
                require(open_capsule(destination/"metadata.age",capsule_pin,key)==body,"replica metadata mismatch")
                checked=enc.open_vault(destination/"backup.age",cipher,cp,mp,key)
                require(checked["age_authenticated"] is True and checked["component_replay_verified"] is True,
                        "replica recovery failed")
            r={"schema":SCHEMA,"cycle_sha256":expected_cycle,"capsule_sha256":capsule_pin,
               "ciphertext_sha256":cipher,"different_source_device_observed":different,
               "two_recipient_replays_at_export":True,"continuous_availability_verified":False,"stored_on_chain":False}
            local.write_new(destination/"REPLICA.json",r)
            enc.sync_directory(destination);enc.sync_directory(parent)
            return {"replica_sha256":c.pin(SCHEMA,r),"cycle_sha256":expected_cycle,
                    "two_recipient_replays_verified":True,"different_source_device_observed":different,
                    "continuous_availability_verified":False,"chain_admission_verified":False,"live_activation":False}
        except BaseException:
            shutil.rmtree(destination);raise


def main():
    p=argparse.ArgumentParser(description=__doc__)
    sub=p.add_subparsers(dest="action",required=True)
    a=sub.add_parser("create")
    for k in ("source","destination","primary","recovery"):a.add_argument("--"+k,type=Path,required=True)
    a.add_argument("--allow-same-device-test",action="store_true")
    for name in ("verify","restore"):
        b=sub.add_parser(name);b.add_argument("--replica",type=Path,required=True)
        b.add_argument("--identity",type=Path,required=True);b.add_argument("--expect-replica",required=True)
        if name=="restore":b.add_argument("--destination",type=Path,required=True)
    for parser in sub.choices.values():parser.add_argument("--expect-cycle",required=True)
    args=p.parse_args()
    try:
        if args.action=="create":
            result=create(args.source,args.destination,args.expect_cycle,args.primary,args.recovery,
                          allow_same_device=args.allow_same_device_test)
        else:
            result=verify(args.replica,args.expect_replica,args.expect_cycle,args.identity,
                          getattr(args,"destination",None))
        print(json.dumps(result,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,EOFError,sqlite3.Error,subprocess.SubprocessError) as exc:
        p.error("replica operation stopped ("+type(exc).__name__+")")


if __name__=="__main__":main()
