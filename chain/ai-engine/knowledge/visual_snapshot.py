"""Private visual recovery package for existing Python and browser memory.

No source raster, external AI, automatic training, or live activation.
The two stores have different semantics; do not merge them by guessing.
"""
from contextlib import closing
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess

from knowledge import active_snapshot as local, continuity as c, visual_memory as vm

SCHEMA="inpinity.active-visual-memory.snapshot.v1"
ROOT=local.ROOT.parents[1]
VISION=ROOT/"explorer/modules/vision.js"
FILES=("chain/ai-engine/knowledge/visual_memory.py","explorer/modules/vision.js",
       "explorer/modules/tripixel.js","explorer/modules/inpimage.js")
MAX_IMAGES=4096
MAX_REVIEWS=8192
MAX_BROWSER=2*1024*1024
MAX_BYTES=local.MAX_BYTES
IMAGE=("id","mask","vector","template","revision","shown","created")
REVIEW=("seq","id","verdict","word","language","note","shown","created")


def require(ok,message):
    if not ok:
        raise ValueError(message)


def runtime():
    return {name:hashlib.sha256((ROOT/name).read_bytes()).hexdigest() for name in FILES}


def bounded_json(text,limit=16384):
    require(isinstance(text,str) and len(text.encode("utf-8"))<=limit,"visual JSON budget")
    return json.loads(text,object_pairs_hook=local.unique)


def browser_validate(backup):
    require(isinstance(backup,dict) and set(backup)=={"schema","examples"}
            and backup["schema"]=="inpinity-visual-examples-v1","browser export envelope")
    raw=c.canonical(backup)
    require(len(raw)<=MAX_BROWSER,"browser export budget")
    # Use the original JS validator, including mosaic, glyph, perspective
    # and crop provenance checks, not a second approximate implementation.
    script="""const fs=require('node:fs'), v=require(process.argv[1]);
const b=JSON.parse(fs.readFileSync(0,'utf8'));
const rows=v.mergeExamples([],b,process.argv[2].split(','));
process.stdout.write(JSON.stringify({schema:b.schema,examples:rows}));"""
    result=subprocess.run(["node","-e",script,str(VISION),",".join(sorted(vm.LANGS))],
                          input=raw,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=20)
    require(result.returncode==0 and len(result.stdout)<=MAX_BROWSER,"browser examples rejected")
    return json.loads(result.stdout,object_pairs_hook=local.unique)


def schema(db):
    return db.execute("SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name").fetchall()


def inspect(db):
    require(db.execute("PRAGMA quick_check").fetchall()==[("ok",)],"visual database integrity")
    require(not db.execute("PRAGMA foreign_key_check").fetchone(),"visual foreign key mismatch")
    with closing(sqlite3.connect(":memory:")) as clean:
        vm.initialize(clean)
        require(schema(db)==schema(clean),"unexpected visual database schema")
    require(db.execute("SELECT count(*) FROM images").fetchone()[0]<=MAX_IMAGES,"image count budget")
    require(db.execute("SELECT count(*) FROM reviews").fetchone()[0]<=MAX_REVIEWS,"review count budget")
    result={"images":[],"reviews":[]}
    total=0
    for table,cols,order in (("images",IMAGE,"id"),("reviews",REVIEW,"seq")):
        for values in db.execute("SELECT "+",".join(cols)+" FROM "+table+" ORDER BY "+order):
            row=dict(zip(cols,values));total+=len(c.canonical(row))
            require(total<=MAX_BYTES,"visual row byte budget")
            result[table].append(row)
    sequence=db.execute("SELECT name,seq FROM sqlite_sequence ORDER BY name").fetchall()
    require(not sequence or len(sequence)==1 and sequence[0][0]=="reviews","unexpected sequence")
    result["review_sequence"]=sequence[0][1] if sequence else None
    return result


def materialize(db,server):
    require(isinstance(server,dict) and set(server)=={"images","reviews","review_sequence"},
            "visual server envelope")
    images,reviews=server["images"],server["reviews"]
    require(isinstance(images,list) and len(images)<=MAX_IMAGES and
            isinstance(reviews,list) and len(reviews)<=MAX_REVIEWS,"visual row budget")
    db.execute("PRAGMA foreign_keys=ON")
    vm.initialize(db)
    last_id="";last_seq=0
    for r in images:
        require(isinstance(r,dict) and set(r)==set(IMAGE),"image row")
        vm.validate(dict(op="observe",id=r["id"],mask=r["mask"],
                         vector=bounded_json(r["vector"]),template=r["template"]))
        vm.validate(dict(op="forget",id=r["id"],revision=r["revision"],confirm=True))
        require(r["id"]>last_id and isinstance(bounded_json(r["shown"]),dict)
                and isinstance(r["created"],str) and 0<len(r["created"])<=64,"image order or metadata")
        last_id=r["id"]
        db.execute("INSERT INTO images("+",".join(IMAGE)+") VALUES(?,?,?,?,?,?,?)",tuple(r[k] for k in IMAGE))
    for r in reviews:
        require(isinstance(r,dict) and set(r)==set(REVIEW),"review row")
        vm.validate(dict(op="review",id=r["id"],revision="0"*32,confirm=True,
                         verdict=r["verdict"],word=r["word"],language=r["language"],note=r["note"]))
        require(type(r["seq"]) is int and last_seq<r["seq"]<2**63 and
                bool(vm.clean(r["word"])) and isinstance(bounded_json(r["shown"]),dict) and
                isinstance(r["created"],str) and 0<len(r["created"])<=64,"review order or metadata")
        last_seq=r["seq"]
        db.execute("INSERT INTO reviews("+",".join(REVIEW)+") VALUES(?,?,?,?,?,?,?,?)",tuple(r[k] for k in REVIEW))
    seq=server["review_sequence"]
    require((seq is None and last_seq==0) or (type(seq) is int and last_seq<=seq<2**63 and seq>=0),
            "review sequence watermark")
    db.execute("DELETE FROM sqlite_sequence WHERE name='reviews'")
    if seq is not None:
        db.execute("INSERT INTO sqlite_sequence(name,seq) VALUES('reviews',?)",(seq,))
    db.commit()
    require(inspect(db)==server,"visual reconstruction mismatch")


