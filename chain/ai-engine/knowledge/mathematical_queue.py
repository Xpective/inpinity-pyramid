"""Read-only prioritization of replayed finding journals, not a scheduler."""
from pathlib import Path
from knowledge import mathematical_cycle as cycle, mathematical_graph as graph

MAX_JOURNALS=8

def build(home,inventory,pin):
    p=graph._scripts();require=p.require
    require(type(inventory) is list and 1<=len(inventory)<=MAX_JOURNALS and p.digest(inventory)==pin,"research inventory pin")
    require(all(type(x) is dict and set(x)=={"journal","head"} and type(x["journal"]) is str and 0<len(x["journal"])<=4096 and p.c.hexkey(x["head"]) for x in inventory),"research inventory fields")
    heads=[x["head"] for x in inventory]
    require(heads==sorted(set(heads)),"research journal order")
    findings=[];tasks={};seen=set()
    for x in inventory:
        history,last=cycle.replay(home,Path(x["journal"]),x["head"])
        require(last is not None,"empty research journal")
        b=last["body"];question=b["question_sha256"]
        require(question not in seen,"duplicate research question");seen.add(question)
        verdict=b["hypothesis_review"]["body"]["verdict"]
        proposal=b["next_task_proposal"];tp=b["next_task_sha256"]
        require((proposal is None)==(tp is None),"proposal identity")
        if proposal is not None:
            p.validate_task(proposal,tp)
            require(verdict=="inconclusive" and proposal["kind"]=="prime-list-v1","queue task scope")
            item=tasks.setdefault(tp,{"task_sha256":tp,"task":proposal,"questions":[],"estimated_limit":proposal["parameters"]["limit"]})
            item["questions"].append(question)
        findings.append({"question_sha256":question,"head":x["head"],"verdict":verdict,"revisions":history,
                         "state":"resolved" if verdict!="inconclusive" else "proposal-ready" if proposal is not None else "blocked"})
    items=list(tasks.values())
    for item in items:item["questions"].sort()
    items.sort(key=lambda t:(-len(t["questions"]),t["estimated_limit"],t["task_sha256"]))
    for i,item in enumerate(items,1):item["priority"]=i
    findings.sort(key=lambda x:x["question_sha256"])
    body={"schema":"inpinity.research-queue.v1","inventory_sha256":pin,"findings":findings,"tasks":items,
          "priority_policy":"more-dependent-questions-then-smaller-prime-limit-then-task-pin-v1",
          "all_journals_recomputed":True,"automatic_task_execution":False,"automatic_learning":False,
          "economic_rights":False,"production_authorized":False}
    require(len(p.w.canonical(body))<=4*1024*1024,"queue report budget")
    return {"body":body,"report_sha256":p.digest(body)}

def run(home,inventory,pin):
    p=graph._scripts()
    return build(home,p.w.read(inventory,65536),pin)
