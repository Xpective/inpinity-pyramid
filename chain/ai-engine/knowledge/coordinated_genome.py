"""Coordinated private SQLite capture, followed by existing recovery replay.

Explicit local operator action. No autonomous service, live activation,
chain admission or proof of historical capture time.
"""
from contextlib import ExitStack, closing
from datetime import datetime, timezone
import json
from pathlib import Path
import shutil
import sqlite3
import tempfile
import time

from knowledge import (active_snapshot as lesson, memory_snapshot as memory,
                       visual_snapshot as visual, dictionary_snapshot as dictionary,
                       model_snapshot as model, unified_genome as unified, continuity as c)

SCHEMA="inpinity.coordinated-private-genome.capture.v1"
DATABASES=("dictionary","lessons","memory","visual")
MAX_DATABASE_BYTES=8*1024**3
MAX_LOCK_SECONDS=60
MAX_RECEIPT_BYTES=128*1024


def require(ok,message):
    if not ok:
        raise ValueError(message)


def now():
    return datetime.now(timezone.utc).isoformat()


def input_db(path):
    path=Path(path)
    require(path.is_file() and not path.is_symlink(),"existing non-symlink database required")
    return path.resolve()


def copy_one(source,target,deadline):
    def progress(status,remaining,total):
        require(time.monotonic()<deadline,"SQLite copy deadline exceeded")
    # A separate read connection can read under our reserved write lock
    # (both rollback-journal and WAL). Never back up from the connection
    # holding BEGIN IMMEDIATE itself.
    target.touch(mode=0o600,exist_ok=False)
    with closing(sqlite3.connect(source.as_uri()+"?mode=ro",uri=True,timeout=0.1)) as src:
        src.execute("PRAGMA query_only=ON")
        with closing(sqlite3.connect(target)) as dst:
            src.backup(dst,pages=128,progress=progress,sleep=0.01)
            require(dst.execute("PRAGMA quick_check").fetchall()==[("ok",)],"copied database integrity")


def freeze(databases,folder):
    """Acquire every writer reservation before reading any database pages.

    Assumes ordinary SQLite locking on local files. Refuses missing,
    aliased or busy inputs. The caller must not run a live migration.
    """
    require(isinstance(databases,dict) and set(databases)==set(DATABASES),"four database inputs required")
    sources={k:input_db(databases[k]) for k in DATABASES}
    identities=[(p.stat().st_dev,p.stat().st_ino) for p in sources.values()]
    require(len(set(identities))==len(DATABASES),"aliased database inputs")
    folder=Path(folder)
    require(folder.is_dir() and not folder.is_symlink(),"private staging directory required")
    copies={k:folder/(k+".sqlite") for k in DATABASES}
    require(not any(p.exists() or p.is_symlink() for p in copies.values()),"copy path already exists")
    start=time.monotonic();deadline=start+MAX_LOCK_SECONDS
    started=now()
    with ExitStack() as stack:
        connections={}
        # Canonical absolute path ordering prevents competing coordinators
        # from intentionally acquiring the same set in opposite orders.
        for k in sorted(sources,key=lambda k:str(sources[k])):
            require(time.monotonic()<deadline,"lock acquisition deadline")
            db=stack.enter_context(closing(sqlite3.connect(sources[k].as_uri()+"?mode=rw",uri=True,
                                                           timeout=min(2,max(0,deadline-time.monotonic())))))
            db.execute("PRAGMA trusted_schema=OFF")
            db.execute("BEGIN IMMEDIATE")
            stack.callback(db.rollback)
            connections[k]=db
        barrier=now()
        # Every database is now stable against other normal SQLite writers.
        sizes={}
        for k,db in connections.items():
            size=db.execute("PRAGMA page_count").fetchone()[0]*db.execute("PRAGMA page_size").fetchone()[0]
            require(0<size<=MAX_DATABASE_BYTES,"database page budget")
            sizes[k]=size
        require(sum(sizes.values())<=MAX_DATABASE_BYTES,"aggregate SQLite copy budget")
        for k in DATABASES:
            require(time.monotonic()<deadline,"copy deadline")
            copy_one(sources[k],copies[k],deadline)
            require(copies[k].stat().st_size==sizes[k],"unexpected copied page count")
        require(time.monotonic()<deadline,"capture deadline")
    # All locks are released before import/training/recovery.
    released=now()
    return copies,{"started_at":started,"barrier_at":barrier,"released_at":released,
                   "elapsed_ms":round((time.monotonic()-start)*1000),
                   "database_bytes":sizes}


