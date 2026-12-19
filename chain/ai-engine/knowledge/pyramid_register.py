"""Local discovery page register. Operator-triggered, never a learning ledger."""
from contextlib import closing
import json
from pathlib import Path

from knowledge import numeric_index as ni, pyramid_discovery as pd, research
from knowledge.indexed_pyramid import valid_code
from knowledge.pyramid_archive import hash_id, checked
from pyramid_language import commitment, load_genesis

MAX_PAGES=4096
MAX_BYTES=256*1024*1024
MAX_PAGE_BYTES=2*1024*1024
FLAGS=("learning_mutated","consensus_mutated","reward_reserved","semantic_evidence","source_verified")


def initialize(db):
    version=db.execute("PRAGMA user_version").fetchone()[0]
    if version==1:
        return
    if version!=0 or db.execute("SELECT 1 FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' LIMIT 1").fetchone():
        raise ValueError("unexpected discovery register schema")
    db.execute("""CREATE TABLE pages (
        snapshot TEXT NOT NULL, seq INTEGER NOT NULL, language TEXT NOT NULL,
        source TEXT NOT NULL, after_code TEXT NOT NULL, next_code TEXT,
        scanned INTEGER NOT NULL, matched INTEGER NOT NULL, id TEXT NOT NULL UNIQUE,
        bytes INTEGER NOT NULL, payload TEXT NOT NULL,
        PRIMARY KEY(snapshot,seq), UNIQUE(snapshot,after_code))""")
    db.execute("PRAGMA user_version=1")


def summary(db,binding):
    if db.execute("PRAGMA user_version").fetchone()[0]!=1:
        raise ValueError("unexpected discovery register schema")
    rows=db.execute("""SELECT seq,after_code,next_code,scanned,matched,id
                     FROM pages WHERE snapshot=? ORDER BY seq LIMIT ?""",
                    (hash_id(binding),MAX_PAGES+1)).fetchall()
    if len(rows)>MAX_PAGES:
        raise ValueError("register capacity exceeded")
    cursor=""
    scanned=matched=0
    for i,(seq,after,nxt,n,m,uid) in enumerate(rows,1):
        hash_id(uid)
        if (seq!=i or cursor is None or after!=cursor
                or type(n) is not int or type(m) is not int
                or not 0<=m<=n<=pd.PAGE
                or (nxt is not None and (not valid_code(nxt,pd.MIN_CODE,pd.MAX_CODE)
                                        or nxt<=after or n!=pd.PAGE))):
            raise ValueError("broken discovery page sequence")
        cursor=nxt
        scanned+=n
        matched+=m
    return dict(pages=len(rows),scanned_codes=scanned,matched_codes=matched,
                next_after_code=cursor,complete=bool(rows) and cursor is None,
                last_report_sha256=rows[-1][-1] if rows else None)


def load(db,binding,after_code,language,source):
    row=db.execute("""SELECT payload,id,next_code,scanned,matched FROM pages
                      WHERE snapshot=? AND after_code=? AND language=? AND source=?""",
                   (binding,after_code,language,source)).fetchone()
    if row is None:
        raise ValueError("saved discovery page not found")
    payload,uid,nxt,n,m=row
    if len(payload.encode("utf-8"))>MAX_PAGE_BYTES:
        raise ValueError("saved discovery page too large")
    r=checked(json.loads(payload),"report_sha256")
    if (r.get("kind")!="inpinity-pyramid-discovery" or r.get("schema")!=1
            or r.get("research_policy")!=pd.POLICY or r.get("local_only") is not True
            or any(r.get(k) is not False for k in FLAGS)
            or (r["report_sha256"],r["index_snapshot"],r["after_code"],r["next_after_code"],
                r["scanned_codes"],r["matched_codes"],r["language"],r["source"])!=
               (uid,binding,after_code,nxt,n,m,language,source)):
        raise ValueError("saved discovery reference mismatch")
    return r


