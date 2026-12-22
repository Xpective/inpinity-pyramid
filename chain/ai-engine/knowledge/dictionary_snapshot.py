"""Replayable local dictionary source package. Original importer, no downloads.

Large source objects are streamed to disk. A package contains actual
source bytes, not just source URLs or an unverified SQLite copy.
"""
from contextlib import closing
import gzip
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import tempfile

from dictionaries.registry import Registry
from knowledge import active_snapshot as local, continuity as c

SCHEMA="inpinity.dictionary-source-recovery.v1"
FILES=("dictionaries/registry.py","dictionaries/normalization.py",
       "importers/source_validator.py","importers/jsonl_importer.py")
MAX_SOURCES=64
MAX_SOURCE_BYTES=8*1024**3
MAX_TOTAL_BYTES=32*1024**3
MAX_EXPANDED_BYTES=64*1024**3
MAX_LINES=20_000_000
MAX_ROW=8*1024**2
MAX_MANIFEST=1024**2
TABLES=(
 ("dictionary_sources","id,digest,language,attribution","id"),
 ("dictionary_entries","source,line,word,normalized,payload","source,line"),
 ("dictionary_rejections","source,line,reason,payload","source,line"),
)


def require(ok,message):
    if not ok:
        raise ValueError(message)


def runtime():
    r=local.runtime()
    r["sources"]={p:hashlib.sha256((local.ROOT/p).read_bytes()).hexdigest() for p in FILES}
    return r


def schema(db):
    return db.execute("SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name").fetchall()


def fingerprint(db):
    with closing(Registry(":memory:")) as clean:
        require(schema(db)==schema(clean.db),"dictionary schema differs from existing Registry")
    require(db.execute("PRAGMA quick_check").fetchall()==[("ok",)],"dictionary integrity")
    result={}
    for table,cols,order in TABLES:
        count=0;h=hashlib.sha256((SCHEMA+"."+table+"\0").encode("ascii"))
        for row in db.execute("SELECT "+cols+" FROM "+table+" ORDER BY "+order):
            raw=c.canonical(row)
            require(len(raw)<=MAX_ROW,"dictionary row byte budget")
            count+=1
            require(count<=(MAX_SOURCES if table=="dictionary_sources" else MAX_LINES),"dictionary row count")
            h.update(len(raw).to_bytes(8,"big"));h.update(raw)
        result[table]={"count":count,"sha256":h.hexdigest()}
    for table in ("dictionary_entries","dictionary_rejections"):
        require(db.execute("SELECT 1 FROM "+table+" e LEFT JOIN dictionary_sources s ON s.id=e.source WHERE s.id IS NULL LIMIT 1").fetchone() is None,
                "orphan dictionary record")
    return result


def database_state(path):
    path=Path(path)
    require(path.is_file() and not path.is_symlink(),"existing dictionary database required")
    with closing(sqlite3.connect(path.resolve().as_uri()+"?mode=ro",uri=True)) as db:
        db.execute("PRAGMA query_only=ON");db.execute("PRAGMA trusted_schema=OFF")
        db.execute("BEGIN")
        state=fingerprint(db)
        sources=[]
        for sid,digest,lang,attr in db.execute("SELECT id,digest,language,attribution FROM dictionary_sources ORDER BY id"):
            require(isinstance(sid,str) and 0<len(sid)<=256 and c.hash_ok(digest) and
                    isinstance(lang,str) and 0<len(lang)<=16 and isinstance(attr,str) and 0<len(attr)<=8192,
                    "source identity")
            valid=db.execute("SELECT count(*) FROM dictionary_entries WHERE source=?",(sid,)).fetchone()[0]
            rejected=db.execute("SELECT count(*) FROM dictionary_rejections WHERE source=?",(sid,)).fetchone()[0]
            require(valid>0,"source without imported entries")
            sources.append({"id":sid,"sha256":digest,"language":lang,"attribution":attr,
                            "accepted":valid,"rejected":rejected})
        return state,sources


