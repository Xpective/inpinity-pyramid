#!/usr/bin/env python3
"""Persistent local range study. Only explicitly named registry files; no SDK writes."""
import argparse
import json
import os
from pathlib import Path
import sqlite3

from block_evidence import ROOT,require,digest
from native_migration_inventory import unique
import pyramid_range_study as r

SCHEMA="inpinity.range-registry.study.v1"
MAX_SEGMENTS=1000
MAX_BYTES=64*1024*1024

def canonical(x):
    return json.dumps(x,sort_keys=True,separators=(",",":"),ensure_ascii=True,allow_nan=False)

def source_record(first,last,pi,phi,observations):
    """Two distinct source labels must agree on exact bytes and range.
    Evidence digests are external assertions, not source authentication."""
    require(type(observations) is list and len(observations)==2,"two observations required")
    seen=set()
    for x in observations:
        require(set(x)=={"source_id","method","evidence_sha256","pi_sha256","phi_sha256"},"source fields")
        for key in ("source_id","method"):
            require(type(x[key]) is str and 0<len(x[key])<=128 and x[key].isascii(),"source label")
        require(x["source_id"] not in seen,"duplicate source")
        seen.add(x["source_id"]);r.hexhash(x["evidence_sha256"])
        require(x["pi_sha256"]==r.sha(pi) and x["phi_sha256"]==r.sha(phi),"source disagreement")
    require(len({x["evidence_sha256"] for x in observations})==2,"distinct evidence required")
    return {"schema":"inpinity.range-source.study.v1","first":first,"last":last,"digit_offset":first-2,
            "observations":sorted(observations,key=lambda x:x["source_id"]),"source_authenticated":False}

def connect(path,readonly):
    require(path.is_file() and not path.is_symlink() and path.stat().st_size<=MAX_BYTES,"registry file")
    db=sqlite3.connect(path.resolve().as_uri()+("?mode=ro" if readonly else "?mode=rw"),uri=True,timeout=10)
    db.execute("PRAGMA trusted_schema=OFF")
    if readonly:db.execute("PRAGMA query_only=ON")
    return db

def create(path):
    # Exclusive initial file: never overwrite an existing registry or other DB.
    fd=os.open(path,os.O_CREAT|os.O_EXCL|os.O_WRONLY,0o600);os.close(fd)
    db=connect(path,False)
    try:
        db.execute("BEGIN IMMEDIATE")
        db.execute("CREATE TABLE metadata (id INTEGER PRIMARY KEY CHECK(id=1), body TEXT NOT NULL)")
        db.execute("""CREATE TABLE segments (id INTEGER PRIMARY KEY, first_slot TEXT NOT NULL UNIQUE,
          last_slot TEXT NOT NULL UNIQUE, manifest TEXT NOT NULL, sources TEXT NOT NULL,
          pi BLOB NOT NULL, phi BLOB NOT NULL, manifest_pin TEXT NOT NULL UNIQUE, cursor_pin TEXT NOT NULL UNIQUE)""")
        db.execute("INSERT INTO metadata VALUES (1,?)",(canonical({"schema":SCHEMA,"genesis_root":ROOT}),))
        db.commit()
    finally:db.close()
    return digest(r.initial_cursor())

def verify_row(cursor,idx,first,last,raw,sources,pi,phi,pin,cursor_pin):
    m=json.loads(raw,object_pairs_hook=unique);src=json.loads(sources,object_pairs_hook=unique)
    require(raw==canonical(m) and sources==canonical(src),"noncanonical row")
    require(first==f'{m["first"]:020d}' and last==f'{m["last"]:020d}' and idx==cursor["segments"]+1,"registry index")
    expected=source_record(m["first"],m["last"],pi,phi,src["observations"])
    require(src==expected and m["source_sha256"]==digest(src),"source record mismatch")
    new=r.advance(cursor,digest(cursor),m,pi,phi,pin)
    require(digest(new)==cursor_pin,"cursor row mismatch")
    return new

