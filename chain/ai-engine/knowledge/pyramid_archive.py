"""Local archive for explicitly generated reports and human review decisions."""
from contextlib import closing
import json
import re
from pathlib import Path

from knowledge import numeric_index as ni, pyramid_review
from pyramid_language import commitment

MAX_REPORTS = 8
MAX_BYTES = 512 * 1024
DECISIONS = ("confirmed_observation", "needs_revision", "rejected")


def hash_id(value):
    if not isinstance(value, str) or not re.fullmatch("[a-f0-9]{64}", value):
        raise ValueError("invalid full SHA-256 identifier")
    return value


def checked(value, field):
    if not isinstance(value, dict) or field not in value:
        raise ValueError("invalid archive record")
    if hash_id(value[field]) != commitment({k:v for k,v in value.items() if k != field}):
        raise ValueError("archive commitment mismatch")
    return value


def pack(value):
    payload = json.dumps(value, ensure_ascii=False, sort_keys=True)
    if len(payload.encode("utf-8")) > MAX_BYTES:
        raise ValueError("archive record too large")
    return payload


def unpack(payload, field):
    if not isinstance(payload, str) or len(payload.encode("utf-8")) > MAX_BYTES:
        raise ValueError("invalid archive payload")
    return checked(json.loads(payload), field)


def validate_report(report):
    checked(report, "report_sha256")
    controls = checked(report["controls"], "report_sha256")
    if report["kind"] != "inpinity-pyramid-research-review" or report["schema"] != 1:
        raise ValueError("unsupported report")
    if any(report.get(k) is not False for k in ("learning_mutated","consensus_mutated",
           "reward_reserved","semantic_evidence","activated","executed","promoted")):
        raise ValueError("unexpected report permissions")
    questions = report["questions"]
    if len(questions) != 4 or len({hash_id(q["id"]) for q in questions}) != 4:
        raise ValueError("invalid question set")
    for q in questions:
        refs = q["references"]
        target = q["context"]["target"] if q["kind"] == "numeric_observation_review" else "method"
        if (refs["control_report_sha256"] != controls["report_sha256"]
                or q["id"] != commitment(["pyramid-research-review-v1",target,refs])
                or q["requires_human_review"] is not True):
            raise ValueError("question reference mismatch")
        if "evidence_sha256" in refs and refs["evidence_sha256"] != commitment(q["evidence"]):
            raise ValueError("evidence commitment mismatch")
    return report


def initialize(db):
    version = db.execute("PRAGMA user_version").fetchone()[0]
    if version == 1:
        return
    if version != 0 or db.execute("SELECT 1 FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' LIMIT 1").fetchone():
        raise ValueError("unexpected research archive schema")
    db.execute("CREATE TABLE reports (id TEXT PRIMARY KEY, payload TEXT NOT NULL)")
    db.execute("CREATE TABLE reviews (report_id TEXT NOT NULL, question_id TEXT NOT NULL, payload TEXT NOT NULL, PRIMARY KEY(report_id,question_id))")
    db.execute("PRAGMA user_version=1")


def load(db, report_id):
    row = db.execute("SELECT payload FROM reports WHERE id=?", (hash_id(report_id),)).fetchone()
    if row is None:
        raise ValueError("report not found")
    report = validate_report(unpack(row[0],"report_sha256"))
    if report["report_sha256"] != report_id:
        raise ValueError("archive report ID mismatch")
    return report


def reviews(db, report):
    uid = report["report_sha256"]
    rows = db.execute("SELECT question_id,payload FROM reviews WHERE report_id=? ORDER BY question_id LIMIT 5",(uid,)).fetchall()
    if len(rows)>4:
        raise ValueError("too many reviews")
    valid = {q["id"] for q in report["questions"]}
    out = []
    for qid,payload in rows:
        record = unpack(payload,"review_sha256")
        if (qid not in valid or record["question_id"] != qid or record["report_sha256"] != uid
                or record["decision"] not in DECISIONS or record["semantic_admitted"] is not False):
            raise ValueError("review reference mismatch")
        out.append(record)
    return out


