#!/usr/bin/env python3
"""Disposable CI subprocess adapter; never signs, broadcasts, or enables retry."""
import argparse
import base64
import json
from pathlib import Path
import sys
import tempfile

import relay_journal as j
import relay_ci_import as evidence

LIMIT=1024*1024

def require(ok,message):
    j.require(ok,message)

def run(db,doc):
    op=doc["operation"];head=doc["expected"]
    if op=="init":
        j.fields(doc,"operation expected profile")
        require(head=="","initial pin must be empty")
        return {"head":j.init(db,doc["profile"])}
    state=j.status(db,head)
    if op in ("prepare","check"):
        j.fields(doc,"operation expected packet action tx_sha256")
        packet=doc["packet"];pid=j.packet(state["profile"],packet)
        action=doc["action"];tx=j.sha(doc["tx_sha256"])
        require(action in j.PREPARE,"invalid preparation")
        if op=="prepare":
            return j.append(db,head,{"packet":packet,"action":action,"evidence":{"tx_sha256":tx}})
        matching=[s for s in state["packets"] if s["packet_id"]==pid]
        require(len(matching)==1 and matching[0]["packet"]==packet and not matching[0]["conflicts"] and
                matching[0]["intent"]=={"action":j.PREPARE[action],"tx_sha256":tx},"prepared intent mismatch")
        return {"head":head,"intent_verified":True,"broadcast_enabled":False}
    if op=="observe":
        j.fields(doc,"operation expected receipt artifact")
        row=evidence.decode_observation(state["profile"],doc["receipt"],doc["artifact"])
        if row["action"]!="send":
            pid=j.packet(state["profile"],row["packet"])
            matches=[s for s in state["packets"] if s["packet_id"]==pid]
            kind=row["action"].split("_")[0]
            require(len(matches)==1 and not matches[0]["conflicts"] and
                    matches[0]["intent"]=={"action":kind,"tx_sha256":row["evidence"]["tx_sha256"]},
                    "observed transaction does not match prepared intent")
        return j.append(db,head,row)
    require(op=="finish","unknown operation")
    j.fields(doc,"operation expected")
    require(state["records"]==31 and len(state["packets"])==7,"fixture record count")
    require(all(s["stage"] in j.TERMINAL and not s["intent"] and not s["conflicts"] for s in state["packets"]),"unsettled intent")
    with tempfile.TemporaryDirectory(dir=db.parent) as tmp:
        archive=Path(tmp)/"archive.json"
        exported=j.export_archive(db,head,archive)
        raw=archive.read_bytes()
    doc=json.loads(raw,object_pairs_hook=j.unique)
    prepared=sum(row["action"] in j.PREPARE for row in doc["records"])
    require(prepared==12,"prepared count")
    return {"head":head,"records":31,"preparations":prepared,"observations":19,
            "archive_sha256":exported["archive_sha256"],"archive":base64.b64encode(raw).decode(),
            "evidence_authenticated":False,"broadcast_enabled":False,"production_authorized":False}

def verify(report,observed_archive,output):
    # Both archives are derived from the same CI fixture, not independent
    # network evidence. Exact observation order and intent hash binding
    # are checked in addition to the portable archive's own journal pin.
    with report.open("rb") as f:
        raw=f.read(evidence.REPORT_LIMIT+1)
    require(len(raw)<=evidence.REPORT_LIMIT,"report size")
    record=json.loads(raw,object_pairs_hook=j.unique)["handshake"]["Transfers"]["PreparedJournal"]
    for k in ("broadcast_enabled","production_authorized","evidence_authenticated"):
        require(record[k] is False,"unexpected authorization")
    archive=evidence.b64(record["archive"],j.ARCHIVE_LIMIT)
    require(evidence.hash_bytes(archive)==record["archive_sha256"],"archive hash")
    require(record["records"]==31 and record["preparations"]==12 and record["observations"]==19,"report counts")
    doc=json.loads(archive,object_pairs_hook=j.unique)
    with observed_archive.open("rb") as f:
        raw=f.read(j.ARCHIVE_LIMIT+1)
    require(len(raw)<=j.ARCHIVE_LIMIT,"observed archive size")
    observed=json.loads(raw,object_pairs_hook=j.unique)
    require(doc["profile"]==observed["profile"],"route mismatch")
    rows=doc["records"];filtered=[];pending=None
    for row in rows:
        if row["action"] in j.PREPARE:
            require(pending is None,"overlapping preparation")
            pending=row
        else:
            if row["action"]=="send":
                require(pending is None,"unexpected preparation")
            else:
                require(pending is not None and pending["packet"]==row["packet"] and
                        j.PREPARE[pending["action"]]==row["action"].split("_")[0] and
                        pending["evidence"]["tx_sha256"]==row["evidence"]["tx_sha256"],"prepare/observe mismatch")
                pending=None
            filtered.append(row)
    require(pending is None and len(rows)==31 and filtered==observed["records"],"observation mismatch")
    with tempfile.TemporaryDirectory(dir=output.parent) as tmp:
        source=Path(tmp)/"archive.json";source.write_bytes(archive)
        result=j.restore_archive(output,record["head"],source)
    return {**result,"preparations":12,"observations":19,"intent_binding_verified":True,
            "external_relayer":False,"production_authorized":False}

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--database",required=True,type=Path)
    parser.add_argument("--verify-report",type=Path)
    parser.add_argument("--observed-archive",type=Path)
    args=parser.parse_args()
    if args.verify_report:
        require(args.observed_archive is not None,"observed archive required")
        result=verify(args.verify_report,args.observed_archive,args.database)
    else:
        raw=sys.stdin.buffer.read(LIMIT+1)
        require(len(raw)<=LIMIT,"request size")
        result=run(args.database,json.loads(raw,object_pairs_hook=j.unique))
    print(json.dumps(result,sort_keys=True,separators=(",",":")))

if __name__=="__main__":
    main()
