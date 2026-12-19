"""Non-redeemable local human-contribution demonstration receipts.

Separate from the fixture Vault, real balances, signing and AI authority.
The operator records a simulation of a reviewed contribution, not a payment.
"""
from collections import Counter
from contextlib import closing
from datetime import date, datetime, timezone
from pathlib import Path
import unicodedata

from knowledge import numeric_index as ni, learning_core
from knowledge import pyramid_word_answers as wa, pyramid_word_review as rv
from knowledge import pyramid_word_lesson as wl, pyramid_word_dna as dna
from knowledge.pyramid_archive import checked, hash_id, pack, unpack
from pyramid_language import commitment

INITIAL=100
REWARD=1
DAILY_LIMIT=10
POLICY="word-contribution-simulation-v1"
START=commitment([POLICY,INITIAL,REWARD,DAILY_LIMIT])
FLAGS=dict(local_only=True,real_payment=False,redeemable=False,
           independent_review_verified=False,source_verified=False,
           learning_mutated=False,consensus_mutated=False,reward_reserved=False)
REFS=("question_id","answer_sha256","review_sha256","lesson_sha256",
      "context_sha256","contribution_sha256")


def utc_day():
    return datetime.now(timezone.utc).date().isoformat()


def valid_day(value):
    if not isinstance(value,str) or len(value)!=10 or date.fromisoformat(value).isoformat()!=value:
        raise ValueError("invalid UTC day")
    return value


def initialize(db):
    version=db.execute("PRAGMA user_version").fetchone()[0]
    if version==1:
        return
    if version!=0 or db.execute("SELECT 1 FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' LIMIT 1").fetchone():
        raise ValueError("unexpected simulation schema")
    db.execute("CREATE TABLE receipts(seq INTEGER PRIMARY KEY, payload TEXT NOT NULL)")
    db.execute("PRAGMA user_version=1")


def replay(db=None):
    rows=[]
    if db is not None:
        if db.execute("PRAGMA user_version").fetchone()[0]!=1:
            raise ValueError("unexpected simulation schema")
        rows=db.execute("SELECT seq,payload FROM receipts ORDER BY seq LIMIT ?",(INITIAL+1,)).fetchall()
    if len(rows)>INITIAL:
        raise ValueError("simulation budget exceeded")
    receipts=[]
    days=Counter()
    seen={k:set() for k in REFS}
    head=START
    last_day=""
    for seq,payload in rows:
        r=unpack(payload,"receipt_sha256")
        fields={"schema","policy","mode","seq","day","previous_head","amount",
                "recipient","receipt_sha256","lesson_head"}|set(REFS)|set(FLAGS)
        if (set(r)!=fields or r["schema"]!=1 or r["policy"]!=POLICY
                or r["mode"]!="SIMULATED INPI" or r["recipient"]!="local-human-demo"
                or type(r["amount"]) is not int or r["amount"]!=REWARD
                or r["seq"]!=seq or seq!=len(receipts)+1 or r["previous_head"]!=head
                or any(r.get(k) is not v for k,v in FLAGS.items())):
            raise ValueError("invalid simulation receipt")
        day=valid_day(r["day"])
        if day<last_day:
            raise ValueError("simulation date moved backwards")
        hash_id(r["lesson_head"])
        for k in REFS:
            value=hash_id(r[k])
            if value in seen[k]:
                raise ValueError("duplicate simulation contribution")
            seen[k].add(value)
        days[day]+=REWARD
        if days[day]>DAILY_LIMIT:
            raise ValueError("simulation daily limit exceeded")
        receipts.append(r)
        head=r["receipt_sha256"]
        last_day=day
    paid=len(receipts)*REWARD
    return dict(schema=1,kind="inpinity-pyramid-word-reward-status",policy=POLICY,
                mode="SIMULATED INPI",initial=INITIAL,available=INITIAL-paid,
                credited=paid,reserved=0,reward=REWARD,daily_limit=DAILY_LIMIT,
                days=dict(days),receipts=receipts,head=head,**FLAGS)


