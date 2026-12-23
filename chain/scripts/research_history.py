"""Pinned assignment and append-only research reviews.

Explicit local coordination; no remote scheduler, worker reward or
proof of physical effort. Historical report pins are retained externally.
"""
import argparse,json
from pathlib import Path
import canonical_work as w
import canonical_contributions as c
from block_evidence import ROOT,require,digest

MAX_HISTORY=64
MAX_REPORT=512*1024

def assignment(job,roster):
    jp=digest(job);rp=digest(roster)
    require(job==w.plan(job["digits"],job["batch"]) and roster==c.roster(jp,roster["keys"]),"assignment inputs")
    return {"schema":"inpinity.research-assignment.v1","genesis_root":ROOT,"plan_sha256":jp,"roster_sha256":rp,
            "algorithm":"ordered-round-robin-v1","assignments":[{"index":i,"range":interval,"worker_public_key":roster["keys"][i%len(roster["keys"])]}
                         for i,interval in enumerate(job["ranges"])],
            "network_scheduler":False,"economic_rights":False,"production_authorized":False}

def load_assignment(path,pin,job,roster):
    a=w.read(path,MAX_REPORT)
    require(a==assignment(job,roster) and digest(a)==pin,"assignment pin mismatch")
    return a

def review(job,roster,a,archive):
    require(a==assignment(job,roster),"assignment mismatch")
    contributions,_=c.records(archive,job,roster)
    require(bool(contributions),"no reviewed contributions")
    counts={key:{"worker_public_key":key,"assigned_intervals":0,"reviewed_intervals":0,"reviewed_terms":0} for key in roster["keys"]}
    for x in a["assignments"]:counts[x["worker_public_key"]]["assigned_intervals"]+=1
    for v in contributions:
        slot=a["assignments"][v["index"]]
        require(v["worker_public_key"]==slot["worker_public_key"] and v["range"]==slot["range"],"worker not assigned to interval")
        row=counts[v["worker_public_key"]];row["reviewed_intervals"]+=1;row["reviewed_terms"]+=v["range"][1]-v["range"][0]
    return {"schema":"inpinity.research-review.v1","genesis_root":ROOT,"plan_sha256":digest(job),
            "roster_sha256":digest(roster),"assignment_sha256":digest(a),"target_digits":job["digits"],
            "reviewed_intervals":len(contributions),"total_intervals":len(a["assignments"]),
            "all_intervals_covered":len(contributions)==len(a["assignments"]),
            "contributions":contributions,"workers":[counts[key] for key in roster["keys"]],
            "signatures_verified":True,"each_interval_recomputed":True,"final_prefix_verified":False,
            "human_identity_authenticated":False,"proof_of_effort":False,"learning_mutated":False,
            "economic_rights":False,"production_authorized":False}

def verify_review(v,job,roster,a):
    # Historical report consistency only. Current archive is independently
    # recomputed by review(); the report is not an arithmetic proof itself.
    require(v["schema"]=="inpinity.research-review.v1" and v["genesis_root"]==ROOT
            and v["plan_sha256"]==digest(job) and v["roster_sha256"]==digest(roster)
            and v["assignment_sha256"]==digest(a) and v["target_digits"]==job["digits"]
            and v["total_intervals"]==len(a["assignments"]) and v["signatures_verified"] is True
            and v["each_interval_recomputed"] is True and all(v[x] is False for x in
            ("final_prefix_verified","human_identity_authenticated","proof_of_effort","learning_mutated","economic_rights","production_authorized")),"historical review scope")
    parts=v["contributions"]
    require(type(parts) is list and 1<=len(parts)<=len(a["assignments"]) and v["reviewed_intervals"]==len(parts)
            and v["all_intervals_covered"] is (len(parts)==len(a["assignments"])),"historical coverage")
    counts={key:{"worker_public_key":key,"assigned_intervals":0,"reviewed_intervals":0,"reviewed_terms":0} for key in roster["keys"]}
    for x in a["assignments"]:counts[x["worker_public_key"]]["assigned_intervals"]+=1
    prev=-1
    for p in parts:
        i=p["index"]
        require(type(i) is int and prev<i<len(a["assignments"]),"historical interval order")
        slot=a["assignments"][i]
        require(p["worker_public_key"]==slot["worker_public_key"] and p["range"]==slot["range"]
                and c.hexkey(p["part_sha256"]) and c.hexkey(p["contribution_sha256"]),"historical contribution identity")
        row=counts[p["worker_public_key"]];row["reviewed_intervals"]+=1;row["reviewed_terms"]+=p["range"][1]-p["range"][0];prev=i
    require(v["workers"]==[counts[key] for key in roster["keys"]],"historical worker counts")

