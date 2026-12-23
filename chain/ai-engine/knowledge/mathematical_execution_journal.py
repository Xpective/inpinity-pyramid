"""Persistent unsigned research execution with detached plan and progress pins.
Single local coordinator. Replaying a checkpoint costs computation; budgets
bound selected tasks, not total replay CPU, memory, or elapsed time.
"""
from pathlib import Path
import os
from knowledge import mathematical_graph as graph, mathematical_executor as executor

MAX_RECORD=512*1024

def file(root,i):return root/("result-%04d.json"%(i+1))

def init(home,inventory,inventory_pin,queue_pin,max_tasks,max_limit_sum,root,confirm=False):
    p=graph._scripts();w=p.w
    p.require(confirm is True,"explicit execution approval")
    work=executor.plan(home,inventory,inventory_pin,queue_pin,max_tasks,max_limit_sum)
    root=Path(root).absolute()
    p.require(root.parent.resolve()==root.parent and not root.resolve().is_relative_to(Path(home).resolve()),"fresh work directory outside AI home")
    root.mkdir(mode=0o700)
    w.write_new(root/"plan.json",work)
    return {"plan_sha256":p.digest(work),"progress_head":p.digest(work),"selected_tasks":len(work["tasks"])}

def load(home,inventory,root,plan_pin):
    p=graph._scripts();w=p.w;root=Path(root).absolute();w.folder(root)
    work=w.read(root/"plan.json",MAX_RECORD)
    p.require(p.digest(work)==plan_pin,"execution plan pin")
    rebuilt=executor.plan(home,inventory,work["inventory_sha256"],work["queue_sha256"],work["max_tasks"],work["max_prime_limit_sum"])
    p.require(work==rebuilt,"execution plan no longer matches queue")
    files=sorted(x for x in root.iterdir() if x.name!="plan.json")
    p.require(len(files)<=len(work["tasks"]),"execution inventory")
    head=plan_pin;results=[]
    for i,f in enumerate(files):
        p.require(f==file(root,i),"execution record sequence")
        envelope=w.read(f,MAX_RECORD)
        result=executor.evaluate(work["tasks"][i])
        body={"schema":"inpinity.research-execution-checkpoint.v1","plan_sha256":plan_pin,"sequence":i+1,"previous":head,"result":result}
        expected={"body":body,"checkpoint_sha256":p.digest(body)}
        p.require(envelope==expected,"execution checkpoint replay mismatch")
        head=expected["checkpoint_sha256"];results.append(result)
    return work,results,head

def status(work,results,head,plan_pin):
    p=graph._scripts()
    complete=len(results)==len(work["tasks"])
    body={"schema":"inpinity.research-execution-progress.v1","plan_sha256":plan_pin,"progress_head":head,
          "completed_tasks":len(results),"selected_tasks":len(work["tasks"]),
          "prime_limit_sum":sum(t["estimated_limit"] for t in work["tasks"][:len(results)]),
          "complete":complete,"final_report":executor.report(work,results) if complete else None,
          "all_saved_results_recomputed":True,"reviewer_quorum_verified":False,
          "automatic_admission":False,"economic_rights":False,"production_authorized":False}
    return {"body":body,"report_sha256":p.digest(body)}

def run(home,inventory,root,plan_pin,action,head=None,max_new=None,confirm=False):
    p=graph._scripts();w=p.w
    p.require(action in ("inspect","resume") and p.c.hexkey(plan_pin),"execution journal input")
    if action=="inspect":p.require(not confirm and max_new is None and (head is None or p.c.hexkey(head)),"read-only inspect")
    else:p.require(confirm is True and p.c.hexkey(head) and type(max_new) is int and 1<=max_new<=4,"resume approval and budget")
    work,results,current=load(home,inventory,root,plan_pin)
    if head is not None:p.require(current==head,"execution progress head mismatch")
    if action=="resume":
        root=Path(root).absolute()
        end=min(len(results)+max_new,len(work["tasks"]))
        for i in range(len(results),end):
            result=executor.evaluate(work["tasks"][i])
            body={"schema":"inpinity.research-execution-checkpoint.v1","plan_sha256":plan_pin,"sequence":i+1,"previous":current,"result":result}
            current=p.digest(body);value={"body":body,"checkpoint_sha256":current}
            p.require(len(w.canonical(value))<=MAX_RECORD,"execution checkpoint size")
            w.write_new(file(root,i),value);results.append(result)
    return status(work,results,current,plan_pin)
