"""Explicit local human decisions on word answers; not learning admission."""
from contextlib import closing
from pathlib import Path
from knowledge import numeric_index as ni, pyramid_word_answers as wa, pyramid_word_preflight as pf
from knowledge.pyramid_archive import checked, hash_id, pack, unpack
from pyramid_language import commitment

DECISIONS=("accepted_proposal","needs_revision","rejected")
FLAGS=dict(wa.FLAGS,source_verified=False,answer_verified=False)
CAPACITY=100


def initialize(db):
    version=db.execute("PRAGMA user_version").fetchone()[0]
    if version==1:
        return
    if version!=0 or db.execute("SELECT 1 FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' LIMIT 1").fetchone():
        raise ValueError("unexpected word review schema")
    db.execute("CREATE TABLE reviews(question_id TEXT PRIMARY KEY,payload TEXT NOT NULL)")
    db.execute("PRAGMA user_version=1")


def validate_preflight(pre,answer):
    checked(pre,"preflight_sha256")
    checked(answer,"answer_sha256")
    q=wa.verify_question(answer["question"])
    if (answer["question_id"]!=q["id"] or answer["status"]!="pending_review"
            or any(answer.get(k) is not v for k,v in wa.FLAGS.items())
            or pre["kind"]!="inpinity-pyramid-word-preflight" or pre["schema"]!=1
            or pre["question"]!=q or pre["question_id"]!=q["id"]
            or pre["answer_sha256"]!=answer["answer_sha256"]
            or pre["original_report_sha256"]!=answer["report_sha256"]
            or pre["current_report_sha256"]!=answer["report_sha256"]
            or pre["answer"]!=answer["answer"] or pre["source"]!=answer["source"]
            or pre["decision"]!="human_review_required"
            or pre["requires_human_review"] is not True
            or any(pre.get(k) is not v for k,v in FLAGS.items())):
        raise ValueError("current matching preflight required")
    checks={c["key"]:c["status"] for c in pre["checks"]}
    if any(checks.get(k)!="pass" for k in ("answer_integrity","report_binding","genesis_and_dictionary")):
        raise ValueError("technical checks incomplete")
    return pre


def load(db,answer):
    if db.execute("PRAGMA user_version").fetchone()[0]!=1:
        raise ValueError("unexpected word review schema")
    qid=hash_id(answer["question_id"])
    row=db.execute("SELECT payload FROM reviews WHERE question_id=?",(qid,)).fetchone()
    if row is None:
        return None
    r=unpack(row[0],"review_sha256")
    if (r["schema"]!=1 or r["question_id"]!=qid or r["answer_sha256"]!=answer["answer_sha256"]
            or r["decision"] not in DECISIONS or r["origin"]!="local_operator_attestation"
            or any(r.get(k) is not v for k,v in FLAGS.items())
            or wa.valid_text(r["note"],600)!=r["note"]):
        raise ValueError("invalid review record")
    validate_preflight(r["preflight"],answer)
    return r


def decide(db,answer,pre,expected,decision,note,confirm=False):
    if confirm is not True or decision not in DECISIONS:
        raise ValueError("explicit human decision required")
    note=wa.valid_text(note,600)
    hash_id(expected)
    validate_preflight(pre,answer)
    if pre["preflight_sha256"]!=expected:
        raise ValueError("preflight changed; review again")
    r=dict(schema=1,question_id=answer["question_id"],answer_sha256=answer["answer_sha256"],
           preflight=pre,decision=decision,note=note,origin="local_operator_attestation",**FLAGS)
    r["review_sha256"]=commitment(r)
    with db:
        db.execute("BEGIN IMMEDIATE")
        initialize(db)
        prior=load(db,answer)
        if prior is not None:
            if prior!=r:
                raise ValueError("immutable first review already stored")
            return prior
        if db.execute("SELECT count(*) FROM reviews").fetchone()[0]>=CAPACITY:
            raise ValueError("word review capacity reached")
        db.execute("INSERT INTO reviews VALUES(?,?)",(r["question_id"],pack(r)))
    return r


def run(home,action,qid,answer_id,preflight_id=None,decision=None,note=None,confirm=False,
        language=None,word=None,related=None,related_language=None):
    if action not in ("status","decide"):
        raise ValueError("invalid word review action")
    hash_id(qid)
    hash_id(answer_id)
    answer=wa.run(home,"status",qid=qid)["answer_record"]
    if answer is None or answer["answer_sha256"]!=answer_id:
        raise ValueError("stored answer missing or changed")
    path=Path(home)/"pyramid-word-reviews"/"reviews.sqlite"
    if action=="status":
        if any(v is not None for v in (preflight_id,decision,note,language,word,related,related_language)) or confirm:
            raise ValueError("unexpected decision fields")
        r=None
        if path.exists():
            with closing(ni.readonly(path)) as db:
                r=load(db,answer)
    else:
        if confirm is not True or decision not in DECISIONS:
            raise ValueError("explicit human decision required")
        hash_id(preflight_id)
        wa.valid_text(note,600)
        # Recompute rather than trust the client's previous result.
        pre=pf.run(home,qid,answer_id,language,word,related,related_language)
        validate_preflight(pre,answer)
        if pre["preflight_sha256"]!=preflight_id:
            raise ValueError("preflight changed; review again")
        with closing(ni.writable(path)) as db:
            r=decide(db,answer,pre,preflight_id,decision,note,confirm)
    return dict(schema=1,kind="inpinity-pyramid-word-review",action=action,
                review_record=r,**FLAGS)
