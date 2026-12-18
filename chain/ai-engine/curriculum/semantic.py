"""Source recall exercises, not independent semantic comprehension tests."""
from pyramid_language import commitment
from curriculum.evaluation import evaluate

def build(graph):
    tasks=[]
    for node in graph["nodes"]:
        if node["kind"]!="sense":
            continue
        glosses=node["sense"].get("glosses",[])
        if not glosses:
            continue
        task={"kind":"source_gloss_recall","sense_id":node["id"],
              "prompt":{"word":node["origin"]["word"],"language":node["origin"]["language"],
                        "source":node["origin"]["source"],"line":node["origin"]["line"],"sense_index":node["index"]},
              "answer":"; ".join(glosses)}
        tasks.append(dict(task,id=commitment(task)))
    tasks.sort(key=lambda t:t["id"])
    if len({t["id"] for t in tasks})!=len(tasks):
        raise ValueError("duplicate task")
    return {"schema":1,"graph_sha256":commitment(graph),"tasks":tasks}

def examine(curriculum,answers):
    tasks=curriculum["tasks"]
    if not tasks or not isinstance(answers,dict) or set(answers)-{t["id"] for t in tasks}:
        raise ValueError("empty curriculum or unknown answer ID")
    report=evaluate(tasks,answers)
    report["curriculum_sha256"]=commitment(curriculum)
    report["answers"]=answers
    report["kind"]="source recall; not independent benchmark"
    return report