def advance(db,dictionary,index,info,pi,phi,rows=1000,expected_snapshot=None,expected_cursor=None):
    state,prefix,binding=pd.scope(index,info,pi,phi,rows)
    with db:
        db.execute("BEGIN IMMEDIATE")
        initialize(db)
        before=summary(db,binding)
        if expected_snapshot is not None and (expected_snapshot!=binding or expected_cursor!=before["next_after_code"]):
            raise ValueError("register changed; reload status before continuing")
        if before["pages"]:
            last=db.execute("SELECT after_code FROM pages WHERE snapshot=? AND seq=?",
                            (binding,before["pages"])).fetchone()[0]
            load(db,binding,last,info["language"],info["source"])
        if before["complete"]:
            return dict(index_snapshot=binding,progress=before,report=None,stored=False)
        count,total=db.execute("SELECT count(*),coalesce(sum(bytes),0) FROM pages").fetchone()
        if count>=MAX_PAGES or total>=MAX_BYTES:
            raise ValueError("discovery register capacity reached")
        # No supplied reports; generate from the open read-only source snapshot.
        r=pd.build(dictionary,index,info,pi,phi,before["next_after_code"],binding,rows)
        checked(r,"report_sha256")
        payload=json.dumps(r,ensure_ascii=False,sort_keys=True,separators=(",",":"))
        size=len(payload.encode("utf-8"))
        if size>MAX_PAGE_BYTES or total+size>MAX_BYTES:
            raise ValueError("discovery register capacity reached")
        db.execute("INSERT INTO pages VALUES(?,?,?,?,?,?,?,?,?,?,?)",
                   (binding,before["pages"]+1,info["language"],info["source"],r["after_code"],
                    r["next_after_code"],r["scanned_codes"],r["matched_codes"],r["report_sha256"],size,payload))
        return dict(index_snapshot=binding,progress=summary(db,binding),report=r,stored=True)


def catalog(db,binding,language,source):
    progress=summary(db,binding)
    rows=db.execute("""SELECT seq,after_code,scanned,matched FROM pages
                        WHERE snapshot=? AND language=? AND source=? ORDER BY seq""",
                    (binding,language,source)).fetchall()
    if len(rows)!=progress["pages"]:
        raise ValueError("register catalog reference mismatch")
    return [dict(page=n,after_code=c,scanned_codes=s,matched_codes=m) for n,c,s,m in rows]


def run(home,action,language,source=None,after_code=None,snapshot=None):
    if action not in ("next","status","show","catalog"):
        raise ValueError("invalid register action")
    if action=="status" and (after_code is not None or snapshot is not None):
        raise ValueError("unexpected status arguments")
    if action=="catalog" and after_code is not None:
        raise ValueError("unexpected catalog cursor")
    if action=="next" and (after_code is None)!=(snapshot is None):
        raise ValueError("expected cursor and snapshot must be supplied together")
    if after_code is not None and after_code!="" and not valid_code(after_code,pd.MIN_CODE,pd.MAX_CODE):
        raise ValueError("invalid cursor")
    if snapshot is not None:
        hash_id(snapshot)
    home=Path(home)
    path=home/"pyramid-discoveries"/"register.sqlite"
    pi,phi=load_genesis()
    if commitment([pi[:900],phi[:900]])!=research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    with closing(ni.readonly(home/"dictionaries.sqlite")) as dictionary, \
         closing(ni.readonly(home/"numeric-index"/"index.sqlite")) as index:
        info=ni.source_info(dictionary,language,source)
        state,prefix,current=pd.scope(index,info,pi,phi)
        binding=snapshot or current
        if action=="next":
            with closing(ni.writable(path)) as db:
                data=advance(db,dictionary,index,info,pi,phi,expected_snapshot=snapshot,expected_cursor=after_code)
        elif action in ("status","catalog") and not path.exists():
            data=dict(index_snapshot=current,progress=dict(pages=0,scanned_codes=0,matched_codes=0,
                      next_after_code="",complete=False,last_report_sha256=None),previous_snapshots=[],page_catalog=[])
        else:
            with closing(ni.readonly(path)) as db:
                if action=="show":
                    data=dict(index_snapshot=binding,report=load(db,binding,after_code or "",language,info["source"]))
                elif action=="catalog":
                    data=dict(index_snapshot=binding,progress=summary(db,binding),
                              page_catalog=catalog(db,binding,language,info["source"]))
                else:
                    progress=summary(db,current)
                    old=db.execute("""SELECT snapshot,count(*) FROM pages WHERE language=? AND source=?
                                    AND snapshot<>? GROUP BY snapshot ORDER BY snapshot LIMIT ?""",
                                   (language,info["source"],current,MAX_PAGES)).fetchall()
                    data=dict(index_snapshot=current,progress=progress,
                              previous_snapshots=[dict(index_snapshot=s,pages=n) for s,n in old],
                              page_catalog=catalog(db,current,language,info["source"]))
        return dict(data,schema=1,kind="inpinity-pyramid-register",action=action,language=language,
                    source=info["source"],current_snapshot=current,index_progress=state,
                    local_only=True,learning_mutated=False,consensus_mutated=False,
                    reward_reserved=False,semantic_evidence=False,real_payment=False)
