"""Explicit bounded research cycle and append-only finding revisions.

Every historical report is replayed from its pinned evidence selection.
No private key use, automatic certification, model updates or token rights.
"""
from pathlib import Path
from math import isqrt
from knowledge import mathematical_graph as graph, mathematical_hypotheses as hypotheses

MAX_REVISIONS=16
ZERO="0"*64

def question(request):
    # A larger prime inventory may answer the same Fibonacci primality
    # question; all other supported requests have exact stable identity.
    if request["kind"]=="fibonacci-prime-v1":
        return {"kind":request["kind"],"fibonacci_task":request["fibonacci_task"]}
    return request

def evaluate(home,selection,selection_pin,request,request_pin):
    p=graph._scripts()
    report=hypotheses.evaluate(graph.build(home,selection,selection_pin),request,request_pin)
    b=report["body"];proposal=None
    if b["verdict"]=="inconclusive" and request["kind"]=="fibonacci-prime-v1":
        limit=isqrt(int(b["witness"]["value"]))
        if 2<=limit<=10000 and limit>b["witness"]["tested_prime_limit"]:
            proposal=p.task("prime-list-v1",{"limit":limit})
    body={"schema":"inpinity.mathematical-research-cycle.v1","question_sha256":p.digest(question(request)),
          "selection_sha256":selection_pin,"hypothesis_review":report,
          "next_task_proposal":proposal,"next_task_sha256":None if proposal is None else p.digest(proposal),
          "decision":"recordable-reviewed-finding" if b["verdict"]!="inconclusive" else "additional-evidence-needed",
          "certificate_admission_required_for_new_tasks":True,"automatic_task_execution":False,
          "automatic_learning":False,"model_weights_mutated":False,"economic_rights":False,"production_authorized":False}
    return {"body":body,"cycle_sha256":p.digest(body)}

def revision_file(path,seq):return path/("finding-%04d.json"%seq)

def transition(previous,current,reason):
    p=graph._scripts()
    if previous is None:
        p.require(reason=="initial","first revision requires initial reason");return
    p.require(reason in ("additional-evidence","corrected-selection"),"revision reason")
    a=previous["body"];b=current["body"]
    p.require(a["question_sha256"]==b["question_sha256"] and a["selection_sha256"]!=b["selection_sha256"],"revision must retain question and change selection")
    av=a["hypothesis_review"]["body"]["verdict"];bv=b["hypothesis_review"]["body"]["verdict"]
    # A sound exact decisive result cannot be contradicted by another
    # valid certificate. Fail closed; do not silently rewrite history.
    p.require(av=="inconclusive" or av==bv,"decisive finding conflict or regression")

def replay(home,path,head):
    p=graph._scripts();w=p.w;path=Path(path).absolute();w.folder(path)
    entries=sorted(path.iterdir());p.require(len(entries)<=MAX_REVISIONS,"finding revision budget")
    previous=None;prior=ZERO;out=[]
    for i,file in enumerate(entries,1):
        p.require(file==revision_file(path,i),"finding sequence")
        envelope=w.read(file,1024*1024);b=envelope["body"]
        p.require(set(envelope)=={"body","revision_sha256"} and p.digest(b)==envelope["revision_sha256"]
                  and set(b)=={"schema","sequence","previous","reason","selection","selection_sha256","request","request_sha256","cycle"}
                  and b["schema"]=="inpinity.mathematical-finding.revision.v1" and b["sequence"]==i and b["previous"]==prior,"finding revision identity")
        current=evaluate(home,b["selection"],b["selection_sha256"],b["request"],b["request_sha256"])
        p.require(current==b["cycle"],"finding historical replay mismatch")
        transition(previous,current,b["reason"]);previous=current;prior=envelope["revision_sha256"]
        out.append({"sequence":i,"revision_sha256":prior,"reason":b["reason"],"cycle":current})
    p.require(prior==head,"finding head mismatch")
    return out,previous

def append(home,path,head,selection,selection_pin,request,request_pin,cycle_pin,reason,confirm=False):
    p=graph._scripts();w=p.w
    p.require(confirm is True and p.c.hexkey(head) and p.c.hexkey(cycle_pin),"explicit finding confirmation and pins")
    revisions,previous=replay(home,path,head)
    p.require(len(revisions)<MAX_REVISIONS,"finding revision budget")
    current=evaluate(home,selection,selection_pin,request,request_pin)
    p.require(current["cycle_sha256"]==cycle_pin,"cycle pin mismatch")
    transition(previous,current,reason)
    body={"schema":"inpinity.mathematical-finding.revision.v1","sequence":len(revisions)+1,"previous":head,"reason":reason,
          "selection":selection,"selection_sha256":selection_pin,"request":request,"request_sha256":request_pin,"cycle":current}
    envelope={"body":body,"revision_sha256":p.digest(body)}
    p.require(len(w.canonical(envelope))<=1024*1024,"finding record budget")
    w.write_new(revision_file(Path(path).absolute(),body["sequence"]),envelope)
    return envelope

def run(home,action,selection=None,selection_pin=None,request=None,request_pin=None,journal=None,head=None,cycle_pin=None,reason=None,confirm=False):
    p=graph._scripts();w=p.w
    if action=="verify":
        p.require(journal is not None and p.c.hexkey(head) and not confirm and all(v is None for v in (selection,selection_pin,request,request_pin,cycle_pin,reason)),"finding history verify inputs")
        revisions,_=replay(home,journal,head)
        body={"schema":"inpinity.mathematical-finding.history.v1","head":head,"revisions":revisions,
              "all_revisions_recomputed":True,"automatic_learning":False,"economic_rights":False,"production_authorized":False}
        return {"body":body,"report_sha256":p.digest(body)}
    p.require(action in ("review","record") and selection is not None and request is not None and p.c.hexkey(selection_pin) and p.c.hexkey(request_pin),"research cycle inputs")
    sel=w.read(selection,65536);req=w.read(request,65536)
    if action=="review":
        p.require(not confirm and all(v is None for v in (journal,head,cycle_pin,reason)),"review is read only")
        return evaluate(home,sel,selection_pin,req,request_pin)
    p.require(journal is not None,"existing dedicated journal directory required")
    return append(home,journal,head,sel,selection_pin,req,request_pin,cycle_pin,reason,confirm)