def object_name(digest,fmt):
    require(c.hash_ok(digest) and fmt in ("jsonl","jsonl.gz"),"source object identity")
    return digest+"."+fmt


def stream_file(path,expected,*,destination=None,limit=MAX_SOURCE_BYTES):
    path=Path(path)
    require(path.is_file() and not path.is_symlink(),"source must be an existing regular file")
    h=hashlib.sha256();size=0
    from contextlib import ExitStack
    with ExitStack() as stack:
        src=stack.enter_context(path.open("rb"))
        dst=stack.enter_context(destination.open("xb")) if destination is not None else None
        for chunk in iter(lambda:src.read(1024*1024),b""):
            size+=len(chunk)
            require(size<=limit,"source byte budget")
            h.update(chunk)
            if dst:dst.write(chunk)
    require(size>0 and h.hexdigest()==expected,"original source checksum mismatch")
    return size


def preflight(path,fmt):
    # Bound expansion and line size before using the existing streaming
    # importer. No source path or executable is taken from the package.
    opener=gzip.open if fmt=="jsonl.gz" else open
    total=lines=0
    with opener(path,"rb") as stream:
        while True:
            raw=stream.readline(MAX_ROW+1)
            if not raw:break
            total+=len(raw);lines+=1
            require(len(raw)<=MAX_ROW and lines<=MAX_LINES and total<=MAX_EXPANDED_BYTES,
                    "expanded source budget")
    return total,lines


def manifest_pin(body):
    return c.pin(SCHEMA,body)


def read_manifest(root):
    root=Path(root)
    require(root.is_dir() and not root.is_symlink(),"invalid package directory")
    path=root/"manifest.json"
    require(path.is_file() and not path.is_symlink(),"missing manifest")
    with path.open("rb") as stream:
        raw=stream.read(MAX_MANIFEST+1)
    require(0<len(raw)<=MAX_MANIFEST,"manifest budget")
    body=json.loads(raw,object_pairs_hook=local.unique)
    require(c.canonical(body)==raw,"manifest encoding")
    return body


def validate(root,body,expected):
    require(isinstance(body,dict) and set(body)=={"schema","runtime","state","sources","classification",
            "source_truth_verified","upstream_dump_included","stored_on_chain","live_activation","full_ai_state"} and
            body["schema"]==SCHEMA and body["runtime"]==runtime() and c.hash_ok(expected)
            and manifest_pin(body)==expected,"manifest pin or runtime mismatch")
    require(body["classification"]=="local-source-package" and all(body[k] is False for k in
            ("source_truth_verified","upstream_dump_included","stored_on_chain","live_activation","full_ai_state")),
            "manifest classification")
    sources=body["sources"]
    require(isinstance(sources,list) and 0<len(sources)<=MAX_SOURCES,"source count")
    folder=root/"sources"
    require(folder.is_dir() and not folder.is_symlink(),"source directory")
    names=set();ids=[];total=expanded=lines=0
    for s in sources:
        require(isinstance(s,dict) and set(s)=={"id","sha256","language","attribution","accepted","rejected","format","bytes"},
                "source row")
        require(isinstance(s["id"],str) and 0<len(s["id"])<=256 and
                isinstance(s["language"],str) and 0<len(s["language"])<=16 and
                isinstance(s["attribution"],str) and 0<len(s["attribution"])<=8192 and
                type(s["accepted"]) is int and s["accepted"]>0 and
                type(s["rejected"]) is int and s["rejected"]>=0 and
                s["accepted"]+s["rejected"]<=MAX_LINES and
                type(s["bytes"]) is int and 0<s["bytes"]<=MAX_SOURCE_BYTES,"source metadata")
        ids.append(s["id"])
        name=object_name(s["sha256"],s["format"])
        if name not in names:
            size=stream_file(folder/name,s["sha256"],limit=min(MAX_SOURCE_BYTES,MAX_TOTAL_BYTES-total))
            require(size==s["bytes"],"source length")
            total+=size
            n,m=preflight(folder/name,s["format"]);expanded+=n;lines+=m
            require(expanded<=MAX_EXPANDED_BYTES and lines<=MAX_LINES,"aggregate expansion budget")
            names.add(name)
        else:
            require((folder/name).stat().st_size==s["bytes"],"shared source length")
    require(ids==sorted(set(ids)),"source order or duplicate")
    require({p.name for p in folder.iterdir()}==names,"unexpected or missing source objects")
    return sources