def history_path(path,seq):return path/("review-%04d.json"%seq)
def load_history(path,expected_head,job,roster,a):
    w.folder(path)
    entries=sorted(path.iterdir())
    require(len(entries)<=MAX_HISTORY,"history budget")
    prior="0"*64;last=None
    for i,p in enumerate(entries,1):
        require(p==history_path(path,i),"history file sequence")
        envelope=w.read(p,MAX_REPORT);body=envelope["body"]
        require(set(envelope)=={"body","checkpoint_sha256"} and digest(body)==envelope["checkpoint_sha256"]
                and body["schema"]=="inpinity.research-history.v1" and body["sequence"]==i and body["previous"]==prior,
                "history chain")
        v=body["review"];verify_review(v,job,roster,a)
        if last is not None:
            current={x["index"]:x for x in v["contributions"]}
            require(len(current)>len(last["contributions"]) and all(current.get(x["index"])==x for x in last["contributions"]),"historical contribution rollback or replacement")
        last=v;prior=envelope["checkpoint_sha256"]
    require(prior==expected_head,"history head mismatch")
    return len(entries),last

def append_history(path,head,job,roster,a,archive):
    seq,last=load_history(path,head,job,roster,a)
    require(seq<MAX_HISTORY,"history budget")
    v=review(job,roster,a,archive)
    if last is not None:
        current={x["index"]:x for x in v["contributions"]}
        require(len(current)>len(last["contributions"]) and all(current.get(x["index"])==x for x in last["contributions"]),"no new immutable contributions")
    body={"schema":"inpinity.research-history.v1","sequence":seq+1,"previous":head,"review":v}
    envelope={"body":body,"checkpoint_sha256":digest(body)}
    require(len(w.canonical(envelope))<=MAX_REPORT,"history report size")
    w.write_new(history_path(path,seq+1),envelope)
    return envelope

def context(job,roster,a,archive,path,head):
    seq,last=load_history(path,head,job,roster,a)
    require(seq>0,"empty research history")
    current=review(job,roster,a,archive)
    require(current==last,"current archive differs from historical head; append a review first")
    body={"schema":"inpinity.research-center.v1","history_head":head,"checkpoints":seq,"review":current,
          "archive_recomputed":True,"history_externally_pinned":True,"learning_mutated":False,
          "economic_rights":False,"production_authorized":False}
    return {"body":body,"report_sha256":digest(body)}

def inputs(job_path,pin,roster_path,rp,assignment_path,ap):
    job=w.load(job_path.absolute(),pin);roster=c.load_roster(roster_path,pin,rp)
    return job,roster,load_assignment(assignment_path,ap,job,roster)

def main():
    p=argparse.ArgumentParser(description=__doc__);sub=p.add_subparsers(dest="action",required=True)
    for action in ("assign","worker","append","context"):
        q=sub.add_parser(action);q.add_argument("--job",type=Path,required=True);q.add_argument("--pin",required=True)
        q.add_argument("--roster",type=Path,required=True);q.add_argument("--roster-pin",required=True)
        if action=="assign":q.add_argument("--output",type=Path,required=True)
        else:
            q.add_argument("--assignment",type=Path,required=True);q.add_argument("--assignment-pin",required=True)
            if action=="worker":
                q.add_argument("--key",type=Path,required=True);q.add_argument("--index",type=int,required=True);q.add_argument("--output",type=Path,required=True)
            else:
                q.add_argument("--archive",type=Path,required=True);q.add_argument("--history",type=Path,required=True);q.add_argument("--head",required=True)
    args=p.parse_args()
    job=w.load(args.job.absolute(),args.pin);reg=c.load_roster(args.roster,args.pin,args.roster_pin)
    if args.action=="assign":
        a=assignment(job,reg);w.write_new(args.output,a);out={"assignment_sha256":digest(a)}
    else:
        a=load_assignment(args.assignment,args.assignment_pin,job,reg)
        if args.action=="worker":
            key=c.read_key(args.key);i=args.index
            require(0<=i<len(a["assignments"]) and c.public(key)==a["assignments"][i]["worker_public_key"],"worker not assigned")
            envelope=c.sign(job,reg,w.task(job,i),key);w.write_new(args.output,envelope);out={"contribution_sha256":digest(envelope)}
        elif args.action=="append":out=append_history(args.history.absolute(),args.head,job,reg,a,args.archive.absolute())
        else:out=context(job,reg,a,args.archive.absolute(),args.history.absolute(),args.head)
    print(json.dumps(out,indent=2,sort_keys=True))
if __name__=="__main__":main()
