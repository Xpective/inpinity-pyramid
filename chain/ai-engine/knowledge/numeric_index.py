"""Operator-built numeric dictionary cache; never learned knowledge."""
from contextlib import closing
import os
from pathlib import Path
import sqlite3

from knowledge.pyramid_lab import SYSTEMS
from linguistics.numeral_systems import encode
from pyramid_language import commitment

PAGE = 1000
MAX_PAGES = 10
LIMIT = 100
POLICY = "numeric-index-v1"


def source_info(db, language, source=None):
    if language not in SYSTEMS:
        raise ValueError("unsupported language")
    if source is not None and (not isinstance(source,str) or not 1<=len(source)<=256):
        raise ValueError("invalid source")
    if source is None:
        row = db.execute("SELECT id,digest,attribution FROM dictionary_sources WHERE language=? ORDER BY id LIMIT 1",
                         (language,)).fetchone()
    else:
        row = db.execute("SELECT id,digest,attribution FROM dictionary_sources WHERE language=? AND id=?",
                         (language,source)).fetchone()
    if row is None:
        raise ValueError("dictionary source unavailable")
    return dict(source=row[0],source_sha256=row[1],attribution=row[2],
                language=language,system=SYSTEMS[language],policy=POLICY)


def initialize(db):
    version = db.execute("PRAGMA user_version").fetchone()[0]
    if version == 1:
        return
    if version != 0 or db.execute("SELECT 1 FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' LIMIT 1").fetchone():
        raise ValueError("unexpected index schema")
    db.execute("CREATE TABLE state(source TEXT PRIMARY KEY, digest TEXT NOT NULL, language TEXT NOT NULL, system TEXT NOT NULL, policy TEXT NOT NULL, cursor INTEGER NOT NULL, scanned INTEGER NOT NULL, indexed INTEGER NOT NULL, skipped INTEGER NOT NULL, complete INTEGER NOT NULL)")
    db.execute("CREATE TABLE codes(source TEXT NOT NULL, line INTEGER NOT NULL, word TEXT NOT NULL, digits TEXT NOT NULL, total TEXT NOT NULL, PRIMARY KEY(source,line))")
    db.execute("CREATE INDEX digits_lookup ON codes(source,digits,line)")
    db.execute("CREATE INDEX total_lookup ON codes(source,total,line)")
    db.execute("PRAGMA user_version=1")


def progress(db, info):
    empty=dict(cursor=0,scanned=0,indexed=0,skipped=0,complete=False,initialized=False)
    if db is None:
        return empty
    if db.execute("PRAGMA user_version").fetchone()[0] != 1:
        raise ValueError("unexpected index schema")
    row=db.execute("SELECT digest,language,system,policy,cursor,scanned,indexed,skipped,complete FROM state WHERE source=?",
                   (info["source"],)).fetchone()
    if row is None:
        return empty
    if tuple(row[:4]) != (info["source_sha256"],info["language"],info["system"],info["policy"]):
        raise ValueError("dictionary source or encoding policy changed")
    if min(row[4:8])<0 or row[5]!=row[6]+row[7] or row[8] not in (0,1):
        raise ValueError("invalid index progress")
    return dict(cursor=row[4],scanned=row[5],indexed=row[6],skipped=row[7],complete=bool(row[8]),initialized=True)


def build_page(dictionary, index, info):
    with index:
        index.execute("BEGIN IMMEDIATE")
        initialize(index)
        state=progress(index,info)
        if state["complete"]:
            return state
        source=info["source"]
        rows=dictionary.execute("SELECT line,word FROM dictionary_entries WHERE source=? AND line>? ORDER BY line LIMIT ?",
                                (source,state["cursor"],PAGE+1)).fetchall()
        more=len(rows)>PAGE
        rows=rows[:PAGE]
        indexed=0
        for line,word in rows:
            if not isinstance(word,str) or not 1<=len(word)<=64:
                continue
            try:
                encoded=encode(word,info["system"])
            except (ValueError,KeyError):
                continue
            index.execute("INSERT INTO codes VALUES(?,?,?,?,?)",
                          (source,line,word,encoded["digits"],str(encoded["sum"])))
            indexed+=1
        cursor=rows[-1][0] if rows else state["cursor"]
        index.execute("INSERT INTO state VALUES(?,?,?,?,?,?,?,?,?,?) ON CONFLICT(source) DO UPDATE SET cursor=excluded.cursor,scanned=excluded.scanned,indexed=excluded.indexed,skipped=excluded.skipped,complete=excluded.complete",
                      (source,info["source_sha256"],info["language"],info["system"],POLICY,cursor,
                       state["scanned"]+len(rows),state["indexed"]+indexed,
                       state["skipped"]+len(rows)-indexed,int(not more)))
        return progress(index,info)


