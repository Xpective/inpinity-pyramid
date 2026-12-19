"""Private local inbox for explicit human replies to archived word questions."""
from contextlib import closing
from pathlib import Path
from knowledge import numeric_index as ni, pyramid_word_dna as dna
from knowledge.pyramid_archive import hash_id, checked, pack, unpack
from pyramid_language import commitment

CAPACITY=100
FLAGS=dict(local_only=True,learning_mutated=False,consensus_mutated=False,
           reward_reserved=False,semantic_admitted=False,real_payment=False)


def valid_text(value,limit):
    if (not isinstance(value,str) or not 1<=len(value)<=limit or not value.strip()
            or any(not c.isprintable() and c not in "\n\t" for c in value)):
        raise ValueError("invalid answer or source text")
    return value.strip()


def initialize(db):
    version=db.execute("PRAGMA user_version").fetchone()[0]
    if version==1:
        return
    if version!=0 or db.execute("SELECT 1 FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' LIMIT 1").fetchone():
        raise ValueError("unexpected word answer schema")
    db.execute("CREATE TABLE answers(question_id TEXT PRIMARY KEY,payload TEXT NOT NULL)")
    db.execute("PRAGMA user_version=1")


def verify_question(q):
    if (q["id"]!=commitment(["pyramid-word-question-v1",{k:v for k,v in q.items() if k!="id"}])
            or q["requires_human_review"] is not True or q["semantic_admitted"] is not False
            or q["reward_reserved"] is not False):
        raise ValueError("invalid question commitment")
    return q


def load(db,qid):
    hash_id(qid)
    if db.execute("PRAGMA user_version").fetchone()[0]!=1:
        raise ValueError("unexpected word answer schema")
    row=db.execute("SELECT payload FROM answers WHERE question_id=?",(qid,)).fetchone()
    if row is None:
        return None
    record=unpack(row[0],"answer_sha256")
    if (record["question_id"]!=qid or verify_question(record["question"])["id"]!=qid
            or record["status"]!="pending_review" or record["schema"]!=1
            or any(record.get(k) is not v for k,v in FLAGS.items())):
        raise ValueError("invalid stored answer")
    hash_id(record["report_sha256"])
    return record


def submit(db,report,qid,report_id,answer,source,confirm=False):
    if confirm is not True:
        raise ValueError("explicit submission confirmation required")
    hash_id(qid)
    hash_id(report_id)
    answer,source=valid_text(answer,600),valid_text(source,200)
    checked(report,"report_sha256")
    if (report["report_sha256"]!=report_id or report["kind"]!="inpinity-pyramid-word-dna"
            or report["schema"]!=1 or report["local_only"] is not True
            or any(report.get(k) is not False for k in ("learning_mutated","consensus_mutated",
                   "reward_reserved","semantic_evidence","real_payment","source_verified"))):
        raise ValueError("report changed; reload word DNA")
    matches=[q for q in report["research_questions"] if q["id"]==qid]
    if len(matches)!=1:
        raise ValueError("question not found in current report")
    q=verify_question(matches[0])
    record=dict(schema=1,question_id=qid,report_sha256=report_id,question=q,
                answer=answer,source=source,status="pending_review",
                origin="local_operator_submission",**FLAGS)
    record["answer_sha256"]=commitment(record)
    with db:
        db.execute("BEGIN IMMEDIATE")
        initialize(db)
        prior=load(db,qid)
        if prior is not None:
            if prior!=record:
                raise ValueError("immutable answer already stored for this question")
            return prior
        if db.execute("SELECT count(*) FROM answers").fetchone()[0]>=CAPACITY:
            raise ValueError("word answer inbox capacity reached")
        db.execute("INSERT INTO answers VALUES(?,?)",(qid,pack(record)))
    return record


def catalog(db):
    ids=db.execute("SELECT question_id FROM answers ORDER BY question_id LIMIT ?",(CAPACITY+1,)).fetchall()
    if len(ids)>CAPACITY:
        raise ValueError("word answer inbox capacity exceeded")
    return [dict(question_id=qid,title=r["question"]["title"],status=r["status"],
                 answer_sha256=r["answer_sha256"],report_sha256=r["report_sha256"])
            for (qid,) in ids for r in [load(db,qid)]]


def run(home,action,qid=None,report_id=None,language=None,word=None,related=None,
        related_language=None,answer=None,source=None,confirm=False):
    if action not in ("status","submit","list"):
        raise ValueError("invalid word answer action")
    path=Path(home)/"pyramid-word-answers"/"inbox.sqlite"
    if action!="submit":
        if any(v is not None for v in (report_id,language,word,related,related_language,answer,source)) or confirm:
            raise ValueError("submission fields not allowed")
        if action=="status":
            hash_id(qid)
        elif qid is not None:
            raise ValueError("unexpected question ID")
        if not path.exists():
            data=dict(answer_record=None) if action=="status" else dict(answers=[])
        else:
            with closing(ni.readonly(path)) as db:
                data=dict(answer_record=load(db,qid)) if action=="status" else dict(answers=catalog(db))
    else:
        hash_id(qid)
        hash_id(report_id)
        valid_text(answer,600)
        valid_text(source,200)
        if confirm is not True:
            raise ValueError("explicit submission confirmation required")
        # Never accept a client-supplied question or report; recompute from local sources.
        report=dna.run(home,language,word,related,related_language)
        with closing(ni.writable(path)) as db:
            data=dict(answer_record=submit(db,report,qid,report_id,answer,source,confirm))
    return dict(schema=1,kind="inpinity-pyramid-word-answers",action=action,**FLAGS,**data)
