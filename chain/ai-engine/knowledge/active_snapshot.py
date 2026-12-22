"""Private, explicitly captured replay snapshot of the existing lesson core.

No live activation, training side effects, network calls or public publication.
The archive contains plaintext lesson text; retain it privately.
"""
from contextlib import closing
import hashlib
import json
from pathlib import Path
import platform
import shutil
import sqlite3
import sys
import tempfile
import unicodedata

from knowledge import continuity as c, learning_core as lc

SCHEMA="inpinity.active-lesson-core.snapshot.v1"
DERIVED="inpinity.active-lesson-core.derived.v1"
MAX_BYTES=64*1024*1024
ROOT=Path(__file__).resolve().parents[1]
# Pin the replay implementation, including the normalization, tokenization,
# existing hash and review semantics. This is not a full runtime image.
FILES=("knowledge/learning_core.py","knowledge/word_dna.py","knowledge/proofs.py",
       "knowledge/merkle.py","knowledge/repetition.py","dictionaries/normalization.py",
       "pyramid_language.py")


def runtime():
    return {"implementation":platform.python_implementation(),
            "python":platform.python_version(),"unicode":unicodedata.unidata_version,
            "sources":{name:hashlib.sha256((ROOT/name).read_bytes()).hexdigest() for name in FILES}}


def unique(items):
    result={}
    for key,value in items:
        if key in result:
            raise ValueError("duplicate JSON field")
        result[key]=value
    return result


def derived(core):
    contexts=[]
    for key in sorted(core.active):
        scope,words=key
        contexts.append({"scope":list(scope),"tokens":list(words),
                         "sources":dict(core.active[key]),"review":core.schedule[key]})
    features=[]
    for (scope,feature),keys in sorted(core.index.items()):
        features.append([list(scope),feature,[[list(k[0]),list(k[1])] for k in sorted(keys)]])
    return {"contexts_sha256":c.pin(DERIVED+".contexts",contexts),
            "feature_index_sha256":c.pin(DERIVED+".features",features),
            "due_sha256":c.pin(DERIVED+".due",core.due())}


def replay(rows,expected_head):
    if not c.hash_ok(expected_head) or not isinstance(rows,list) or len(rows)>lc.LIMIT:
        raise ValueError("external head or lesson count")
    core=lc.Core()
    for seq,row in enumerate(rows,1):
        if not isinstance(row,dict) or set(row)!={"seq","lesson","head"} or type(row["seq"]) is not int or row["seq"]!=seq:
            raise ValueError("lesson sequence")
        if len(c.canonical(row["lesson"]))>64000:
            raise ValueError("lesson budget")
        result=core.apply(row["lesson"])
        if result["replayed"] or core.head!=row["head"]:
            raise ValueError("lesson replay mismatch")
    if core.head!=expected_head:
        raise ValueError("unexpected external lesson head")
    return core


def build(rows,expected_head):
    if len(c.canonical(rows))>MAX_BYTES:
        raise ValueError("lesson archive budget")
    core=replay(rows,expected_head)
    body={"schema":SCHEMA,"classification":"private-local-plaintext",
          "runtime":runtime(),"rows":rows,"state":core.state(),"derived":derived(core),
          "lesson_core_replay_verified":True,"full_ai_state":False,
          "live_activation":False,"stored_on_chain":False}
    if len(c.canonical(body))>MAX_BYTES:
        raise ValueError("snapshot byte budget")
    return dict(body,snapshot_sha256=c.pin(SCHEMA,body))


def capture(path,expected_head):
    path=Path(path)
    if path.is_symlink() or not path.is_file():
        raise ValueError("explicit existing lesson database required")
    rows=[];total=0
    with closing(sqlite3.connect(path.resolve().as_uri()+"?mode=ro",uri=True)) as db:
        db.execute("PRAGMA query_only=ON")
        db.execute("BEGIN")
        for seq,payload,head in db.execute("SELECT seq,payload,head FROM lessons ORDER BY seq"):
            if len(rows)>=lc.LIMIT or not isinstance(payload,str) or len(payload)>16000:
                raise ValueError("invalid ledger row")
            row={"seq":seq,"lesson":json.loads(payload,object_pairs_hook=unique),"head":head}
            total+=len(c.canonical(row))
            if total>MAX_BYTES:
                raise ValueError("lesson capture budget")
            rows.append(row)
    return build(rows,expected_head)


def verify(snapshot,expected_snapshot,expected_head):
    if not isinstance(snapshot,dict) or not c.hash_ok(expected_snapshot) or len(c.canonical(snapshot))>MAX_BYTES:
        raise ValueError("snapshot or detached pin")
    if snapshot.get("runtime")!=runtime():
        raise ValueError("replay runtime mismatch; use the retained compatible implementation")
    rebuilt=build(snapshot["rows"],expected_head)
    if rebuilt["snapshot_sha256"]!=expected_snapshot or c.canonical(rebuilt)!=c.canonical(snapshot):
        raise ValueError("snapshot replay or pin mismatch")
    return rebuilt


def restore(snapshot,expected_snapshot,expected_head,destination):
    checked=verify(snapshot,expected_snapshot,expected_head)
    dest=Path(destination)
    dest.mkdir(mode=0o700,parents=False,exist_ok=False)
    try:
        # Fixed local filename. Never trust an archive-supplied path.
        db=dest/"lessons.sqlite"
        db.touch(mode=0o600,exist_ok=False)
        with closing(sqlite3.connect(db)) as conn, conn:
            conn.execute("CREATE TABLE lessons(seq INTEGER PRIMARY KEY,payload TEXT,head TEXT)")
        core,_=lc.transact(db,[r["lesson"] for r in checked["rows"]],expected=lc.Core().head)
        if core.head!=expected_head or capture(db,expected_head)!=checked:
            raise ValueError("restored database differs")
        report=review(checked)
        write_new(dest/"RECOVERY_VERIFIED.json",report)
    except BaseException:
        shutil.rmtree(dest)
        raise
    return report


def review(snapshot):
    return {"schema":SCHEMA+".review","snapshot_sha256":snapshot["snapshot_sha256"],
            "state":snapshot["state"],"derived":snapshot["derived"],
            "lesson_core_replay_verified":True,"full_ai_state":False,
            "live_activation":False,"stored_on_chain":False}


def read(path):
    path=Path(path)
    if path.is_symlink() or not path.is_file():
        raise ValueError("invalid snapshot file")
    with path.open("rb") as stream:
        raw=stream.read(MAX_BYTES+1)
    if not 0<len(raw)<=MAX_BYTES:
        raise ValueError("snapshot byte budget")
    obj=json.loads(raw,object_pairs_hook=unique)
    if c.canonical(obj)!=raw:
        raise ValueError("noncanonical snapshot")
    return obj


def write_new(path,obj):
    path=Path(path)
    raw=c.canonical(obj)
    if len(raw)>MAX_BYTES:
        raise ValueError("output byte budget")
    import os
    with tempfile.NamedTemporaryFile(dir=path.parent) as tmp:
        tmp.write(raw);tmp.flush();os.fsync(tmp.fileno())
        os.link(tmp.name,path)
    fd=os.open(path.parent,os.O_RDONLY)
    try:os.fsync(fd)
    finally:os.close(fd)
