#!/usr/bin/env python3
"""Explicit inspection and safe continuation of a previously captured cycle.

No recapture, adoption of unreceipted artifacts, signer or broadcaster.
Only trusted original plan/configuration and retained stage pins authorize
local continuation. All files remain private.
"""
import argparse
import json
from pathlib import Path
import sqlite3
import subprocess

import knowledge_cycle_orchestrator as g
import private_genome_cycle as cycle
from knowledge import continuity as c, active_snapshot as local
import knowledge_health as health

NAMES=("reserved","captured","sealed","recovered","prepared")
PAYLOADS=({"plan","config_sha256"},{"capture_sha256","manifest_sha256"},{"ciphertext_sha256"},
          {"primary_replay_verified","recovery_replay_verified","health_sha256"},
          {"work_sha256","commitment_sha256"})
LIMIT=128*1024
require=g.require


def filename(index):
    return str(index+1).zfill(2)+"-"+NAMES[index]+".json"


def present(path):
    return path.exists() or path.is_symlink()


def read_private(path):
    require(path.is_file() and not path.is_symlink() and path.stat().st_mode&0o077==0,
            "private regular receipt required")
    obj,raw=cycle.read_json(path,LIMIT)
    require(c.canonical(obj)==raw,"noncanonical receipt")
    return obj


def stages(folder):
    """Structural inspection only; a locally recomputed pin is not trust."""
    folder=g.private_root(folder)
    values=[];previous="";plan_pin=None
    for i,name in enumerate(NAMES):
        path=folder/filename(i)
        if not present(path):break
        row=read_private(path)
        require(isinstance(row,dict) and set(row)=={"schema","stage","ordinal","previous_sha256","plan_sha256","payload"}
                and row["schema"]==g.STAGE and row["stage"]==name and type(row["ordinal"]) is int
                and row["ordinal"]==i+1 and row["previous_sha256"]==previous
                and c.hash_ok(row["plan_sha256"]),"invalid stage lineage")
        if i==0:plan_pin=row["plan_sha256"]
        require(row["plan_sha256"]==plan_pin,"stage plan changed")
        data=row["payload"]
        require(isinstance(data,dict) and set(data)==PAYLOADS[i],"stage payload")
        for key,value in data.items():
            if key.endswith("_sha256"):require(c.hash_ok(value),"stage pin")
            elif key.endswith("_verified"):require(value is True,"stage replay flag")
        if i==0:
            plan=data["plan"]
            require(isinstance(plan,dict) and plan.get("schema")==cycle.PLAN
                    and plan.get("action")=="prepare_verified_backup"
                    and plan.get("plan_sha256")==plan_pin
                    and c.pin(cycle.PLAN,{k:v for k,v in plan.items() if k!="plan_sha256"})==plan_pin
                    and type(plan.get("target_window")) is int and plan["target_window"]>0
                    and plan["target_window"]%100==0 and folder.name==str(plan["target_window"]),
                    "reservation identity")
        previous=c.pin(g.STAGE,row);values.append(row)
    require(bool(values),"no complete reservation receipt")
    for i in range(len(values),len(NAMES)):
        require(not present(folder/filename(i)),"noncontiguous stage history")
    expected={".cycle.lock",*(filename(i) for i in range(len(values)))}
    for minimum,name in ((2,"package"),(3,"backup.age"),(4,"health.json"),(5,"outbox")):
        path=folder/name
        require(present(path)==(len(values)>=minimum),"missing or unreceipted artifact: "+name)
        if len(values)>=minimum:
            require(not path.is_symlink() and path.stat().st_mode&0o077==0,"private artifact required")
            expected.add(name)
    if present(folder/"CYCLE.json"):
        require(len(values)==5,"premature completion receipt");expected.add("CYCLE.json")
    require({p.name for p in folder.iterdir()}<=expected,"unexpected cycle artifact")
    return values,previous


def inspect(folder):
    values,pin=stages(folder)
    return {"last_stage":values[-1]["stage"],"candidate_stage_sha256":pin,
            "completion_receipt_present":present(folder/"CYCLE.json"),
            "structural_check_only":True,"external_pin_verified":False,
            "artifact_replay_verified":False,"execution_authorized":False}


