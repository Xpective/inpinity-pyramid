import argparse
import json
from pathlib import Path
from curriculum.alphabet_learning import exercises as alphabet_tasks
from curriculum.word_learning import exercises as word_tasks
from curriculum.evaluation import evaluate
from knowledge.graph import lexical_graph
from linguistics.word_roots import root_families
from pyramid_language import commitment
from knowledge_memory import Memory

def load_entries():
    root = Path(__file__).resolve().parent / "datasets"
    entries = []
    for lang in ("hebrew","greek"):
        entries.extend(json.loads((root/lang/"seed.json").read_text(encoding="utf-8")))
    return entries

def build_tasks(entries):
    return alphabet_tasks("he") + alphabet_tasks("gr") + word_tasks(entries)

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--answers", type=Path)
    parser.add_argument("--memory", type=Path)
    args = parser.parse_args()
    entries = load_entries()
    tasks = build_tasks(entries)
    report = {"schema":1,"dataset_sha256":commitment(entries),"task_count":len(tasks),
              "root_families":[{"script":k[0],"root":k[1],"words":v} for k,v in root_families(entries).items()],
              "graph_edges":len(lexical_graph(entries)), "dataset_status":"unreviewed editorial seed"}
    if args.answers:
        report["evaluation"] = evaluate(tasks,json.loads(args.answers.read_text(encoding="utf-8")))
    else:
        report["tasks"] = [{k:v for k,v in t.items() if k != "answer"} for t in tasks]
    output = {"report":report,"sha256":commitment(report)}
    if args.memory:
        memory = Memory(args.memory)
        try:
            output["record"] = memory.append(report,"learning center v1; unreviewed")
            output["checkpoint"] = memory.checkpoint()
        finally:
            memory.close()
    print(json.dumps(output,ensure_ascii=False,indent=2))

if __name__ == "__main__":
    main()
