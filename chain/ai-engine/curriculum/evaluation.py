from pyramid_language import commitment

def evaluate(tasks, answers):
    ids = [t["id"] for t in tasks]
    if len(set(ids)) != len(ids):
        raise ValueError("duplicate task")
    if not isinstance(answers, dict) or any(not isinstance(v,str) for v in answers.values()):
        raise ValueError("answers must map IDs to strings")
    results = [{"id": t["id"], "correct": answers.get(t["id"]) == t["answer"]} for t in tasks]
    return {"schema": 1, "task_commitment": commitment(tasks), "total": len(tasks),
            "correct": sum(r["correct"] for r in results), "results": results}