def replay(root,body,expected,destination):
    sources=validate(root,body,expected)
    registry=Registry(destination)
    try:
        for s in sources:
            path=root/"sources"/object_name(s["sha256"],s["format"])
            # expected_count retains original rejection semantics. Zero
            # rejected rows are also compatible with strict direct import.
            count=registry.ingest(path,s["id"],s["language"],s["sha256"],s["attribution"],
                                  expected_count=s["accepted"]+s["rejected"])
            require(count==s["accepted"],"accepted count mismatch")
        require(fingerprint(registry.db)==body["state"],"replayed dictionary differs from captured state")
    finally:
        registry.close()


def review(body):
    return {"schema":SCHEMA+".review","manifest_sha256":manifest_pin(body),
            "sources":len(body["sources"]),"state":body["state"],
            "original_import_replayed":True,"source_truth_verified":False,
            "upstream_dump_included":False,"full_ai_state":False,
            "stored_on_chain":False,"live_activation":False}


def capture(database,mapping,destination):
    state,sources=database_state(database)
    require(isinstance(mapping,dict) and sources and set(mapping)=={s["id"] for s in sources},
            "explicit source mapping must cover the whole registry")
    destination=Path(destination)
    destination.mkdir(mode=0o700,parents=False,exist_ok=False)
    try:
        folder=destination/"sources";folder.mkdir(mode=0o700)
        total=0
        for s in sources:
            path=Path(mapping[s["id"]])
            fmt="jsonl.gz" if path.name.endswith(".gz") else "jsonl"
            out=folder/object_name(s["sha256"],fmt)
            if out.exists():
                size=stream_file(path,s["sha256"])
                require(size==out.stat().st_size,"shared source size mismatch")
            else:
                size=stream_file(path,s["sha256"],destination=out,limit=min(MAX_SOURCE_BYTES,MAX_TOTAL_BYTES-total))
                total+=size
            s.update(format=fmt,bytes=size)
        body={"schema":SCHEMA,"runtime":runtime(),"state":state,"sources":sources,
              "classification":"local-source-package","source_truth_verified":False,
              "upstream_dump_included":False,"stored_on_chain":False,
              "live_activation":False,"full_ai_state":False}
        require(len(c.canonical(body))<=MAX_MANIFEST,"manifest size")
        with tempfile.TemporaryDirectory(prefix="dictionary-replay-") as tmp:
            replay(destination,body,manifest_pin(body),Path(tmp)/"dictionary.sqlite")
        local.write_new(destination/"manifest.json",body)
        return review(body)
    except BaseException:
        shutil.rmtree(destination)
        raise


def verify(root,expected,destination=None):
    root=Path(root);body=read_manifest(root)
    if destination is None:
        with tempfile.TemporaryDirectory(prefix="dictionary-verify-") as tmp:
            replay(root,body,expected,Path(tmp)/"dictionary.sqlite")
    else:
        dest=Path(destination);dest.mkdir(mode=0o700,parents=False,exist_ok=False)
        try:
            db=dest/"dictionary.sqlite";db.touch(mode=0o600,exist_ok=False)
            replay(root,body,expected,db)
            local.write_new(dest/"RECOVERY_VERIFIED.json",review(body))
        except BaseException:
            shutil.rmtree(dest)
            raise
    return review(body)
