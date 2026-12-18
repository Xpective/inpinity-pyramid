"""Derive correction history without changing source assertions."""
from curriculum.adaptive import plan
from pyramid_language import commitment

def consolidate(curriculum,reports):
    schedule=plan(curriculum,reports)
    states={t["id"]:{"open_errors":[],"corrections":[]} for t in curriculum["tasks"]}
    seen=set()
    cycle=0
    for item in reports:
        session,report=item if isinstance(item,tuple) else (None,item)
        digest=commitment(report)
        key=("legacy",digest) if session is None else ("session",session)
        if key in seen:
            continue
        seen.add(key)
        cycle+=1
        for result in report["results"]:
            tid=result["id"]
            if tid not in report["answers"]:
                continue
            state=states[tid]
            event={"cycle":cycle,"session_id":session,"evaluation_sha256":digest}
            if result["correct"]:
                if state["open_errors"]:
                    state["corrections"].append({"errors":state["open_errors"],"resolution":event})
                    state["open_errors"]=[]
            else:
                state["open_errors"].append(event)
    return {"schema":1,"kind":"recall-consolidation","curriculum_sha256":commitment(curriculum),
            "schedule_sha256":commitment(schedule),"unique_attempts":cycle,"tasks":states,
            "resolved_errors":sum(len(c["errors"]) for s in states.values() for c in s["corrections"]),
            "open_errors":sum(len(s["open_errors"]) for s in states.values()),
            "status":"source recall corrections; not factual verification"}
