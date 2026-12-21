#!/usr/bin/env python3
"""Derived event journal, never a consensus store. Explicit local capture/import."""
import argparse
import base64
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import sqlite3
import tempfile

import block_evidence as blocks
from block_evidence import ROOT, NETWORK, require, number, hash32
import subbatch_archive as archive
import recovery_checkpoint as checkpoint
from native_migration_inventory import unique

SCHEMA="inpinity.event-index.v1"
DEFAULT_DB=Path.home()/".inpinity-local/event-index.sqlite"
LIMIT=64*1024**2
ROW_LIMIT=4*1024**2
SOURCES=("rpc-observation","checkpoint-verified-relative")
# Portable logical schema: TEXT and BIGINT work in SQLite and PostgreSQL.
# Transaction locking, connection, parameter dialect and migrations are
# SQLite-only for now. PostgreSQL execution requires a separate adapter.
DDL=(
    "CREATE TABLE profile (id INTEGER PRIMARY KEY CHECK(id=1), body TEXT NOT NULL)",
    "CREATE TABLE journal (height BIGINT PRIMARY KEY, body TEXT NOT NULL, head TEXT NOT NULL UNIQUE)",
)
ROUTES={"rarity":"/api/v1/rarity/census","subbatches":"/api/v1/subbatch",
        "creator_fixture":"/api/v1/creator/security/demo","economy_fixture":"/api/v1/tokenomics/distribution"}

def canon(v):
    return checkpoint.canonical(v).decode("ascii")

def pin(previous,row):
    return blocks.digest({"schema":SCHEMA,"previous":previous,"row":row})

def canonical_hash(s):
    require(hash32(s)==s,"noncanonical hash")
    return s

def profile(network,fingerprint,source):
    from recovery_witness import network as network_name
    require(source in SOURCES,"invalid source")
    return {"schema":SCHEMA,"network":network_name(network),"genesis_root":ROOT,
            "fingerprint":canonical_hash(fingerprint),"source":source}

def event_rows(value):
    if value is None:return []
    require(type(value) is list and len(value)<=10000,"invalid event list")
    out=[]
    for item in value:
        require(type(item) is dict and type(item.get("type")) is str and 0<len(item["type"])<=256,"invalid event type")
        attrs=item.get("attributes",[])
        if attrs is None:attrs=[]
        require(type(attrs) is list and len(attrs)<=1000,"invalid attributes")
        # Preserve event order, but do not expose arbitrary attribute content.
        out.append({"type":item["type"],"attributes_sha256":blocks.digest(attrs),"attribute_count":len(attrs)})
    return out

def row(entry,previous,after,result=None,*,source_pin=None):
    txs=[base64.b64decode(t,validate=True) for t in entry["txs"]]
    require(len(txs)<=131072 and archive.data_hash(txs).hex()==entry["data_hash"],"transaction commitment mismatch")
    codes=entry["codes"]
    require(len(codes)==len(txs),"result count mismatch")
    h=number(entry["height"])
    require(1<h<2**63,"invalid block height")
    if result is not None:
        require(number(result["height"])==h and type(result["txs_results"]) is list
                and [number(t.get("code",0)) for t in result["txs_results"]]==codes,
                "execution result mismatch")
    tx=[]
    for i,(raw,code) in enumerate(zip(txs,codes)):
        code=number(code)
        require(code<2**32,"invalid code")
        tx.append({"index":i,"txid":hashlib.sha256(raw).hexdigest(),"code":code,
                   "events":None if result is None else event_rows(result["txs_results"][i].get("events"))})
    events=None
    if result is not None:
        require(number(result["height"])==h,"result height mismatch")
        events={k:event_rows(result.get(k)) for k in ("begin_block_events","end_block_events","finalize_block_events")}
    r={"height":h,"block":canonical_hash(entry["block"]),"previous":canonical_hash(previous),
       "prior_app":canonical_hash(entry["prior_app"]),"after_app":canonical_hash(after),
       "data_hash":canonical_hash(entry["data_hash"]),"transactions":tx,"block_events":events,
       "checkpoint_pin":None if source_pin is None else canonical_hash(source_pin)}
    require(len(canon(r))<=ROW_LIMIT,"event row too large")
    return r

def open_read(path):
    require(path.is_file() and not path.is_symlink(),"index not found or symlink")
    db=sqlite3.connect(path.resolve().as_uri()+"?mode=ro",uri=True,timeout=3)
    db.execute("PRAGMA query_only=ON")
    return db

def stored_profile(db):
    value=json.loads(db.execute("SELECT body FROM profile WHERE id=1").fetchone()[0],object_pairs_hook=unique)
    require(value==profile(value["network"],value["fingerprint"],value["source"]),"index profile invalid")
    return value

def linked(prev,r):
    require(r["height"]==prev["height"]+1 and r["previous"]==prev["block"]
            and r["prior_app"]==prev["after_app"],"index gap or divergent history")