def lookup(dictionary,index,info,digits,after_line=0):
    if (not isinstance(digits,str) or not 1<=len(digits)<=384
            or not digits.isascii() or not digits.isdigit()):
        raise ValueError("invalid target")
    if type(after_line) is not int or not 0<=after_line<2**53:
        raise ValueError("invalid lookup cursor")
    state=progress(index,info)
    if not state["initialized"]:
        raise ValueError("build numeric index for this source first")
    source=info["source"]
    rows=index.execute("SELECT line,word,digits,total FROM codes WHERE source=? AND line>? AND (digits=? OR total=?) ORDER BY line LIMIT ?",
                       (source,after_line,digits,digits,LIMIT+1)).fetchall()
    results=[]
    for line,word,code,total in rows[:LIMIT]:
        original=dictionary.execute("SELECT word FROM dictionary_entries WHERE source=? AND line=?",
                                    (source,line)).fetchone()
        if original!=(word,):
            raise ValueError("indexed dictionary entry changed")
        enc=encode(word,info["system"])
        if (code,total)!=(enc["digits"],str(enc["sum"])):
            raise ValueError("indexed encoding mismatch")
        results.append(dict(line=line,word=word,encoding=enc,
                            fields=[field for field in ("digits","sum") if str(enc[field])==digits]))
    return dict(target=digits,results=results,after_line=after_line,
                next_after_line=results[-1]["line"] if len(rows)>LIMIT else None,
                scope_complete=state["complete"])


def readonly(path):
    db=sqlite3.connect(Path(path).resolve().as_uri()+"?mode=ro",uri=True)
    db.execute("PRAGMA query_only=ON")
    db.execute("BEGIN")
    return db


def writable(path):
    path.parent.mkdir(mode=0o700,parents=True,exist_ok=True)
    if path.parent.is_symlink() or path.parent.stat().st_mode & 0o077:
        raise OSError("private numeric index directory required")
    fd=os.open(path,os.O_CREAT|os.O_RDWR|os.O_NOFOLLOW,0o600)
    try:
        if os.fstat(fd).st_mode & 0o077:
            raise OSError("private numeric index file required")
    finally:
        os.close(fd)
    return sqlite3.connect(path,timeout=5)


def run(home,action,language,source=None,pages=1,digits=None,after_line=0):
    if action not in ("build","status","lookup") or type(pages) is not int or not 1<=pages<=MAX_PAGES:
        raise ValueError("invalid action or build budget")
    if action!="build" and pages!=1:
        raise ValueError("pages only for build")
    if action!="lookup" and (digits is not None or after_line!=0):
        raise ValueError("digits and lookup cursor only for lookup")
    path=Path(home)/"numeric-index"/"index.sqlite"
    with closing(readonly(Path(home)/"dictionaries.sqlite")) as dictionary:
        info=source_info(dictionary,language,source)
        if action=="build":
            with closing(writable(path)) as index:
                for _ in range(pages):
                    state=build_page(dictionary,index,info)
                    if state["complete"]:
                        break
                data=state
        elif not path.exists():
            if action=="lookup":
                raise ValueError("build numeric index first")
            data=progress(None,info)
        else:
            with closing(readonly(path)) as index:
                data=progress(index,info)
                if action=="lookup":
                    data=dict(data,**lookup(dictionary,index,info,digits,after_line))
    report=dict(info,**data,schema=1,kind="inpinity-numeric-index",action=action,
                learning_mutated=False,consensus_mutated=False,reward_reserved=False,
                source_verified=False,local_only=True)
    return dict(report,report_sha256=commitment(report))
