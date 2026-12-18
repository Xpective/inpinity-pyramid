"""Deterministic, read-only coordination of recall development."""
import argparse
import json
from adaptive_learning import history
from semantic_learning import load
from knowledge_memory import Memory
from curriculum.adaptive import plan
from curriculum.consolidation import consolidate
from pyramid_language import commitment
from learning_cycle import persist

def develop(curriculum,reports,checkpoint):
    reports=list(reports)
    schedule=plan(curriculum,reports)
    correction=consolidate(curriculum,reports)
    if correction["schedule_sha256"]!=commitment(schedule):
        raise ValueError("schedule mismatch")
    due=[]
    for task in schedule["due_tasks"]:
        tid=task["id"]
        state=schedule["state"][tid]
        reason=("unresolved_error" if correction["tasks"][tid]["open_errors"]
                else "unseen" if not state["attempts"] else "scheduled_review")
        due.append({"task":task,"reason":reason})
    return {"schema":1,"kind":"recall-evolution-plan",
            "curriculum_sha256":commitment(curriculum),
            "memory_checkpoint":checkpoint,
            "schedule":schedule,"consolidation":correction,
            "schedule_sha256":commitment(schedule),
            "consolidation_sha256":commitment(correction),
            "next_actions":due,
            "decision":"review" if due else "wait_for_review_cycle",
            "status":"planning only; no model promotion or consensus authority"}

def main():
    p=argparse.ArgumentParser()
    for name in ("curriculum","artifacts","memory","output"):
        p.add_argument("--"+name,required=True)
    a=p.parse_args()
    curriculum=load(a.curriculum)
    memory=Memory(a.memory)
    try:
        memory.db.execute("BEGIN")
        report=develop(curriculum,history(memory,a.artifacts,curriculum),memory.checkpoint())
    finally:
        memory.close()
    print(json.dumps({"sha256":persist(a.output,report),
        "next_cycle":report["schedule"]["next_cycle"],
        "resolved_errors":report["consolidation"]["resolved_errors"],
        "open_errors":report["consolidation"]["open_errors"],
        "decision":report["decision"],"next_actions":report["next_actions"],
        "memory_checkpoint":report["memory_checkpoint"]},ensure_ascii=False,indent=2))

if __name__=="__main__":
    main()
