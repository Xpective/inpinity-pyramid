#!/usr/bin/env python3
"""Offline, pinned relay observation/intent journal. Never broadcasts or signs.

A digest authenticates bytes relative to a retained pin, not the claims in
them. Evidence SHA256s reference externally retained artifacts; this module
does not authenticate headers, proofs, receipts or transaction inclusion.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import sqlite3
import struct
import tempfile

SCHEMA="inpinity.relay-journal.v1"
LIMIT=4096
ROW_LIMIT=8192
DB_LIMIT=64*1024*1024
U64=2**64-1
ARCHIVE_SCHEMA="inpinity.relay-journal.archive.v1"
ARCHIVE_LIMIT=LIMIT*(ROW_LIMIT+128)+8192

def require(ok,message):
    if not ok:
        raise ValueError(message)

def fields(v,keys):
    require(type(v) is dict and set(v)==set(keys.split()),"unexpected fields")

def sha(v):
    require(type(v) is str and re.fullmatch(r"[a-f0-9]{64}",v) is not None,"invalid hash")
    return v

def uint(v,minimum=0,maximum=U64):
    require(type(v) is int and minimum<=v<=maximum,"invalid integer")
    return v

def canonical(v):
    return json.dumps(v,sort_keys=True,separators=(",",":"),ensure_ascii=True,allow_nan=False)

def digest(v):
    return hashlib.sha256((SCHEMA+"\0"+canonical(v)).encode("ascii")).hexdigest()

def unique(pairs):
    out=dict(pairs)
    require(len(out)==len(pairs),"duplicate JSON key")
    return out

def decode(raw):
    require(len(raw)<=ROW_LIMIT,"journal row too large")
    return json.loads(raw,object_pairs_hook=unique)

def profile(v):
    fields(v,"a b")
    for s in ("a","b"):
        side=v[s]
        fields(side,"network genesis_sha256 port channel")
        require(type(side["network"]) is str and re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,127}",side["network"]),"network")
        sha(side["genesis_sha256"])
        require(side["port"]=="transfer" and type(side["channel"]) is str and
                re.fullmatch(r"channel-(0|[1-9][0-9]{0,19})",side["channel"]),"ICS20 path")
        uint(int(side["channel"][8:]))
    require(v["a"]["network"]!=v["b"]["network"] and v["a"]["genesis_sha256"]!=v["b"]["genesis_sha256"],"distinct chains required")
    return v

def other(s):
    return "b" if s=="a" else "a"

def revision(network):
    tail=network.rsplit("-",1)[-1]
    return uint(int(tail)) if re.fullmatch(r"[0-9]{1,20}",tail) and "-" in network else 0

def packet(p,v):
    fields(v,"source sequence data_sha256 timeout_revision timeout_height timeout_timestamp_ns commitment")
    require(v["source"] in ("a","b"),"invalid source")
    uint(v["sequence"],1)
    raw=bytes.fromhex(sha(v["data_sha256"]))
    rev,h,ts=(uint(v[k]) for k in ("timeout_revision","timeout_height","timeout_timestamp_ns"))
    require(h>0 or ts>0,"timeout required")
    if h:
        require(rev==revision(p[other(v["source"])]["network"]),"timeout revision")
    else:
        require(rev==0,"zero height revision")
    expected=hashlib.sha256(struct.pack(">QQQ",ts,rev,h)+raw).hexdigest()
    require(sha(v["commitment"])==expected,"packet commitment mismatch")
    return digest({"profile":p,"source":v["source"],"sequence":v["sequence"]})

# Preparation records an unsigned journal claim about an already prepared
# transaction hash. The raw transaction, signer and keys are never stored.
PREPARE={"prepare_receive":"receive","prepare_ack":"ack","prepare_timeout":"timeout"}
OBSERVE={"send":"sent","receive_success":"received_success","receive_error":"received_error",
         "ack_success":"acknowledged_success","ack_error":"acknowledged_error","timeout":"timed_out"}
TERMINAL={"acknowledged_success","acknowledged_error","timed_out"}

def apply(p,states,row):
    fields(row,"packet action evidence")
    v=row["packet"];pid=packet(p,v)
    action=row["action"];ev=row["evidence"]
    require(type(action) is str and (action in PREPARE or action in OBSERVE),"unknown action")
    state=states.get(pid)
    if state is not None:
        require(state["packet"]==v,"packet identity reused with different commitment")
    if action in PREPARE:
        fields(ev,"tx_sha256")
        sha(ev["tx_sha256"])
        require(state is not None and not state["intent"] and not state["conflicts"],"intent requires reconciliation")
        allowed=("prepare_receive","prepare_timeout") if state["stage"]=="sent" else (
            ("prepare_ack",) if state["stage"] in ("received_success","received_error") else ())
        require(action in allowed,"invalid preparation stage")
        state["intent"]={"action":PREPARE[action],"tx_sha256":ev["tx_sha256"]}
        return
    extra=(" ack_sha256" if action.startswith(("receive_","ack_")) else
           " proof_revision proof_height proof_timestamp_ns" if action=="timeout" else "")
    fields(ev,"network tx_sha256 height app_hash artifact_sha256"+extra)
    src=v["source"];dst=other(src)
    side=dst if action.startswith("receive_") else src
    require(ev["network"]==p[side]["network"],"wrong transaction network")
    uint(ev["height"],1,2**63-2)
    for k in ("tx_sha256","app_hash","artifact_sha256"):
        sha(ev[k])
    if action=="send":
        require(state is None,"send already recorded")
        states[pid]={"packet":v,"stage":"sent","ack_sha256":None,"intent":None,"conflicts":[]}
        return
    require(state is not None,"send observation required")
    stage=state["stage"]
    if action.startswith("receive_"):
        require(stage=="sent","receive out of order")
        state["ack_sha256"]=sha(ev["ack_sha256"])
        kind="receive"
    elif action.startswith("ack_"):
        require(stage=="received_"+action[4:],"ack outcome mismatch or already settled")
        require(sha(ev["ack_sha256"])==state["ack_sha256"],"ack commitment mismatch")
        kind="ack"
    else:
        require(stage=="sent","timeout after receive or settlement")
        rev,h,ts=(uint(ev[k]) for k in ("proof_revision","proof_height","proof_timestamp_ns"))
        require(h>0 and rev==revision(p[dst]["network"]),"timeout proof identity")
        require((v["timeout_height"]>0 and rev==v["timeout_revision"] and h>=v["timeout_height"]) or
                (v["timeout_timestamp_ns"]>0 and ts>=v["timeout_timestamp_ns"]),"premature timeout claim")
        kind="timeout"
    if state["intent"]:
        intent=state["intent"]
        if intent!={"action":kind,"tx_sha256":ev["tx_sha256"]}:
            # Another relayer may legitimately settle the packet. Retain
            # that observation AND the conflicting prepared hash. Never
            # automatically unlock or rebroadcast an ambiguous intent.
            state["conflicts"].append({"prepared":intent,"observed":kind,"tx_sha256":ev["tx_sha256"]})
        state["intent"]=None
    state["stage"]=OBSERVE[action]

def connect(path,readonly=False):
    require(path.is_file() and not path.is_symlink() and path.stat().st_size<=DB_LIMIT,"invalid journal file")
    db=sqlite3.connect(path.resolve().as_uri()+("?mode=ro" if readonly else "?mode=rw"),uri=True,timeout=3)
    if readonly:
        db.execute("PRAGMA query_only=ON")
    else:
        db.execute("PRAGMA synchronous=FULL")
    return db

def init(path,p):
    p=profile(p)
    require(not path.exists() and not path.is_symlink(),"journal already exists")
    head=digest({"profile":p})
    with tempfile.TemporaryDirectory(dir=path.parent) as tmp:
        staged=Path(tmp)/"journal.sqlite"
        db=sqlite3.connect(staged)
        try:
            db.execute("PRAGMA synchronous=FULL")
            with db:
                db.execute("CREATE TABLE profile (id INTEGER PRIMARY KEY CHECK(id=1), body TEXT NOT NULL)")
                db.execute("CREATE TABLE journal (ordinal INTEGER PRIMARY KEY, body TEXT NOT NULL, head TEXT NOT NULL UNIQUE)")
                db.execute("INSERT INTO profile VALUES(1,?)",(canonical(p),))
        finally:
            db.close()
        os.chmod(staged,0o600)
        os.link(staged,path)
    return head

def replay(db,expected,*,extension=None):
    sha(expected)
    meta=db.execute("SELECT id,body FROM profile").fetchall()
    require(len(meta)==1 and meta[0][0]==1,"journal profile")
    p=profile(decode(meta[0][1]))
    require(canonical(p)==meta[0][1],"noncanonical profile")
    head=digest({"profile":p});states={};seen=set();count=0
    anchored=head==expected
    for ordinal,body,stored in db.execute("SELECT ordinal,body,head FROM journal ORDER BY ordinal"):
        count+=1
        require(count<=LIMIT and ordinal==count,"journal gap or limit")
        row=decode(body)
        identity=digest(row)
        require(canonical(row)==body and identity not in seen,"noncanonical or duplicate row")
        require(stored==digest({"previous":head,"row":row}),"journal digest mismatch")
        apply(p,states,row);seen.add(identity)
        if extension is not None and anchored:
            extension.append({"ordinal":ordinal,"row":row,"head":stored})
        head=stored
        anchored=anchored or head==expected
    require(head==expected or (extension is not None and anchored),"external journal pin mismatch")
    return p,states,seen,count,head

def append(path,expected,row):
    body=canonical(row)
    require(len(body)<=ROW_LIMIT,"journal row too large")
    db=connect(path)
    try:
        db.execute("BEGIN IMMEDIATE")
        p,states,seen,count,head=replay(db,expected)
        if digest(row) in seen:
            db.rollback()
            return {"head":head,"inserted":False}
        require(count<LIMIT,"journal full")
        apply(p,states,row)
        new=digest({"previous":head,"row":row})
        db.execute("INSERT INTO journal VALUES(?,?,?)",(count+1,body,new))
        db.commit()
        return {"head":new,"inserted":True}
    finally:
        db.close()

def status(path,expected):
    db=connect(path,True)
    try:
        db.execute("BEGIN")
        p,states,_,count,head=replay(db,expected)
        rows=[]
        for pid,s in sorted(states.items()):
            if s["intent"] or s["conflicts"]:
                next_step="reconcile_prepared_hash_with_fresh_chain_proofs"
            elif s["stage"]=="sent":
                next_step="review_receipt_or_timeout_with_fresh_chain_proofs"
            elif s["stage"] in TERMINAL:
                next_step="review_terminal_evidence"
            else:
                next_step="review_acknowledgement_with_fresh_chain_proofs"
            rows.append({"packet_id":pid,**s,"next_review":next_step})
        return {"schema":SCHEMA,"head":head,"profile":p,"records":count,"packets":rows,
                "external_pin_checked":True,"evidence_authenticated":False,
                "automatic_retry_enabled":False,"broadcast_enabled":False,"production_authorized":False}
    finally:
        db.close()

def recover(path,trusted_prefix):
    """Review a possible committed suffix after a crash before pin export.

    A known prefix authenticates the prefix only. An attacker can append
    a coherent suffix; never adopt the candidate head automatically.
    """
    db=connect(path,True)
    try:
        db.execute("BEGIN")
        extension=[]
        _,_,_,count,head=replay(db,trusted_prefix,extension=extension)
        return {"schema":SCHEMA,"trusted_prefix":trusted_prefix,
                "candidate_head":head,"records":count,
                "unreviewed_records":len(extension),"extension":extension,
                "candidate_head_authenticated":False,
                "manual_review_required":bool(extension),
                "evidence_authenticated":False,"automatic_adoption":False,
                "broadcast_enabled":False,"production_authorized":False}
    finally:
        db.close()

def export_archive(path,expected,output):
    """Export a single read snapshot, only after exact external pin replay."""
    db=connect(path,True)
    try:
        db.execute("BEGIN")
        p,_,_,count,head=replay(db,expected)
        rows=[decode(body) for (body,) in db.execute("SELECT body FROM journal ORDER BY ordinal")]
        require(len(rows)==count,"archive count")
        raw=canonical({"schema":ARCHIVE_SCHEMA,"profile":p,"head":head,"records":rows}).encode("ascii")
        require(len(raw)<=ARCHIVE_LIMIT,"archive too large")
    finally:
        db.close()
    require(not output.exists() and not output.is_symlink(),"archive already exists")
    with tempfile.TemporaryDirectory(dir=output.parent) as tmp:
        staged=Path(tmp)/"archive.json"
        with staged.open("xb") as f:
            os.chmod(staged,0o600)
            f.write(raw)
            f.flush()
            os.fsync(f.fileno())
        os.link(staged,output)
    return {"schema":ARCHIVE_SCHEMA,"head":head,"records":count,
            "archive_sha256":hashlib.sha256(raw).hexdigest(),
            "evidence_authenticated":False,"broadcast_enabled":False}

def restore_archive(path,expected,archive):
    """Rebuild only a new database; never restore over a running journal.

    Exact external journal head authenticates profile and ordered records,
    not blockchain claims. No keys, execution or intent release.
    """
    sha(expected)
    require(not path.exists() and not path.is_symlink(),"journal already exists")
    require(archive.is_file() and not archive.is_symlink(),"invalid archive file")
    with archive.open("rb") as f:
        raw=f.read(ARCHIVE_LIMIT+1)
    require(len(raw)<=ARCHIVE_LIMIT,"archive too large")
    doc=json.loads(raw,object_pairs_hook=unique)
    fields(doc,"schema profile head records")
    require(doc["schema"]==ARCHIVE_SCHEMA and sha(doc["head"])==expected,"archive pin mismatch")
    p=profile(doc["profile"])
    rows=doc["records"]
    require(type(rows) is list and len(rows)<=LIMIT,"archive row limit")
    require(canonical(doc).encode("ascii")==raw,"noncanonical archive")
    # Validate semantic history and digest chain before creating files.
    states={};seen=set();head=digest({"profile":p});entries=[]
    for ordinal,row in enumerate(rows,1):
        body=canonical(row)
        require(len(body)<=ROW_LIMIT,"journal row too large")
        identity=digest(row)
        require(identity not in seen,"duplicate archive row")
        apply(p,states,row)
        seen.add(identity)
        head=digest({"previous":head,"row":row})
        entries.append((ordinal,body,head))
    require(head==expected,"archive digest mismatch")
    with tempfile.TemporaryDirectory(dir=path.parent) as tmp:
        staged=Path(tmp)/"restored.sqlite"
        init(staged,p)
        db=connect(staged)
        try:
            db.execute("BEGIN IMMEDIATE")
            db.executemany("INSERT INTO journal VALUES(?,?,?)",entries)
            replay(db,expected)
            db.commit()
        finally:
            db.close()
        os.link(staged,path)
    return {"schema":ARCHIVE_SCHEMA,"head":head,"records":len(rows),
            "archive_sha256":hashlib.sha256(raw).hexdigest(),
            "evidence_authenticated":False,"broadcast_enabled":False,
            "automatic_retry_enabled":False,"production_authorized":False}

def load(path):
    with open(path,"rb") as f:
        return decode(f.read(ROW_LIMIT+1))

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--database",required=True,type=Path)
    sub=parser.add_subparsers(dest="action",required=True)
    create=sub.add_parser("init");create.add_argument("--profile",required=True,type=Path)
    add=sub.add_parser("append");add.add_argument("--expect-head",required=True);add.add_argument("--record",required=True,type=Path)
    read=sub.add_parser("status");read.add_argument("--expect-head",required=True)
    recovery=sub.add_parser("recover");recovery.add_argument("--trusted-prefix",required=True)
    export=sub.add_parser("export");export.add_argument("--expect-head",required=True);export.add_argument("--output",required=True,type=Path)
    restore=sub.add_parser("restore");restore.add_argument("--expect-head",required=True);restore.add_argument("--archive",required=True,type=Path)
    args=parser.parse_args()
    if args.action=="init":
        result={"head":init(args.database,load(args.profile))}
    elif args.action=="append":
        result=append(args.database,args.expect_head,load(args.record))
    elif args.action=="status":
        result=status(args.database,args.expect_head)
    elif args.action=="recover":
        result=recover(args.database,args.trusted_prefix)
    elif args.action=="export":
        result=export_archive(args.database,args.expect_head,args.output)
    else:
        result=restore_archive(args.database,args.expect_head,args.archive)
    print(json.dumps(result,indent=2,sort_keys=True))

if __name__=="__main__":
    main()
