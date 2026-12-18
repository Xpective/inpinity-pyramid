"""Read verified learning history and persist a consolidation checkpoint."""
import argparse
import json
from adaptive_learning import history
from semantic_learning import load
from knowledge_memory import Memory
from curriculum.consolidation import consolidate
from learning_cycle import persist

def main():
    p=argparse.ArgumentParser()
    for name in ("curriculum","artifacts","memory","output"):
        p.add_argument("--"+name,required=True)
    a=p.parse_args()
    curriculum=load(a.curriculum)
    memory=Memory(a.memory)
    try:
        memory.db.execute("BEGIN")
        result=consolidate(curriculum,history(memory,a.artifacts,curriculum))
        result["memory_checkpoint"]=memory.checkpoint()
    finally:
        memory.close()
    digest=persist(a.output,result)
    print(json.dumps({"sha256":digest,"unique_attempts":result["unique_attempts"],
                      "resolved_errors":result["resolved_errors"],"open_errors":result["open_errors"],
                      "memory_checkpoint":result["memory_checkpoint"]},indent=2))

if __name__=="__main__":
    main()
