"""Build curricula and record source-recall attempts in the existing evidence ledger."""
import argparse
import json
from pathlib import Path
from curriculum.semantic import build,examine
from knowledge_memory import Memory
from learning_cycle import persist
from pyramid_language import commitment

def load(path):
    path=Path(path)
    value=json.loads(path.read_text(encoding="utf-8"))
    if commitment(value)!=path.stem:
        raise ValueError("artifact hash mismatch")
    return value

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--graph",required=True)
    p.add_argument("--output",required=True)
    p.add_argument("--answers")
    p.add_argument("--memory")
    a=p.parse_args()
    curriculum=build(load(a.graph))
    digest=persist(a.output,curriculum)
    result={"curriculum_sha256":digest,"tasks":[{k:v for k,v in t.items() if k!="answer"} for t in curriculum["tasks"]]}
    if a.answers:
        answers=json.loads(Path(a.answers).read_text(encoding="utf-8"))
        report=examine(curriculum,answers)
        result["evaluation"]=report
        result["evaluation_sha256"]=persist(a.output,report)
        if a.memory:
            memory=Memory(a.memory)
            try:
                memory.checkpoint()
                result["evidence"]=memory.append({"kind":"source_recall_attempt","evaluation_sha256":result["evaluation_sha256"]},"semantic_learning/v1")
                result["memory"]=memory.checkpoint()
            finally:
                memory.close()
    print(json.dumps(result,ensure_ascii=False,indent=2))

if __name__=="__main__":
    main()