def capture(*,databases,expected_lesson_head,expected_memory_checkpoint,
            recall_artifacts,dictionary_sources,model_reports,destination,browser_export=None):
    require(c.hash_ok(expected_lesson_head) and c.hash_ok(expected_memory_checkpoint),
            "detached original ledger pins required")
    require(isinstance(model_reports,(list,tuple)) and 1<=len(model_reports)<=model.MAX_REPORTS,
            "explicit selected model reports required")
    dest=Path(destination)
    dest.mkdir(mode=0o700,parents=False,exist_ok=False)
    try:
        # Temporary raw database copies never form part of the final
        # package, and are removed after the recovery snapshots are built.
        with tempfile.TemporaryDirectory(prefix=".sqlite-cut-",dir=dest) as tmp:
            copies,observation=freeze(databases,Path(tmp))
            pins={}
            snap=lesson.capture(copies["lessons"],expected_lesson_head)
            lesson.write_new(dest/"lessons.json",snap)
            pins["lessons"]={"pin":snap["snapshot_sha256"],"head":expected_lesson_head}
            snap=memory.capture(copies["memory"],recall_artifacts,expected_memory_checkpoint)
            lesson.write_new(dest/"memory.json",snap)
            pins["memory"]={"pin":snap["snapshot_sha256"],"checkpoint":expected_memory_checkpoint}
            snap=visual.capture(copies["visual"],browser_export)
            lesson.write_new(dest/"visual.json",snap)
            pins["visual"]={"pin":snap["snapshot_sha256"]}
            report=dictionary.capture(copies["dictionary"],dictionary_sources,dest/"dictionary")
            dp=report["manifest_sha256"];pins["dictionary"]={"pin":dp}
            snap=model.capture(dest/"dictionary",dp,model_reports)
            lesson.write_new(dest/"models.json",snap)
            pins["models"]={"pin":snap["snapshot_sha256"]}
        result=unified.build(dest,pins)
        body={"schema":SCHEMA,"classification":"private-local-capture-observation",
              "manifest_sha256":result["manifest_sha256"],"observation":observation,
              "sqlite_databases":list(DATABASES),
              "sqlite_writer_barrier_reported":True,
              "browser_export_included":browser_export is not None,
              "external_artifacts_verified_by_selected_pins":True,
              "all_store_atomic_capture":False,"application_transaction_consistency_proven":False,
              "historical_capture_time_independently_verified":False,
              "full_ai_state":False,"encrypted":False,"stored_on_chain":False,"live_activation":False}
        lesson.write_new(dest/"capture-receipt.json",body)
        return review(body,result)
    except BaseException:
        shutil.rmtree(dest)
        raise


def review(body,result):
    return {"schema":SCHEMA+".review","capture_sha256":c.pin(SCHEMA,body),
            "manifest_sha256":result["manifest_sha256"],"merkle":result["merkle"],
            "components":result["components"],"observation":body["observation"],
            "sqlite_writer_barrier_reported":True,"sqlite_writer_barrier_independently_verified":False,
            "all_store_atomic_capture":False,"application_transaction_consistency_proven":False,
            "historical_capture_time_independently_verified":False,"full_ai_state":False,
            "encrypted":False,"stored_on_chain":False,"live_activation":False}


def verify(root,expected,expected_manifest,destination=None):
    root=unified.root_path(root)
    require(c.hash_ok(expected) and c.hash_ok(expected_manifest),"detached capture and manifest pins")
    body,raw=unified.read_small(root/"capture-receipt.json")
    require(len(raw)<=MAX_RECEIPT_BYTES and c.canonical(body)==raw and c.pin(SCHEMA,body)==expected,
            "capture receipt encoding or pin")
    require(isinstance(body,dict) and set(body)=={"schema","classification","manifest_sha256","observation",
            "sqlite_databases","sqlite_writer_barrier_reported","browser_export_included",
            "external_artifacts_verified_by_selected_pins","all_store_atomic_capture",
            "application_transaction_consistency_proven","historical_capture_time_independently_verified",
            "full_ai_state","encrypted","stored_on_chain","live_activation"} and
            body["schema"]==SCHEMA and body["classification"]=="private-local-capture-observation" and
            body["manifest_sha256"]==expected_manifest and body["sqlite_databases"]==list(DATABASES) and
            body["sqlite_writer_barrier_reported"] is True and
            body["external_artifacts_verified_by_selected_pins"] is True and
            type(body["browser_export_included"]) is bool and
            all(body[k] is False for k in ("all_store_atomic_capture","application_transaction_consistency_proven",
                "historical_capture_time_independently_verified","full_ai_state","encrypted","stored_on_chain","live_activation")),
            "capture receipt profile")
    o=body["observation"]
    require(isinstance(o,dict) and set(o)=={"started_at","barrier_at","released_at","elapsed_ms","database_bytes"}
            and type(o["elapsed_ms"]) is int and 0<=o["elapsed_ms"]<=MAX_LOCK_SECONDS*1000+1000,
            "capture observation")
    times=[datetime.fromisoformat(o[k]) for k in ("started_at","barrier_at","released_at")]
    require(all(t.utcoffset() is not None for t in times) and times==sorted(times),"capture time order")
    sizes=o["database_bytes"]
    require(isinstance(sizes,dict) and set(sizes)==set(DATABASES) and
            all(type(n) is int and n>0 for n in sizes.values()) and sum(sizes.values())<=MAX_DATABASE_BYTES,
            "recorded database size budget")
    # Check receipt-dependent facts before any restoration is published.
    manifest=unified.read_manifest(root,expected_manifest)
    row=next(r for r in manifest["records"] if r[1]=="visual")
    require(row[4]["server_included"] is True and
            (row[4]["browser_examples"] is not None)==body["browser_export_included"],
            "visual capture coverage")
    result=unified.verify(root,expected_manifest,destination)
    return review(body,result)
