"""Explicit bounded execution of a freshly replayed local queue. Unsigned results only."""
from knowledge import mathematical_graph as graph, mathematical_queue as queue

def plan(home,inventory,inventory_pin,queue_pin,max_tasks,max_limit_sum):
    p=graph._scripts();require=p.require
    require(p.c.hexkey(queue_pin),"queue pin")
    require(type(max_tasks) is int and 1<=max_tasks<=4 and type(max_limit_sum) is int and 2<=max_limit_sum<=20000,"executor budget")
    q=queue.run(home,inventory,inventory_pin)
    require(q["report_sha256"]==queue_pin,"queue changed")
    tasks=[];spent=0
    for t in q["body"]["tasks"]:
        limit=t["estimated_limit"]
        if len(tasks)>=max_tasks or spent+limit>max_limit_sum:break
        p.validate_task(t["task"],t["task_sha256"])
        require(t["task"]["kind"]=="prime-list-v1" and t["task"]["parameters"]["limit"]==limit,"executor task scope")
        tasks.append(t);spent+=limit
    return {"schema":"inpinity.research-execution-plan.v1","queue_sha256":queue_pin,"inventory_sha256":inventory_pin,
            "max_tasks":max_tasks,"max_prime_limit_sum":max_limit_sum,"queue_task_count":len(q["body"]["tasks"]),"tasks":tasks,
            "budget_units":"sum-of-prime-limits-not-time-or-memory","production_authorized":False}

def evaluate(t):
    p=graph._scripts()
    v=p.evaluate(t["task"],t["task_sha256"])
    return {"task_sha256":t["task_sha256"],"priority":t["priority"],"result":v,"result_sha256":p.digest(v)}

def report(work,results):
    p=graph._scripts()
    p.require(len(results)==len(work["tasks"]),"incomplete execution")
    body={"schema":"inpinity.research-execution.v1","queue_sha256":work["queue_sha256"],"inventory_sha256":work["inventory_sha256"],
          "max_tasks":work["max_tasks"],"max_prime_limit_sum":work["max_prime_limit_sum"],
          "prime_limit_sum":sum(t["estimated_limit"] for t in work["tasks"]),
          "results":results,"remaining_tasks":work["queue_task_count"]-len(results),
          "budget_units":"sum-of-prime-limits-not-time-or-memory","reviewer_quorum_verified":False,
          "automatic_admission":False,"automatic_learning":False,"economic_rights":False,"production_authorized":False}
    return {"body":body,"report_sha256":p.digest(body)}

def run(home,inventory,inventory_pin,queue_pin,max_tasks,max_limit_sum,confirm=False):
    p=graph._scripts();p.require(confirm is True,"explicit execution approval")
    work=plan(home,inventory,inventory_pin,queue_pin,max_tasks,max_limit_sum)
    return report(work,[evaluate(t) for t in work["tasks"]])
