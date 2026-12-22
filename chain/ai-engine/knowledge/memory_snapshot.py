"""Private recovery of the existing evidence ledger and recall artifacts.

No claims are promoted to truth, no external sources are fetched and no
active database is replaced. Only the two supported recall profiles
have their artifact closure and adaptive schedule reconstructed.
"""
from contextlib import closing
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3

from curriculum import adaptive, semantic, sessions
from knowledge import active_snapshot as local, continuity as c
from knowledge_memory import Memory
from pyramid_language import commitment

SCHEMA="inpinity.active-memory.snapshot.v1"
MAX_ROWS=8192
MAX_ARTIFACTS=4096
MAX_OBJECT=8*1024*1024
MAX_BYTES=local.MAX_BYTES
FILES=("knowledge_memory.py","adaptive_learning.py","semantic_learning.py",
       "curriculum/adaptive.py","curriculum/semantic.py","curriculum/sessions.py",
       "curriculum/evaluation.py","pyramid_language.py")


def runtime():
    r=local.runtime()
    r["sources"]={p:hashlib.sha256((local.ROOT/p).read_bytes()).hexdigest() for p in FILES}
    return r


def checked_size(obj,limit=MAX_BYTES):
    if len(c.canonical(obj))>limit:
        raise ValueError("memory snapshot byte budget")


def recall_kind(record):
    claim=record["claim"]
    if record["source"]=="semantic_learning/v1" and claim.get("kind")=="source_recall_attempt":
        return "legacy"
    if record["source"]==sessions.SOURCE and claim.get("kind")=="source_recall_session":
        return "session"
    return None


def artifact(root,pin):
    if not c.hash_ok(pin):
        raise ValueError("invalid artifact pin")
    path=root/(pin+".json")
    if root.is_symlink() or path.is_symlink() or not path.is_file() or not path.resolve().is_relative_to(root.resolve()):
        raise ValueError("missing or unsafe recall artifact")
    with path.open("rb") as stream:
        raw=stream.read(MAX_OBJECT+1)
    if not 0<len(raw)<=MAX_OBJECT:
        raise ValueError("recall artifact budget")
    obj=json.loads(raw,object_pairs_hook=local.unique)
    if commitment(obj)!=pin:
        raise ValueError("recall artifact digest")
    return obj


def replay(rows,expected):
    if not c.hash_ok(expected) or not isinstance(rows,list) or len(rows)>MAX_ROWS:
        raise ValueError("memory head or row budget")
    memory=Memory(":memory:")
    seen=set()
    try:
        for i,row in enumerate(rows,1):
            if (not isinstance(row,dict) or set(row)!={"seq","digest","record"} or
                type(row["seq"]) is not int or row["seq"]!=i or not c.hash_ok(row["digest"]) or row["digest"] in seen):
                raise ValueError("memory sequence or duplicate")
            r=row["record"]
            if not isinstance(r,dict) or set(r)!={"schema","claim","source","status","previous"} or type(r["schema"]) is not int or r["schema"]!=1:
                raise ValueError("memory record schema")
            checked_size(r,MAX_OBJECT)
            digest=memory.append(r["claim"],r["source"],r["status"],r["previous"])
            if digest!=row["digest"] or commitment(r)!=digest:
                raise ValueError("memory record digest")
            seen.add(digest)
        checkpoint=memory.checkpoint()
        if checkpoint["count"]!=len(rows) or checkpoint["sha256"]!=expected:
            raise ValueError("external memory checkpoint mismatch")
        return checkpoint
    finally:
        memory.close()


def schedules(rows,artifacts):
    if not isinstance(artifacts,dict) or len(artifacts)>MAX_ARTIFACTS:
        raise ValueError("artifact count budget")
    for pin,obj in artifacts.items():
        checked_size(obj,MAX_OBJECT)
        if not c.hash_ok(pin) or commitment(obj)!=pin:
            raise ValueError("artifact digest mismatch")
    used=set();groups={};curricula={};session_ids={};unresolved=0
    for row in rows:
        record=row["record"];claim=record["claim"]
        kind=recall_kind(record)
        if kind is None:
            unresolved+=1
            continue
        ev=claim["evaluation_sha256"]
        if not c.hash_ok(ev) or ev not in artifacts:
            raise ValueError("missing evaluation")
        report=artifacts[ev]
        cur=report["curriculum_sha256"]
        if not c.hash_ok(cur) or cur not in artifacts:
            raise ValueError("missing curriculum")
        curriculum=artifacts[cur]
        if semantic.examine(curriculum,report["answers"])!=report:
            raise ValueError("recall evaluation replay mismatch")
        used.update((ev,cur));curricula[cur]=curriculum
        if kind=="session":
            sid=claim["session_id"]
            if sessions.claim_for(sid,report)!=claim or (sid in session_ids and session_ids[sid]!=ev):
                raise ValueError("recall session identity conflict")
            session_ids[sid]=ev
            item=(sid,report)
        else:
            item=report
        groups.setdefault(cur,[]).append(item)
    if used!=set(artifacts):
        raise ValueError("unreferenced artifact")
    return {pin:adaptive.plan(curricula[pin],groups[pin]) for pin in sorted(groups)},unresolved