def evidence(home,qid,aid,rid,language,word,sentence,related=None,related_language=None):
    for value in (qid,aid,rid):
        hash_id(value)
    answer=wa.run(home,"status",qid=qid)["answer_record"]
    if answer is None or answer["answer_sha256"]!=aid:
        raise ValueError("stored answer missing or changed")
    review=rv.run(home,"status",qid,aid)["review_record"]
    if review is None or review["review_sha256"]!=rid:
        raise ValueError("stored review missing or changed")
    report=dna.run(home,language,word,related,related_language)
    item,_=wl.proposal(answer,review,report,sentence)
    core=learning_core.transact(Path(home)/"learning-core"/"lessons.sqlite")[0]
    key=learning_core.lesson_key(item)
    if (core.events.get(item["id"])!=item or
            core.active.get(key,{}).get(item["source"])!=item["id"] or
            core.labels(key)!={item["label"]}):
        raise ValueError("exact active, uncontested learned lesson required")
    normalized=" ".join(unicodedata.normalize("NFC",answer["answer"]).casefold().split())
    return dict(question_id=qid,answer_sha256=aid,review_sha256=rid,
                lesson_sha256=commitment(item),context_sha256=commitment(key),
                contribution_sha256=commitment(["word-contribution-v1",normalized]),
                lesson_head=core.head)


def preview(state,refs,day):
    valid_day(day)
    for k in (*REFS,"lesson_head"):
        hash_id(refs[k])
    collisions=[r for r in state["receipts"] if any(r[k]==refs[k] for k in REFS)]
    if collisions:
        status="already_recorded" if len(collisions)==1 and all(
            collisions[0][k]==refs[k] for k in REFS) else "blocked_duplicate_contribution"
    elif state["receipts"] and day<state["receipts"][-1]["day"]:
        status="blocked_clock"
    elif state["available"]<REWARD:
        status="blocked_budget"
    elif state["days"].get(day,0)+REWARD>DAILY_LIMIT:
        status="blocked_daily_limit"
    else:
        status="ready_for_explicit_simulation_confirmation"
    r=dict(schema=1,kind="inpinity-pyramid-word-reward-preview",policy=POLICY,
           mode="SIMULATED INPI",status=status,day=day,amount=REWARD,
           refs=refs,ledger_head=state["head"],available=state["available"],
           credited=state["credited"],requires_explicit_confirmation=True,**FLAGS)
    return dict(r,preview_sha256=commitment(r))


def record(db,refs,day,expected,confirm=False):
    if confirm is not True:
        raise ValueError("explicit simulation confirmation required")
    hash_id(expected)
    with db:
        db.execute("BEGIN IMMEDIATE")
        initialize(db)
        state=replay(db)
        pre=preview(state,refs,day)
        if pre["preview_sha256"]!=expected or pre["status"]!="ready_for_explicit_simulation_confirmation":
            raise ValueError("simulation preview changed or blocked")
        r=dict(schema=1,policy=POLICY,mode="SIMULATED INPI",
               seq=len(state["receipts"])+1,day=day,previous_head=state["head"],
               amount=REWARD,recipient="local-human-demo",**refs,**FLAGS)
        r["receipt_sha256"]=commitment(r)
        db.execute("INSERT INTO receipts VALUES(?,?)",(r["seq"],pack(r)))
        after=replay(db)
    return dict(schema=1,kind="inpinity-pyramid-word-reward-result",
                receipt=r,state=after,**FLAGS)


def run(home,action,qid=None,aid=None,rid=None,language=None,word=None,sentence=None,
        related=None,related_language=None,preview_id=None,confirm=False):
    if action not in ("status","preview","record"):
        raise ValueError("invalid simulation action")
    home=Path(home)
    path=home/"pyramid-word-rewards"/"simulation.sqlite"
    if action=="status":
        if any(v is not None for v in (qid,aid,rid,language,word,sentence,related,related_language,preview_id)) or confirm:
            raise ValueError("unexpected simulation fields")
    elif action=="record":
        hash_id(preview_id)
        if confirm is not True:
            raise ValueError("explicit simulation confirmation required")
    elif preview_id is not None or confirm:
        raise ValueError("write fields not allowed for preview")
    if action=="record":
        refs=evidence(home,qid,aid,rid,language,word,sentence,related,related_language)
        # Reject a changed preview before creating an empty store.
        day=utc_day()
        if path.exists():
            with closing(ni.readonly(path)) as db:
                state=replay(db)
        else:
            state=replay()
        pre=preview(state,refs,day)
        if pre["preview_sha256"]!=preview_id or pre["status"]!="ready_for_explicit_simulation_confirmation":
            raise ValueError("simulation preview changed or blocked")
        with closing(ni.writable(path)) as db:
            return record(db,refs,day,preview_id,confirm)
    if path.exists():
        with closing(ni.readonly(path)) as db:
            state=replay(db)
    else:
        state=replay()
    if action=="status":
        return state
    refs=evidence(home,qid,aid,rid,language,word,sentence,related,related_language)
    return preview(state,refs,utc_day())