def inspect_row(h,body,head,previous):
    require(len(body)<=ROW_LIMIT,"row too large")
    r=json.loads(body,object_pairs_hook=unique)
    require(r["height"]==h and canon(r)==body and pin(previous,r)==head,"journal digest mismatch")
    return r

def audit_db(db,expected=None):
    p=stored_profile(db)
    head=blocks.digest(p);last=None;first=None;count=0
    for h,body,stored in db.execute("SELECT height,body,head FROM journal ORDER BY height"):
        r=inspect_row(h,body,stored,head)
        if last is not None:linked(last,r)
        else:first=h
        last=r;head=stored;count+=1
    if expected is not None:require(canonical_hash(expected)==head,"external journal pin mismatch")
    return p,first,last,count,head

def audit(path,expected=None):
    db=open_read(path)
    try:
        db.execute("BEGIN")
        p,first,last,count,head=audit_db(db,expected)
        return {"profile":p,"first_height":first,"last_height":None if last is None else last["height"],
                "blocks":count,"head":head,"external_pin_checked":expected is not None}
    finally:db.close()

def append(path,p,rows):
    require(p==profile(p["network"],p["fingerprint"],p["source"]),"invalid profile")
    require(type(rows) is list and 1<=len(rows)<=1000 and sum(len(canon(r)) for r in rows)<=LIMIT,"invalid window")
    require(not path.is_symlink(),"symlink index rejected")
    for prev,r in zip(rows,rows[1:]):linked(prev,r)
    if path.exists():
        return _append(path,p,rows,new=False)
    # First publication is atomic and never replaces an existing index.
    with tempfile.TemporaryDirectory(dir=path.parent) as tmp:
        staged=Path(tmp)/"journal.sqlite"
        result=_append(staged,p,rows,new=True)
        os.chmod(staged,0o600)
        os.link(staged,path)
        return result

def _append(path,p,rows,*,new):
    db=sqlite3.connect(path,timeout=5)
    try:
        db.execute("BEGIN IMMEDIATE")
        if new:
            for sql in DDL:db.execute(sql)
            db.execute("INSERT INTO profile VALUES(1,?)",(canon(p),))
        old,_,last,_,head=audit_db(db)
        require(old==p,"index profile/source mismatch")
        inserted=0
        for r in rows:
            require((r["checkpoint_pin"] is not None)==(p["source"]=="checkpoint-verified-relative"),"source mismatch")
            require((r["block_events"] is None)==(p["source"]=="checkpoint-verified-relative"),"event provenance mismatch")
            body=canon(r)
            require(len(body)<=ROW_LIMIT,"row too large")
            found=db.execute("SELECT body FROM journal WHERE height=?",(r["height"],)).fetchone()
            if found is not None:
                require(found[0]==body,"conflicting replay")
                continue
            if last is not None:linked(last,r)
            head=pin(head,r)
            db.execute("INSERT INTO journal VALUES(?,?,?)",(r["height"],body,head))
            last=r;inserted+=1
        db.commit()
        return {"inserted":inserted,"head":head}
    finally:db.close()

def live_window(rpc,genesis,start,count):
    body=blocks.verify(blocks.capture(rpc,genesis,start=start,count=count))
    fingerprint=blocks.digest({k:v for k,v in body["genesis"].items() if k!="local_file_sha256"})
    p=profile(NETWORK,fingerprint,"rpc-observation")
    records=body["records"]
    last=records[-1]["height"]
    require(blocks.status_height(rpc)>last+1,"successor not historical")
    following=blocks.block_record(rpc,last+1)
    raw=archive.capture(rpc,NETWORK,fingerprint,records)
    rows=[]
    for i,(r,e) in enumerate(zip(records,raw["blocks"])):
        nxt=records[i+1] if i+1<len(records) else following
        require(nxt["previous_block_hash"]==r["block_hash"],"successor mismatch")
        result=rpc("block_results",height=r["height"])
        txs=result.get("txs_results") or []
        require(type(txs) is list and [number(t.get("code",0)) for t in txs]==e["codes"],"execution observation changed")
        result=dict(result,txs_results=txs)
        rows.append(row(e,r["previous_block_hash"],nxt["prior_app_hash"],result))
    require(blocks.status_height(rpc)>last+1,"RPC regressed")
    return p,rows

def verified_window(bundle,evidence,raw,expect):
    body=checkpoint.verify(bundle,evidence,raw,expect)["body"]
    doc=json.loads(raw,object_pairs_hook=unique)
    p=profile(doc["network"],doc["fingerprint"],"checkpoint-verified-relative")
    headers=evidence["headers"]
    rows=[]
    for i,e in enumerate(doc["blocks"]):
        hdr=headers[i]
        after=doc["blocks"][i+1]["prior_app"] if i+1<len(headers) else body["checkpoint"]["app_hash"]
        rows.append(row(e,hash32(hdr["last_block_id"]["hash"]),after,source_pin=expect))
    return p,rows

