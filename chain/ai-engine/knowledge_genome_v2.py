"""Extend a content-addressed V1 snapshot with replayed learning state."""
import argparse
import json
from pathlib import Path
from contextlib import closing
from knowledge_lab import connect
from knowledge_memory import Memory
from knowledge.merkle import Accumulator
from semantic_learning import load
from curriculum.semantic import build
from adaptive_learning import history
from evolution_controller import develop
from pyramid_language import commitment
from learning_cycle import persist

def assemble(base,graphs,curricula,memory,artifacts):
    if base.get("schema")!=1 or base.get("kind")!="offchain-knowledge-genome":
        raise ValueError("expected genome V1")
    checkpoint=memory.checkpoint()
    graph_map={commitment(g):g for g in graphs}
    curriculum_map={commitment(c):c for c in curricula}
    if not graph_map or not curriculum_map:
        raise ValueError("graphs and curricula required")
    records=[]
    for digest,c in sorted(curriculum_map.items()):
        g=graph_map.get(c["graph_sha256"])
        if g is None or build(g)!=c:
            raise ValueError("curriculum source mismatch")
        report=develop(c,history(memory,artifacts,c),checkpoint)
        records.append({"curriculum":digest,"graph":c["graph_sha256"],
                        "controller":commitment(report),
                        "schedule":report["schedule_sha256"],
                        "consolidation":report["consolidation_sha256"],
                        "attempts":report["schedule"]["unique_attempts"],
                        "open_errors":report["consolidation"]["open_errors"],
                        "resolved_errors":report["consolidation"]["resolved_errors"]})
    acc=Accumulator()
    for digest in sorted(graph_map):
        acc.append(["graph",digest])
    for record in records:
        acc.append(["learning",record])
    return {"schema":2,"kind":"offchain-knowledge-genome",
            "base_genome_sha256":commitment(base),"base":base,
            "memory_checkpoint":checkpoint,"graphs":sorted(graph_map),
            "learning":records,"learning_merkle":{"count":acc.count,"root":acc.root()},
            "status":"selected learning scope; historical V1 base; not consensus"}

def main():
    p=argparse.ArgumentParser()
    for name in ("base","memory","artifacts","output"):
        p.add_argument("--"+name,required=True)
    for name in ("graph","curriculum"):
        p.add_argument("--"+name,action="append",required=True)
    a=p.parse_args()
    base=load(a.base)
    graphs=[load(x) for x in a.graph]
    curricula=[load(x) for x in a.curriculum]
    with closing(connect(a.memory)) as db:
        db.execute("BEGIN")
        memory=Memory.__new__(Memory)
        memory.db=db
        report=assemble(base,graphs,curricula,memory,a.artifacts)
    print(json.dumps({"genome_sha256":persist(a.output,report),
        "base_genome_sha256":report["base_genome_sha256"],
        "memory_checkpoint":report["memory_checkpoint"],
        "graphs":len(report["graphs"]),"learning":report["learning"],
        "learning_merkle":report["learning_merkle"]},indent=2))

if __name__=="__main__":
    main()
