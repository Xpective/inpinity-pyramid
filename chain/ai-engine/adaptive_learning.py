"""Replay committed recall attempts from the existing evidence ledger."""
import argparse
import json
from pathlib import Path
from curriculum.adaptive import plan
from curriculum.sessions import SOURCE, claim_for
from semantic_learning import load
from knowledge_memory import Memory
from learning_cycle import persist
from pyramid_language import commitment

def history(memory,artifacts,curriculum):
    memory.checkpoint()
    reports=[]
    for (payload,) in memory.db.execute("SELECT payload FROM evidence ORDER BY seq"):
        record=json.loads(payload)
        claim=record["claim"]
        legacy=record["source"]=="semantic_learning/v1" and claim.get("kind")=="source_recall_attempt"
        session=record["source"]==SOURCE and claim.get("kind")=="source_recall_session"
        if not (legacy or session):
            continue
        digest=claim["evaluation_sha256"]
        if len(digest)!=64 or any(c not in "0123456789abcdef" for c in digest):
            raise ValueError("invalid evaluation digest")
        report=load(Path(artifacts)/(digest+".json"))
        if session and claim_for(claim["session_id"],report)!=claim:
            raise ValueError("session commitment mismatch")
        if report["curriculum_sha256"]==commitment(curriculum):
            reports.append((claim["session_id"],report) if session else report)
    return reports

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--curriculum",required=True)
    p.add_argument("--artifacts",required=True)
    p.add_argument("--memory",required=True)
    p.add_argument("--output",required=True)
    a=p.parse_args()
    curriculum=load(a.curriculum)
    memory=Memory(a.memory)
    try:
        memory.db.execute("BEGIN")
        reports=history(memory,a.artifacts,curriculum)
        result=plan(curriculum,reports)
        result["memory_checkpoint"]=memory.checkpoint()
    finally:
        memory.close()
    print(json.dumps({"sha256":persist(a.output,result),**result},ensure_ascii=False,indent=2))

if __name__=="__main__":
    main()