def summary(path):
    db=open_read(path)
    try:
        db.execute("BEGIN")
        p=stored_profile(db)
        first,last,count=db.execute("SELECT MIN(height),MAX(height),COUNT(*) FROM journal").fetchone()
        require(count>0 and last-first+1==count,"empty or gapped index")
        selected=list(reversed(list(db.execute("SELECT height,body,head FROM journal ORDER BY height DESC LIMIT 20"))))
        prior=db.execute("SELECT head FROM journal WHERE height=?",(selected[0][0]-1,)).fetchone()
        previous=prior[0] if prior else blocks.digest(p)
        items=[];old=None
        for h,body,head in selected:
            r=inspect_row(h,body,head,previous)
            if old is not None:linked(old,r)
            old=r;previous=head
            tx=r["transactions"]
            types=Counter(e["type"] for events in (r["block_events"] or {}).values() for e in events)
            for t in tx:
                types.update(e["type"] for e in t["events"] or [])
            items.append({"height":str(h),"block":r["block"],"transactions":len(tx),
                          "failed":sum(t["code"]!=0 for t in tx),"sub_batches":(len(tx)+15)//16,
                          "event_count":sum(types.values()) if r["block_events"] is not None else None,
                          "checkpoint_pin":r["checkpoint_pin"]})
        return {"schema":SCHEMA,"profile":p,"first_height":str(first),"last_height":str(last),"blocks":count,
                "head":previous,"recent":items,"routes":ROUTES,"scope":"stored_window_not_live_tip",
                "event_attributes_authenticated":False,"independent_chain_trust":False,
                "consensus_mutated":False,"reward_reserved":False,"full_audit_performed":False}
    finally:db.close()

def exercise(bundle,evidence,raw):
    """Reuse the actual signed success/failure window from the restore drill."""
    expected=bundle["checkpoint_sha256"]
    p,rows=verified_window(bundle,evidence,raw,expected)
    tx=[t for r in rows for t in r["transactions"]]
    require(len(tx)==20 and [t["code"] for t in tx]==[0,5]*10,"signed event journal result drift")
    with tempfile.TemporaryDirectory() as tmp:
        first=Path(tmp)/"first.sqlite"
        second=Path(tmp)/"rebuilt.sqlite"
        # Split window to verify re-opening and continuation.
        split=len(rows)//2
        append(first,p,rows[:split])
        final=append(first,p,rows[split:])
        require(append(first,p,rows)["inserted"]==0,"journal duplicate")
        rebuilt=append(second,p,rows)
        require(final["head"]==rebuilt["head"],"journal rebuild drift")
        require(audit(first,final["head"])==audit(second,final["head"]),"journal audit drift")
        require(summary(first)==summary(second),"journal summary drift")
        from event_portable import export_sqlite,validate
        portable=export_sqlite(first,final["head"])
        require(portable==export_sqlite(second,final["head"]),"portable signed journal drift")
        require(validate(portable,final["head"])["blocks"]==len(rows),"portable verification drift")
        return {"portable_sha256":blocks.digest(portable),"portable_verified":True,"blocks":len(rows),"transactions":len(tx),"failed":sum(t["code"]!=0 for t in tx),
                "head":final["head"],"rebuild_verified":True,"event_attributes_authenticated":False}

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--database",type=Path,default=DEFAULT_DB)
    sub=parser.add_subparsers(dest="action",required=True)
    c=sub.add_parser("capture");c.add_argument("--genesis",type=Path,required=True)
    c.add_argument("--start",type=int);c.add_argument("--count",type=int,default=100)
    c.add_argument("--rpc-port",type=int,default=26657)
    v=sub.add_parser("import-checkpoint");v.add_argument("directory",type=Path);v.add_argument("--expect",required=True)
    a=sub.add_parser("audit");a.add_argument("--expect-head")
    sub.add_parser("summary")
    args=parser.parse_args()
    path=args.database
    if args.action=="capture":
        rpc=blocks.rpc_client(args.rpc_port)
        start=args.start
        if start is None:
            start=audit(path)["last_height"]+1 if path.exists() else blocks.status_height(rpc)-args.count-1
        p,rows=live_window(rpc,args.genesis,start,args.count)
        out=append(path,p,rows)
    elif args.action=="import-checkpoint":
        d=args.directory
        b=json.loads(checkpoint.read(d/"checkpoint.json",65536),object_pairs_hook=unique)
        e=json.loads(checkpoint.read(d/"headers.json",checkpoint.MAX_EVIDENCE),object_pairs_hook=unique)
        raw=checkpoint.read(d/"isbp.json",LIMIT)
        p,rows=verified_window(b,e,raw,args.expect)
        out=append(path,p,rows)
    elif args.action=="audit":out=audit(path,args.expect_head)
    else:out=summary(path)
    print(json.dumps(out,indent=2,sort_keys=True))

if __name__=="__main__":main()
