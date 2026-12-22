"""Derived, local authenticated index for verified study-page prefixes.

Existing passport and page identities are untouched. A separately trusted
index manifest pin is necessary; a Merkle proof alone does not establish
that the index was built honestly from the selected archive.
"""
import json
import sqlite3
from pathlib import Path

from knowledge import continuity as c, continuity_pages as pages, merkle, proofs

SCHEMA = "inpinity.knowledge-continuity.index.v1"
ROW = "inpinity.knowledge-continuity.index-row.v1"
MAX_COUNT = pages.MAX_SCAN * pages.MAX_ROWS


def read_db(path):
    if path.is_symlink() or not path.is_file():
        raise ValueError("invalid index file")
    db = sqlite3.connect(path.resolve().as_uri()+"?mode=ro",uri=True)
    db.execute("PRAGMA query_only=ON")
    return db


def subtree(db,start,count):
    if count==1 or count & (count-1)==0:
        row=db.execute("SELECT digest FROM nodes WHERE start=? AND span=?",(start,count)).fetchone()
        if row is None or not c.hash_ok(row[0]):
            raise ValueError("missing or invalid Merkle node")
        return bytes.fromhex(row[0])
    split=1<<((count-1).bit_length()-1)
    return merkle.parent(subtree(db,start,split),subtree(db,start+split,count-split))


def record(p,page_pin):
    return [ROW,p["window_end"],p["passport_sha256"],p["content_sha256"],page_pin]


def build(root,tail,path,*,scan_limit=pages.DEFAULT_SCAN):
    """Full semantic verification before building an independent index file."""
    root,path=Path(root),Path(path)
    verified=pages.verify(root,tail,scan_limit=scan_limit)
    count=verified["passports"]
    if not 1<=count<=MAX_COUNT:
        raise ValueError("index count")
    # Reserve only an unused file, never merge/overwrite.
    with path.open("xb"):
        pass
    db=None
    try:
        db=sqlite3.connect(path)
        db.executescript("""
        CREATE TABLE records (ordinal INTEGER PRIMARY KEY, window TEXT UNIQUE NOT NULL,
                              payload TEXT NOT NULL);
        CREATE TABLE nodes (start INTEGER NOT NULL, span INTEGER NOT NULL,
                            digest TEXT NOT NULL, PRIMARY KEY(start,span));
        CREATE TABLE meta (manifest TEXT NOT NULL);
        """)
        ordinal=count
        next_pin=tail
        # The second pass reads immutable, hash-checked pages in reverse order.
        while next_pin:
            page=pages.page(root,next_pin)
            for p in reversed(page["passports"]):
                ordinal-=1
                r=record(p,next_pin)
                db.execute("INSERT INTO records VALUES (?,?,?)",
                           (ordinal,r[1].zfill(20),c.canonical(r).decode("ascii")))
            next_pin=page["previous_page_sha256"]
        if ordinal!=0:
            raise ValueError("index record count changed")
        acc=merkle.Accumulator()
        for i,raw in db.execute("SELECT ordinal,payload FROM records ORDER BY ordinal"):
            r=json.loads(raw)
            acc.append(r)
            start,span,node=i,1,merkle.leaf(r)
            db.execute("INSERT INTO nodes VALUES (?,?,?)",(start,span,node.hex()))
            while start>=span and start % (span*2)==span:
                left=subtree(db,start-span,span)
                node=merkle.parent(left,node)
                start-=span
                span*=2
                db.execute("INSERT INTO nodes VALUES (?,?,?)",(start,span,node.hex()))
        if acc.count!=count or subtree(db,0,count).hex()!=acc.root():
            raise ValueError("index root mismatch")
        tip=verified["tip"]
        manifest={"schema":SCHEMA,"algorithm":"sha256-ordered-v1",
                  "tail_page_sha256":tail,"chain_id":tip["chain_id"],
                  "genesis_root":tip["genesis_root"],"tip_passport_sha256":tip["passport_sha256"],
                  "last_window":tip["window_end"],"count":count,"root":acc.root(),
                  "stored_on_chain":False,"active_knowledge":False}
        db.execute("INSERT INTO meta VALUES (?)",(c.canonical(manifest).decode("ascii"),))
        db.commit()
        return dict(manifest,index_sha256=c.pin(SCHEMA,manifest))
    except BaseException:
        if db is not None:
            db.close()
            db=None
        path.unlink(missing_ok=True)
        raise
    finally:
        if db is not None:
            db.close()