def replay(db,expected):
    require(r.hexhash(expected)==expected,"external cursor pin")
    require(db.execute("SELECT id,body FROM metadata").fetchall()==[(1,canonical({"schema":SCHEMA,"genesis_root":ROOT}))],"registry profile")
    cursor=r.initial_cursor();size=0
    for row in db.execute("SELECT id,first_slot,last_slot,manifest,sources,pi,phi,manifest_pin,cursor_pin FROM segments ORDER BY id"):
        size+=sum(len(v) for v in row[3:7])
        require(cursor["segments"]<MAX_SEGMENTS and size<=MAX_BYTES//2,"audit budget")
        cursor=verify_row(cursor,*row)
    require(digest(cursor)==expected,"external cursor pin mismatch")
    return cursor

def audit(path,pin):
    db=connect(path,True)
    try:
        db.execute("BEGIN");cursor=replay(db,pin)
        return {"schema":SCHEMA,"cursor":cursor,"cursor_sha256":pin,"source_authenticated":False,
                "external_cursor_pin_checked":True,"onchain_registered":False}
    finally:db.close()

def append(path,prior_pin,m,pi,phi,sources,manifest_pin):
    db=connect(path,False)
    try:
        db.execute("BEGIN IMMEDIATE");cursor=replay(db,prior_pin)
        require(cursor["segments"]<MAX_SEGMENTS,"segment limit")
        src=source_record(m["first"],m["last"],pi,phi,sources)
        require(m["source_sha256"]==digest(src),"source pin mismatch")
        new=r.advance(cursor,prior_pin,m,pi,phi,manifest_pin)
        pin=digest(new)
        db.execute("INSERT INTO segments VALUES (?,?,?,?,?,?,?,?,?)",(new["segments"],f'{m["first"]:020d}',f'{m["last"]:020d}',
                   canonical(m),canonical(src),pi,phi,manifest_pin,pin))
        require(replay(db,pin)==new,"post-insert replay")
        db.commit()
        return pin
    except Exception:
        db.rollback();raise
    finally:db.close()

def score(path,pin,slot):
    c=r.coordinate(slot)
    if slot<=1000000:
        audit(path,pin)
        return r.genesis_score(slot)
    db=connect(path,True)
    try:
        db.execute("BEGIN");cursor=replay(db,pin)
        if slot>cursor["last"]:return {"slot":slot,"score":None,"status":"UNVERIFIED","source_authenticated":False}
        text=f"{slot:020d}"
        row=db.execute("SELECT manifest,pi,phi,manifest_pin FROM segments WHERE first_slot<=? AND last_slot>=?",(text,text)).fetchone()
        require(row is not None,"missing indexed row")
        raw,pi,phi,mp=row;m=json.loads(raw,object_pairs_hook=unique)
        start=(c["row"]-1)**2+1;end=c["row"]**2
        require(m["first"]<=start<=end<=m["last"],"incomplete row")
        i=start-m["first"];j=end-m["first"]+1
        return {"slot":slot,"score":r.row_score(c["row"],c["position"],pi[i:j],phi[i:j]),
                "cursor_sha256":pin,"manifest_sha256":mp,"status":"PIN_VERIFIED_SUPPLIED_DIGITS","source_authenticated":False}
    finally:db.close()

def fixture_segment(cursor,row):
    first=(row-1)**2+1;last=row**2
    # Deliberately artificial full rows and source assertions.
    pi=phi=bytes([49+(row%2)])*(2*row-1)
    src=[{"source_id":label,"method":"synthetic fixture","evidence_sha256":digest([label,row]),
          "pi_sha256":r.sha(pi),"phi_sha256":r.sha(phi)} for label in ("fixture-a","fixture-b")]
    record=source_record(first,last,pi,phi,src)
    m=r.make(first,last,pi,phi,cursor["head"],digest(record))
    return m,pi,phi,src,digest(m)

def demo(path):
    pin=create(path)
    for row in (1001,1002):
        cursor=audit(path,pin)["cursor"]
        pin=append(path,pin,*fixture_segment(cursor,row))
    return {"registry":audit(path,pin),"score":score(path,pin,1000002),
            "missing":score(path,pin,1004005),"synthetic":True,"policy_activated":False}

def main():
    p=argparse.ArgumentParser(description=__doc__);sub=p.add_subparsers(dest="action",required=True)
    for name in ("demo","audit","score"):
        a=sub.add_parser(name);a.add_argument("--database",required=True,type=Path)
        if name!="demo":a.add_argument("--expect",required=True)
        if name=="score":a.add_argument("--slot",required=True,type=int)
    a=p.parse_args()
    result=demo(a.database) if a.action=="demo" else audit(a.database,a.expect) if a.action=="audit" else score(a.database,a.expect,a.slot)
    print(json.dumps(result,indent=2,sort_keys=True))
if __name__=="__main__":main()