def resume(report,known_record,expected_plan,*,folder,expected_config,expected_stage,primary,recovery):
    folder=g.private_root(folder)
    plan=cycle.plan(report,known_record)
    require(plan["action"]=="prepare_verified_backup" and plan["plan_sha256"]==expected_plan,
            "original reviewed plan required")
    require(c.hash_ok(expected_config) and c.hash_ok(expected_stage),"detached pins required")
    with g.locked(folder):
        rows,previous=stages(folder)
        require(previous==expected_stage and rows[0]["payload"]=={"plan":plan,"config_sha256":expected_config},
                "stage pin or reservation mismatch")
        require(len(rows)>=2,"no captured package; operator review required")
        recipients=g.encrypted.recipients([g.recipient_for(primary),g.recipient_for(recovery)])
        def append(name,payload):
            nonlocal previous
            i=len(rows)
            require(i<len(NAMES) and NAMES[i]==name,"invalid stage transition")
            row={"schema":g.STAGE,"stage":name,"ordinal":i+1,"previous_sha256":previous,
                 "plan_sha256":expected_plan,"payload":payload}
            local.write_new(folder/filename(i),row)
            rows.append(row);previous=c.pin(g.STAGE,row)
        captured=rows[1]["payload"];cp=captured["capture_sha256"];mp=captured["manifest_sha256"]
        verified=g.coordinated.verify(folder/"package",cp,mp)
        require(verified["capture_sha256"]==cp and verified["manifest_sha256"]==mp,"capture identity")
        archive=folder/"backup.age"
        if len(rows)==2:
            sealed=g.encrypted.seal(folder/"package",cp,mp,recipients,archive)
            append("sealed",{"ciphertext_sha256":sealed["ciphertext_sha256"]})
        cipher=rows[2]["payload"]["ciphertext_sha256"]
        a=health.inspect_encrypted(archive,cipher,cp,mp,primary)
        b=health.inspect_encrypted(archive,cipher,cp,mp,recovery)
        require(a["components"]==b["components"]==health.project(verified["components"],"encrypted")["components"],
                "recovery component disagreement")
        if len(rows)==3:
            pin=health.publish(folder/"health.json",b)["health_sha256"]
            append("recovered",{"primary_replay_verified":True,"recovery_replay_verified":True,"health_sha256":pin})
        health_pin=rows[3]["payload"]["health_sha256"]
        stored=read_private(folder/"health.json")
        # A previous local-clock timestamp is retained, not regenerated.
        require(isinstance(stored,dict) and isinstance(stored.get("reviewed_at"),str)
                and stored==dict(b,reviewed_at=stored["reviewed_at"])
                and c.pin(health.SCHEMA,stored)==health_pin,"health report mismatch")
        outbox=folder/"outbox"
        if len(rows)==4:
            outbox.mkdir(mode=0o700,exist_ok=False)
            result=cycle.prepare(report,known_record,expected_plan,outbox=outbox,archive=archive,
                                 ciphertext=cipher,capture=cp,manifest=mp,identity=primary)
            require(result["archive_replay_verified_at_preparation"] is True and result["signed"] is False
                    and result["broadcast"] is False,"outbox preparation profile")
            append("prepared",{"work_sha256":result["work_sha256"],"commitment_sha256":result["commitment_sha256"]})
        payload=rows[4]["payload"];work_pin=payload["work_sha256"];opaque=payload["commitment_sha256"]
        window=str(plan["target_window"])
        require({p.name for p in outbox.iterdir()}=={window},"outbox layout")
        work_dir=g.private_root(outbox/window)
        require({p.name for p in work_dir.iterdir()}=={"opening.json","work.json"},"work layout")
        work=cycle.load_work(work_dir,work_pin)
        opening=cycle.opening.read_opening(work_dir/"opening.json")
        require(work["plan"]==plan and work["request"]["commitment_sha256"]==opaque
                and opening["fields"][6:9]==[cipher,cp,mp],"prepared opening binding")
        receipt={"schema":g.SCHEMA,"window_end":window,"plan_sha256":expected_plan,
                 "last_stage_sha256":previous,"work_sha256":work_pin,"commitment_sha256":opaque,
                 "health_sha256":health_pin,"dual_recipient_replay_verified":True,"historical_observation_only":True,
                 "fresh_reconciliation_required":True,"signed":False,"broadcast":False,
                 "execution_authorized":False,"stored_on_chain":False}
        path=folder/"CYCLE.json"
        if present(path):
            require(read_private(path)==receipt,"completion receipt mismatch")
        else:local.write_new(path,receipt)
        return dict(receipt,cycle_sha256=c.pin(g.SCHEMA,receipt))


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    sub=parser.add_subparsers(dest="action",required=True)
    i=sub.add_parser("inspect");i.add_argument("--folder",required=True,type=Path)
    r=sub.add_parser("resume");r.add_argument("--folder",required=True,type=Path)
    r.add_argument("--evidence",required=True,type=Path,action="append")
    for k in ("network","authority","anchor","as-of","known-record","expect-plan","expect-config","expect-stage"):
        r.add_argument("--"+k,required=True)
    for k in ("anchor-height","last-height","trusting-seconds"):r.add_argument("--"+k,required=True,type=int)
    for k in ("primary","recovery"):r.add_argument("--"+k,required=True,type=Path)
    a=parser.parse_args()
    try:
        if a.action=="inspect":
            with g.locked(g.private_root(a.folder)):result=inspect(a.folder)
        else:
            require(len(a.evidence)==2,"two original private evidence files required")
            evidence=[cycle.read_json(p,cycle.cp.MAX_EVIDENCE)[0] for p in a.evidence]
            report=cycle.verify_pair(evidence,network=a.network,authority=a.authority,anchor=a.anchor,
                        anchor_height=a.anchor_height,last_height=a.last_height,as_of=a.as_of,
                        trusting_seconds=a.trusting_seconds)
            result=resume(report,a.known_record,a.expect_plan,folder=a.folder,expected_config=a.expect_config,
                          expected_stage=a.expect_stage,primary=a.primary,recovery=a.recovery)
        print(json.dumps(result,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,EOFError,sqlite3.Error,subprocess.SubprocessError) as exc:
        parser.error("knowledge cycle continuation stopped ("+type(exc).__name__+")")


if __name__=="__main__":main()
