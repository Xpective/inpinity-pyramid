#!/usr/bin/env python3
"""Bounded portable event-index transfer. Never connects to a DB implicitly."""
import argparse
import json
from pathlib import Path
import event_index as e
from block_evidence import digest,require
from native_migration_inventory import unique

SCHEMA="inpinity.event-portable.v1"
MAX_ROWS=10000

def validate(doc,expected):
    require(set(doc)=={"schema","profile","rows","head"} and doc["schema"]==SCHEMA,"portable schema")
    p=doc["profile"]
    require(p==e.profile(p["network"],p["fingerprint"],p["source"]),"profile")
    rows=doc["rows"]
    require(type(rows) is list and 1<=len(rows)<=MAX_ROWS,"row count")
    head=digest(p);previous=None;size=0
    for item in rows:
        require(type(item) is list and len(item)==3,"row tuple")
        h,body,stored=item
        require(type(h) is int and type(body) is str and type(stored) is str,"row fields")
        size+=len(body);require(size<=e.LIMIT,"portable size")
        row=e.inspect_row(h,body,stored,head)
        if previous is not None:e.linked(previous,row)
        previous=row;head=stored
    require(head==doc["head"]==e.canonical_hash(expected),"external journal pin")
    return {"blocks":len(rows),"first_height":rows[0][0],"last_height":rows[-1][0],"head":head,"profile":p}

def export_sqlite(path,expected):
    db=e.open_read(path)
    try:
        db.execute("BEGIN")
        p=e.stored_profile(db);rows=[];size=0
        for h,body,head in db.execute("SELECT height,body,head FROM journal ORDER BY height"):
            size+=len(body);require(len(rows)<MAX_ROWS and size<=e.LIMIT,"portable bound")
            rows.append([h,body,head])
        doc={"schema":SCHEMA,"profile":p,"rows":rows,"head":expected}
        validate(doc,expected)
        return doc
    finally:db.close()

def import_postgres(conn,doc,expected):
    """Import into NEW fixed schema, using caller-supplied dedicated connection.
    No DROP/TRUNCATE/overwrite. An existing schema is a hard error.
    Caller must supply an idle autocommit connection to a dedicated database.
    """
    report=validate(doc,expected)
    require(conn.autocommit,"dedicated autocommit connection required")
    with conn.transaction():
        with conn.cursor() as cur:
            cur.execute("CREATE SCHEMA inpinity_event_v1")
            cur.execute("CREATE TABLE inpinity_event_v1.profile (id INTEGER PRIMARY KEY CHECK(id=1), body TEXT NOT NULL)")
            cur.execute("CREATE TABLE inpinity_event_v1.journal (height BIGINT PRIMARY KEY, body TEXT NOT NULL, head TEXT NOT NULL UNIQUE)")
            cur.execute("INSERT INTO inpinity_event_v1.profile VALUES (1,%s)",(e.canon(doc["profile"]),))
            cur.executemany("INSERT INTO inpinity_event_v1.journal VALUES (%s,%s,%s)",doc["rows"])
            require(read_postgres(cur,expected)==doc,"PostgreSQL roundtrip mismatch")
    return dict(report,postgres_imported=True,consensus_changed=False)

def read_postgres(cur,expected):
    cur.execute("SELECT body FROM inpinity_event_v1.profile WHERE id=1")
    p=json.loads(cur.fetchone()[0],object_pairs_hook=unique)
    cur.execute("SELECT height,body,head FROM inpinity_event_v1.journal ORDER BY height LIMIT 10001")
    rows=[];size=0
    for h,body,head in cur:
        size+=len(body);require(len(rows)<MAX_ROWS and size<=e.LIMIT,"portable bound")
        rows.append([h,body,head])
    doc={"schema":SCHEMA,"profile":p,"rows":rows,"head":expected}
    validate(doc,expected);return doc

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--database",type=Path,default=e.DEFAULT_DB)
    parser.add_argument("--expect-head",required=True);parser.add_argument("--output",type=Path,required=True)
    a=parser.parse_args();doc=export_sqlite(a.database,a.expect_head)
    with a.output.open("x") as f:json.dump(doc,f,sort_keys=True,separators=(",",":"))
    print(json.dumps(dict(validate(doc,a.expect_head),portable_sha256=digest(doc),postgres_imported=False),indent=2))
if __name__=="__main__":main()