def validate_manifest(m,expected):
    if not isinstance(m,dict) or not c.hash_ok(expected) or c.pin(SCHEMA,m)!=expected:
        raise ValueError("external index pin mismatch")
    if (set(m)!={"schema","algorithm","tail_page_sha256","chain_id","genesis_root",
                "tip_passport_sha256","last_window","count","root","stored_on_chain","active_knowledge"}
            or m["schema"]!=SCHEMA or m["algorithm"]!="sha256-ordered-v1"
            or type(m["count"]) is not int or not 1<=m["count"]<=MAX_COUNT
            or m["stored_on_chain"] is not False or m["active_knowledge"] is not False
            or any(not c.hash_ok(m[k]) for k in ("tail_page_sha256","genesis_root","tip_passport_sha256","root"))):
        raise ValueError("invalid index manifest")
    import re
    if not isinstance(m["chain_id"],str) or not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,95}",m["chain_id"]):
        raise ValueError("invalid chain id")
    if c.height(m["last_window"])//100 < m["count"]:
        raise ValueError("index window count")


def verify(bundle,expected,window):
    end=c.height(window)
    if not isinstance(bundle,dict) or set(bundle)!={"manifest","proof"}:
        raise ValueError("proof envelope")
    m,p=bundle["manifest"],bundle["proof"]
    validate_manifest(m,expected)
    if (not isinstance(p,dict) or set(p)!={"record","index","count","siblings","root"}
            or type(p["count"]) is not int or p["count"]!=m["count"] or p["root"]!=m["root"]
            or type(p["index"]) is not int or not 0<=p["index"]<p["count"]
            or not isinstance(p["siblings"],list) or len(p["siblings"])>32):
        raise ValueError("proof profile")
    r=p["record"]
    if (not isinstance(r,list) or len(r)!=5 or r[0]!=ROW or r[1]!=window
            or any(not c.hash_ok(h) for h in r[2:]) or end>c.height(m["last_window"])
            or end//100 < p["index"]+1
            or (p["index"]==p["count"]-1 and (window!=m["last_window"] or r[2]!=m["tip_passport_sha256"]))
            or any(not isinstance(s,list) or len(s)!=2 or s[0] not in ("left","right")
                   or not c.hash_ok(s[1]) for s in p["siblings"])):
        raise ValueError("proof record or siblings")
    if not proofs.verify(p,m["root"]):
        raise ValueError("Merkle inclusion mismatch")
    return {"index_sha256":expected,"tail_page_sha256":m["tail_page_sha256"],
            "window_end":window,"passport_sha256":r[2],"content_sha256":r[3],
            "page_sha256":r[4],"siblings":len(p["siblings"]),
            "membership_verified":True,"semantic_replay_verified":False,
            "chain_anchor_verified":False,"stored_on_chain":False}


def prove(path,expected,window):
    c.height(window)
    db=read_db(Path(path))
    try:
        db.execute("BEGIN")
        meta=db.execute("SELECT manifest FROM meta LIMIT 2").fetchall()
        if len(meta)!=1 or len(meta[0][0])>65536:
            raise ValueError("invalid index metadata")
        m=json.loads(meta[0][0])
        validate_manifest(m,expected)
        row=db.execute("SELECT ordinal,payload FROM records WHERE window=?",
                       (window.zfill(20),)).fetchone()
        if row is None:
            raise ValueError("window not found in local index; absence not authenticated")
        index,raw=row
        if type(index) is not int or not 0<=index<m["count"] or len(raw)>4096:
            raise ValueError("invalid index row")
        siblings=[]
        def walk(start,n,i):
            if n==1:
                return
            split=1<<((n-1).bit_length()-1)
            if i<split:
                walk(start,split,i)
                siblings.append(["right",subtree(db,start+split,n-split).hex()])
            else:
                walk(start+split,n-split,i-split)
                siblings.append(["left",subtree(db,start,split).hex()])
        walk(0,m["count"],index)
        bundle={"manifest":m,"proof":{"record":json.loads(raw),"index":index,
                "count":m["count"],"siblings":siblings,"root":m["root"]}}
        verify(bundle,expected,window)
        return bundle
    finally:
        db.close()