def archive(db, report):
    validate_report(report)
    uid = report["report_sha256"]
    with db:
        db.execute("BEGIN IMMEDIATE")
        initialize(db)
        row = db.execute("SELECT 1 FROM reports WHERE id=?", (uid,)).fetchone()
        if row:
            if load(db,uid) != report:
                raise ValueError("existing report differs")
        else:
            if db.execute("SELECT count(*) FROM reports").fetchone()[0] >= MAX_REPORTS:
                raise ValueError("archive capacity reached")
            db.execute("INSERT INTO reports VALUES(?,?)",(uid,pack(report)))
    return uid


def decide(db, report_id, question_id, decision, note, confirm=False):
    if confirm is not True or decision not in DECISIONS:
        raise ValueError("explicit human confirmation and valid decision required")
    hash_id(question_id)
    if (not isinstance(note,str) or not 1<=len(note.strip())<=1000 or len(note)>1000
            or any(not c.isprintable() and c not in "\n\t" for c in note)):
        raise ValueError("invalid review note")
    with db:
        db.execute("BEGIN IMMEDIATE")
        report = load(db,report_id)
        if question_id not in {q["id"] for q in report["questions"]}:
            raise ValueError("question not found in report")
        record = dict(schema=1,report_sha256=report_id,question_id=question_id,
                      decision=decision,note=note.strip(),review_origin="local_operator",
                      semantic_admitted=False,real_payment=False)
        record["review_sha256"] = commitment(record)
        prior = next((r for r in reviews(db,report) if r["question_id"]==question_id),None)
        if prior is not None:
            if prior != record:
                raise ValueError("immutable review already recorded")
            return prior
        db.execute("INSERT INTO reviews VALUES(?,?,?)",(report_id,question_id,pack(record)))
        return record


def summary(db):
    ids = db.execute("SELECT id FROM reports ORDER BY id LIMIT ?",(MAX_REPORTS+1,)).fetchall()
    if len(ids)>MAX_REPORTS:
        raise ValueError("archive capacity exceeded")
    result=[]
    for (uid,) in ids:
        report=load(db,uid)
        saved=reviews(db,report)
        result.append(dict(report_sha256=uid,control_sha256=report["controls"]["report_sha256"],
                           reviewed=len(saved),pending=4-len(saved),
                           corrected_positive_queries=report["controls"]["adjusted_at_or_below_005"]))
    return result


def run(home, action, report_id=None, question_id=None, decision=None, note=None, confirm=False):
    if action not in ("prepare","status","show","review"):
        raise ValueError("invalid archive action")
    if action in ("show","review"):
        hash_id(report_id)
    elif report_id is not None:
        raise ValueError("unexpected report identifier")
    if action!="review" and (any(v is not None for v in (question_id,decision,note)) or confirm):
        raise ValueError("review arguments only for review")
    if action=="review":
        hash_id(question_id)
        if confirm is not True or decision not in DECISIONS:
            raise ValueError("explicit human confirmation required")
    path=Path(home)/"pyramid-research"/"archive.sqlite"
    if action=="prepare":
        # Compute internally, never accept an externally supplied report.
        report=pyramid_review.run()
        with closing(ni.writable(path)) as db:
            uid=archive(db,report)
        data=dict(report_sha256=uid,questions=report["questions"])
    elif action=="status" and not path.exists():
        data=dict(reports=[])
    elif action=="review":
        if not path.is_file():
            raise ValueError("prepare research report first")
        with closing(ni.writable(path)) as db:
            data=dict(review=decide(db,report_id,question_id,decision,note,confirm))
    else:
        with closing(ni.readonly(path)) as db:
            if action=="status":
                data=dict(reports=summary(db))
            else:
                report=load(db,report_id)
                data=dict(report=report,reviews=reviews(db,report))
    return dict(data,schema=1,kind="inpinity-pyramid-archive",action=action,
                local_only=True,learning_mutated=False,consensus_mutated=False,
                reward_reserved=False,semantic_evidence=False,real_payment=False)
