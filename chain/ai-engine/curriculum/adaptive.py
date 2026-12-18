"""Deterministic error-driven recall scheduling over verified attempts."""
from curriculum.semantic import examine
from pyramid_language import commitment

def plan(curriculum,reports):
    tasks=curriculum["tasks"]
    if not tasks or len({t["id"] for t in tasks})!=len(tasks):
        raise ValueError("invalid curriculum")
    state={t["id"]:{"attempts":0,"errors":0,"streak":0,"due":0} for t in tasks}
    seen=set()
    cycle=0
    for report in reports:
        if examine(curriculum,report["answers"])!=report:
            raise ValueError("evaluation mismatch")
        digest=commitment(report)
        if digest in seen:
            continue
        seen.add(digest)
        cycle+=1
        for result in report["results"]:
            tid=result["id"]
            if tid not in report["answers"]:
                continue
            s=state[tid]
            s["attempts"]+=1
            if result["correct"]:
                s["streak"]+=1
                s["due"]=cycle+min(32,2**min(5,s["streak"]-1))
            else:
                s["errors"]+=1
                s["streak"]=0
                s["due"]=cycle+1
    next_cycle=cycle+1
    due=[t for t in tasks if state[t["id"]]["due"]<=next_cycle]
    due.sort(key=lambda t:(-state[t["id"]]["errors"],state[t["id"]]["due"],t["id"]))
    return {"schema":1,"curriculum_sha256":commitment(curriculum),
            "unique_attempts":cycle,"next_cycle":next_cycle,"state":state,
            "due_tasks":[{k:v for k,v in t.items() if k!="answer"} for t in due],
            "status":"logical-cycle recall schedule; not semantic mastery"}