def derive(server):
    if server is None:
        return None
    with closing(sqlite3.connect(":memory:")) as db:
        materialize(db,server)
        # Compare actual existing read-model state, not guessed past
        # observations. A deleted review cannot be recreated from this DB.
        latest=db.execute("SELECT id,seq,verdict,word,language,note FROM latest ORDER BY id").fetchall()
        motifs=db.execute("""SELECT i.id,i.mask,i.vector,l.word,l.language,l.note,l.seq
          FROM images i JOIN latest l ON l.id=i.id WHERE l.verdict IN ('yes','correct')
          ORDER BY l.seq DESC""").fetchall()
        return {"stats":vm.stats(db),"latest_sha256":c.pin(SCHEMA+".latest",latest),
                "motifs_sha256":c.pin(SCHEMA+".motifs",motifs)}


def build(server,browser):
    require(server is not None or browser is not None,"select at least one visual store")
    require(len(c.canonical({"server":server,"browser":browser}))<=MAX_BYTES,"visual package byte budget")
    browser=browser_validate(browser) if browser is not None else None
    body={"schema":SCHEMA,"classification":"private-local-plaintext","runtime":runtime(),
          "server":server,"browser":browser,"server_derived":derive(server),
          "browser_examples":len(browser["examples"]) if browser is not None else None,
          "historical_review_replay_verified":False,"original_rasters_included":False,
          "cross_store_atomic_capture":False,"full_ai_state":False,
          "live_activation":False,"stored_on_chain":False}
    result=dict(body,snapshot_sha256=c.pin(SCHEMA,body))
    require(len(c.canonical(result))<=MAX_BYTES,"snapshot byte budget")
    return result


def capture(db_path=None,browser_path=None):
    server=browser=None
    if db_path is not None:
        path=Path(db_path)
        require(path.is_file() and not path.is_symlink(),"existing visual database required")
        with closing(sqlite3.connect(path.resolve().as_uri()+"?mode=ro",uri=True)) as db:
            db.execute("PRAGMA query_only=ON")
            db.execute("PRAGMA trusted_schema=OFF")
            db.execute("BEGIN")
            server=inspect(db)
    if browser_path is not None:
        path=Path(browser_path)
        require(path.is_file() and not path.is_symlink(),"existing browser JSON export required")
        with path.open("rb") as stream:
            raw=stream.read(MAX_BROWSER+1)
        require(0<len(raw)<=MAX_BROWSER,"browser export byte budget")
        browser=json.loads(raw,object_pairs_hook=local.unique)
    return build(server,browser)


def verify(snapshot,expected):
    require(isinstance(snapshot,dict) and c.hash_ok(expected) and snapshot.get("runtime")==runtime()
            and len(c.canonical(snapshot))<=MAX_BYTES,"visual pin, runtime or budget")
    rebuilt=build(snapshot["server"],snapshot["browser"])
    require(rebuilt["snapshot_sha256"]==expected and c.canonical(rebuilt)==c.canonical(snapshot),
            "visual snapshot mismatch")
    return rebuilt


def review(snapshot):
    return {k:snapshot[k] for k in ("snapshot_sha256","server_derived","browser_examples",
            "historical_review_replay_verified","original_rasters_included","cross_store_atomic_capture",
            "full_ai_state","live_activation","stored_on_chain")}


def restore(snapshot,expected,destination):
    checked=verify(snapshot,expected)
    dest=Path(destination);dest.mkdir(mode=0o700,parents=False,exist_ok=False)
    try:
        db_path=browser_path=None
        if checked["server"] is not None:
            directory=dest/"visual-memory";directory.mkdir(mode=0o700)
            db_path=directory/"examples.sqlite";db_path.touch(mode=0o600,exist_ok=False)
            with closing(sqlite3.connect(db_path)) as db:
                materialize(db,checked["server"])
        if checked["browser"] is not None:
            browser_path=dest/"inpinity-bildwissen.json"
            local.write_new(browser_path,checked["browser"])
        require(capture(db_path,browser_path)==checked,"recovered visual package mismatch")
        result=review(checked);local.write_new(dest/"RECOVERY_VERIFIED.json",result)
        return result
    except BaseException:
        shutil.rmtree(dest)
        raise