def build(rows,artifacts,expected):
    checked_size({"rows":rows,"artifacts":artifacts})
    checkpoint=replay(rows,expected)
    plans,unresolved=schedules(rows,artifacts)
    body={"schema":SCHEMA,"classification":"private-local-plaintext","runtime":runtime(),
          "rows":rows,"artifacts":artifacts,"checkpoint":checkpoint,
          "adaptive_plans":plans,"unresolved_other_records":unresolved,
          "memory_replay_verified":True,"recall_evaluations_replayed":True,
          "all_referenced_artifacts_covered":False,"source_truth_verified":False,
          "full_ai_state":False,"live_activation":False,"stored_on_chain":False}
    result=dict(body,snapshot_sha256=c.pin(SCHEMA,body))
    checked_size(result)
    return result


def capture(db_path,artifact_root,expected):
    db_path=Path(db_path);artifact_root=Path(artifact_root)
    if db_path.is_symlink() or not db_path.is_file():
        raise ValueError("existing memory database required")
    rows=[];total=0
    with closing(sqlite3.connect(db_path.resolve().as_uri()+"?mode=ro",uri=True)) as db:
        db.execute("PRAGMA query_only=ON");db.execute("BEGIN")
        for seq,digest,payload in db.execute("SELECT seq,digest,payload FROM evidence ORDER BY seq"):
            if len(rows)>=MAX_ROWS or not isinstance(payload,str) or len(payload)>MAX_OBJECT:
                raise ValueError("memory row budget")
            row={"seq":seq,"digest":digest,"record":json.loads(payload,object_pairs_hook=local.unique)}
            total+=len(c.canonical(row))
            if total>MAX_BYTES:
                raise ValueError("memory capture byte budget")
            rows.append(row)
    replay(rows,expected)
    artifacts={}
    def add(pin):
        nonlocal total
        if not c.hash_ok(pin):
            raise ValueError("artifact pin")
        if pin not in artifacts:
            if len(artifacts)>=MAX_ARTIFACTS:
                raise ValueError("artifact count budget")
            obj=artifact(artifact_root,pin)
            total+=len(c.canonical(obj))
            if total>MAX_BYTES:
                raise ValueError("artifact aggregate budget")
            artifacts[pin]=obj
        return artifacts[pin]
    for row in rows:
        record=row["record"]
        if recall_kind(record):
            report=add(record["claim"]["evaluation_sha256"])
            add(report["curriculum_sha256"])
    return build(rows,artifacts,expected)


def verify(snapshot,expected_snapshot,expected_checkpoint):
    if not isinstance(snapshot,dict) or not c.hash_ok(expected_snapshot) or snapshot.get("runtime")!=runtime():
        raise ValueError("snapshot pin or incompatible runtime")
    checked_size(snapshot)
    rebuilt=build(snapshot["rows"],snapshot["artifacts"],expected_checkpoint)
    if rebuilt["snapshot_sha256"]!=expected_snapshot or c.canonical(rebuilt)!=c.canonical(snapshot):
        raise ValueError("memory replay or detached pin mismatch")
    return rebuilt


def review(snapshot):
    return {"schema":SCHEMA+".review","snapshot_sha256":snapshot["snapshot_sha256"],
            "checkpoint":snapshot["checkpoint"],"recall_artifact_count":len(snapshot["artifacts"]),
            "adaptive_plan_count":len(snapshot["adaptive_plans"]),
            "unresolved_other_records":snapshot["unresolved_other_records"],
            "memory_replay_verified":True,"recall_evaluations_replayed":True,
            "all_referenced_artifacts_covered":False,"source_truth_verified":False,
            "full_ai_state":False,"live_activation":False,"stored_on_chain":False}


def restore(snapshot,expected_snapshot,expected_checkpoint,destination):
    checked=verify(snapshot,expected_snapshot,expected_checkpoint)
    dest=Path(destination);dest.mkdir(mode=0o700,parents=False,exist_ok=False)
    try:
        db=dest/"memory.sqlite"
        db.touch(mode=0o600,exist_ok=False)
        memory=Memory(db)
        try:
            for row in checked["rows"]:
                r=row["record"]
                if memory.append(r["claim"],r["source"],r["status"],r["previous"])!=row["digest"]:
                    raise ValueError("restored memory digest")
        finally:
            memory.close()
        folder=dest/"recall-artifacts";folder.mkdir(mode=0o700)
        for pin,obj in checked["artifacts"].items():
            local.write_new(folder/(pin+".json"),obj)
        if capture(db,folder,expected_checkpoint)!=checked:
            raise ValueError("restored memory differs")
        result=review(checked)
        local.write_new(dest/"RECOVERY_VERIFIED.json",result)
    except BaseException:
        shutil.rmtree(dest)
        raise
    return result
